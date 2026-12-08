import { useState, type FormEvent } from 'react'
import { AlertTriangle, CheckCircle2, Info, SearchCheck } from 'lucide-react'
import { verifyItemDocument } from '../api/client'
import type { SupplyItem, SystemMeta, VerifyResult } from '../types/supplychain'
import { formatBytes } from '../utils/format'
import { ModalShell } from './ModalShell'

interface VerifyModalProps {
  item: SupplyItem
  meta: SystemMeta | null
  onClose: () => void
}

export function VerifyModal({ item, meta, onClose }: VerifyModalProps) {
  const [file, setFile] = useState<File | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [result, setResult] = useState<VerifyResult | null>(null)

  const maxBytes = meta?.maxUploadBytes ?? 10 * 1024 * 1024
  const acceptAttr = meta?.allowedExtensions.join(',') ?? '.pdf,.png,.jpg,.jpeg,.txt,.csv,.json'

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (!file) {
      setError('Pilih dokumen terlebih dahulu.')
      return
    }
    if (file.size > maxBytes) {
      setError(`Ukuran file melebihi batas maksimal ${formatBytes(maxBytes)}.`)
      return
    }

    setError(null)
    setLoading(true)
    try {
      const data = await verifyItemDocument(item.itemId, file)
      setResult(data)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Verifikasi gagal.')
    } finally {
      setLoading(false)
    }
  }

  return (
    <ModalShell
      title={`Validasi & Tamper Detection — ${item.itemId}`}
      maxWidthClass="max-w-2xl"
      onClose={onClose}
    >
      <div className="space-y-4 p-5">
        <p className="text-xs leading-relaxed text-slate-600">
          Unggah dokumen pendukung untuk menghitung ulang digest SHA-256 dan membandingkannya secara
          silang terhadap catatan permanen di ledger Hyperledger Fabric serta konten live pada IPFS
          private swarm.
        </p>

        <form onSubmit={handleSubmit} className="flex flex-wrap items-center gap-2">
          <input
            type="file"
            required
            accept={acceptAttr}
            onChange={(e) => setFile(e.target.files?.[0] ?? null)}
            aria-label="Pilih file untuk verifikasi"
            className="min-w-0 flex-1 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs text-slate-700 file:mr-3 file:rounded file:border-0 file:bg-slate-100 file:px-2.5 file:py-1 file:text-xs file:font-medium file:text-slate-700 hover:file:bg-slate-200"
          />
          <button
            type="submit"
            disabled={loading}
            className="inline-flex items-center gap-1.5 rounded-lg bg-slate-900 px-3.5 py-2 text-xs font-medium text-white hover:bg-slate-800 disabled:opacity-60"
          >
            <SearchCheck className="h-3.5 w-3.5" />
            {loading ? 'Memverifikasi...' : 'Cek Integritas'}
          </button>
        </form>

        {error && (
          <div role="alert" className="rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-800">
            {error}
          </div>
        )}

        {result && (
          <div className="space-y-3">
            <VerdictBanner result={result} />

            <div className="overflow-hidden rounded-lg border border-slate-200">
              <table className="w-full text-left text-xs">
                <tbody className="divide-y divide-slate-200">
                  <tr>
                    <th className="w-44 bg-slate-50 px-3 py-2 font-medium text-slate-600">
                      On-Chain SHA-256
                    </th>
                    <td className="break-all px-3 py-2 font-mono text-slate-800">
                      {result.blockchainDocHash || '-'}
                    </td>
                  </tr>
                  <tr>
                    <th className="bg-slate-50 px-3 py-2 font-medium text-slate-600">
                      Uploaded SHA-256
                    </th>
                    <td
                      className={`break-all px-3 py-2 font-mono ${
                        result.fileMatch ? 'text-emerald-700' : 'font-semibold text-rose-700'
                      }`}
                    >
                      {result.uploadedHash || '-'}
                    </td>
                  </tr>
                  <tr>
                    <th className="bg-slate-50 px-3 py-2 font-medium text-slate-600">
                      IPFS CID
                    </th>
                    <td className="break-all px-3 py-2 font-mono text-slate-800">
                      {result.blockchainIpfsCid || '-'}
                    </td>
                  </tr>
                  <tr>
                    <th className="bg-slate-50 px-3 py-2 font-medium text-slate-600">
                      Live IPFS SHA-256
                    </th>
                    <td
                      className={`break-all px-3 py-2 font-mono ${
                        result.ipfsMatch === false ? 'font-semibold text-rose-700' : 'text-slate-800'
                      }`}
                    >
                      {result.ipfsHash || 'Tidak tersedia / belum ada dokumen IPFS'}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        )}
      </div>
    </ModalShell>
  )
}

function VerdictBanner({ result }: { result: VerifyResult }) {
  switch (result.verdict) {
    case 'VALID':
      return (
        <div className="flex items-start gap-2.5 rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-xs text-emerald-900">
          <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-emerald-700" />
          <div>
            <p className="font-semibold">VALID — Data Asli</p>
            <p className="mt-0.5 text-emerald-800">
              Digest SHA-256 dokumen unggahan dan isi file live pada IPFS cocok 100% dengan ledger blockchain.
            </p>
          </div>
        </div>
      )
    case 'VALID_IPFS_UNAVAILABLE':
      return (
        <div className="flex items-start gap-2.5 rounded-lg border border-amber-200 bg-amber-50 p-3 text-xs text-amber-900">
          <Info className="mt-0.5 h-4 w-4 shrink-0 text-amber-700" />
          <div>
            <p className="font-semibold">VALID (Ledger Match) — IPFS Tidak Terjangkau</p>
            <p className="mt-0.5 text-amber-800">
              Dokumen unggahan cocok dengan hash SHA-256 di ledger, namun konten IPFS tidak dapat ditarik saat ini.
            </p>
          </div>
        </div>
      )
    case 'TAMPERED_IPFS':
      return (
        <div className="flex items-start gap-2.5 rounded-lg border border-rose-200 bg-rose-50 p-3 text-xs text-rose-900">
          <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-rose-700" />
          <div>
            <p className="font-semibold">PERINGATAN — INTEGRITAS IPFS TIDAK COCOK</p>
            <p className="mt-0.5 text-rose-800">
              Konten yang tersimpan di node IPFS berbeda dari digest SHA-256 yang tercatat permanen di ledger!
            </p>
          </div>
        </div>
      )
    case 'NO_DOCUMENT_HASH':
      return (
        <div className="flex items-start gap-2.5 rounded-lg border border-slate-200 bg-slate-100 p-3 text-xs text-slate-800">
          <Info className="mt-0.5 h-4 w-4 shrink-0 text-slate-600" />
          <div>
            <p className="font-semibold">TIDAK ADA HASH DOKUMEN ON-CHAIN</p>
            <p className="mt-0.5 text-slate-600">
              Item ini dibuat tanpa lampiran SHA-256 sehingga verifikasi keaslian dokumen tidak dapat dilakukan.
            </p>
          </div>
        </div>
      )
    case 'TAMPERED_FILE':
    default:
      return (
        <div className="flex items-start gap-2.5 rounded-lg border border-rose-200 bg-rose-50 p-3 text-xs text-rose-900">
          <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-rose-700" />
          <div>
            <p className="font-semibold">TERDETEKSI PERUBAHAN DATA (TAMPERED)</p>
            <p className="mt-0.5 text-rose-800">
              Hash SHA-256 dokumen yang diunggah tidak sesuai dengan catatan ledger blockchain!
            </p>
          </div>
        </div>
      )
  }
}
