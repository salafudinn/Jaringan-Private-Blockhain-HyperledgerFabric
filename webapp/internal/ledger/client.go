package ledger

import (
	"context"
	"errors"

	"supplychain-webapp/internal/model"
)

var (
	// ErrNotFound indicates the requested asset does not exist on the ledger.
	ErrNotFound = errors.New("item not found")
	// ErrAlreadyExists indicates an item with the same ID already exists.
	ErrAlreadyExists = errors.New("item already exists")
	// ErrForbidden indicates the active organization lacks ownership to mutate the asset.
	ErrForbidden = errors.New("organization is not authorized to modify this item")
	// ErrUnavailable indicates the Fabric peer/gateway is unreachable.
	ErrUnavailable = errors.New("blockchain ledger unavailable")
)

// Client abstracts Hyperledger Fabric chaincode evaluation/submission and local simulation.
type Client interface {
	GetAllItems(ctx context.Context) ([]model.SupplyItem, error)
	QueryByStatus(ctx context.Context, status string) ([]model.SupplyItem, error)
	ReadItem(ctx context.Context, itemID string) (*model.SupplyItem, error)
	GetItemHistory(ctx context.Context, itemID string) ([]model.HistoryRecord, error)
	CreateItem(ctx context.Context, itemID, name, sku string, quantity int, unit, origin, ipfsCid, docHash, actorOrg string) error
	TransferItem(ctx context.Context, itemID, newOwnerOrg, newLocation, ipfsCid, docHash, actorOrg string) error
	UpdateStatus(ctx context.Context, itemID, status, location, ipfsCid, docHash, actorOrg string) error
	Health(ctx context.Context) error
	Close() error
}
