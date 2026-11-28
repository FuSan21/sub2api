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
