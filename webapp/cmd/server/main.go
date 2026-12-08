package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"supplychain-webapp/internal/config"
	"supplychain-webapp/internal/ipfs"
	"supplychain-webapp/internal/ledger"
	"supplychain-webapp/internal/model"
	"supplychain-webapp/internal/server"
	"supplychain-webapp/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	ledgerClient, ipfsClient, err := buildBackends(cfg)
	if err != nil {
		logger.Error("failed to initialize blockchain/IPFS backends", "mode", cfg.AppMode, "error", err)
		os.Exit(1)
	}
	defer func() {
		if closeErr := ledgerClient.Close(); closeErr != nil {
			logger.Warn("error closing ledger client", "error", closeErr)
		}
	}()

	svc := service.NewSupplyChainService(cfg, ledgerClient, ipfsClient)
	app := server.New(cfg, svc, logger)

	errCh := make(chan error, 1)
	go func() {
		logger.Info(
			"SupplyChain Ledger web app starting",
			"addr", cfg.ListenAddr(),
			"mode", cfg.AppMode,
			"channel", cfg.FabricChannel,
			"chaincode", cfg.FabricChaincode,
			"mspId", cfg.FabricMSPID,
		)
		errCh <- app.Listen(cfg.ListenAddr())
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		logger.Info("shutdown signal received", "signal", sig.String())
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := app.ShutdownWithContext(ctx); err != nil {
			logger.Error("graceful shutdown failed", "error", err)
		}
	case err := <-errCh:
		if err != nil {
			logger.Error("server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	}
}

func buildBackends(cfg config.Config) (ledger.Client, ipfs.Client, error) {
	if cfg.AppMode == config.ModeFabric {
		fc, err := ledger.NewFabricClient(cfg)
		if err != nil {
			return nil, nil, fmt.Errorf("init fabric client: %w", err)
		}
		ic := ipfs.NewHTTPClient(cfg.IPFSAPIURL, cfg.IPFSTimeout)
		return fc, ic, nil
	}

	var blobDir string
	if cfg.MockDataFile != "" {
		blobDir = filepath.Join(filepath.Dir(cfg.MockDataFile), "mock-ipfs")
	}
	mockIPFS := ipfs.NewMockClient(blobDir)
	seeds := buildMockSeeds(mockIPFS)
	mockLedger, err := ledger.NewMockClient(cfg.MockDataFile, seeds)
	if err != nil {
		return nil, nil, fmt.Errorf("init mock ledger: %w", err)
	}
	return mockLedger, mockIPFS, nil
}

func buildMockSeeds(mockIPFS *ipfs.MockClient) []model.SupplyItem {
	sampleDoc := []byte("Certificate of Analysis - Batch AMOX-500-2026\nManufacturer: Pharma Plant Jakarta (Org1MSP)\nLot: L-2026-001\nStatus: QC Passed\n")
	cid1, _ := mockIPFS.Add(context.Background(), "coa-amox-001.txt", sampleDoc)
	sum1 := sha256.Sum256(sampleDoc)
	hash1 := hex.EncodeToString(sum1[:])

	sampleDoc2 := []byte("Cold-Chain Manifest - Insulin Glargine\nTemp Range: 2C - 8C\nCarrier: MedLogix Nusantara (Org2MSP)\n")
	cid2, _ := mockIPFS.Add(context.Background(), "manifest-ins-002.txt", sampleDoc2)
	sum2 := sha256.Sum256(sampleDoc2)
	hash2 := hex.EncodeToString(sum2[:])

	now := time.Now().UTC()
	t1 := now.Add(-2 * time.Hour).Format(time.RFC3339)
	t2 := now.Add(-45 * time.Minute).Format(time.RFC3339)

	return []model.SupplyItem{
		{
			DocType:         "item",
			ItemID:          "ITEM-001",
			Name:            "Amoxicillin 500mg",
			SKU:             "SKU-AMOX-500",
			Quantity:        120,
			Unit:            "box",
			Origin:          "Jakarta",
			CurrentLocation: "Jakarta",
			OwnerOrg:        "Org1MSP",
			Status:          "CREATED",
			IPFSCID:         cid1,
			DocHash:         hash1,
			UpdatedBy:       "Org1MSP",
			CreatedAt:       t1,
			UpdatedAt:       t1,
		},
		{
			DocType:         "item",
			ItemID:          "ITEM-002",
			Name:            "Insulin Cold-Chain Pen",
			SKU:             "SKU-INS-100",
			Quantity:        60,
			Unit:            "pack",
			Origin:          "Bandung",
			CurrentLocation: "RSUD Surabaya",
			OwnerOrg:        "Org2MSP",
			Status:          "IN_TRANSIT",
			IPFSCID:         cid2,
			DocHash:         hash2,
			UpdatedBy:       "Org2MSP",
			CreatedAt:       t1,
			UpdatedAt:       t2,
		},
	}
}
