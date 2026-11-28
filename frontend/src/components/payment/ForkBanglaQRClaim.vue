<template>
  <!-- [fork] Bangla QR: how to pay, and the transaction ID the payer submits for admin review -->
  <div class="card space-y-4 p-5">
    <ol class="list-decimal space-y-1 pl-5 text-sm text-gray-600 dark:text-gray-300">
      <li>Scan the QR with your bKash, Nagad, Upay or bank app.</li>
      <li>
        Check the amount is <strong class="text-gray-900 dark:text-white">{{ amountText }}</strong> and pay.
        If your app asks for an amount, enter exactly that.
      </li>
      <li>Copy the transaction ID (TrxID) from the payment confirmation and submit it below.</li>
    </ol>

    <div v-if="claim?.status === 'confirmed'" class="rounded-lg bg-emerald-50 px-3 py-2 text-sm text-emerald-700 dark:bg-emerald-900/20 dark:text-emerald-300">
      Payment confirmed.
    </div>
    <div v-else-if="claim?.status === 'rejected'" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700 dark:bg-red-900/20 dark:text-red-300">
      This payment was rejected. Contact support if you were charged.
    </div>
    <template v-else>
      <div v-if="claim?.trx_id" class="rounded-lg bg-blue-50 px-3 py-2 text-sm text-blue-700 dark:bg-blue-900/20 dark:text-blue-300">
        TrxID <strong class="font-mono">{{ claim.trx_id }}</strong> submitted. We'll confirm it shortly — you can close this page;
        your balance or subscription updates once it's confirmed.
      </div>
      <form class="flex gap-2" @submit.prevent="submit">
        <input
          v-model="trxId"
          type="text"
          autocomplete="off"
          spellcheck="false"
          maxlength="64"
          :placeholder="claim?.trx_id ? 'Correct the TrxID' : 'Transaction ID, e.g. BKA1B2C3D4'"
          class="input flex-1 font-mono"
        />
        <button type="submit" class="btn btn-primary" :disabled="busy || !valid">
          {{ busy ? 'Submitting…' : claim?.trx_id ? 'Update' : 'Submit' }}
        </button>
      </form>
      <p class="text-xs text-gray-400 dark:text-gray-500">Order {{ outTradeNo }} · keep this in case you need support.</p>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useAppStore } from '@/stores'
import { getBanglaQRClaim, submitBanglaQRClaim, type BanglaQRClaim } from '@/api/forkBanglaQR'
import { formatPaymentAmount } from '@/components/payment/currency'
import { extractApiErrorMessage } from '@/utils/apiError'

const props = defineProps<{ orderId: number; payAmount: number; currency?: string; outTradeNo?: string }>()

const appStore = useAppStore()
const claim = ref<BanglaQRClaim | null>(null)
const trxId = ref('')
const busy = ref(false)

const amountText = computed(() => formatPaymentAmount(props.payAmount, props.currency || 'BDT'))
const valid = computed(() => /^[A-Za-z0-9-]{4,64}$/.test(trxId.value.trim()))

onMounted(async () => {
  try {
    claim.value = await getBanglaQRClaim(props.orderId)
  } catch {
    claim.value = null // the form still works without the current claim
  }
})

async function submit() {
  if (!valid.value) return
  busy.value = true
  try {
    claim.value = await submitBanglaQRClaim(props.orderId, trxId.value.trim())
    trxId.value = ''
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, 'Failed to submit the transaction ID'))
  } finally {
    busy.value = false
  }
}
</script>
