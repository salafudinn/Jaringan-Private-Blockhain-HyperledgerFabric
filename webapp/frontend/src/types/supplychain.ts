export type ItemStatus =
  | 'CREATED'
  | 'IN_TRANSIT'
  | 'DELIVERED'
  | 'VERIFIED'
  | 'QUARANTINED'

export interface SupplyItem {
  docType: string
  itemId: string
  name: string
  sku: string
  quantity: number
  unit: string
  origin: string
  currentLocation: string
  ownerOrg: string
  status: string
  ipfsCid: string
  docHash: string
  updatedBy: string
  createdAt: string
  updatedAt: string
}

export interface HistoryRecord {
  txId: string
  timestamp: string
  isDelete: boolean
  value?: SupplyItem
}

export interface MutationResponse {
  ok: boolean
  itemId?: string
  ipfsCid: string
  docHash: string
  actorOrg?: string
}

export type VerifyVerdict =
  | 'VALID'
  | 'VALID_IPFS_UNAVAILABLE'
  | 'VALID_IPFS_ONLY'
  | 'TAMPERED_FILE'
  | 'TAMPERED_IPFS'
  | 'NO_DOCUMENT_HASH'
  | 'UNVERIFIED'

export interface VerifyResult {
  itemId: string
  name: string
  blockchainDocHash: string
  blockchainIpfsCid: string
  uploadedHash: string | null
  ipfsHash: string | null
  hasOnChainHash: boolean
  fileMatch: boolean | null
  ipfsMatch: boolean | null
  valid: boolean
  verdict: VerifyVerdict
}

export interface SystemMeta {
  mode: 'mock' | 'fabric'
  channel: string
  chaincode: string
  mspId: string
  allowedOrgs: string[]
  allowedStatuses: string[]
  allowedExtensions: string[]
  maxUploadBytes: number
  writeKeyRequired: boolean
  enforceOrgRbac: boolean
  allowActorSwitching: boolean
}

export interface HealthStatus {
  status: string
  mode: string
  channel: string
  chaincode: string
  mspId: string
  ledgerOk: boolean
  ipfsOk: boolean
  ipfsDetail?: string
}

export interface RequestContextOptions {
  actorOrg?: string
  apiKey?: string
}
