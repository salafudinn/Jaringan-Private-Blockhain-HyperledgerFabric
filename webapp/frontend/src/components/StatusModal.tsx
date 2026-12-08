import { useState, type FormEvent } from 'react'
import type { SupplyItem, SystemMeta } from '../types/supplychain'
import { formatBytes } from '../utils/format'
import { ModalShell } from './ModalShell'

interface StatusModalProps {
  item: SupplyItem
  meta: SystemMeta | null
  onSubmit: (itemId: string, formData: FormData) => Promise<void>
  onClose: () => void
}

export function StatusModal({ item, meta, onSubmit, onClose }: StatusModalProps) {
  const statuses = meta?.allowedStatuses ?? ['IN_TRANSIT', 'DELIVERED', 'VERIFIED', 'QUARANTINED']

  const [status, setStatus] = useState(statuses.includes(item.status) ? item.status : statuses[0])
  const [location, setLocation] = useState(item.currentLocation)
  const [file, setFile] = useState<File | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const maxBytes = meta?.maxUploadBytes ?? 10 * 1024 * 1024
  const acceptAttr = meta?.allowedExtensions.join(',') ?? '.pdf,.png,.jpg,.jpeg,.txt,.csv,.json'

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setError(null)
    if (file && file.size > maxBytes) {
      setError(`Ukuran file melebihi batas maksimal ${formatBytes(maxBytes)}.`)
      return
    }

    const fd = new FormData()
    fd.append('status', status)
    fd.append('location', location.trim())
    if (file) {
      fd.append('file', file)
    }

    setSubmitting(true)
    try {
      await onSubmit(item.itemId, fd)
      onClose()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Update status gagal.')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <ModalShell title={`Update Status — ${item.itemId}`} onClose={onClose}>
      <form onSubmit={handleSubmit} className="space-y-3.5 p-5">
        {error && (
          <div role="alert" className="rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-800">
            {error}
          </div>
        )}

        <div>
          <label htmlFor="update-status-select" className="mb-1 block text-xs font-medium text-slate-700">
            Status Baru
          </label>
          <select
            id="update-status-select"
            value={status}
            onChange={(e) => setStatus(e.target.value)}
            className="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm text-slate-900 focus:border-teal-600 focus:outline-none focus:ring-2 focus:ring-teal-600/20"
          >
            {statuses.map((st) => (
              <option key={st} value={st}>
                {st}
              </option>
            ))}
          </select>
        </div>

        <div>
          <label htmlFor="update-status-loc" className="mb-1 block text-xs font-medium text-slate-700">
            Lokasi Saat Ini
          </label>
          <input
            id="update-status-loc"
            type="text"
            required
            value={location}
            onChange={(e) => setLocation(e.target.value)}
            placeholder="RSUD Surabaya"
            className="w-full rounded-lg border border-slate-300 px-3 py-1.5 text-sm text-slate-900 focus:border-teal-600 focus:outline-none focus:ring-2 focus:ring-teal-600/20"
          />
        </div>

        <div>
          <label htmlFor="update-status-file" className="mb-1 block text-xs font-medium text-slate-700">
            Dokumen Pendukung (Opsional)
          </label>
          <input
            id="update-status-file"
            type="file"
            accept={acceptAttr}
            onChange={(e) => setFile(e.target.files?.[0] ?? null)}
            className="w-full rounded-lg border border-slate-300 px-3 py-1.5 text-xs text-slate-700"
          />
        </div>

        <div className="flex justify-end gap-2 pt-2">
          <button
            type="button"
            onClick={onClose}
            className="rounded-lg border border-slate-300 px-3.5 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
          >
            Batal
          </button>
          <button
            type="submit"
            disabled={submitting}
            className="rounded-lg bg-teal-700 px-3.5 py-1.5 text-xs font-medium text-white hover:bg-teal-800 disabled:opacity-60"
          >
            {submitting ? 'Menyimpan...' : 'Simpan Status'}
          </button>
        </div>
      </form>
    </ModalShell>
  )
}
