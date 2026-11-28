// [fork] Combines a subscription's Claude quota (x, 1x = one Claude Pro account) with its
// group's USD limits: which limits apply, which one binds first, and why it is blocked.
// Shared by the admin Subscriptions "Usage" cell and the user Subscriptions page.
import type { UsageShareStatus } from '@/api/admin/forkUsageShare'
import type { UserSubscription } from '@/types'

/**
 * Whether the Claude quota applies to a subscription: its group has Claude pool
 * accounts or a quota is enforced. Other groups (OpenAI, Gemini, ...) also get a
 * status row, but showing empty 5h / 7d bars for them would be noise.
 */
export const forkQuotaApplies = (s: UsageShareStatus | null | undefined): s is UsageShareStatus =>
  !!s && (s.accounts > 0 || s.enforced)

export interface QuotaWindow {
  key: 'q5h' | 'q7d'
  label: '5h' | '7d'
  name: string
  used: number
  limit: number | null // null = no quota
  capacity: number // pool size in x
  ratio: number // used / limit; 0 without a quota
  nextDrop?: string
}

export interface LimitRef {
  key: string
  name: string
  ratio: number
}

export interface QuotaSummary {
  windows: QuotaWindow[]
  hasUsd: boolean
  /** Number of limits that apply (quota windows with a quota + USD limits). */
  limitCount: number
  /** The limit closest to (or furthest past) running out. */
  binding: LimitRef | null
  /** Comma-separated names of the limits that block the user; '' when not blocked. */
  blockReason: string
}

const ratioOf = (used: number, limit: number | null) =>
  limit === null ? 0 : limit > 0 ? used / limit : 1

export function forkQuotaSummary(status: UsageShareStatus, sub: UserSubscription): QuotaSummary {
  const windows: QuotaWindow[] = [
    { key: 'q5h', label: '5h', name: '5h quota', used: status.used_5h_x, limit: status.quota_5h_x,
      capacity: status.capacity_5h_x, ratio: ratioOf(status.used_5h_x, status.quota_5h_x), nextDrop: status.next_drop_5h },
    { key: 'q7d', label: '7d', name: '7d quota', used: status.used_7d_x, limit: status.quota_7d_x,
      capacity: status.capacity_7d_x, ratio: ratioOf(status.used_7d_x, status.quota_7d_x), nextDrop: status.next_drop_7d }
  ]

  const g = sub.group
  const usd: LimitRef[] = []
  const addUsd = (key: string, name: string, used: number | null | undefined, limit: number | null | undefined) => {
    if (limit) usd.push({ key, name, ratio: (used ?? 0) / limit })
  }
  addUsd('daily', 'daily $', sub.daily_usage_usd, g?.daily_limit_usd)
  addUsd('weekly', 'weekly $', sub.weekly_usage_usd, g?.weekly_limit_usd)
  addUsd('monthly', 'monthly $', sub.monthly_usage_usd, g?.monthly_limit_usd)

  const all: LimitRef[] = [...windows.filter(w => w.limit !== null), ...usd]
  const binding = all.reduce<LimitRef | null>((best, l) => (best === null || l.ratio > best.ratio ? l : best), null)

  const reasons: string[] = []
  // Over quota only blocks when the pool has no spare capacity (status.blocked).
  if (status.blocked) for (const w of windows) if (w.limit !== null && w.used >= w.limit) reasons.push(w.name)
  for (const l of usd) if (l.ratio >= 1) reasons.push(l.name)

  return { windows, hasUsd: usd.length > 0, limitCount: all.length, binding, blockReason: reasons.join(', ') }
}

/** Bar width for a quota window; scaled to the pool size when there is no quota. */
export const quotaBarWidth = (w: QuotaWindow): string => {
  const max = w.limit ?? w.capacity
  if (!max || max <= 0) return w.used > 0 ? '100%' : '0%'
  return `${Math.min(100, Math.max(0, (w.used / max) * 100))}%`
}

/** Same thresholds as the upstream USD bars; grey when there is no quota. */
export const quotaBarClass = (w: QuotaWindow): string => {
  if (w.limit === null) return 'bg-gray-400'
  if (w.ratio >= 0.9) return 'bg-red-500'
  if (w.ratio >= 0.7) return 'bg-orange-500'
  return 'bg-green-500'
}

export const trimX = (v: number) => String(Number(v.toFixed(v >= 10 ? 1 : 2)))

/** "2d 3h" / "3h 5m" / "5m" until `at`, '' if past or missing. */
export const forkCountdown = (at: string | null | undefined, now: number): string => {
  if (!at) return ''
  const mins = Math.round((new Date(at).getTime() - now) / 60_000)
  if (mins <= 0) return ''
  const d = Math.floor(mins / 1440)
  const h = Math.floor((mins % 1440) / 60)
  const m = mins % 60
  return d > 0 ? `${d}d ${h}h` : h > 0 ? `${h}h ${m}m` : `${m}m`
}
