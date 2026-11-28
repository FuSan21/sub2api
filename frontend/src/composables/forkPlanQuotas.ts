// [fork] Claude quota each plan grants (x, 1x = one Claude Pro account), for the plan
// cards at checkout. One shared request for all cards.
import { ref } from 'vue'
import { apiClient } from '@/api/client'
import type { UsageQuota } from '@/api/admin/forkUsageShare'

const quotas = ref<Record<string, UsageQuota>>({})
let inflight: Promise<void> | null = null
let loaded = false

function ensureLoaded(): Promise<void> {
  if (loaded) return Promise.resolve()
  inflight ??= apiClient
    .get<Record<string, UsageQuota>>('/user/plan-quotas')
    .then(({ data }) => {
      quotas.value = data ?? {}
      loaded = true
    })
    .catch(() => {}) // optional: the card falls back to upstream's display
    .finally(() => {
      inflight = null
    })
  return inflight
}

const fmt = (v: number) => `${Number(v.toFixed(2))}x`

/** "2x / 5h · 2x / week", or '' when the plan grants no Claude quota. */
export function useForkPlanQuota() {
  void ensureLoaded()
  const quotaFor = (planId: number) => quotas.value[String(planId)]
  const quotaLabel = (planId: number): string => {
    const q = quotaFor(planId)
    if (!q || (q.quota_5h_x == null && q.quota_7d_x == null)) return ''
    const parts: string[] = []
    if (q.quota_5h_x != null) parts.push(`${fmt(q.quota_5h_x)} / 5h`)
    if (q.quota_7d_x != null) parts.push(`${fmt(q.quota_7d_x)} / week`)
    return parts.join(' · ')
  }
  return { quotaLabel }
}
