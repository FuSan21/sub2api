// [fork] The "Unlimited" badge stays hidden until the Claude quota statuses have loaded.
import { beforeEach, describe, expect, it, vi } from 'vitest'

const { getAllUsageShareStatuses, getMyUsageShare } = vi.hoisted(() => ({
  getAllUsageShareStatuses: vi.fn(),
  getMyUsageShare: vi.fn()
}))
vi.mock('@/api/admin/forkUsageShare', () => ({ getAllUsageShareStatuses, getMyUsageShare }))

const quotaStatus = { subscription_id: 7, accounts: 2, enforced: true }

describe.each([
  ['admin', '@/composables/forkUsageShareStatuses', 'useForkUsageShareStatuses', 'forkHideUnlimited', getAllUsageShareStatuses],
  ['user', '@/composables/forkMyUsageShare', 'useForkMyUsageShare', 'forkMyHideUnlimited', getMyUsageShare]
] as const)('%s forkHideUnlimited', (_name, path, useName, hideName, apiFn) => {
  beforeEach(() => {
    vi.resetModules() // fresh module-level state per test
    apiFn.mockReset()
  })

  const load = async () => {
    const mod = (await import(path)) as Record<string, any>
    return { use: mod[useName] as () => { ensureLoaded: () => Promise<void> }, hide: mod[hideName] as (id: number) => boolean }
  }

  it('hides the badge while loading, then only for quota subscriptions', async () => {
    let resolve!: (v: unknown) => void
    apiFn.mockReturnValue(new Promise(r => (resolve = r)))
    const { use, hide } = await load()
    const p = use().ensureLoaded()
    expect(hide(7)).toBe(true)
    expect(hide(8)).toBe(true)
    resolve([quotaStatus])
    await p
    expect(hide(7)).toBe(true)
    expect(hide(8)).toBe(false)
  })

  it('shows the badge again when the request fails', async () => {
    apiFn.mockRejectedValue(new Error('boom'))
    const { use, hide } = await load()
    await use().ensureLoaded()
    expect(hide(7)).toBe(false)
  })
})
