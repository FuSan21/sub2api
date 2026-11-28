<template>
  <!-- [fork] Bangla QR orders awaiting review: check the TrxID in your bank / wallet app, then confirm or reject -->
  <div v-if="orders.length" class="card overflow-hidden">
    <div class="flex items-center justify-between border-b border-gray-100 px-4 py-3 dark:border-dark-700">
      <div>
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white">Bangla QR payments to review</h3>
        <p class="text-xs text-gray-500 dark:text-gray-400">
          Find the TrxID and amount in your bank or wallet app before confirming. Confirming credits the user immediately.
        </p>
      </div>
      <button class="btn btn-secondary btn-sm" :disabled="loading" @click="load">Refresh</button>
    </div>
    <div class="overflow-x-auto">
      <table class="w-full text-sm">
        <thead class="bg-gray-50 text-left text-xs text-gray-500 dark:bg-dark-800 dark:text-gray-400">
          <tr>
            <th class="px-4 py-2 font-medium">Order</th>
            <th class="px-4 py-2 font-medium">User</th>
            <th class="px-4 py-2 font-medium">Amount</th>
            <th class="px-4 py-2 font-medium">TrxID</th>
            <th class="px-4 py-2 font-medium">Status</th>
            <th class="px-4 py-2 text-right font-medium">Action</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100 dark:divide-dark-700">
          <tr v-for="o in orders" :key="o.order_id">
            <td class="px-4 py-2">
              <div class="font-mono text-xs text-gray-900 dark:text-white">{{ o.out_trade_no }}</div>
              <div class="text-xs text-gray-400">{{ o.order_type === 'subscription' ? 'Subscription' : 'Top-up' }} · {{ formatOrderDateTime(o.created_at) }}</div>
            </td>
            <td class="px-4 py-2 text-xs text-gray-700 dark:text-gray-300">{{ o.user_name || o.user_email }}</td>
            <td class="whitespace-nowrap px-4 py-2 font-medium text-gray-900 dark:text-white">{{ formatPaymentAmount(o.pay_amount, 'BDT') }}</td>
            <td class="px-4 py-2">
              <span v-if="o.trx_id" class="font-mono text-xs text-gray-900 dark:text-white">{{ o.trx_id }}</span>
              <input
                v-else
                v-model="manualTrx[o.order_id]"
                type="text"
                maxlength="64"
                placeholder="Not submitted — enter to confirm"
                class="input h-8 w-48 px-2 font-mono text-xs"
              />
            </td>
            <td class="px-4 py-2 text-xs">
              <span v-if="o.claim_status === 'pending'" class="font-medium text-amber-600 dark:text-amber-400">TrxID submitted</span>
              <span v-else class="text-gray-400">{{ o.order_status === 'PENDING' ? 'Waiting for payer' : o.order_status.toLowerCase() }}</span>
            </td>
            <td class="whitespace-nowrap px-4 py-2 text-right">
              <button class="btn btn-primary btn-sm mr-1" :disabled="busy === o.order_id || !canConfirm(o)" @click="confirm(o)">Confirm</button>
              <button class="btn btn-secondary btn-sm" :disabled="busy === o.order_id" @click="reject(o)">Reject</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useAppStore } from '@/stores/app'
import { confirmBanglaQROrder, listBanglaQROrders, rejectBanglaQROrder, type BanglaQROrder } from '@/api/forkBanglaQR'
import { formatPaymentAmount } from '@/components/payment/currency'
import { formatOrderDateTime } from '@/components/payment/orderUtils'
import { extractApiErrorMessage } from '@/utils/apiError'

const emit = defineEmits<{ changed: [] }>()

const appStore = useAppStore()
const orders = ref<BanglaQROrder[]>([])
const loading = ref(false)
const busy = ref<number | null>(null)
const manualTrx = reactive<Record<number, string>>({})

const trxOf = (o: BanglaQROrder) => o.trx_id || (manualTrx[o.order_id] ?? '').trim()
const canConfirm = (o: BanglaQROrder) => /^[A-Za-z0-9-]{4,64}$/.test(trxOf(o))

async function load() {
  loading.value = true
  try {
    orders.value = await listBanglaQROrders()
  } catch {
    orders.value = [] // optional panel; the orders table below still works
  } finally {
    loading.value = false
  }
}

async function act(o: BanglaQROrder, fn: () => Promise<void>, failMsg: string) {
  busy.value = o.order_id
  try {
    await fn()
    await load()
    emit('changed')
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, failMsg))
  } finally {
    busy.value = null
  }
}

function confirm(o: BanglaQROrder) {
  const amount = formatPaymentAmount(o.pay_amount, 'BDT')
  if (!window.confirm(`Confirm ${amount} received with TrxID ${trxOf(o)}? The user is credited immediately.`)) return
  void act(o, () => confirmBanglaQROrder(o.order_id, o.trx_id ? undefined : trxOf(o)), 'Failed to confirm the payment')
}

function reject(o: BanglaQROrder) {
  if (!window.confirm(`Reject order ${o.out_trade_no}? It will be cancelled and nothing is credited.`)) return
  void act(o, () => rejectBanglaQROrder(o.order_id), 'Failed to reject the payment')
}

onMounted(load)
defineExpose({ load })
</script>
