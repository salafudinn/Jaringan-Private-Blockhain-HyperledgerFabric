import { useCallback, useEffect, useState } from 'react'
import { CheckCircle2, AlertCircle, X } from 'lucide-react'
import {
  createItem,
  fetchHealth,
  fetchItems,
  fetchMeta,
  transferItem,
  updateItemStatus,
} from './api/client'
import { CreateItemCard } from './components/CreateItemCard'
import { HeaderBar } from './components/HeaderBar'
import { HistoryModal } from './components/HistoryModal'
import { LedgerTable } from './components/LedgerTable'
import { StatusModal } from './components/StatusModal'
import { TransferModal } from './components/TransferModal'
import { VerifyModal } from './components/VerifyModal'
import type { HealthStatus, SupplyItem, SystemMeta } from './types/supplychain'

type ActiveModal =
  | { kind: 'verify'; item: SupplyItem }
  | { kind: 'history'; item: SupplyItem }
  | { kind: 'transfer'; item: SupplyItem }
  | { kind: 'status'; item: SupplyItem }
  | null

interface BannerAlert {
  type: 'success' | 'error'
  message: string
}

export function App() {
  const [meta, setMeta] = useState<SystemMeta | null>(null)
  const [health, setHealth] = useState<HealthStatus | null>(null)
  const [items, setItems] = useState<SupplyItem[]>([])
  const [loading, setLoading] = useState(true)
  const [statusFilter, setStatusFilter] = useState('ALL')
  const [searchQuery, setSearchQuery] = useState('')
  const [actorOrg, setActorOrg] = useState('Org1MSP')
  const [apiKey, setApiKey] = useState('')
  const [alert, setAlert] = useState<BannerAlert | null>(null)
  const [modal, setModal] = useState<ActiveModal>(null)

  const loadItems = useCallback(async (filter: string) => {
    setLoading(true)
    try {
      const list = await fetchItems(filter)
      setItems(list)
    } catch (err) {
      setAlert({
        type: 'error',
        message: err instanceof Error ? err.message : 'Gagal memuat data ledger.',
      })
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchMeta()
      .then((m) => {
        setMeta(m)
        setActorOrg(m.mspId)
      })
      .catch(() => {})
    fetchHealth()
      .then(setHealth)
      .catch(() => {})
  }, [])

  useEffect(() => {
    void loadItems(statusFilter)
  }, [loadItems, statusFilter])

  const requestCtx = {
    actorOrg: meta?.allowActorSwitching ? actorOrg : undefined,
    apiKey: apiKey.trim() || undefined,
  }

  async function handleCreateItem(fd: FormData) {
    const res = await createItem(fd, requestCtx)
    const ipfsNote = res.ipfsCid ? ` (IPFS CID: ${res.ipfsCid})` : ' (tanpa dokumen IPFS)'
    setAlert({
      type: 'success',
      message: `Item ${res.itemId ?? ''} berhasil dicatat ke blockchain${ipfsNote}.`,
    })
    await loadItems(statusFilter)
  }

  async function handleTransfer(itemId: string, fd: FormData) {
    const res = await transferItem(itemId, fd, requestCtx)
    const ipfsNote = res.ipfsCid ? ` (IPFS CID: ${res.ipfsCid})` : ''
    setAlert({
      type: 'success',
      message: `Kepemilikan ${itemId} berhasil ditransfer${ipfsNote}.`,
    })
    await loadItems(statusFilter)
  }

  async function handleUpdateStatus(itemId: string, fd: FormData) {
    const res = await updateItemStatus(itemId, fd, requestCtx)
    const ipfsNote = res.ipfsCid ? ` (IPFS CID: ${res.ipfsCid})` : ''
    setAlert({
      type: 'success',
      message: `Status ${itemId} berhasil diperbarui${ipfsNote}.`,
    })
    await loadItems(statusFilter)
  }

  const totalCount = items.length
  const transitCount = items.filter((i) => i.status === 'IN_TRANSIT').length
  const verifiedCount = items.filter((i) => i.status === 'VERIFIED' || i.status === 'DELIVERED').length
  const quarantineCount = items.filter((i) => i.status === 'QUARANTINED').length

  return (
    <div className="min-h-screen bg-slate-50 text-slate-900">
      <HeaderBar
        meta={meta}
        health={health}
        actorOrg={actorOrg}
        onActorOrgChange={setActorOrg}
        apiKey={apiKey}
        onApiKeyChange={setApiKey}
      />

      <main className="mx-auto max-w-7xl space-y-5 px-4 py-6 sm:px-6">
        {alert && (
          <div
            role="status"
            className={`flex items-center justify-between gap-3 rounded-lg border px-4 py-2.5 text-xs ${
              alert.type === 'success'
                ? 'border-emerald-200 bg-emerald-50 text-emerald-900'
                : 'border-rose-200 bg-rose-50 text-rose-900'
            }`}
          >
            <div className="flex items-center gap-2">
              {alert.type === 'success' ? (
                <CheckCircle2 className="h-4 w-4 shrink-0 text-emerald-700" />
              ) : (
                <AlertCircle className="h-4 w-4 shrink-0 text-rose-700" />
              )}
              <span>{alert.message}</span>
            </div>
            <button
              type="button"
              onClick={() => setAlert(null)}
              aria-label="Tutup notifikasi"
              className="rounded p-0.5 opacity-70 hover:opacity-100"
            >
              <X className="h-3.5 w-3.5" />
            </button>
          </div>
        )}

        <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
          <SummaryCard label="Total Aset" value={totalCount} />
          <SummaryCard label="In Transit" value={transitCount} tone="amber" />
          <SummaryCard label="Delivered / Verified" value={verifiedCount} tone="emerald" />
          <SummaryCard label="Quarantined" value={quarantineCount} tone="rose" />
        </div>

        <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
          <div className="lg:col-span-4">
            <CreateItemCard meta={meta} onSubmit={handleCreateItem} />
          </div>

          <div className="lg:col-span-8">
            <LedgerTable
              items={items}
              loading={loading}
              statusFilter={statusFilter}
              searchQuery={searchQuery}
              onSearchChange={setSearchQuery}
              onStatusFilterChange={setStatusFilter}
              onRefresh={() => void loadItems(statusFilter)}
              onVerify={(item) => setModal({ kind: 'verify', item })}
              onHistory={(item) => setModal({ kind: 'history', item })}
              onTransfer={(item) => setModal({ kind: 'transfer', item })}
              onUpdateStatus={(item) => setModal({ kind: 'status', item })}
            />
          </div>
        </div>
      </main>

      {modal?.kind === 'verify' && (
        <VerifyModal item={modal.item} meta={meta} onClose={() => setModal(null)} />
      )}
      {modal?.kind === 'history' && (
        <HistoryModal item={modal.item} onClose={() => setModal(null)} />
      )}
      {modal?.kind === 'transfer' && (
        <TransferModal
          item={modal.item}
          meta={meta}
          onSubmit={handleTransfer}
          onClose={() => setModal(null)}
        />
      )}
      {modal?.kind === 'status' && (
        <StatusModal
          item={modal.item}
          meta={meta}
          onSubmit={handleUpdateStatus}
          onClose={() => setModal(null)}
        />
      )}
    </div>
  )
}

function SummaryCard({
  label,
  value,
  tone = 'slate',
}: {
  label: string
  value: number
  tone?: 'slate' | 'amber' | 'emerald' | 'rose'
}) {
  const toneClass = {
    slate: 'text-slate-900',
    amber: 'text-amber-700',
    emerald: 'text-emerald-700',
    rose: 'text-rose-700',
  }[tone]

  return (
    <div className="rounded-xl border border-slate-200 bg-white px-4 py-3 shadow-xs">
      <div className="text-xs font-medium text-slate-500">{label}</div>
      <div className={`mt-1 text-2xl font-semibold tabular-nums ${toneClass}`}>{value}</div>
    </div>
  )
}
