<template>
  <!--
    [fork] Claude quota block on a user's subscription card, above the upstream USD rows.
    Same rules as the admin Usage cell (utils/forkQuotaSummary): adds "Claude quota" / "USD"
    headings and a closest-limit / limit-reached line only when both kinds apply.
  -->
  <div v-if="summary" class="space-y-4">
    <div v-if="summary.hasUsd" class="section-label">Claude quota</div>

    <div v-for="w in summary.windows" :key="w.key" class="space-y-2">
      <div class="flex items-center justify-between">
        <span class="text-sm font-medium text-gray-700 dark:text-gray-300" :title="HINT">
          {{ w.key === 'q5h' ? '5-hour' : 'Weekly' }}
        </span>
        <span class="text-sm text-gray-500 dark:text-dark-400">
          {{ trimX(w.used) }}x / {{ w.limit === null ? 'no quota' : trimX(w.limit) + 'x' }}
        </span>
      </div>
      <div class="relative h-2 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600">
        <div
          class="absolute inset-y-0 left-0 rounded-full transition-all duration-300"
          :class="quotaBarClass(w)"
          :style="{ width: quotaBarWidth(w) }"
        ></div>
      </div>
      <p v-if="w.used > 0 && forkCountdown(w.nextDrop, now)" class="text-xs text-gray-500 dark:text-dark-400">
        Part of it frees up in {{ forkCountdown(w.nextDrop, now) }}
      </p>
    </div>

    <p v-if="summary.blockReason" class="text-xs font-medium text-red-600 dark:text-red-400">
      Limit reached: {{ summary.blockReason }}
      <template v-if="status!.frees_at"> · frees up in {{ forkCountdown(status!.frees_at, now) }}</template>
    </p>
    <p v-else-if="status!.frees_at" class="text-xs font-medium text-amber-600 dark:text-amber-400">
      Over quota, running on spare capacity
    </p>
    <p v-else-if="summary.hasUsd && summary.binding" class="text-xs text-gray-500 dark:text-dark-400">
      Closest to its limit: {{ summary.binding.name }} ({{ Math.round(summary.binding.ratio * 100) }}%)
    </p>
    <p v-else class="text-xs text-gray-400 dark:text-dark-500">{{ HINT }}</p>

    <div v-if="summary.hasUsd" class="section-label">USD</div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useIntervalFn } from '@vueuse/core'
import { useForkMyUsageShare } from '@/composables/forkMyUsageShare'
import {
  forkCountdown,
  forkQuotaApplies,
  forkQuotaSummary,
  quotaBarClass,
  quotaBarWidth,
  trimX
} from '@/utils/forkQuotaSummary'
import type { UserSubscription } from '@/types'

const props = defineProps<{ subscription: UserSubscription }>()

const HINT = '1x = the full 5-hour or weekly limit of one Claude Pro ($20) plan'

const { statuses, ensureLoaded } = useForkMyUsageShare()
void ensureLoaded()

const status = computed(() => statuses.value.find(s => s.subscription_id === props.subscription.id) ?? null)
const summary = computed(() => (forkQuotaApplies(status.value) ? forkQuotaSummary(status.value, props.subscription) : null))

const now = ref(Date.now())
useIntervalFn(() => (now.value = Date.now()), 60_000)
</script>

<style scoped>
.section-label {
  @apply text-xs font-semibold uppercase tracking-wide text-gray-400 dark:text-dark-500;
}
</style>
