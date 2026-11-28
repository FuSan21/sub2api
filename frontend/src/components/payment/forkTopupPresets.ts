// [fork] Top-up quick amounts per payment currency. Upstream's 10 / 20 / 50 ... make sense
// for CNY or USD but not BDT (৳10 is about 8 cents), so BDT gets amounts that come to
// round dollars at the fork's 10 USD = 1250 BDT rate (balance recharge multiplier 0.008).
const DEFAULT_PRESETS = [10, 20, 50, 100, 200, 500, 1000, 2000, 5000]

const PRESETS_BY_CURRENCY: Record<string, number[]> = {
  // $1, $2, $5, $10, $20, $50, $100, $200, $500
  BDT: [125, 250, 625, 1250, 2500, 6250, 12500, 25000, 62500]
}

export function forkTopupPresets(currency?: string | null): number[] {
  return PRESETS_BY_CURRENCY[String(currency || '').trim().toUpperCase()] ?? DEFAULT_PRESETS
}
