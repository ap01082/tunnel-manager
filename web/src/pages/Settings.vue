<template>
  <div class="settings-page" style="max-width: 600px; margin: 0 auto">
    <!-- Cloudflare 设置 -->
    <n-card title="Cloudflare 设置">
      <n-form :model="cfForm" label-placement="top">
        <n-form-item label="API Token">
          <n-input
            v-model:value="cfForm.apiToken"
            :type="showCfToken ? 'text' : 'password'"
            placeholder="输入 Cloudflare API Token"
          >
            <template #suffix>
              <n-button quaternary size="tiny" @click="showCfToken = !showCfToken">
                {{ showCfToken ? '隐藏' : '显示' }}
              </n-button>
            </template>
          </n-input>
        </n-form-item>
        <n-form-item label="Account ID">
          <n-input v-model:value="cfForm.accountId" placeholder="输入 Cloudflare Account ID" />
        </n-form-item>
      </n-form>
      <n-space justify="end">
        <n-button @click="handleTestCf" :loading="testingCf">测试连接</n-button>
        <n-button type="primary" @click="handleSaveCf" :loading="savingCf">保存</n-button>
      </n-space>
    </n-card>

    <n-card title="如何获取 API Token 和 Account ID" size="small" style="margin-top: 16px">
      <div style="font-size: 13px; color: #555; line-height: 1.8">
        <div style="font-weight: 600; color: #333; margin-bottom: 8px">一、获取 API Token</div>
        <div style="margin-bottom: 4px">
          1. 登录 <a href="https://dash.cloudflare.com/profile/api-tokens" target="_blank" style="color: #1a73e8">Cloudflare Dashboard - API Tokens</a>
        </div>
        <div style="margin-bottom: 4px">
          2. 点击 <strong>Create Token</strong>（创建令牌）
        </div>
        <div style="margin-bottom: 4px">
          3. 选择 <strong>Custom token</strong>（自定义令牌）
        </div>
        <div style="margin-bottom: 4px">4. 权限需要包含：</div>
        <div style="margin-left: 16px; margin-bottom: 4px">
          <code>Account - Cloudflare Tunnel - Edit</code>（管理隧道）
        </div>
        <div style="margin-left: 16px; margin-bottom: 4px">
          <code>Zone - DNS - Edit</code>（管理 DNS 记录）
        </div>
        <div style="margin-left: 16px; margin-bottom: 12px">
          <code>Zone - Zone - Read</code>（读取域名列表）
        </div>
        <div style="margin-bottom: 16px">
          5. 创建后复制 Token（只显示一次），粘贴到上方输入框
        </div>

        <div style="font-weight: 600; color: #333; margin-bottom: 8px">二、获取 Account ID</div>
        <div style="margin-bottom: 4px">
          1. 登录 <a href="https://dash.cloudflare.com" target="_blank" style="color: #1a73e8">Cloudflare Dashboard</a>
        </div>
        <div style="margin-bottom: 4px">2. 在左侧选择任意一个域名</div>
        <div style="margin-bottom: 4px">
          3. 右侧边栏向下滚动，找到 <strong>API</strong> 区域
        </div>
        <div style="margin-bottom: 12px">
          4. 复制 <strong>Account ID</strong> 的值，粘贴到上方输入框
        </div>

        <div style="border-top: 1px solid #e8e8e8; padding-top: 12px; margin-top: 4px">
          <a href="https://developers.cloudflare.com/api/tokens/create/" target="_blank" style="color: #1a73e8; font-size: 12px">
            官方文档：创建 API Token
          </a>
        </div>
      </div>
    </n-card>

    <!-- 腾讯云设置 -->
    <n-card title="腾讯云 DNSPod 设置" style="margin-top: 24px">
      <n-form :model="txForm" label-placement="top">
        <n-form-item label="SecretId">
          <n-input
            v-model:value="txForm.secretId"
            :type="showTxId ? 'text' : 'password'"
            placeholder="输入腾讯云 SecretId"
          >
            <template #suffix>
              <n-button quaternary size="tiny" @click="showTxId = !showTxId">
                {{ showTxId ? '隐藏' : '显示' }}
              </n-button>
            </template>
          </n-input>
        </n-form-item>
        <n-form-item label="SecretKey">
          <n-input
            v-model:value="txForm.secretKey"
            :type="showTxKey ? 'text' : 'password'"
            placeholder="输入腾讯云 SecretKey"
          >
            <template #suffix>
              <n-button quaternary size="tiny" @click="showTxKey = !showTxKey">
                {{ showTxKey ? '隐藏' : '显示' }}
              </n-button>
            </template>
          </n-input>
        </n-form-item>
      </n-form>
      <n-space justify="end">
        <n-button @click="handleTestTx" :loading="testingTx">测试连接</n-button>
        <n-button type="primary" @click="handleSaveTx" :loading="savingTx">保存</n-button>
      </n-space>
    </n-card>

    <n-card title="如何获取腾讯云 SecretId 和 SecretKey" size="small" style="margin-top: 16px">
      <div style="font-size: 13px; color: #555; line-height: 1.8">
        <div style="font-weight: 600; color: #333; margin-bottom: 8px">一、创建 API 密钥</div>
        <div style="margin-bottom: 4px">
          1. 登录 <a href="https://console.cloud.tencent.com/cam/capi" target="_blank" style="color: #1a73e8">腾讯云控制台 - API 密钥管理</a>
        </div>
        <div style="margin-bottom: 4px">
          2. 如果是首次使用，点击 <strong>新建密钥</strong>
        </div>
        <div style="margin-bottom: 4px">
          3. 系统会同时生成 <strong>SecretId</strong> 和 <strong>SecretKey</strong>
        </div>
        <div style="margin-bottom: 12px">
          4. 分别复制 SecretId 和 SecretKey，粘贴到上方输入框
        </div>

        <div style="font-weight: 600; color: #333; margin-bottom: 8px">二、安全建议</div>
        <div style="margin-bottom: 4px">
          1. 建议使用 <strong>子账号</strong> 的密钥，而非主账号
        </div>
        <div style="margin-bottom: 4px">
          2. 前往 <a href="https://console.cloud.tencent.com/cam" target="_blank" style="color: #1a73e8">访问管理 (CAM)</a> 创建子用户
        </div>
        <div style="margin-bottom: 4px">
          3. 给子用户授权策略：<code>QcloudDNSPodFullAccess</code>（DNSPod 全权限）
        </div>
        <div style="margin-bottom: 12px">
          4. 用子用户的 SecretId/SecretKey 填入上方输入框
        </div>

        <div style="border-top: 1px solid #e8e8e8; padding-top: 12px; margin-top: 4px">
          <a href="https://cloud.tencent.com/document/product/1427/56166" target="_blank" style="color: #1a73e8; font-size: 12px">
            官方文档：DNSPod API 密钥管理
          </a>
        </div>
      </div>
    </n-card>

    <!-- 节点密钥设置 -->
    <n-card title="节点密钥" style="margin-top: 24px">
      <n-form :model="nodeForm" label-placement="top">
        <n-form-item label="节点密钥">
          <n-input
            v-model:value="nodeForm.secretKey"
            :type="showNodeKey ? 'text' : 'password'"
            placeholder="输入节点密钥（用于节点上报认证）"
          >
            <template #suffix>
              <n-button quaternary size="tiny" @click="showNodeKey = !showNodeKey">
                {{ showNodeKey ? '隐藏' : '显示' }}
              </n-button>
            </template>
          </n-input>
        </n-form-item>
      </n-form>
      <n-space justify="end">
        <n-button @click="handleGenerateKey">随机生成</n-button>
        <n-button type="primary" @click="handleSaveNode" :loading="savingNode">保存</n-button>
      </n-space>
    </n-card>

    <n-card title="说明" size="small" style="margin-top: 16px">
      <div style="font-size: 13px; color: #555; line-height: 1.8">
        <p>节点密钥用于远程设备向本系统上报 IP 地址。在节点管理页面获取安装脚本时，脚本会自动携带此密钥。</p>
        <p>所有设备使用同一个密钥即可。点击"随机生成"可以快速生成一个随机密钥。</p>
      </div>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { NCard, NForm, NFormItem, NInput, NButton, NSpace } from 'naive-ui'
import { putSettings, getSettings, listTunnels, dnsPodListZones } from '@/api/client'
import { useSettingsStore } from '@/stores/settings'

const settings = useSettingsStore()

// Cloudflare
const showCfToken = ref(false)
const savingCf = ref(false)
const testingCf = ref(false)
const cfForm = ref({ apiToken: '', accountId: '' })

// 腾讯云
const showTxId = ref(false)
const showTxKey = ref(false)
const savingTx = ref(false)
const testingTx = ref(false)
const txForm = ref({ secretId: '', secretKey: '' })

// 节点密钥
const showNodeKey = ref(false)
const savingNode = ref(false)
const nodeForm = ref({ secretKey: '' })

onMounted(async () => {
  await settings.fetch()
  cfForm.value.accountId = settings.accountId || ''
  cfForm.value.apiToken = settings.apiToken || ''
  txForm.value.secretId = settings.tencentSecretId || ''
  txForm.value.secretKey = settings.tencentSecretKey || ''
  nodeForm.value.secretKey = settings.nodeSecretKey || ''
})

// ===== Cloudflare =====
async function handleSaveCf() {
  if (!cfForm.value.apiToken || !cfForm.value.accountId) {
    window.$message?.warning('请填写 API Token 和 Account ID')
    return
  }
  savingCf.value = true
  try {
    await putSettings({ api_token: cfForm.value.apiToken, account_id: cfForm.value.accountId })
    window.$message?.success('Cloudflare 设置已保存')
    await settings.fetch()
    cfForm.value.apiToken = settings.apiToken || ''
    cfForm.value.accountId = settings.accountId || ''
  } finally {
    savingCf.value = false
  }
}

async function handleTestCf() {
  testingCf.value = true
  try {
    if (cfForm.value.apiToken && cfForm.value.accountId) {
      await putSettings({ api_token: cfForm.value.apiToken, account_id: cfForm.value.accountId })
    }
    await listTunnels()
    window.$message?.success('Cloudflare 连接成功！')
    await settings.fetch()
  } catch { /* interceptor */ }
  finally { testingCf.value = false }
}

// ===== 腾讯云 =====
async function handleSaveTx() {
  if (!txForm.value.secretId || !txForm.value.secretKey) {
    window.$message?.warning('请填写 SecretId 和 SecretKey')
    return
  }
  savingTx.value = true
  try {
    await putSettings({ tencent_secret_id: txForm.value.secretId, tencent_secret_key: txForm.value.secretKey })
    window.$message?.success('腾讯云设置已保存')
    await settings.fetch()
    txForm.value.secretId = settings.tencentSecretId || ''
    txForm.value.secretKey = settings.tencentSecretKey || ''
  } finally {
    savingTx.value = false
  }
}

async function handleTestTx() {
  testingTx.value = true
  try {
    if (txForm.value.secretId && txForm.value.secretKey) {
      await putSettings({ tencent_secret_id: txForm.value.secretId, tencent_secret_key: txForm.value.secretKey })
    }
    await dnsPodListZones()
    window.$message?.success('腾讯云 DNSPod 连接成功！')
    await settings.fetch()
  } catch { /* interceptor */ }
  finally { testingTx.value = false }
}

// ===== 节点密钥 =====
function handleGenerateKey() {
  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789'
  let key = ''
  for (let i = 0; i < 32; i++) {
    key += chars.charAt(Math.floor(Math.random() * chars.length))
  }
  nodeForm.value.secretKey = key
}

async function handleSaveNode() {
  if (!nodeForm.value.secretKey) {
    window.$message?.warning('请填写或生成节点密钥')
    return
  }
  savingNode.value = true
  try {
    await putSettings({ node_secret_key: nodeForm.value.secretKey })
    window.$message?.success('节点密钥已保存')
    await settings.fetch()
    nodeForm.value.secretKey = settings.nodeSecretKey || ''
  } finally {
    savingNode.value = false
  }
}
</script>
