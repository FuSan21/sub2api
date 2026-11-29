// [fork] Cloudflare Access passwordless login: browsers that already passed
// Cloudflare Access are signed in with that identity; admins configure it here.
import { apiClient } from './client'
import type { LoginResponse } from './auth'

export interface CloudflareAccessSettings {
  enabled: boolean
  team_domain: string
  audience: string
  auto_register: boolean
}

/** Returned when Access login does not apply (disabled, no JWT, unknown user). */
export interface CloudflareAccessUnavailable {
  available: false
  reason?: string
}

export type CloudflareAccessLoginResponse = LoginResponse | CloudflareAccessUnavailable

export function isCloudflareAccessUnavailable(
  response: CloudflareAccessLoginResponse
): response is CloudflareAccessUnavailable {
  return 'available' in response && response.available === false
}

export async function loginWithCloudflareAccess(): Promise<CloudflareAccessLoginResponse> {
  const { data } = await apiClient.post<CloudflareAccessLoginResponse>('/auth/cf-access/login')
  return data
}

export async function getCloudflareAccessSettings(): Promise<CloudflareAccessSettings> {
  const { data } = await apiClient.get<CloudflareAccessSettings>('/admin/settings/cloudflare-access')
  return data
}

export async function updateCloudflareAccessSettings(
  settings: CloudflareAccessSettings
): Promise<CloudflareAccessSettings> {
  const { data } = await apiClient.put<CloudflareAccessSettings>(
    '/admin/settings/cloudflare-access',
    settings
  )
  return data
}
