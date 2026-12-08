import type {
  HealthStatus,
  HistoryRecord,
  MutationResponse,
  RequestContextOptions,
  SupplyItem,
  SystemMeta,
  VerifyResult,
} from '../types/supplychain'

interface ErrorPayload {
  error?: string
  code?: string
}

async function parseResponse<T>(res: Response): Promise<T> {
  const text = await res.text()
  const payload = text ? (JSON.parse(text) as unknown) : null

  if (!res.ok) {
    const errObj = (payload ?? {}) as ErrorPayload
    throw new Error(errObj.error || `Request failed with status ${res.status}`)
  }
  return payload as T
}

function buildHeaders(ctx?: RequestContextOptions): HeadersInit {
  const headers: Record<string, string> = {}
  if (ctx?.actorOrg) {
    headers['X-Actor-Org'] = ctx.actorOrg
  }
  if (ctx?.apiKey) {
    headers['X-API-Key'] = ctx.apiKey
  }
  return headers
}

export async function fetchMeta(): Promise<SystemMeta> {
  const res = await fetch('/api/meta')
  return parseResponse<SystemMeta>(res)
}

export async function fetchHealth(): Promise<HealthStatus> {
  const res = await fetch('/api/health')
  return parseResponse<HealthStatus>(res)
}

export async function fetchItems(statusFilter?: string): Promise<SupplyItem[]> {
  const query = statusFilter && statusFilter !== 'ALL' ? `?status=${encodeURIComponent(statusFilter)}` : ''
  const res = await fetch(`/api/items${query}`)
  return parseResponse<SupplyItem[]>(res)
}

export async function fetchItemHistory(itemId: string): Promise<HistoryRecord[]> {
  const res = await fetch(`/api/items/${encodeURIComponent(itemId)}/history`)
  return parseResponse<HistoryRecord[]>(res)
}

export async function createItem(formData: FormData, ctx?: RequestContextOptions): Promise<MutationResponse> {
  const res = await fetch('/api/items', {
    method: 'POST',
    headers: buildHeaders(ctx),
    body: formData,
  })
  return parseResponse<MutationResponse>(res)
}

export async function transferItem(
  itemId: string,
  formData: FormData,
  ctx?: RequestContextOptions,
): Promise<MutationResponse> {
  const res = await fetch(`/api/items/${encodeURIComponent(itemId)}/transfer`, {
    method: 'POST',
    headers: buildHeaders(ctx),
    body: formData,
  })
  return parseResponse<MutationResponse>(res)
}

export async function updateItemStatus(
  itemId: string,
  formData: FormData,
  ctx?: RequestContextOptions,
): Promise<MutationResponse> {
  const res = await fetch(`/api/items/${encodeURIComponent(itemId)}/status`, {
    method: 'POST',
    headers: buildHeaders(ctx),
    body: formData,
  })
  return parseResponse<MutationResponse>(res)
}

export async function verifyItemDocument(itemId: string, file: File): Promise<VerifyResult> {
  const formData = new FormData()
  formData.append('file', file)
  const res = await fetch(`/api/items/${encodeURIComponent(itemId)}/verify`, {
    method: 'POST',
    body: formData,
  })
  return parseResponse<VerifyResult>(res)
}
