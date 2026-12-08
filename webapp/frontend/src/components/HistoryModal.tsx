import { useEffect, useState } from 'react'
import { fetchItemHistory } from '../api/client'
import type { HistoryRecord, SupplyItem } from '../types/supplychain'
import { formatTimestamp, statusBadgeClasses, truncateMiddle } from '../utils/format'
import { ModalShell } from './ModalShell'

interface HistoryModalProps {
  item: SupplyItem
  onClose: () => void
}

export function HistoryModal({ item, onClose }: HistoryModalProps) {
  const [records, setRecords] = useState<HistoryRecord[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let active = true
    setLoading(true)
    fetchItemHistory(item.itemId)
      .then((data) => {
        if (active) setRecords(data)
      })
      .catch((err) => {
        if (active) setError(err instanceof Error ? err.message : 'Gagal memuat riwayat.')
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [item.itemId])

  return (
    <ModalShell
      title={`Audit Trail Ledger — ${item.itemId}`}
      maxWidthClass="max-w-4xl"
      onClose={onClose}
    >
      <div className="p-0">
        {loading ? (
          <div className="px-5 py-8 text-center text-xs text-slate-500">Memuat riwayat transaksi...</div>
        ) : error ? (
          <div className="p-5">
            <div role="alert" className="rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-800">
              {error}
            </div>
          </div>
        ) : records.length === 0 ? (
          <div className="px-5 py-8 text-center text-xs text-slate-500">Belum ada riwayat transaksi.</div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead className="border-b border-slate-200 bg-slate-50 text-slate-600">
                <tr>
                  <th className="px-4 py-2.5">Waktu</th>
                  <th className="px-4 py-2.5">TxID</th>
                  <th className="px-4 py-2.5">Owner / Actor</th>
                  <th className="px-4 py-2.5">Lokasi</th>
                  <th className="px-4 py-2.5">Status</th>
                  <th className="px-4 py-2.5">IPFS CID / SHA-256</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {records.map((rec) => {
                  const val = rec.value
                  return (
                    <tr key={rec.txId} className="hover:bg-slate-50">
                      <td className="whitespace-nowrap px-4 py-2.5 text-slate-700">
                        {formatTimestamp(rec.timestamp || val?.updatedAt)}
                      </td>
                      <td className="px-4 py-2.5 font-mono text-slate-600" title={rec.txId}>
                        {truncateMiddle(rec.txId, 8, 6)}
                      </td>
                      <td className="px-4 py-2.5">
                        <div className="font-medium text-slate-800">{val?.ownerOrg || '-'}</div>
                        {val?.updatedBy && (
                          <div className="text-[11px] text-slate-500">by {val.updatedBy}</div>
                        )}
                      </td>
                      <td className="px-4 py-2.5 text-slate-700">{val?.currentLocation || '-'}</td>
                      <td className="px-4 py-2.5">
                        <span
                          className={`rounded border px-2 py-0.5 text-[11px] font-medium ${statusBadgeClasses(
                            val?.status || '',
                          )}`}
                        >
                          {val?.status || (rec.isDelete ? 'DELETED' : '-')}
                        </span>
                      </td>
                      <td className="px-4 py-2.5 font-mono text-[11px] text-slate-600">
                        <div>{truncateMiddle(val?.ipfsCid, 8, 6)}</div>
                        <div className="text-slate-400">{truncateMiddle(val?.docHash, 8, 6)}</div>
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </ModalShell>
  )
}
