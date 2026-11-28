<template>
  <!--
    [fork] Claude quota block at the top of the admin Subscriptions "Usage" cell.
    Shows 5h / 7d usage vs. quota in x (1x = one Claude Pro account), styled like the
    upstream USD rows that follow it. When USD limits apply too, adds a "binding" /
    block-reason line covering both, and a "USD" heading above the upstream rows.
  -->
  <div v-if="summary" class="space-y-2">
    <div v-if="summary.hasUsd" class="section-label">Quota</div>

    <div v-for="w in summary.windows" :key="w.key" class="space-y-1">
      <div class="flex items-center gap-2" :title="tooltip(w)">
        <span class="row-label">{{ w.label }}</span>
        <div class="h-1.5 flex-1 rounded-full bg-gray-200 dark:bg-dark-600">
          <div
            class="h-1.5 rounded-full transition-all"
            :class="[quotaBarClass(w), w.key === summary.binding?.key ? 'ring-2 ring-primary-400/60' : '']"
            :style="{ width: quotaBarWidth(w) }"
          ></div>
        </div>
        <span class="row-amount">
          {{ trimX(w.used) }}x
          <span class="text-gray-400">/</span>
          {{ w.limit === null ? '∞' : trimX(w.limit) + 'x' }}
        </span>
      </div>
      <div v-if="forkCountdown(w.nextDrop, now)" class="reset-info">next drop {{ forkCountdown(w.nextDrop, now) }}</div>
    </div>

    <div class="flex flex-wrap items-center gap-1 text-[10px]">
      <span v-if="summary.blockReason" class="font-medium text-red-600 dark:text-red-400">blocked · {{ summary.blockReason }} ·</span>
      <span v-else-if="status!.frees_at" class="font-medium text-amber-600 dark:text-amber-400">over quota · spare capacity ·</span>
      <span v-else-if="summary.binding && summary.limitCount > 1" class="font-medium text-primary-600 dark:text-primary-400">
        binding · {{ summary.binding.name }} {{ Math.round(summary.binding.ratio * 100) }}% ·
      </span>
      <span class="text-gray-400">{{ quotaSourceLabel(status!.quota_source) }}</span>
      <button type="button" class="text-primary-600 hover:underline dark:text-primary-400" @click="startEdit">edit</button>
    </div>

    <div v-if="editing" class="flex flex-wrap items-center gap-1">
      <input v-model="q5" type="number" min="0" step="0.1" placeholder="5h ∞" class="hide-spinner input h-7 w-16 px-1.5 text-xs" />
      <input v-model="q7" type="number" min="0" step="0.1" placeholder="7d ∞" class="hide-spinner input h-7 w-16 px-1.5 text-xs" />
      <button type="button" class="btn btn-primary btn-sm px-2 py-0.5 text-xs" :disabled="busy || invalid" @click="save(false)">Set</button>
      <button type="button" class="btn btn-sm px-2 py-0.5 text-xs" title="Use the group default" :disabled="busy" @click="save(true)">Default</button>
      <button type="button" class="btn btn-sm px-2 py-0.5 text-xs" :disabled="busy" @click="editing = false">✕</button>
    </div>

    <div v-if="summary.hasUsd" class="section-label pt-1">USD</div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useIntervalFn } from '@vueuse/core'
import { useAppStore } from '@/stores/app'
import { parseQuotaInput, quotaSourceLabel, setSubscriptionQuota } from '@/api/admin/forkUsageShare'
import { useForkUsageShareStatuses } from '@/composables/forkUsageShareStatuses'
import { extractApiErrorMessage } from '@/utils/apiError'
import {
  forkCountdown,
  forkQuotaApplies,
  forkQuotaSummary,
  quotaBarClass,
  quotaBarWidth,
  trimX,
  type QuotaWindow
} from '@/utils/forkQuotaSummary'
import type { UserSubscription } from '@/types'

const props = defineProps<{ subscription: UserSubscription }>()

type NumInput = number | string | null | undefined
const appStore = useAppStore()
const { statuses, ensureLoaded } = useForkUsageShareStatuses()
void ensureLoaded()

const status = computed(() => statuses.value.find(s => s.subscription_id === props.subscription.id) ?? null)
const summary = computed(() => (forkQuotaApplies(status.value) ? forkQuotaSummary(status.value, props.subscription) : null))

const now = ref(Date.now())
useIntervalFn(() => (now.value = Date.now()), 60_000)

const tooltip = (w: QuotaWindow) =>
  `${w.label}: ${trimX(w.used)}x used of ${w.limit === null ? 'no quota' : trimX(w.limit) + 'x'} (pool ${trimX(w.capacity)}x; 1x = one Claude Pro account)`

const editing = ref(false)
const busy = ref(false)
const q5 = ref<NumInput>(null)
const q7 = ref<NumInput>(null)
const invalid = computed(() => parseQuotaInput(q5.value) === undefined || parseQuotaInput(q7.value) === undefined)

const startEdit = () => {
  q5.value = status.value?.quota_5h_x ?? null
  q7.value = status.value?.quota_7d_x ?? null
  editing.value = true
}

const save = async (clear: boolean) => {
  busy.value = true
  try {
    await setSubscriptionQuota(
      props.subscription.id,
      clear ? null : { quota_5h_x: parseQuotaInput(q5.value) ?? null, quota_7d_x: parseQuotaInput(q7.value) ?? null }
    )
    editing.value = false
    await ensureLoaded(true)
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, 'Failed to save quota'))
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
/* Mirrors the upstream .usage-* rows in SubscriptionsView so both blocks look alike. */
.section-label {
  @apply text-[10px] font-semibold uppercase tracking-wide text-gray-400 dark:text-gray-500;
}
.row-label {
  @apply w-10 flex-shrink-0 text-xs font-medium text-gray-500 dark:text-gray-400;
}
.row-amount {
  @apply whitespace-nowrap text-xs tabular-nums text-gray-600 dark:text-gray-300;
}
.reset-info {
  @apply flex items-center gap-1 pl-12 text-[10px] text-blue-600 dark:text-blue-400;
}
</style>
