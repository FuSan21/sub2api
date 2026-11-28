// [fork] Usage share for the signed-in user: one shared request for their subscriptions'
// Claude quota statuses, used by the user Subscriptions page (refreshed at most every 30s).
import { ref } from 'vue'
import { getMyUsageShare, type UsageShareStatus } from '@/api/admin/forkUsageShare'
import { forkQuotaApplies } from '@/utils/forkQuotaSummary'

const statuses = ref<UsageShareStatus[]>([])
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
      })
    return inflight
  }
  return { statuses, ensureLoaded }
}

/** Whether the Claude quota applies to one of the user's subscriptions. */
export const forkMySubscriptionHasQuota = (subscriptionId: number): boolean =>
  forkQuotaApplies(statuses.value.find(s => s.subscription_id === subscriptionId))
