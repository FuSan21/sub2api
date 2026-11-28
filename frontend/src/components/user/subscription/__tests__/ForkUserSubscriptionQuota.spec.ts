// [fork] Claude quota block on the user Subscriptions page.
import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import ForkUserSubscriptionQuota from '../ForkUserSubscriptionQuota.vue'
import { forkMySubscriptionHasQuota, useForkMyUsageShare } from '@/composables/forkMyUsageShare'
import type { UsageShareStatus } from '@/api/admin/forkUsageShare'
import type { UserSubscription } from '@/types'

const { getMyUsageShare } = vi.hoisted(() => ({ getMyUsageShare: vi.fn() }))
vi.mock('@/api/admin/forkUsageShare', async () => {
  const actual = await vi.importActual<typeof import('@/api/admin/forkUsageShare')>('@/api/admin/forkUsageShare')
  return { ...actual, getMyUsageShare }
})

const status = (over: Partial<UsageShareStatus> = {}): UsageShareStatus => ({
  user_id: 1, email: 'a@b.c', username: 'a', group_id: 1, group_name: 'claude',
  subscription_id: 7, quota_source: 'plan', enforced: true, accounts: 2,
  capacity_5h_x: 10, capacity_7d_x: 10, used_5h_x: 1, used_7d_x: 2,
  quota_5h_x: 2, quota_7d_x: 10, remaining_5h_x: 1, remaining_7d_x: 8,
  blocked: false,
  ...over
})

const sub = (group: Record<string, number | null> = {}, usage: Record<string, number> = {}) =>
  ({ id: 7, group: { daily_limit_usd: null, weekly_limit_usd: null, monthly_limit_usd: null, ...group }, ...usage }) as unknown as UserSubscription

const mountWith = async (st: UsageShareStatus[], subscription: UserSubscription) => {
  getMyUsageShare.mockResolvedValue(st)
  await useForkMyUsageShare().ensureLoaded(true)
  const w = mount(ForkUserSubscriptionQuota, { props: { subscription } })
  await flushPromises()
  return w
}

describe('ForkUserSubscriptionQuota', () => {
  it('stays hidden for non-Claude groups', async () => {
    const w = await mountWith([status({ accounts: 0, enforced: false, quota_source: 'none' })], sub())
    expect(w.text()).toBe('')
    expect(forkMySubscriptionHasQuota(7)).toBe(false)
  })

  it('shows quota only with the x explanation', async () => {
    const w = await mountWith([status()], sub())
    expect(forkMySubscriptionHasQuota(7)).toBe(true)
    expect(w.text()).toContain('1x / 2x')
    expect(w.text()).toContain('Claude Pro')
    expect(w.text()).not.toContain('USD')
  })

  it('names the closest limit when USD applies too', async () => {
    const w = await mountWith([status()], sub({ weekly_limit_usd: 50 }, { weekly_usage_usd: 45 }))
    expect(w.text()).toContain('Claude quota')
    expect(w.text()).toContain('USD')
    expect(w.text()).toContain('Closest to its limit: weekly $ (90%)')
  })

  it('explains a block', async () => {
    const w = await mountWith([status({ used_7d_x: 11, blocked: true })], sub({ daily_limit_usd: 5 }, { daily_usage_usd: 1 }))
    expect(w.text()).toContain('Limit reached: 7d quota')
  })
})
