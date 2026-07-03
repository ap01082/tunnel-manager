import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getSettings } from '@/api/client'

export const useSettingsStore = defineStore('settings', () => {
  const configured = ref(false)
  const accountId = ref('')
  const apiToken = ref('')
  const tencentConfigured = ref(false)
  const tencentSecretId = ref('')
  const tencentSecretKey = ref('')
  const nodeSecretKey = ref('')
  const loaded = ref(false)

  async function fetch() {
    try {
      const data: any = await getSettings()
      configured.value = data.configured
      accountId.value = data.account_id
      apiToken.value = data.api_token
      tencentConfigured.value = data.tencent_configured
      tencentSecretId.value = data.tencent_secret_id
      tencentSecretKey.value = data.tencent_secret_key
      nodeSecretKey.value = data.node_secret_key || ''
      loaded.value = true
    } catch {
      loaded.value = true
    }
  }

  return { configured, accountId, apiToken, tencentConfigured, tencentSecretId, tencentSecretKey, nodeSecretKey, loaded, fetch }
})
