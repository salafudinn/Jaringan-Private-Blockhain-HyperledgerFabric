package ipfs

import (
	"context"
	"crypto/sha256"
	"math/big"
	"os"
	"path/filepath"
	"sync"
)

const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// MockClient stores documents in memory (and optionally on disk) with deterministic CIDv0 IDs.
type MockClient struct {
	mu      sync.RWMutex
	blobs   map[string][]byte
	blobDir string
}

// NewMockClient creates a mock IPFS client. When blobDir is non-empty, objects persist to disk.
func NewMockClient(blobDir string) *MockClient {
	return &MockClient{
		blobs:   make(map[string][]byte),
		blobDir: blobDir,
	}
}

// ComputeCIDv0 computes a canonical IPFS CIDv0 (base58btc multihash sha2-256) for data.
func ComputeCIDv0(data []byte) string {
	digest := sha256.Sum256(data)
	multihash := make([]byte, 0, 34)
	multihash = append(multihash, 0x12, 0x20)
	multihash = append(multihash, digest[:]...)
	return encodeBase58(multihash)
}

// Add stores a copy of data in memory (and optional blobDir) and returns its deterministic CIDv0.
func (m *MockClient) Add(_ context.Context, _ string, data []byte) (string, error) {
	cid := ComputeCIDv0(data)
	copied := make([]byte, len(data))
	copy(copied, data)

	m.mu.Lock()
	m.blobs[cid] = copied
	blobDir := m.blobDir
	m.mu.Unlock()

	if blobDir != "" {
		if err := os.MkdirAll(blobDir, 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(blobDir, cid), copied, 0o600); err != nil {
			return "", err
		}
	}
	return cid, nil
}

// Cat returns a defensive copy of the stored bytes for cid.
func (m *MockClient) Cat(_ context.Context, cid string) ([]byte, error) {
	m.mu.RLock()
	data, ok := m.blobs[cid]
	blobDir := m.blobDir
	m.mu.RUnlock()

	if ok {
		copied := make([]byte, len(data))
		copy(copied, data)
		return copied, nil
	}
	if blobDir != "" {
		if raw, err := os.ReadFile(filepath.Join(blobDir, filepath.Base(cid))); err == nil {
			return raw, nil
		}
	}
	return nil, ErrNotFound
}

// Health always succeeds for the local mock store.
func (m *MockClient) Health(_ context.Context) (string, error) {
	return "mock-ipfs-private-swarm", nil
}

// OverwriteForTest replaces stored bytes under an existing CID to simulate off-chain tampering.
func (m *MockClient) OverwriteForTest(cid string, tampered []byte) {
	copied := make([]byte, len(tampered))
	copy(copied, tampered)

	m.mu.Lock()
	m.blobs[cid] = copied
	m.mu.Unlock()
}

func encodeBase58(input []byte) string {
	x := new(big.Int).SetBytes(input)
	base := big.NewInt(58)
	zero := big.NewInt(0)
	mod := new(big.Int)

	var chars []byte
	for x.Cmp(zero) > 0 {
		x.DivMod(x, base, mod)
		chars = append(chars, base58Alphabet[mod.Int64()])
	}
	for _, b := range input {
		if b != 0 {
			break
		}
		chars = append(chars, base58Alphabet[0])
	}
	for i, j := 0, len(chars)-1; i < j; i, j = i+1, j-1 {
		chars[i], chars[j] = chars[j], chars[i]
	}
	return string(chars)
}
