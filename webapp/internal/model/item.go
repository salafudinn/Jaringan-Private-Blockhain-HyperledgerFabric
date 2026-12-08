package model

// SupplyItem mirrors the on-chain asset schema defined in chaincode/supplychain/main.go.
type SupplyItem struct {
	DocType         string `json:"docType"`
	ItemID          string `json:"itemId"`
	Name            string `json:"name"`
	SKU             string `json:"sku"`
	Quantity        int    `json:"quantity"`
	Unit            string `json:"unit"`
	Origin          string `json:"origin"`
	CurrentLocation string `json:"currentLocation"`
	OwnerOrg        string `json:"ownerOrg"`
	Status          string `json:"status"`
	IPFSCID         string `json:"ipfsCid"`
	DocHash         string `json:"docHash"`
	UpdatedBy       string `json:"updatedBy"`
	CreatedAt       string `json:"createdAt"`
	UpdatedAt       string `json:"updatedAt"`
}

// HistoryRecord mirrors the on-chain transaction history payload from GetItemHistory.
type HistoryRecord struct {
	TxID      string      `json:"txId"`
	Timestamp string      `json:"timestamp"`
	IsDelete  bool        `json:"isDelete"`
	Value     *SupplyItem `json:"value,omitempty"`
}

// CreateItemInput captures validated request fields for CreateItem.
type CreateItemInput struct {
	ItemID   string
	Name     string
	SKU      string
	Quantity int
	Unit     string
	Origin   string
	ActorOrg string
	File     *UploadedDocument
}

// TransferItemInput captures validated request fields for TransferItem.
type TransferItemInput struct {
	ItemID      string
	NewOwnerOrg string
	NewLocation string
	ActorOrg    string
	File        *UploadedDocument
}

// UpdateStatusInput captures validated request fields for UpdateStatus.
type UpdateStatusInput struct {
	ItemID   string
	Status   string
	Location string
	ActorOrg string
	File     *UploadedDocument
}

// UploadedDocument represents a validated upload payload ready for IPFS and hashing.
type UploadedDocument struct {
	Filename    string
	ContentType string
	Data        []byte
	SHA256Hex   string
}

// MutationResponse preserves backward-compatible API response keys for create/transfer/status.
type MutationResponse struct {
	OK       bool   `json:"ok"`
	ItemID   string `json:"itemId,omitempty"`
	IPFSCID  string `json:"ipfsCid"`
	DocHash  string `json:"docHash"`
	ActorOrg string `json:"actorOrg,omitempty"`
}

// VerifyResult contains detailed integrity comparisons between uploaded file, ledger, and IPFS.
type VerifyResult struct {
	ItemID            string  `json:"itemId"`
	Name              string  `json:"name"`
	BlockchainDocHash string  `json:"blockchainDocHash"`
	BlockchainIPFSCID string  `json:"blockchainIpfsCid"`
	UploadedHash      *string `json:"uploadedHash"`
	IPFSHash          *string `json:"ipfsHash"`
	HasOnChainHash    bool    `json:"hasOnChainHash"`
	FileMatch         *bool   `json:"fileMatch"`
	IPFSMatch         *bool   `json:"ipfsMatch"`
	Valid             bool    `json:"valid"`
	Verdict           string  `json:"verdict"`
}

// SystemMeta exposes non-sensitive runtime configuration to the frontend UI.
type SystemMeta struct {
	Mode               string   `json:"mode"`
	Channel            string   `json:"channel"`
	Chaincode          string   `json:"chaincode"`
	MSPID              string   `json:"mspId"`
	AllowedOrgs        []string `json:"allowedOrgs"`
	AllowedStatuses    []string `json:"allowedStatuses"`
	AllowedExtensions  []string `json:"allowedExtensions"`
	MaxUploadBytes     int64    `json:"maxUploadBytes"`
	WriteKeyRequired   bool     `json:"writeKeyRequired"`
	EnforceOrgRBAC     bool     `json:"enforceOrgRbac"`
	AllowActorSwitching bool    `json:"allowActorSwitching"`
}

// HealthStatus summarizes backend, ledger, and IPFS readiness.
type HealthStatus struct {
	Status     string `json:"status"`
	Mode       string `json:"mode"`
	Channel    string `json:"channel"`
	Chaincode  string `json:"chaincode"`
	MSPID      string `json:"mspId"`
	LedgerOK   bool   `json:"ledgerOk"`
	IPFSOK     bool   `json:"ipfsOk"`
	IPFSDetail string `json:"ipfsDetail,omitempty"`
}
