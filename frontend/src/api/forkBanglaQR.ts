// [fork] Bangla QR payments: the payer submits their transaction ID; admins confirm or reject.
import { apiClient } from './client'

export interface BanglaQRClaim {
  trx_id: string
  status: '' | 'pending' | 'confirmed' | 'rejected'
  submitted_at?: string
}

export interface BanglaQROrder {
  order_id: number
  out_trade_no: string
  user_id: number
  user_email: string
  user_name: string
  order_type: string
  pay_amount: number
  order_status: string
  created_at: string
  trx_id: string
  claim_status: '' | 'pending' | 'confirmed' | 'rejected'
  submitted_at?: string
}

export async function getBanglaQRClaim(orderId: number): Promise<BanglaQRClaim> {
  const { data } = await apiClient.get<BanglaQRClaim>(`/payment/orders/${orderId}/banglaqr`)
  return data
}

export async function submitBanglaQRClaim(orderId: number, trxId: string): Promise<BanglaQRClaim> {
  const { data } = await apiClient.post<BanglaQRClaim>(`/payment/orders/${orderId}/banglaqr`, { trx_id: trxId })
  return data
}

export async function listBanglaQROrders(days = 7): Promise<BanglaQROrder[]> {
  const { data } = await apiClient.get<BanglaQROrder[]>('/admin/payment/banglaqr/orders', { params: { days } })
  return data ?? []
}

export async function confirmBanglaQROrder(orderId: number, trxId?: string): Promise<void> {
  await apiClient.post(`/admin/payment/banglaqr/orders/${orderId}/confirm`, trxId ? { trx_id: trxId } : {})
}

export async function rejectBanglaQROrder(orderId: number): Promise<void> {
  await apiClient.post(`/admin/payment/banglaqr/orders/${orderId}/reject`)
}
