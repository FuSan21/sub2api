import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import SubscriptionProgressMini from '../SubscriptionProgressMini.vue'
const store = vi.hoisted(() => ({ activeSubscriptions: [] as unknown[], hasActiveSubscriptions: true, fetchActiveSubscriptions: vi.fn().mockResolvedValue(undefined) }))
vi.mock('@/stores', () => ({ useSubscriptionStore: () => store }))
vi.mock('@/utils/featureFlags', () => ({ FeatureFlags: { subscription: 'subscription' }, isFeatureFlagEnabled: () => true }))
const share = vi.hoisted(() => ({ list: [] as unknown[] }))
vi.mock('@/api/admin/forkUsageShare', () => ({ getMyUsageShare: () => Promise.resolve(share.list) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)
beforeEach(() => { vi.useFakeTimers(); vi.setSystemTime(new Date(2026, 8, 22, 12)) })
afterEach(() => vi.useRealTimers())
describe('subscription expiry calendar labels', () => {
  it.each([
    [new Date(2026, 8, 22, 18), 'expiresToday'],
    [new Date(2026, 8, 23, 18), 'expiresTomorrow'],
    [new Date(2026, 8, 22, 12), 'expired'],
    [new Date(2026, 8, 25, 12), 'daysRemaining'],
  ])('labels %s as %s', async (expires, label) => {
    store.activeSubscriptions = [{ id: 1, group_id: 1, expires_at: expires.toISOString(), group: { name: 'Plan' } }]
    const w = mount(SubscriptionProgressMini, { global: { stubs: { Icon: true, RouterLink: true } } })
    await w.get('button').trigger('click')
    expect(w.text()).toContain('subscriptionProgress.' + label)
  })
})

// [fork] Claude-quota plans have no USD limits but must not show as Unlimited in the header.
describe('fork Claude quota in the header dropdown', () => {
  it('shows the quota rows instead of Unlimited', async () => {
    vi.useRealTimers()
    share.list = [{ subscription_id: 7, accounts: 2, enforced: true, used_5h_x: 0.5, used_7d_x: 1, quota_5h_x: 1, quota_7d_x: 3,
      capacity_5h_x: 2, capacity_7d_x: 2, blocked: false }]
    store.activeSubscriptions = [{ id: 7, group_id: 1, expires_at: new Date(Date.now() + 21 * 864e5).toISOString(), group: { name: 'claude-plans' } }]
    const w = mount(SubscriptionProgressMini, { global: { stubs: { Icon: true, RouterLink: true } } })
    await new Promise(r => setTimeout(r, 0))
    await w.get('button').trigger('click')
    expect(w.text()).not.toContain('subscriptionProgress.unlimited')
    expect(w.text()).toContain('0.5x/1x')
    expect(w.text()).toContain('1x/3x')
  })
})
