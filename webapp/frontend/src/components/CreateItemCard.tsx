import { useRef, useState, type FormEvent } from 'react'
import { PlusCircle, UploadCloud } from 'lucide-react'
import type { SystemMeta } from '../types/supplychain'
import { formatBytes } from '../utils/format'

interface CreateItemCardProps {
  meta: SystemMeta | null
  onSubmit: (formData: FormData) => Promise<void>
}

export function CreateItemCard({ meta, onSubmit }: CreateItemCardProps) {
  const [itemId, setItemId] = useState('')
  const [sku, setSku] = useState('')
  const [name, setName] = useState('')
  const [quantity, setQuantity] = useState('100')
  const [unit, setUnit] = useState('box')
  const [origin, setOrigin] = useState('Jakarta')
  const [file, setFile] = useState<File | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [localError, setLocalError] = useState<string | null>(null)
  const fileInputRef = useRef<HTMLInputElement>(null)

  const maxBytes = meta?.maxUploadBytes ?? 10 * 1024 * 1024
  const acceptAttr = meta?.allowedExtensions.join(',') ?? '.pdf,.png,.jpg,.jpeg,.txt,.csv,.json'

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setLocalError(null)

    if (file && file.size > maxBytes) {
      setLocalError(`Ukuran file melebihi batas maksimal ${formatBytes(maxBytes)}.`)
      return
    }

    const fd = new FormData()
    fd.append('itemId', itemId.trim())
    fd.append('sku', sku.trim())
    fd.append('name', name.trim())
    fd.append('quantity', quantity)
    fd.append('unit', unit.trim())
    fd.append('origin', origin.trim())
    if (file) {
      fd.append('file', file)
    }

    setSubmitting(true)
    try {
      await onSubmit(fd)
      setItemId('')
      setSku('')
      setName('')
      setQuantity('100')
      setUnit('box')
      setOrigin('Jakarta')
      setFile(null)
      if (fileInputRef.current) {
        fileInputRef.current.value = ''
      }
    } catch (err) {
      setLocalError(err instanceof Error ? err.message : 'Gagal mencatat item.')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <section className="rounded-xl border border-slate-200 bg-white shadow-xs">
      <div className="border-b border-slate-200 px-5 py-3.5">
        <h2 className="flex items-center gap-2 text-sm font-semibold text-slate-900">
          <PlusCircle className="h-4 w-4 text-teal-700" />
          Registrasi Item Baru
        </h2>
        <p className="mt-0.5 text-xs text-slate-500">
          File disimpan ke IPFS private swarm; digest SHA-256 dicatat permanen di ledger.
        </p>
      </div>

      <form onSubmit={handleSubmit} className="space-y-3.5 p-5">
        {localError && (
          <div
            role="alert"
            className="rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-800"
          >
            {localError}
          </div>
        )}

        <div className="grid grid-cols-2 gap-3">
          <div>
            <label htmlFor="create-item-id" className="mb-1 block text-xs font-medium text-slate-700">
              Item ID
            </label>
            <input
              id="create-item-id"
              type="text"
              required
              value={itemId}
              onChange={(e) => setItemId(e.target.value)}
              placeholder="ITEM-003"
              className="w-full rounded-lg border border-slate-300 px-3 py-1.5 text-sm text-slate-900 focus:border-teal-600 focus:outline-none focus:ring-2 focus:ring-teal-600/20"
            />
          </div>

          <div>
            <label htmlFor="create-sku" className="mb-1 block text-xs font-medium text-slate-700">
              SKU
            </label>
            <input
              id="create-sku"
              type="text"
              required
              value={sku}
              onChange={(e) => setSku(e.target.value)}
              placeholder="SKU-AMOX-500"
              className="w-full rounded-lg border border-slate-300 px-3 py-1.5 text-sm text-slate-900 focus:border-teal-600 focus:outline-none focus:ring-2 focus:ring-teal-600/20"
            />
          </div>
        </div>

        <div>
          <label htmlFor="create-name" className="mb-1 block text-xs font-medium text-slate-700">
            Nama Barang
          </label>
          <input
            id="create-name"
            type="text"
            required
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Amoxicillin 500mg"
            className="w-full rounded-lg border border-slate-300 px-3 py-1.5 text-sm text-slate-900 focus:border-teal-600 focus:outline-none focus:ring-2 focus:ring-teal-600/20"
          />
        </div>

        <div className="grid grid-cols-3 gap-2.5">
          <div>
            <label htmlFor="create-qty" className="mb-1 block text-xs font-medium text-slate-700">
              Qty
            </label>
            <input
              id="create-qty"
              type="number"
              min={1}
              required
              value={quantity}
              onChange={(e) => setQuantity(e.target.value)}
              className="w-full rounded-lg border border-slate-300 px-2.5 py-1.5 text-sm tabular-nums text-slate-900 focus:border-teal-600 focus:outline-none focus:ring-2 focus:ring-teal-600/20"
            />
          </div>

          <div>
            <label htmlFor="create-unit" className="mb-1 block text-xs font-medium text-slate-700">
              Unit
            </label>
            <input
              id="create-unit"
              type="text"
              required
              value={unit}
              onChange={(e) => setUnit(e.target.value)}
              className="w-full rounded-lg border border-slate-300 px-2.5 py-1.5 text-sm text-slate-900 focus:border-teal-600 focus:outline-none focus:ring-2 focus:ring-teal-600/20"
            />
          </div>

          <div>
            <label htmlFor="create-origin" className="mb-1 block text-xs font-medium text-slate-700">
              Asal
            </label>
            <input
              id="create-origin"
              type="text"
              required
              value={origin}
              onChange={(e) => setOrigin(e.target.value)}
              className="w-full rounded-lg border border-slate-300 px-2.5 py-1.5 text-sm text-slate-900 focus:border-teal-600 focus:outline-none focus:ring-2 focus:ring-teal-600/20"
            />
          </div>
        </div>

        <div>
          <label htmlFor="create-file" className="mb-1 block text-xs font-medium text-slate-700">
            Dokumen Pendukung (Opsional)
          </label>
          <label
            htmlFor="create-file"
            className="flex cursor-pointer items-center gap-2.5 rounded-lg border border-dashed border-slate-300 bg-slate-50 px-3 py-2.5 text-xs text-slate-600 transition hover:border-teal-600 hover:bg-teal-50/40"
          >
            <UploadCloud className="h-4 w-4 shrink-0 text-teal-700" />
            <span className="truncate">
              {file ? `${file.name} (${formatBytes(file.size)})` : 'Pilih dokumen PDF, gambar, teks, CSV, atau JSON'}
            </span>
          </label>
          <input
            ref={fileInputRef}
            id="create-file"
            type="file"
            accept={acceptAttr}
            onChange={(e) => setFile(e.target.files?.[0] ?? null)}
            className="sr-only"
          />
          <p className="mt-1 text-[11px] text-slate-500">
            Format: {meta?.allowedExtensions.join(', ') ?? '.pdf, .png, .jpg, .txt, .csv, .json'} (maks {formatBytes(maxBytes)})
          </p>
        </div>

        <button
          type="submit"
          disabled={submitting}
          className="inline-flex w-full items-center justify-center rounded-lg bg-teal-700 px-4 py-2 text-sm font-medium text-white transition hover:bg-teal-800 focus:outline-none focus:ring-2 focus:ring-teal-600 focus:ring-offset-1 disabled:cursor-not-allowed disabled:opacity-60"
        >
          {submitting ? 'Mengirim Transaksi...' : 'Catat ke Blockchain'}
        </button>
      </form>
    </section>
  )
}
