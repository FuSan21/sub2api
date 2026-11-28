// [fork] Claude quota block in the admin Subscriptions "Usage" cell.
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import ForkSubscriptionQuotaCell from '../ForkSubscriptionQuotaCell.vue'
import { forkSubscriptionHasQuota, useForkUsageShareStatuses } from '@/composables/forkUsageShareStatuses'
import type { UsageShareStatus } from '@/api/admin/forkUsageShare'
import type { UserSubscription } from '@/types'

const { getAllUsageShareStatuses } = vi.hoisted(() => ({ getAllUsageShareStatuses: vi.fn() }))

vi.mock('@/api/admin/forkUsageShare', async () => {
  const actual = await vi.importActual<typeof import('@/api/admin/forkUsageShare')>('@/api/admin/forkUsageShare')
  return { ...actual, getAllUsageShareStatuses, setSubscriptionQuota: vi.fn() }
})
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn() }) }))

const status = (over: Partial<UsageShareStatus> = {}): UsageShareStatus => ({
  user_id: 1, email: 'a@b.c', username: 'a', group_id: 1, group_name: 'claude',
  subscription_id: 7, quota_source: 'admin', enforced: true, accounts: 2,
  capacity_5h_x: 10, capacity_7d_x: 10, used_5h_x: 1, used_7d_x: 2,
  quota_5h_x: 2, quota_7d_x: 10, remaining_5h_x: 1, remaining_7d_x: 8,
  blocked: false,
  ...over
})

const sub = (group: Record<string, number | null> = {}, usage: Record<string, number> = {}) =>
  ({ id: 7, group: { daily_limit_usd: null, weekly_limit_usd: null, monthly_limit_usd: null, ...group }, ...usage }) as unknown as UserSubscription

const mountWith = async (st: UsageShareStatus[], subscription: UserSubscription) => {
  getAllUsageShareStatuses.mockResolvedValue(st)
  await useForkUsageShareStatuses().ensureLoaded(true)
  const w = mount(ForkSubscriptionQuotaCell, { props: { subscription } })
  await flushPromises()
  return w
}

describe('ForkSubscriptionQuotaCell', () => {
  beforeEach(() => getAllUsageShareStatuses.mockReset())

  it('renders nothing for groups without Claude accounts or quota', async () => {
    const w = await mountWith([status({ accounts: 0, enforced: false, quota_source: 'none' })], sub())
    expect(w.text()).toBe('')
    expect(forkSubscriptionHasQuota(7)).toBe(false)
  })

  it('shows a single quota without section headings or a binding line', async () => {
    const w = await mountWith([status({ quota_7d_x: null })], sub())
    expect(forkSubscriptionHasQuota(7)).toBe(true)
    expect(w.text()).toContain('1x')
    expect(w.text()).not.toContain('USD')
    expect(w.text()).not.toContain('binding')
  })

  it('names the binding limit across quota and USD', async () => {
    // 5h quota at 50%, daily $ at 80% -> daily $ binds.
    const w = await mountWith([status()], sub({ daily_limit_usd: 10 }, { daily_usage_usd: 8 }))
    expect(w.text()).toContain('Quota')
    expect(w.text()).toContain('USD')
    expect(w.text()).toContain('binding · daily $ 80%')
  })

  it('gives the block reason', async () => {
    const w = await mountWith(
      [status({ used_5h_x: 2.5, blocked: true })],
      sub({ monthly_limit_usd: 100 }, { monthly_usage_usd: 120 })
    )
    expect(w.text()).toContain('blocked · 5h quota, monthly $')
  })
})
