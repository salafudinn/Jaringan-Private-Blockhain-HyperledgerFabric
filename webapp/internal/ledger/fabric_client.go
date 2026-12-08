package ledger

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-gateway/pkg/hash"
	"github.com/hyperledger/fabric-gateway/pkg/identity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"

	"supplychain-webapp/internal/config"
	"supplychain-webapp/internal/model"
)

// FabricClient connects to a Hyperledger Fabric peer via the official Fabric Gateway Go SDK.
type FabricClient struct {
	conn     *grpc.ClientConn
	gateway  *client.Gateway
	contract *client.Contract
}

// NewFabricClient initializes a TLS-authenticated gRPC connection and Fabric Gateway session.
func NewFabricClient(cfg config.Config) (*FabricClient, error) {
	tlsCertPEM, err := os.ReadFile(cfg.FabricTLSCertPath)
	if err != nil {
		return nil, fmt.Errorf("read fabric TLS cert %s: %w", cfg.FabricTLSCertPath, err)
	}
	certPool := x509.NewCertPool()
	if !certPool.AppendCertsFromPEM(tlsCertPEM) {
		return nil, fmt.Errorf("parse fabric TLS CA certificate from %s", cfg.FabricTLSCertPath)
	}

	creds := credentials.NewClientTLSFromCert(certPool, cfg.FabricPeerHostAlias)
	conn, err := grpc.NewClient(cfg.FabricPeerEndpoint, grpc.WithTransportCredentials(creds))
	if err != nil {
		return nil, fmt.Errorf("create gRPC client to %s: %w", cfg.FabricPeerEndpoint, err)
	}

	certPEM, err := os.ReadFile(cfg.FabricCertPath)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("read client identity cert %s: %w", cfg.FabricCertPath, err)
	}
	cert, err := identity.CertificateFromPEM(certPEM)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("parse client certificate: %w", err)
	}
	id, err := identity.NewX509Identity(cfg.FabricMSPID, cert)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("create X.509 identity: %w", err)
	}

	keyPath, err := resolvePrivateKeyPath(cfg.FabricKeyPath, cfg.FabricKeyDir)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	keyPEM, err := os.ReadFile(keyPath)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("read private key %s: %w", keyPath, err)
	}
	privKey, err := identity.PrivateKeyFromPEM(keyPEM)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("parse private key: %w", err)
	}
	sign, err := identity.NewPrivateKeySign(privKey)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("create private key signer: %w", err)
	}

	gw, err := client.Connect(
		id,
		client.WithSign(sign),
		client.WithHash(hash.SHA256),
		client.WithClientConnection(conn),
		client.WithEvaluateTimeout(cfg.FabricTimeout),
		client.WithEndorseTimeout(cfg.FabricTimeout),
		client.WithSubmitTimeout(cfg.FabricTimeout),
		client.WithCommitStatusTimeout(cfg.FabricTimeout*2),
	)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("connect fabric gateway: %w", err)
	}

	network := gw.GetNetwork(cfg.FabricChannel)
	contract := network.GetContract(cfg.FabricChaincode)

	return &FabricClient{
		conn:     conn,
		gateway:  gw,
		contract: contract,
	}, nil
}

func resolvePrivateKeyPath(explicitPath, keyDir string) (string, error) {
	if explicitPath != "" {
		return explicitPath, nil
	}
	entries, err := os.ReadDir(keyDir)
	if err != nil {
		return "", fmt.Errorf("read keystore directory %s: %w", keyDir, err)
	}
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		return filepath.Join(keyDir, entry.Name()), nil
	}
	return "", fmt.Errorf("no private key file found in %s", keyDir)
}

// GetAllItems evaluates the chaincode GetAllItems query.
func (f *FabricClient) GetAllItems(ctx context.Context) ([]model.SupplyItem, error) {
	raw, err := f.contract.EvaluateWithContext(ctx, "GetAllItems")
	if err != nil {
		return nil, mapFabricError(err)
	}
	if len(raw) == 0 {
		return []model.SupplyItem{}, nil
	}
	var items []model.SupplyItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("unmarshal GetAllItems response: %w", err)
	}
	if items == nil {
		items = []model.SupplyItem{}
	}
	return items, nil
}

// QueryByStatus evaluates QueryByStatus on chaincode.
func (f *FabricClient) QueryByStatus(ctx context.Context, itemStatus string) ([]model.SupplyItem, error) {
	raw, err := f.contract.EvaluateWithContext(ctx, "QueryByStatus", client.WithArguments(itemStatus))
	if err != nil {
		return nil, mapFabricError(err)
	}
	if len(raw) == 0 {
		return []model.SupplyItem{}, nil
	}
	var items []model.SupplyItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("unmarshal QueryByStatus response: %w", err)
	}
	if items == nil {
		items = []model.SupplyItem{}
	}
	return items, nil
}

// ReadItem evaluates ReadItem for a single asset ID.
func (f *FabricClient) ReadItem(ctx context.Context, itemID string) (*model.SupplyItem, error) {
	raw, err := f.contract.EvaluateWithContext(ctx, "ReadItem", client.WithArguments(itemID))
	if err != nil {
		return nil, mapFabricError(err)
	}
	var item model.SupplyItem
	if err := json.Unmarshal(raw, &item); err != nil {
		return nil, fmt.Errorf("unmarshal ReadItem response: %w", err)
	}
	return &item, nil
}

// GetItemHistory evaluates GetItemHistory for a single asset ID.
func (f *FabricClient) GetItemHistory(ctx context.Context, itemID string) ([]model.HistoryRecord, error) {
	raw, err := f.contract.EvaluateWithContext(ctx, "GetItemHistory", client.WithArguments(itemID))
	if err != nil {
		return nil, mapFabricError(err)
	}
	if len(raw) == 0 {
		return []model.HistoryRecord{}, nil
	}
	var records []model.HistoryRecord
	if err := json.Unmarshal(raw, &records); err != nil {
		return nil, fmt.Errorf("unmarshal GetItemHistory response: %w", err)
	}
	if records == nil {
		records = []model.HistoryRecord{}
	}
	return records, nil
}

// CreateItem submits a new item transaction to the endorsing peers and orderer.
func (f *FabricClient) CreateItem(ctx context.Context, itemID, name, sku string, quantity int, unit, origin, ipfsCid, docHash, _ string) error {
	_, err := f.contract.SubmitWithContext(
		ctx,
		"CreateItem",
		client.WithArguments(itemID, name, sku, fmt.Sprintf("%d", quantity), unit, origin, ipfsCid, docHash),
	)
	return mapFabricError(err)
}

// TransferItem submits an ownership transfer transaction.
func (f *FabricClient) TransferItem(ctx context.Context, itemID, newOwnerOrg, newLocation, ipfsCid, docHash, _ string) error {
	_, err := f.contract.SubmitWithContext(
		ctx,
		"TransferItem",
		client.WithArguments(itemID, newOwnerOrg, newLocation, ipfsCid, docHash),
	)
	return mapFabricError(err)
}

// UpdateStatus submits a lifecycle status update transaction.
func (f *FabricClient) UpdateStatus(ctx context.Context, itemID, itemStatus, location, ipfsCid, docHash, _ string) error {
	_, err := f.contract.SubmitWithContext(
		ctx,
		"UpdateStatus",
		client.WithArguments(itemID, itemStatus, location, ipfsCid, docHash),
	)
	return mapFabricError(err)
}

// Health verifies gateway connectivity by evaluating GetAllItems.
func (f *FabricClient) Health(ctx context.Context) error {
	_, err := f.contract.EvaluateWithContext(ctx, "GetAllItems")
	return mapFabricError(err)
}

// Close terminates the Fabric Gateway and underlying gRPC connection.
func (f *FabricClient) Close() error {
	var gwErr error
	if f.gateway != nil {
		gwErr = f.gateway.Close()
	}
	if f.conn != nil {
		if err := f.conn.Close(); err != nil && gwErr == nil {
			gwErr = err
		}
	}
	return gwErr
}

func mapFabricError(err error) error {
	if err == nil {
		return nil
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "does not exist"):
		return fmt.Errorf("%w: %v", ErrNotFound, err)
	case strings.Contains(msg, "already exists"):
		return fmt.Errorf("%w: %v", ErrAlreadyExists, err)
	}
	if st, ok := status.FromError(err); ok {
		if st.Code() == codes.Unavailable || st.Code() == codes.DeadlineExceeded {
			return fmt.Errorf("%w: %v", ErrUnavailable, err)
		}
	}
	return err
}
