<template>
  <!-- [fork] Cloudflare Access passwordless login -->
  <div class="card">
    <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Cloudflare Access login</h2>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        Sign users in automatically when they already passed Cloudflare Access. The Access token is
        verified against your team's signing keys and the application audience, so requests that reach
        the server directly (for example over local DNS) cannot forge a login.
      </p>
    </div>
    <div class="space-y-5 p-6">
      <p v-if="loadError" role="alert" class="text-sm text-red-600">{{ loadError }}</p>
      <div class="flex items-center justify-between">
        <div>
          <label class="font-medium text-gray-900 dark:text-white">Enable Cloudflare Access login</label>
          <p class="text-sm text-gray-500 dark:text-gray-400">
            The login page signs in with the Access identity, matched to a user by email.
          </p>
        </div>
        <Toggle v-model="form.enabled" :disabled="!loaded" />
      </div>

      <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
        <div>
          <label class="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-300">Team domain</label>
          <input
            v-model="form.team_domain"
            type="text"
            class="input font-mono text-sm"
            placeholder="myteam.cloudflareaccess.com"
            :disabled="!loaded"
          />
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            Shown in Zero Trust → Settings, e.g. myteam.cloudflareaccess.com.
          </p>
        </div>
        <div>
          <label class="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-300">Application audience (AUD tag)</label>
          <input
            v-model="form.audience"
            type="text"
            class="input font-mono text-sm"
            placeholder="AUD tag from the Access application"
            :disabled="!loaded"
          />
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            Access → Applications → your app → Overview. Separate several with commas.
          </p>
        </div>
      </div>

      <div class="flex items-center justify-between">
        <div>
          <label class="font-medium text-gray-900 dark:text-white">Create unknown users</label>
          <p class="text-sm text-gray-500 dark:text-gray-400">
            Register an account for an Access email with no sub2api user. Requires registration to be
            enabled; otherwise only existing users are signed in.
          </p>
        </div>
        <Toggle v-model="form.auto_register" :disabled="!loaded" />
      </div>

      <div class="flex justify-end">
        <button type="button" class="btn btn-primary" :disabled="!loaded || saving" @click="save">
          {{ saving ? 'Saving…' : 'Save' }}
        </button>
      </div>
    </div>
    <TotpStepUpDialog :controller="stepUp" />
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import Toggle from '@/components/common/Toggle.vue'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { useStepUp, isStepUpCancelled } from '@/composables/useStepUp'
import { useAppStore } from '@/stores'
import { extractApiErrorMessage } from '@/utils/apiError'
import {
  getCloudflareAccessSettings,
  updateCloudflareAccessSettings,
  type CloudflareAccessSettings
} from '@/api/forkCloudflareAccess'

const appStore = useAppStore()
const stepUp = useStepUp()

const form = reactive<CloudflareAccessSettings>({
  enabled: false,
  team_domain: '',
  audience: '',
  auto_register: false
})
const loaded = ref(false)
const saving = ref(false)
const loadError = ref('')

async function load(): Promise<void> {
  try {
    Object.assign(form, await getCloudflareAccessSettings())
    loaded.value = true
    loadError.value = ''
  } catch (err) {
    loadError.value = extractApiErrorMessage(err, 'Failed to load Cloudflare Access settings')
  }
}

async function save(): Promise<void> {
  saving.value = true
  try {
    const updated = await stepUp.run(() => updateCloudflareAccessSettings({ ...form }))
    Object.assign(form, updated)
    appStore.showSuccess('Cloudflare Access settings saved')
  } catch (err) {
    if (!isStepUpCancelled(err)) {
      appStore.showError(extractApiErrorMessage(err, 'Failed to save Cloudflare Access settings'))
    }
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
