export function truncateMiddle(value: string | null | undefined, head = 10, tail = 6): string {
  if (!value) return '-'
  if (value.length <= head + tail + 3) return value
  return `${value.slice(0, head)}...${value.slice(-tail)}`
}

export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  const kb = bytes / 1024
  if (kb < 1024) return `${kb.toFixed(1)} KB`
  return `${(kb / 1024).toFixed(1)} MB`
}

export function formatTimestamp(iso: string | undefined): string {
  if (!iso) return '-'
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  return date.toLocaleString('id-ID', {
    dateStyle: 'medium',
    timeStyle: 'short',
  })
}

export function isValidCIDFormat(cid: string | undefined): boolean {
  if (!cid) return false
  return cid.startsWith('Qm') || cid.startsWith('bafy')
}

export function statusBadgeClasses(status: string): string {
  switch (status) {
    case 'VERIFIED':
    case 'DELIVERED':
      return 'bg-emerald-50 text-emerald-800 border-emerald-200'
    case 'IN_TRANSIT':
      return 'bg-amber-50 text-amber-800 border-amber-200'
    case 'QUARANTINED':
      return 'bg-rose-50 text-rose-800 border-rose-200'
    case 'CREATED':
    default:
      return 'bg-teal-50 text-teal-800 border-teal-200'
  }
}

export async function copyTextToClipboard(value: string): Promise<boolean> {
  if (!value) return false
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(value)
      return true
    }
  } catch {
    // Fallback below for non-HTTPS origins.
  }
  try {
    const textarea = document.createElement('textarea')
    textarea.value = value
    textarea.setAttribute('readonly', '')
    textarea.style.position = 'fixed'
    textarea.style.opacity = '0'
    document.body.appendChild(textarea)
    textarea.select()
    const ok = document.execCommand('copy')
    document.body.removeChild(textarea)
    return ok
  } catch {
    return false
  }
}
