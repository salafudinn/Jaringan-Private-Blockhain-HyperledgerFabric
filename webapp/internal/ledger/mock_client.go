package ledger

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"sync"
	"time"

	"supplychain-webapp/internal/model"
)

type persistedMockState struct {
	Items   map[string]model.SupplyItem      `json:"items"`
	History map[string][]model.HistoryRecord `json:"history"`
	Seq     uint64                           `json:"seq"`
}

// MockClient simulates the supplychain chaincode ledger in memory with optional JSON persistence.
type MockClient struct {
	mu       sync.RWMutex
	items    map[string]model.SupplyItem
	history  map[string][]model.HistoryRecord
	seq      uint64
	dataFile string
}

// NewMockClient initializes a race-safe mock ledger with optional JSON persistence and seed items.
func NewMockClient(dataFile string, seeds []model.SupplyItem) (*MockClient, error) {
	m := &MockClient{
		items:    make(map[string]model.SupplyItem),
		history:  make(map[string][]model.HistoryRecord),
		dataFile: dataFile,
	}

	if dataFile != "" {
		if raw, err := os.ReadFile(dataFile); err == nil {
			var loaded persistedMockState
			if err := json.Unmarshal(raw, &loaded); err != nil {
				return nil, fmt.Errorf("parse mock data file %s: %w", dataFile, err)
			}
			if loaded.Items != nil {
				m.items = loaded.Items
			}
			if loaded.History != nil {
				m.history = loaded.History
			}
			m.seq = loaded.Seq
			return m, nil
		}
	}

	for _, item := range seeds {
		m.items[item.ItemID] = item
		copied := item
		m.history[item.ItemID] = []model.HistoryRecord{
			{
				TxID:      m.nextTxID(item.ItemID, "CREATE", item.CreatedAt),
				Timestamp: item.CreatedAt,
				IsDelete:  false,
				Value:     &copied,
			},
		}
	}

	if dataFile != "" {
		if err := m.persistLocked(); err != nil {
			return nil, err
		}
	}
	return m, nil
}

// GetAllItems returns all items sorted by UpdatedAt descending, then ItemID ascending.
func (m *MockClient) GetAllItems(_ context.Context) ([]model.SupplyItem, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]model.SupplyItem, 0, len(m.items))
	for _, item := range m.items {
		out = append(out, item)
	}
	sortItems(out)
	return out, nil
}

// QueryByStatus returns items matching status.
func (m *MockClient) QueryByStatus(_ context.Context, status string) ([]model.SupplyItem, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]model.SupplyItem, 0)
	for _, item := range m.items {
		if item.Status == status {
			out = append(out, item)
		}
	}
	sortItems(out)
	return out, nil
}

// ReadItem fetches a single item by ID.
func (m *MockClient) ReadItem(_ context.Context, itemID string) (*model.SupplyItem, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	item, ok := m.items[itemID]
	if !ok {
		return nil, ErrNotFound
	}
	copied := item
	return &copied, nil
}

// GetItemHistory returns the chronological transaction history for itemID.
func (m *MockClient) GetItemHistory(_ context.Context, itemID string) ([]model.HistoryRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if _, ok := m.items[itemID]; !ok {
		return nil, ErrNotFound
	}
	recs := m.history[itemID]
	out := make([]model.HistoryRecord, 0, len(recs))
	for _, r := range recs {
		recCopy := r
		if r.Value != nil {
			valCopy := *r.Value
			recCopy.Value = &valCopy
		}
		out = append(out, recCopy)
	}
	slices.Reverse(out)
	return out, nil
}

// CreateItem creates a new asset and records its initial history transaction.
func (m *MockClient) CreateItem(_ context.Context, itemID, name, sku string, quantity int, unit, origin, ipfsCid, docHash, actorOrg string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.items[itemID]; exists {
		return ErrAlreadyExists
	}
	now := time.Now().UTC().Format(time.RFC3339)
	item := model.SupplyItem{
		DocType:         "item",
		ItemID:          itemID,
		Name:            name,
		SKU:             sku,
		Quantity:        quantity,
		Unit:            unit,
		Origin:          origin,
		CurrentLocation: origin,
		OwnerOrg:        actorOrg,
		Status:          "CREATED",
		IPFSCID:         ipfsCid,
		DocHash:         docHash,
		UpdatedBy:       actorOrg,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	m.items[itemID] = item
	copied := item
	m.history[itemID] = append(m.history[itemID], model.HistoryRecord{
		TxID:      m.nextTxID(itemID, "CREATE", now),
		Timestamp: now,
		IsDelete:  false,
		Value:     &copied,
	})
	return m.persistLocked()
}

// TransferItem updates OwnerOrg, CurrentLocation, Status=IN_TRANSIT, and optional document metadata.
func (m *MockClient) TransferItem(_ context.Context, itemID, newOwnerOrg, newLocation, ipfsCid, docHash, actorOrg string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	item, ok := m.items[itemID]
	if !ok {
		return ErrNotFound
	}
	now := time.Now().UTC().Format(time.RFC3339)
	item.OwnerOrg = newOwnerOrg
	item.CurrentLocation = newLocation
	item.Status = "IN_TRANSIT"
	if ipfsCid != "" {
		item.IPFSCID = ipfsCid
	}
	if docHash != "" {
		item.DocHash = docHash
	}
	item.UpdatedBy = actorOrg
	item.UpdatedAt = now

	m.items[itemID] = item
	copied := item
	m.history[itemID] = append(m.history[itemID], model.HistoryRecord{
		TxID:      m.nextTxID(itemID, "TRANSFER", now),
		Timestamp: now,
		IsDelete:  false,
		Value:     &copied,
	})
	return m.persistLocked()
}

// UpdateStatus updates Status and optional location/document metadata.
func (m *MockClient) UpdateStatus(_ context.Context, itemID, status, location, ipfsCid, docHash, actorOrg string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	item, ok := m.items[itemID]
	if !ok {
		return ErrNotFound
	}
	now := time.Now().UTC().Format(time.RFC3339)
	item.Status = status
	if location != "" {
		item.CurrentLocation = location
	}
	if ipfsCid != "" {
		item.IPFSCID = ipfsCid
	}
	if docHash != "" {
		item.DocHash = docHash
	}
	item.UpdatedBy = actorOrg
	item.UpdatedAt = now

	m.items[itemID] = item
	copied := item
	m.history[itemID] = append(m.history[itemID], model.HistoryRecord{
		TxID:      m.nextTxID(itemID, "STATUS", now),
		Timestamp: now,
		IsDelete:  false,
		Value:     &copied,
	})
	return m.persistLocked()
}

// Health always succeeds for the local mock ledger.
func (m *MockClient) Health(_ context.Context) error {
	return nil
}

// Close is a no-op for the mock ledger.
func (m *MockClient) Close() error {
	return nil
}

func (m *MockClient) nextTxID(itemID, op, ts string) string {
	m.seq++
	raw := fmt.Sprintf("%d:%s:%s:%s", m.seq, itemID, op, ts)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (m *MockClient) persistLocked() error {
	if m.dataFile == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(m.dataFile), 0o755); err != nil {
		return fmt.Errorf("create mock data directory: %w", err)
	}
	payload := persistedMockState{
		Items:   m.items,
		History: m.history,
		Seq:     m.seq,
	}
	encoded, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal mock state: %w", err)
	}
	if err := os.WriteFile(m.dataFile, encoded, 0o600); err != nil {
		return fmt.Errorf("write mock state: %w", err)
	}
	return nil
}

func sortItems(items []model.SupplyItem) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].UpdatedAt != items[j].UpdatedAt {
			return items[i].UpdatedAt > items[j].UpdatedAt
		}
		return items[i].ItemID < items[j].ItemID
	})
}
