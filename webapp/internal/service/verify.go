package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"supplychain-webapp/internal/model"
	"supplychain-webapp/internal/validate"
)

// VerifyDocument checks uploaded file SHA-256 and live IPFS object SHA-256 against the ledger hash.
func (s *SupplyChainService) VerifyDocument(ctx context.Context, rawID string, doc *model.UploadedDocument) (*model.VerifyResult, error) {
	id, err := validate.ItemID(rawID)
	if err != nil {
		return nil, err
	}
	item, err := s.ledger.ReadItem(ctx, id)
	if err != nil {
		return nil, err
	}

	var uploadedHash *string
	if doc != nil {
		h := doc.SHA256Hex
		uploadedHash = &h
	}

	var ipfsHash *string
	if _, err := validate.IPFSCID(item.IPFSCID); err == nil {
		if data, catErr := s.ipfs.Cat(ctx, item.IPFSCID); catErr == nil {
			sum := sha256.Sum256(data)
			h := hex.EncodeToString(sum[:])
			ipfsHash = &h
		}
	}

	onChainHash := strings.ToLower(strings.TrimSpace(item.DocHash))
	hasOnChainHash := len(onChainHash) == 64

	var fileMatch *bool
	if uploadedHash != nil && hasOnChainHash {
		m := *uploadedHash == onChainHash
		fileMatch = &m
	}

	var ipfsMatch *bool
	if ipfsHash != nil && hasOnChainHash {
		m := *ipfsHash == onChainHash
		ipfsMatch = &m
	}

	valid, verdict := computeVerifyVerdict(hasOnChainHash, item.IPFSCID, fileMatch, ipfsMatch)

	return &model.VerifyResult{
		ItemID:            item.ItemID,
		Name:              item.Name,
		BlockchainDocHash: item.DocHash,
		BlockchainIPFSCID: item.IPFSCID,
		UploadedHash:      uploadedHash,
		IPFSHash:          ipfsHash,
		HasOnChainHash:    hasOnChainHash,
		FileMatch:         fileMatch,
		IPFSMatch:         ipfsMatch,
		Valid:             valid,
		Verdict:           verdict,
	}, nil
}

// FetchIPFSObject validates the CID and retrieves the stored document bytes + SHA-256 digest.
func (s *SupplyChainService) FetchIPFSObject(ctx context.Context, rawCID string) ([]byte, string, error) {
	cid, err := validate.IPFSCID(rawCID)
	if err != nil {
		return nil, "", err
	}
	data, err := s.ipfs.Cat(ctx, cid)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(data)
	return data, hex.EncodeToString(sum[:]), nil
}

func computeVerifyVerdict(hasOnChainHash bool, ipfsCID string, fileMatch, ipfsMatch *bool) (bool, string) {
	if !hasOnChainHash {
		return false, "NO_DOCUMENT_HASH"
	}
	if fileMatch != nil && !*fileMatch {
		return false, "TAMPERED_FILE"
	}
	if ipfsMatch != nil && !*ipfsMatch {
		return false, "TAMPERED_IPFS"
	}
	if fileMatch != nil && *fileMatch {
		if ipfsMatch == nil && strings.TrimSpace(ipfsCID) != "" {
			return true, "VALID_IPFS_UNAVAILABLE"
		}
		return true, "VALID"
	}
	if ipfsMatch != nil && *ipfsMatch {
		return true, "VALID_IPFS_ONLY"
	}
	return false, "UNVERIFIED"
}
