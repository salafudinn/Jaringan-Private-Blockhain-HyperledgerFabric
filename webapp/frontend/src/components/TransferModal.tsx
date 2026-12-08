import { useState, type FormEvent } from 'react'
import type { SupplyItem, SystemMeta } from '../types/supplychain'
import { formatBytes } from '../utils/format'
import { ModalShell } from './ModalShell'

interface TransferModalProps {
  item: SupplyItem
  meta: SystemMeta | null
  onSubmit: (itemId: string, formData: FormData) => Promise<void>
  onClose: () => void
}

export function TransferModal({ item, meta, onSubmit, onClose }: TransferModalProps) {
  const orgs = meta?.allowedOrgs ?? ['Org1MSP', 'Org2MSP', 'Org3MSP']
  const defaultTarget = orgs.find((o) => o !== item.ownerOrg) ?? orgs[0]

  const [newOwnerOrg, setNewOwnerOrg] = useState(defaultTarget)
  const [newLocation, setNewLocation] = useState('')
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
    fd.append('newOwnerOrg', newOwnerOrg)
    fd.append('newLocation', newLocation.trim())
    if (file) {
      fd.append('file', file)
    }

    setSubmitting(true)
    try {
      await onSubmit(item.itemId, fd)
      onClose()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Transfer gagal.')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <ModalShell title={`Transfer Kepemilikan — ${item.itemId}`} onClose={onClose}>
      <form onSubmit={handleSubmit} className="space-y-3.5 p-5">
        {error && (
          <div role="alert" className="rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-800">
            {error}
          </div>
        )}

        <div>
          <label htmlFor="transfer-org" className="mb-1 block text-xs font-medium text-slate-700">
            Organisasi Tujuan
          </label>
          <select
            id="transfer-org"
            value={newOwnerOrg}
            onChange={(e) => setNewOwnerOrg(e.target.value)}
            className="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm text-slate-900 focus:border-teal-600 focus:outline-none focus:ring-2 focus:ring-teal-600/20"
          >
            {orgs.map((org) => (
              <option key={org} value={org}>
                {org}
              </option>
            ))}
          </select>
        </div>

        <div>
          <label htmlFor="transfer-loc" className="mb-1 block text-xs font-medium text-slate-700">
            Lokasi Baru
          </label>
          <input
            id="transfer-loc"
            type="text"
            required
            value={newLocation}
            onChange={(e) => setNewLocation(e.target.value)}
            placeholder="Gudang Bandung"
            className="w-full rounded-lg border border-slate-300 px-3 py-1.5 text-sm text-slate-900 focus:border-teal-600 focus:outline-none focus:ring-2 focus:ring-teal-600/20"
          />
        </div>

        <div>
          <label htmlFor="transfer-file" className="mb-1 block text-xs font-medium text-slate-700">
            Dokumen Berita Acara (Opsional)
          </label>
          <input
            id="transfer-file"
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
            {submitting ? 'Memproses...' : 'Submit Transfer'}
          </button>
        </div>
      </form>
    </ModalShell>
  )
}
