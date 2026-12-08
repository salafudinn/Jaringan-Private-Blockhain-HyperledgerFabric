package service

import (
	"context"
	"errors"
	"testing"

	"supplychain-webapp/internal/config"
	"supplychain-webapp/internal/ipfs"
	"supplychain-webapp/internal/ledger"
	"supplychain-webapp/internal/model"
	"supplychain-webapp/internal/validate"
)

func newTestService(t *testing.T, enforceRBAC bool) (*SupplyChainService, *ipfs.MockClient) {
	t.Helper()
	cfg := config.Config{
		AppMode:                 config.ModeMock,
		FabricMSPID:             "Org1MSP",
		FabricChannel:           "medicalchannel",
		FabricChaincode:         "supplychain",
		MaxUploadBytes:          1024 * 1024,
		AllowedUploadExtensions: []string{".txt", ".pdf", ".json"},
		EnforceOrgRBAC:          enforceRBAC,
	}
	mockIPFS := ipfs.NewMockClient("")
	mockLedger, err := ledger.NewMockClient("", nil)
	if err != nil {
		t.Fatalf("NewMockClient: %v", err)
	}
	return NewSupplyChainService(cfg, mockLedger, mockIPFS), mockIPFS
}

func TestVerifyDocumentCases(t *testing.T) {
	ctx := context.Background()
	svc, mockIPFS := newTestService(t, false)

	originalBytes := []byte("Batch COA 2026-001\nStatus: Approved\n")
	doc, err := validate.Document("coa.txt", originalBytes, 1024*1024, []string{".txt"})
	if err != nil {
		t.Fatalf("validate.Document: %v", err)
	}

	res, err := svc.CreateItem(ctx, model.CreateItemInput{
		ItemID:   "ITEM-101",
		Name:     "Amoxicillin",
		SKU:      "SKU-101",
		Quantity: 50,
		Unit:     "box",
		Origin:   "Jakarta",
		ActorOrg: "Org1MSP",
		File:     doc,
	})
	if err != nil {
		t.Fatalf("CreateItem: %v", err)
	}

	// 1. Valid match (both local file & IPFS match on-chain SHA-256)
	v1, err := svc.VerifyDocument(ctx, "ITEM-101", doc)
	if err != nil {
		t.Fatalf("VerifyDocument valid: %v", err)
	}
	if !v1.Valid || v1.Verdict != "VALID" {
		t.Fatalf("expected VALID, got valid=%v verdict=%s", v1.Valid, v1.Verdict)
	}

	// 2. Tampered file (1 byte modified)
	tamperedBytes := []byte("Batch COA 2026-001\nStatus: Approved!")
	tamperedDoc, err := validate.Document("coa.txt", tamperedBytes, 1024*1024, []string{".txt"})
	if err != nil {
		t.Fatalf("validate tampered doc: %v", err)
	}
	v2, err := svc.VerifyDocument(ctx, "ITEM-101", tamperedDoc)
	if err != nil {
		t.Fatalf("VerifyDocument tampered file: %v", err)
	}
	if v2.Valid || v2.Verdict != "TAMPERED_FILE" {
		t.Fatalf("expected TAMPERED_FILE, got valid=%v verdict=%s", v2.Valid, v2.Verdict)
	}

	// 3. Tampered IPFS object while local file still matches on-chain SHA-256
	mockIPFS.OverwriteForTest(res.IPFSCID, []byte("corrupted off-chain content"))
	v3, err := svc.VerifyDocument(ctx, "ITEM-101", doc)
	if err != nil {
		t.Fatalf("VerifyDocument tampered ipfs: %v", err)
	}
	if v3.Valid || v3.Verdict != "TAMPERED_IPFS" {
		t.Fatalf("expected TAMPERED_IPFS, got valid=%v verdict=%s", v3.Valid, v3.Verdict)
	}

	// 4. Item without document hash
	_, err = svc.CreateItem(ctx, model.CreateItemInput{
		ItemID:   "ITEM-NODOC",
		Name:     "Syringe",
		SKU:      "SKU-SYR",
		Quantity: 10,
		Unit:     "pack",
		Origin:   "Surabaya",
		ActorOrg: "Org1MSP",
	})
	if err != nil {
		t.Fatalf("CreateItem without doc: %v", err)
	}
	v4, err := svc.VerifyDocument(ctx, "ITEM-NODOC", doc)
	if err != nil {
		t.Fatalf("VerifyDocument no doc: %v", err)
	}
	if v4.Valid || v4.Verdict != "NO_DOCUMENT_HASH" {
		t.Fatalf("expected NO_DOCUMENT_HASH, got valid=%v verdict=%s", v4.Valid, v4.Verdict)
	}
}

func TestEnforceOrgRBAC(t *testing.T) {
	ctx := context.Background()
	svc, _ := newTestService(t, true)

	_, err := svc.CreateItem(ctx, model.CreateItemInput{
		ItemID:   "ITEM-RBAC",
		Name:     "Insulin",
		SKU:      "SKU-INS",
		Quantity: 20,
		Unit:     "vial",
		Origin:   "Bandung",
		ActorOrg: "Org1MSP",
	})
	if err != nil {
		t.Fatalf("CreateItem: %v", err)
	}

	// Org2MSP cannot update status while item is owned by Org1MSP.
	_, err = svc.UpdateStatus(ctx, model.UpdateStatusInput{
		ItemID:   "ITEM-RBAC",
		Status:   "VERIFIED",
		Location: "Bandung",
		ActorOrg: "Org2MSP",
	})
	if !errors.Is(err, ledger.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for non-owner org, got %v", err)
	}

	// Org1MSP transfers ownership to Org2MSP.
	_, err = svc.TransferItem(ctx, model.TransferItemInput{
		ItemID:      "ITEM-RBAC",
		NewOwnerOrg: "Org2MSP",
		NewLocation: "Semarang",
		ActorOrg:    "Org1MSP",
	})
	if err != nil {
		t.Fatalf("TransferItem by owner failed: %v", err)
	}

	// Now Org2MSP is owner and can update status.
	_, err = svc.UpdateStatus(ctx, model.UpdateStatusInput{
		ItemID:   "ITEM-RBAC",
		Status:   "DELIVERED",
		Location: "RS Kariadi",
		ActorOrg: "Org2MSP",
	})
	if err != nil {
		t.Fatalf("UpdateStatus by new owner failed: %v", err)
	}
}
