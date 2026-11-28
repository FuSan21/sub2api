// [fork] Usage share: one shared request for every live subscription's status,
// used by the admin Users and Subscriptions table cells (refreshed at most every 30s).
import { ref } from 'vue'
import { getAllUsageShareStatuses, type UsageShareStatus } from '@/api/admin/forkUsageShare'
import { forkQuotaApplies } from '@/utils/forkQuotaSummary'

const statuses = ref<UsageShareStatus[]>([])
/** True once the first request finished (successfully or not). */
const loaded = ref(false)
let loadedAt = 0
let inflight: Promise<void> | null = null

export function useForkUsageShareStatuses() {
  const ensureLoaded = (force = false) => {
    if (inflight || (!force && Date.now() - loadedAt < 30_000)) return inflight ?? Promise.resolve()
    inflight = getAllUsageShareStatuses()
      .then(list => {
        statuses.value = list
      })
      .catch(() => {})
      .finally(() => {
        loadedAt = Date.now()
        inflight = null
        loaded.value = true
      })
    return inflight
  }
  return { statuses, loaded, ensureLoaded }
}

/** forkQuotaApplies by subscription id, reading the shared (reactive) status list. */
export const forkSubscriptionHasQuota = (subscriptionId: number): boolean =>
  forkQuotaApplies(statuses.value.find(s => s.subscription_id === subscriptionId))

/**
 * Whether the upstream "Unlimited" badge must stay hidden: the Claude quota applies, or
 * the statuses haven't arrived yet (otherwise the badge flashes before the quota loads).
 * If the request fails, the badge shows again.
 */
export const forkHideUnlimited = (subscriptionId: number): boolean => !loaded.value || forkSubscriptionHasQuota(subscriptionId)
