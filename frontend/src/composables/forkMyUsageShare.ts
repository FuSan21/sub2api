// [fork] Usage share for the signed-in user: one shared request for their subscriptions'
// Claude quota statuses, used by the user Subscriptions page (refreshed at most every 30s).
import { ref } from 'vue'
import { getMyUsageShare, type UsageShareStatus } from '@/api/admin/forkUsageShare'
import { forkQuotaApplies } from '@/utils/forkQuotaSummary'

const statuses = ref<UsageShareStatus[]>([])
/** True once the first request finished (successfully or not). */
const loaded = ref(false)
let loadedAt = 0
let inflight: Promise<void> | null = null

export function useForkMyUsageShare() {
  const ensureLoaded = (force = false) => {
    if (inflight || (!force && Date.now() - loadedAt < 30_000)) return inflight ?? Promise.resolve()
    inflight = getMyUsageShare()
      .then(list => {
        statuses.value = list
      })
      .catch(() => {}) // optional; the page just shows the USD view
      .finally(() => {
        loadedAt = Date.now()
        inflight = null
        loaded.value = true
      })
    return inflight
  }
  return { statuses, loaded, ensureLoaded }
}

/** Whether the Claude quota applies to one of the user's subscriptions. */
export const forkMySubscriptionHasQuota = (subscriptionId: number): boolean =>
  forkQuotaApplies(statuses.value.find(s => s.subscription_id === subscriptionId))

/**
 * Whether the upstream "Unlimited" badge must stay hidden: the Claude quota applies, or
 * the statuses haven't arrived yet (otherwise the badge flashes before the quota loads).
 * If the request fails, the badge shows again.
 */
export const forkMyHideUnlimited = (subscriptionId: number): boolean => !loaded.value || forkMySubscriptionHasQuota(subscriptionId)

/** "1x / 5h · 1x / week" for one of the user's subscriptions, or '' when no Claude quota applies. */
export const forkMySubscriptionQuotaLabel = (subscriptionId: number): string => {
  const s = statuses.value.find(x => x.subscription_id === subscriptionId)
  if (!forkQuotaApplies(s) || (s.quota_5h_x == null && s.quota_7d_x == null)) return ''
  const fmt = (v: number) => `${Number(v.toFixed(2))}x`
  const parts: string[] = []
  if (s.quota_5h_x != null) parts.push(`${fmt(s.quota_5h_x)} / 5h`)
  if (s.quota_7d_x != null) parts.push(`${fmt(s.quota_7d_x)} / week`)
  return parts.join(' · ')
}
