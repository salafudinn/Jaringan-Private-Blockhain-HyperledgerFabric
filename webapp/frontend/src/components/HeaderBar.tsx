import { KeyRound, ShieldCheck } from 'lucide-react'
import type { HealthStatus, SystemMeta } from '../types/supplychain'

interface HeaderBarProps {
  meta: SystemMeta | null
  health: HealthStatus | null
  actorOrg: string
  onActorOrgChange: (org: string) => void
  apiKey: string
  onApiKeyChange: (key: string) => void
}

export function HeaderBar({
  meta,
  health,
  actorOrg,
  onActorOrgChange,
  apiKey,
  onApiKeyChange,
}: HeaderBarProps) {
  const isFabric = meta?.mode === 'fabric'

  return (
    <header className="border-b border-slate-200 bg-white">
      <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-4 px-4 py-3.5 sm:px-6">
        <div className="flex items-center gap-3">
          <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-teal-700 text-white">
            <ShieldCheck className="h-5 w-5" />
          </div>
          <div>
            <h1 className="text-base font-semibold tracking-tight text-slate-900">
              SupplyChain Ledger
            </h1>
            <p className="text-xs text-slate-500">
              Hyperledger Fabric &amp; IPFS Integrity Console
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2 text-xs">
          <span
            className={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 font-medium ${
              isFabric
                ? 'border-emerald-200 bg-emerald-50 text-emerald-800'
                : 'border-amber-200 bg-amber-50 text-amber-800'
            }`}
          >
            <span
              className={`h-1.5 w-1.5 rounded-full ${
                isFabric ? 'bg-emerald-600' : 'bg-amber-600'
              }`}
            />
            {isFabric ? 'Live Fabric Gateway' : 'Local Mock Mode'}
          </span>

          <span className="rounded-md border border-slate-200 bg-slate-50 px-2.5 py-1 font-medium text-slate-700">
            Channel: {meta?.channel ?? 'medicalchannel'}
          </span>

          <span className="rounded-md border border-slate-200 bg-slate-50 px-2.5 py-1 font-medium text-slate-700">
            Chaincode: {meta?.chaincode ?? 'supplychain'}
          </span>

          <span
            className={`rounded-md border px-2.5 py-1 font-medium ${
              health?.ledgerOk && health?.ipfsOk
                ? 'border-teal-200 bg-teal-50 text-teal-800'
                : 'border-rose-200 bg-rose-50 text-rose-800'
            }`}
          >
            Ledger {health?.ledgerOk ? 'OK' : 'Down'} / IPFS {health?.ipfsOk ? 'OK' : 'Down'}
          </span>

          {meta?.allowActorSwitching ? (
            <label className="inline-flex items-center gap-1.5 rounded-md border border-slate-200 bg-white px-2 py-1 text-slate-700">
              <span className="text-slate-500">Org:</span>
              <select
                aria-label="Organisasi aktif simulator"
                value={actorOrg}
                onChange={(e) => onActorOrgChange(e.target.value)}
                className="bg-transparent font-medium text-slate-900 focus:outline-none"
              >
                {meta.allowedOrgs.map((org) => (
                  <option key={org} value={org}>
                    {org}
                  </option>
                ))}
              </select>
            </label>
          ) : (
            <span className="rounded-md border border-slate-200 bg-slate-50 px-2.5 py-1 font-medium text-slate-700">
              Identity: {meta?.mspId ?? 'Org1MSP'}
            </span>
          )}

          {meta?.writeKeyRequired && (
            <label className="inline-flex items-center gap-1.5 rounded-md border border-slate-200 bg-white px-2 py-1 text-slate-700">
              <KeyRound className="h-3.5 w-3.5 text-slate-500" />
              <input
                type="password"
                value={apiKey}
                onChange={(e) => onApiKeyChange(e.target.value)}
                placeholder="Write API Key"
                aria-label="Write API Key"
                className="w-28 bg-transparent text-xs text-slate-900 placeholder:text-slate-400 focus:outline-none"
              />
            </label>
          )}
        </div>
      </div>
    </header>
  )
}
