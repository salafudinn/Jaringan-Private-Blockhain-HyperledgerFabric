package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"supplychain-webapp/internal/config"
	"supplychain-webapp/internal/ipfs"
	"supplychain-webapp/internal/ledger"
	"supplychain-webapp/internal/model"
	"supplychain-webapp/internal/validate"
)

// SupplyChainService coordinates input checks, optional RBAC policy, IPFS uploads, and ledger transactions.
type SupplyChainService struct {
	cfg    config.Config
	ledger ledger.Client
	ipfs   ipfs.Client
}

// NewSupplyChainService constructs a SupplyChainService with explicit dependencies.
func NewSupplyChainService(cfg config.Config, l ledger.Client, i ipfs.Client) *SupplyChainService {
	return &SupplyChainService{
		cfg:    cfg,
		ledger: l,
		ipfs:   i,
	}
}

// Meta returns non-sensitive network and upload policy metadata for the UI.
func (s *SupplyChainService) Meta() model.SystemMeta {
	return model.SystemMeta{
		Mode:                s.cfg.AppMode,
		Channel:             s.cfg.FabricChannel,
		Chaincode:           s.cfg.FabricChaincode,
		MSPID:               s.cfg.FabricMSPID,
		AllowedOrgs:         append([]string(nil), validate.AllowedOrgs...),
		AllowedStatuses:     append([]string(nil), validate.AllowedUpdateStatuses...),
		AllowedExtensions:   append([]string(nil), s.cfg.AllowedUploadExtensions...),
		MaxUploadBytes:      s.cfg.MaxUploadBytes,
		WriteKeyRequired:    s.cfg.WriteAPIKey != "",
		EnforceOrgRBAC:      s.cfg.EnforceOrgRBAC,
		AllowActorSwitching: s.cfg.AppMode == config.ModeMock,
	}
}

// Health probes both the blockchain ledger and IPFS storage node.
func (s *SupplyChainService) Health(ctx context.Context) model.HealthStatus {
	ledgerErr := s.ledger.Health(ctx)
	ipfsDetail, ipfsErr := s.ipfs.Health(ctx)

	status := "ok"
	if ledgerErr != nil || ipfsErr != nil {
		status = "degraded"
	}
	return model.HealthStatus{
		Status:     status,
		Mode:       s.cfg.AppMode,
		Channel:    s.cfg.FabricChannel,
		Chaincode:  s.cfg.FabricChaincode,
		MSPID:      s.cfg.FabricMSPID,
		LedgerOK:   ledgerErr == nil,
		IPFSOK:     ipfsErr == nil,
		IPFSDetail: ipfsDetail,
	}
}

// ListItems fetches all items or filters by a validated status whitelist.
func (s *SupplyChainService) ListItems(ctx context.Context, rawStatus string) ([]model.SupplyItem, error) {
	if strings.TrimSpace(rawStatus) == "" {
		return s.ledger.GetAllItems(ctx)
	}
	cleanStatus, err := validate.Status(rawStatus, true)
	if err != nil {
		return nil, err
	}
	return s.ledger.QueryByStatus(ctx, cleanStatus)
}

// GetItem fetches a single supply item by validated ID.
func (s *SupplyChainService) GetItem(ctx context.Context, rawID string) (*model.SupplyItem, error) {
	id, err := validate.ItemID(rawID)
	if err != nil {
		return nil, err
	}
	return s.ledger.ReadItem(ctx, id)
}

// GetItemHistory fetches the immutable audit trail for a validated item ID.
func (s *SupplyChainService) GetItemHistory(ctx context.Context, rawID string) ([]model.HistoryRecord, error) {
	id, err := validate.ItemID(rawID)
	if err != nil {
		return nil, err
	}
	return s.ledger.GetItemHistory(ctx, id)
}

// CreateItem validates input, checks duplicates, uploads any document to IPFS, and commits on-chain.
func (s *SupplyChainService) CreateItem(ctx context.Context, input model.CreateItemInput) (*model.MutationResponse, error) {
	if _, err := s.ledger.ReadItem(ctx, input.ItemID); err == nil {
		return nil, ledger.ErrAlreadyExists
	} else if !errors.Is(err, ledger.ErrNotFound) {
		return nil, err
	}

	ipfsCID, docHash, err := s.uploadIfPresent(ctx, input.File)
	if err != nil {
		return nil, err
	}

	if err := s.ledger.CreateItem(
		ctx,
		input.ItemID,
		input.Name,
		input.SKU,
		input.Quantity,
		input.Unit,
		input.Origin,
		ipfsCID,
		docHash,
		input.ActorOrg,
	); err != nil {
		return nil, err
	}

	return &model.MutationResponse{
		OK:       true,
		ItemID:   input.ItemID,
		IPFSCID:  ipfsCID,
		DocHash:  docHash,
		ActorOrg: input.ActorOrg,
	}, nil
}

// TransferItem enforces optional organization RBAC, uploads optional evidence, and submits TransferItem.
func (s *SupplyChainService) TransferItem(ctx context.Context, input model.TransferItemInput) (*model.MutationResponse, error) {
	existing, err := s.ledger.ReadItem(ctx, input.ItemID)
	if err != nil {
		return nil, err
	}
	if s.cfg.EnforceOrgRBAC && existing.OwnerOrg != input.ActorOrg {
		return nil, fmt.Errorf("%w: owned by %s, caller is %s", ledger.ErrForbidden, existing.OwnerOrg, input.ActorOrg)
	}

	ipfsCID, docHash, err := s.uploadIfPresent(ctx, input.File)
	if err != nil {
		return nil, err
	}

	if err := s.ledger.TransferItem(
		ctx,
		input.ItemID,
		input.NewOwnerOrg,
		input.NewLocation,
		ipfsCID,
		docHash,
		input.ActorOrg,
	); err != nil {
		return nil, err
	}

	return &model.MutationResponse{
		OK:       true,
		ItemID:   input.ItemID,
		IPFSCID:  ipfsCID,
		DocHash:  docHash,
		ActorOrg: input.ActorOrg,
	}, nil
}

// UpdateStatus enforces optional organization RBAC, uploads optional evidence, and submits UpdateStatus.
func (s *SupplyChainService) UpdateStatus(ctx context.Context, input model.UpdateStatusInput) (*model.MutationResponse, error) {
	existing, err := s.ledger.ReadItem(ctx, input.ItemID)
	if err != nil {
		return nil, err
	}
	if s.cfg.EnforceOrgRBAC && existing.OwnerOrg != input.ActorOrg {
		return nil, fmt.Errorf("%w: owned by %s, caller is %s", ledger.ErrForbidden, existing.OwnerOrg, input.ActorOrg)
	}

	ipfsCID, docHash, err := s.uploadIfPresent(ctx, input.File)
	if err != nil {
		return nil, err
	}

	if err := s.ledger.UpdateStatus(
		ctx,
		input.ItemID,
		input.Status,
		input.Location,
		ipfsCID,
		docHash,
		input.ActorOrg,
	); err != nil {
		return nil, err
	}

	return &model.MutationResponse{
		OK:       true,
		ItemID:   input.ItemID,
		IPFSCID:  ipfsCID,
		DocHash:  docHash,
		ActorOrg: input.ActorOrg,
	}, nil
}

func (s *SupplyChainService) uploadIfPresent(ctx context.Context, doc *model.UploadedDocument) (string, string, error) {
	if doc == nil {
		return "", "", nil
	}
	cid, err := s.ipfs.Add(ctx, doc.Filename, doc.Data)
	if err != nil {
		return "", "", fmt.Errorf("ipfs upload failed: %w", err)
	}
	return cid, doc.SHA256Hex, nil
}
