import { useState } from 'react'
import {
  ArrowLeftRight,
  Check,
  Clock,
  Copy,
  Download,
  PencilLine,
  RefreshCw,
  Search,
  ShieldCheck,
} from 'lucide-react'
import type { SupplyItem } from '../types/supplychain'
import { isValidCIDFormat, statusBadgeClasses, truncateMiddle } from '../utils/format'

const STATUS_FILTERS = ['ALL', 'CREATED', 'IN_TRANSIT', 'DELIVERED', 'VERIFIED', 'QUARANTINED']

interface LedgerTableProps {
  items: SupplyItem[]
  loading: boolean
  statusFilter: string
  searchQuery: string
  onSearchChange: (q: string) => void
  onStatusFilterChange: (status: string) => void
  onRefresh: () => void
  onVerify: (item: SupplyItem) => void
  onHistory: (item: SupplyItem) => void
  onTransfer: (item: SupplyItem) => void
  onUpdateStatus: (item: SupplyItem) => void
}

export function LedgerTable({
  items,
  loading,
  statusFilter,
  searchQuery,
  onSearchChange,
  onStatusFilterChange,
  onRefresh,
  onVerify,
  onHistory,
  onTransfer,
  onUpdateStatus,
}: LedgerTableProps) {
  const [copiedKey, setCopiedKey] = useState<string | null>(null)

  const normalizedQuery = searchQuery.trim().toLowerCase()
  const filteredItems = items.filter((item) => {
    if (!normalizedQuery) return true
    return (
      item.itemId.toLowerCase().includes(normalizedQuery) ||
      item.name.toLowerCase().includes(normalizedQuery) ||
      item.sku.toLowerCase().includes(normalizedQuery) ||
      item.ownerOrg.toLowerCase().includes(normalizedQuery) ||
      item.currentLocation.toLowerCase().includes(normalizedQuery)
    )
  })

  async function handleCopy(key: string, value: string) {
    try {
      await navigator.clipboard.writeText(value)
      setCopiedKey(key)
      setTimeout(() => setCopiedKey(null), 1500)
    } catch {
      // Clipboard API may be unavailable on non-HTTPS origins.
    }
  }

  return (
    <section className="rounded-xl border border-slate-200 bg-white shadow-xs">
      <div className="space-y-3 border-b border-slate-200 px-5 py-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 className="text-sm font-semibold text-slate-900">Data Ledger Blockchain</h2>
            <p className="text-xs text-slate-500">
              Menampilkan {filteredItems.length} dari {items.length} aset supply chain
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <div className="relative">
              <Search className="pointer-events-none absolute top-2.5 left-2.5 h-3.5 w-3.5 text-slate-400" />
              <input
                type="search"
                value={searchQuery}
                onChange={(e) => onSearchChange(e.target.value)}
                placeholder="Cari ID, nama, org, lokasi..."
                aria-label="Cari item ledger"
                className="w-56 rounded-lg border border-slate-300 py-1.5 pr-3 pl-8 text-xs text-slate-900 focus:border-teal-600 focus:outline-none focus:ring-2 focus:ring-teal-600/20"
              />
            </div>

            <button
              type="button"
              onClick={onRefresh}
              disabled={loading}
              className="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition hover:bg-slate-50 focus:outline-none focus:ring-2 focus:ring-teal-600/30 disabled:opacity-60"
            >
              <RefreshCw className={`h-3.5 w-3.5 ${loading ? 'animate-spin' : ''}`} />
              Refresh
            </button>
          </div>
        </div>

        <div className="flex flex-wrap gap-1.5">
          {STATUS_FILTERS.map((status) => {
            const active = statusFilter === status
            return (
              <button
                key={status}
                type="button"
                onClick={() => onStatusFilterChange(status)}
                className={`rounded-md border px-2.5 py-1 text-[11px] font-medium transition ${
                  active
                    ? 'border-teal-700 bg-teal-700 text-white'
                    : 'border-slate-200 bg-slate-50 text-slate-600 hover:bg-slate-100'
                }`}
              >
                {status}
              </button>
            )
          })}
        </div>
      </div>

      <div className="overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-slate-200 bg-slate-50/80 text-xs font-medium text-slate-600">
            <tr>
              <th className="px-4 py-3">Item</th>
              <th className="px-4 py-3">Qty &amp; Lokasi</th>
              <th className="px-4 py-3">Owner &amp; Status</th>
              <th className="px-4 py-3">IPFS CID &amp; SHA-256</th>
              <th className="px-4 py-3 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {loading && items.length === 0 ? (
              <tr>
                <td colSpan={5} className="px-4 py-10 text-center text-xs text-slate-500">
                  Memuat data dari ledger...
                </td>
              </tr>
            ) : filteredItems.length === 0 ? (
              <tr>
                <td colSpan={5} className="px-4 py-10 text-center text-xs text-slate-500">
                  Tidak ada data item yang sesuai filter.
                </td>
              </tr>
            ) : (
              filteredItems.map((item) => {
                const cidValid = isValidCIDFormat(item.ipfsCid)
                return (
                  <tr key={item.itemId} className="hover:bg-slate-50/70">
                    <td className="px-4 py-3 align-top">
                      <div className="font-semibold text-slate-900">{item.itemId}</div>
                      <div className="text-xs text-slate-600">{item.name}</div>
                      <div className="font-mono text-[11px] text-slate-400">{item.sku}</div>
                    </td>

                    <td className="px-4 py-3 align-top">
                      <div className="font-medium tabular-nums text-slate-900">
                        {item.quantity} {item.unit}
                      </div>
                      <div className="text-xs text-slate-500">{item.currentLocation}</div>
                    </td>

                    <td className="px-4 py-3 align-top">
                      <div className="flex flex-col items-start gap-1">
                        <span className="rounded border border-slate-200 bg-slate-50 px-2 py-0.5 text-[11px] font-medium text-slate-700">
                          {item.ownerOrg}
                        </span>
                        <span
                          className={`rounded border px-2 py-0.5 text-[11px] font-medium ${statusBadgeClasses(
                            item.status,
                          )}`}
                        >
                          {item.status}
                        </span>
                      </div>
                    </td>

                    <td className="px-4 py-3 align-top font-mono text-[11px]">
                      <div className="flex items-center gap-1.5 text-slate-700">
                        {cidValid ? (
                          <a
                            href={`/api/ipfs/${encodeURIComponent(item.ipfsCid)}`}
                            className="inline-flex items-center gap-1 text-teal-700 hover:underline"
                            title={item.ipfsCid}
                          >
                            <Download className="h-3 w-3" />
                            {truncateMiddle(item.ipfsCid, 8, 6)}
                          </a>
                        ) : (
                          <span className="text-slate-400">CID: -</span>
                        )}
                        {item.ipfsCid && (
                          <button
                            type="button"
                            onClick={() => handleCopy(`cid-${item.itemId}`, item.ipfsCid)}
                            title="Salin IPFS CID"
                            className="text-slate-400 hover:text-slate-700"
                          >
                            {copiedKey === `cid-${item.itemId}` ? (
                              <Check className="h-3 w-3 text-emerald-600" />
                            ) : (
                              <Copy className="h-3 w-3" />
                            )}
                          </button>
                        )}
                      </div>

                      <div className="mt-1 flex items-center gap-1.5 text-slate-500" title={item.docHash}>
                        <span>SHA: {truncateMiddle(item.docHash, 8, 6)}</span>
                        {item.docHash && (
                          <button
                            type="button"
                            onClick={() => handleCopy(`sha-${item.itemId}`, item.docHash)}
                            title="Salin SHA-256"
                            className="text-slate-400 hover:text-slate-700"
                          >
                            {copiedKey === `sha-${item.itemId}` ? (
                              <Check className="h-3 w-3 text-emerald-600" />
                            ) : (
                              <Copy className="h-3 w-3" />
                            )}
                          </button>
                        )}
                      </div>
                    </td>

                    <td className="px-4 py-3 text-right align-top">
                      <div className="inline-flex flex-wrap justify-end gap-1">
                        <button
                          type="button"
                          onClick={() => onVerify(item)}
                          title="Verifikasi integritas dokumen"
                          className="inline-flex items-center gap-1 rounded-md border border-emerald-300 bg-emerald-50 px-2 py-1 text-xs font-medium text-emerald-800 hover:bg-emerald-100"
                        >
                          <ShieldCheck className="h-3.5 w-3.5" />
                          Verify
                        </button>
                        <button
                          type="button"
                          onClick={() => onHistory(item)}
                          title="Audit Trail Ledger"
                          aria-label={`Riwayat ${item.itemId}`}
                          className="inline-flex items-center rounded-md border border-slate-200 bg-white p-1.5 text-slate-600 hover:bg-slate-50 hover:text-slate-900"
                        >
                          <Clock className="h-3.5 w-3.5" />
                        </button>
                        <button
                          type="button"
                          onClick={() => onTransfer(item)}
                          title="Transfer Kepemilikan"
                          aria-label={`Transfer ${item.itemId}`}
                          className="inline-flex items-center rounded-md border border-slate-200 bg-white p-1.5 text-slate-600 hover:bg-slate-50 hover:text-slate-900"
                        >
                          <ArrowLeftRight className="h-3.5 w-3.5" />
                        </button>
                        <button
                          type="button"
                          onClick={() => onUpdateStatus(item)}
                          title="Update Status"
                          aria-label={`Update status ${item.itemId}`}
                          className="inline-flex items-center rounded-md border border-slate-200 bg-white p-1.5 text-slate-600 hover:bg-slate-50 hover:text-slate-900"
                        >
                          <PencilLine className="h-3.5 w-3.5" />
                        </button>
                      </div>
                    </td>
                  </tr>
                )
              })
            )}
          </tbody>
        </table>
      </div>
    </section>
  )
}
