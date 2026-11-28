<template>
  <!-- [fork] Compact Claude quota rows (5h / 7d in x) for the header subscription dropdown. -->
  <template v-if="summary">
    <div v-for="w in summary.windows" :key="w.key" class="flex items-center gap-2" :title="HINT">
      <span class="w-8 flex-shrink-0 text-[10px] text-gray-500">{{ w.label }}</span>
      <div class="h-1.5 min-w-0 flex-1 rounded-full bg-gray-200 dark:bg-dark-600">
        <div class="h-1.5 rounded-full transition-all" :class="quotaBarClass(w)" :style="{ width: quotaBarWidth(w) }"></div>
      </div>
      <span class="w-24 flex-shrink-0 text-right text-[10px] text-gray-500">
        {{ trimX(w.used) }}x/{{ w.limit === null ? '∞' : trimX(w.limit) + 'x' }}
      </span>
    </div>
    <p v-if="summary.blockReason" class="text-[10px] font-medium text-red-600 dark:text-red-400">
      Limit reached: {{ summary.blockReason }}
    </p>
  </template>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useForkMyUsageShare } from '@/composables/forkMyUsageShare'
import { forkQuotaApplies, forkQuotaSummary, quotaBarClass, quotaBarWidth, trimX } from '@/utils/forkQuotaSummary'
import type { UserSubscription } from '@/types'

const props = defineProps<{ subscription: UserSubscription }>()

const HINT = '1x = the full 5-hour or weekly limit of one Claude Pro ($20) plan'

const { statuses } = useForkMyUsageShare()
const status = computed(() => statuses.value.find(s => s.subscription_id === props.subscription.id) ?? null)
const summary = computed(() => (forkQuotaApplies(status.value) ? forkQuotaSummary(status.value, props.subscription) : null))
</script>
