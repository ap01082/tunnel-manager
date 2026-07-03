<template>
  <div style="max-width: 700px; margin: 0 auto; padding-top: 20px">
    <h2 style="margin-bottom: 4px">创建隧道</h2>
    <p style="color: #666; margin-bottom: 24px">
      创建隧道并将 HTTP 网络服务器、SSH 服务器、远程桌面或其他协议安全连接至 Cloudflare。
    </p>

    <!-- Step 1: 隧道名称 -->
    <n-card v-if="step === 1" title="隧道名称">
      <n-form :model="form" label-placement="top">
        <n-form-item label="隧道名称 *" :validation-status="nameError ? 'error' : undefined" :feedback="nameError">
          <n-input v-model:value="form.name" placeholder="输入隧道名称" />
        </n-form-item>
      </n-form>
      <div style="display: flex; justify-content: flex-end; gap: 12px; margin-top: 16px">
        <n-button @click="$router.push('/tunnels')">取消</n-button>
        <n-button type="primary" @click="handleCreate" :loading="creating">创建隧道</n-button>
      </div>
    </n-card>

    <!-- Step 2: 安装命令 -->
    <n-card v-if="step === 2" title="设置环境">
      <div style="margin-bottom: 16px">
        <div style="font-weight: 500; margin-bottom: 4px">隧道名称</div>
        <n-tag type="info">{{ form.name }}</n-tag>
      </div>

      <div style="margin-bottom: 16px">
        <div style="font-weight: 500; margin-bottom: 8px">选择操作系统</div>
        <n-space>
          <n-button v-for="os in osList" :key="os.value"
            :type="selectedOS === os.value ? 'primary' : 'default'"
            size="small" @click="selectedOS = os.value"
          >{{ os.label }}</n-button>
        </n-space>
      </div>

      <div v-if="needsArchSelection(selectedOS)" style="margin-bottom: 16px">
        <div style="font-weight: 500; margin-bottom: 8px">架构</div>
        <n-space>
          <n-button v-for="arch in filteredArchList" :key="arch"
            :type="selectedArch === arch ? 'primary' : 'default'"
            size="small" @click="selectedArch = arch"
          >{{ arch }}</n-button>
        </n-space>
      </div>

      <n-alert type="warning" style="margin-bottom: 16px">
        <strong>安全通知</strong><br>
        此令牌授予对您帐户的访问权限。请妥善保管以便防止数据外泄。
      </n-alert>

      <div style="margin-bottom: 12px">
        <div style="font-weight: 500; margin-bottom: 4px">安装并运行</div>
        <p style="color: #666; font-size: 13px">运行以下命令安装并连接您的隧道。</p>
      </div>

      <!-- 安装命令 -->
      <div v-for="(cmd, i) in installCommands" :key="i" style="margin-bottom: 12px">
        <div style="font-size: 13px; margin-bottom: 4px">
          <span style="color: #333">{{ i + 1 }}. </span>
          <template v-if="cmd.isLink">
            <span style="color: #333">{{ cmd.label.split(' ')[0] }} <a :href="cmd.display" target="_blank" style="color: #1a73e8; text-decoration: underline">{{ cmd.label.split(' ').slice(1).join(' ') }}</a></span>
          </template>
          <template v-else-if="cmd.isText">
            <span style="color: #333">{{ cmd.label }}</span>
          </template>
          <template v-else>
            <span style="color: #333">{{ cmd.label }}</span>
          </template>
        </div>
        <div v-if="!cmd.isLink && !cmd.isText && cmd.display"
          style="background: #f5f5f5; border: 1px solid #e0e0e0; border-radius: 8px; padding: 10px 14px; font-family: monospace; font-size: 13px; display: flex; align-items: flex-start; justify-content: space-between; gap: 8px; word-break: break-all; white-space: pre-wrap">
          <code style="flex: 1">{{ cmd.display }}</code>
          <n-button size="tiny" quaternary style="flex-shrink: 0" @click="copyText(cmd.copy)">📋</n-button>
        </div>
      </div>

      <div style="display: flex; justify-content: flex-end; gap: 12px; margin-top: 24px">
        <n-button @click="$router.push('/tunnels')">取消</n-button>
        <n-button type="primary" @click="step = 3">继续</n-button>
      </div>
    </n-card>

    <!-- Step 3: 连接状态 -->
    <n-card v-if="step === 3" title="连接状态">
      <p style="color: #666">正在等待您的隧道连接...</p>
      <div style="border: 1px solid #e0e0e0; border-radius: 8px; padding: 24px; text-align: center; margin: 16px 0">
        <template v-if="connected">
          <n-tag type="success" size="large">已连接</n-tag>
          <p style="margin-top: 8px; color: #333">隧道已成功连接！</p>
        </template>
        <template v-else>
          <n-spin size="medium" />
          <p style="margin-top: 8px; color: #999">尚未检测到连接</p>
          <p style="font-size: 12px; color: #bbb">请确保上述安装命令已被运行。</p>
        </template>
      </div>
      <div style="display: flex; justify-content: flex-end; gap: 12px">
        <n-button @click="$router.push('/tunnels')">完成</n-button>
      </div>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  NCard, NForm, NFormItem, NInput, NButton, NSpace, NTag, NAlert, NSpin,
} from 'naive-ui'
import { createTunnel, getTunnel } from '@/api/client'
import { copyText as clipboardCopy } from '@/utils/clipboard'

const step = ref(1)
const creating = ref(false)
const nameError = ref('')
const form = ref({ name: '' })
const tunnelId = ref('')
const tunnelToken = ref('')
const connected = ref(false)

const osList = [
  { label: 'Windows', value: 'windows' },
  { label: 'macOS', value: 'macos' },
  { label: 'Debian', value: 'debian' },
  { label: 'Red Hat', value: 'redhat' },
  { label: 'Docker', value: 'docker' },
]
const archList = ['64-bit', '32-bit', 'arm64', 'arm32']
const selectedOS = ref('debian')
const selectedArch = ref('64-bit')

// Docker/macOS 不需要选架构，Windows 只有 64/32-bit
const needsArchSelection = (os: string) => os !== 'docker' && os !== 'macos'
const filteredArchList = computed(() => {
  if (selectedOS.value === 'windows') return ['64-bit', '32-bit']
  return archList
})

// 切换 OS 时，如果当前架构不在新列表中则重置
watch(selectedOS, (os) => {
  const list = os === 'windows' ? ['64-bit', '32-bit'] : archList
  if (!list.includes(selectedArch.value)) {
    selectedArch.value = '64-bit'
  }
})

const installCommands = computed(() => {
  const masked = tunnelToken.value
    ? tunnelToken.value.slice(0, 8) + '******' + tunnelToken.value.slice(-4)
    : '***'
  const realToken = tunnelToken.value || '***'
  const os = selectedOS.value
  const archMap: Record<string, string> = { '64-bit': 'amd64', '32-bit': '386', 'arm64': 'arm64', 'arm32': 'arm' }
  const arch = archMap[selectedArch.value] || 'amd64'

  if (os === 'windows') {
    const file = `cloudflared-windows-${arch}.msi`
    const url = `https://github.com/cloudflare/cloudflared/releases/latest/download/${file}`
    return [
      { label: `Download ${file}`, display: url, copy: url, isLink: true },
      { label: 'Run the installer', display: '', copy: '', isText: true },
      { label: 'Open Command Prompt as Administrator', display: '', copy: '', isText: true },
      { label: 'Run the following command:', display: `cloudflared.exe service install ${masked}`, copy: `cloudflared.exe service install ${realToken}` },
    ]
  }

  if (os === 'macos') {
    return [
      { label: 'Install cloudflared', display: 'brew install cloudflared &&', copy: 'brew install cloudflared' },
      { label: 'Install as service', display: `sudo cloudflared service install ${masked}`, copy: `sudo cloudflared service install ${realToken}` },
      { label: 'Or, run tunnel (manual)', display: `cloudflared tunnel run --token ${masked}`, copy: `cloudflared tunnel run --token ${realToken}` },
    ]
  }

  if (os === 'debian') {
    const installCmd = `# Add cloudflare gpg key\nsudo mkdir -p --mode=0755 /usr/share/keyrings\ncurl -fsSL https://pkg.cloudflare.com/cloudflare-main.gpg | sudo tee /usr/share/keyrings/cloudflare-main.gpg >/dev/null\n\n# Add this repo to your apt repositories\necho 'deb [signed-by=/usr/share/keyrings/cloudflare-main.gpg] https://pkg.cloudflare.com/cloudflared any main' | sudo tee /etc/apt/sources.list.d/cloudflared.list\n\n# install cloudflared\nsudo apt-get update && sudo apt-get install cloudflared`
    return [
      { label: 'Install cloudflared', display: installCmd, copy: installCmd },
      { label: 'Install as service', display: `sudo cloudflared service install ${masked}`, copy: `sudo cloudflared service install ${realToken}` },
      { label: 'Or, run tunnel (manual)', display: `cloudflared tunnel run --token ${masked}`, copy: `cloudflared tunnel run --token ${realToken}` },
    ]
  }

  if (os === 'redhat') {
    const installCmd = `# Add cloudflared.repo to /etc/yum.repos.d/\ncurl -fsSl https://pkg.cloudflare.com/cloudflared-ascii.repo | sudo tee /etc/yum.repos.d/cloudflared.repo\n\n# update repo\nsudo yum update\n\n# install cloudflared\nsudo yum install cloudflared`
    return [
      { label: 'Install cloudflared', display: installCmd, copy: installCmd },
      { label: 'Install as service', display: `sudo cloudflared service install ${masked}`, copy: `sudo cloudflared service install ${realToken}` },
      { label: 'Or, run tunnel (manual)', display: `cloudflared tunnel run --token ${masked}`, copy: `cloudflared tunnel run --token ${realToken}` },
    ]
  }

  // docker
  const dockerCmd = `docker run cloudflare/cloudflared:latest tunnel --no-autoupdate run --token ${masked}`
  const dockerCmdReal = `docker run cloudflare/cloudflared:latest tunnel --no-autoupdate run --token ${realToken}`
  return [
    { label: 'Run tunnel with Docker', display: dockerCmd, copy: dockerCmdReal },
  ]
})

async function handleCreate() {
  if (!form.value.name.trim()) {
    nameError.value = 'Tunnel 名称为必填项'
    return
  }
  nameError.value = ''
  creating.value = true
  try {
    const data: any = await createTunnel(form.value.name)
    tunnelId.value = data.tunnel?.id || data.tunnel?.ID || ''
    tunnelToken.value = data.token || ''
    step.value = 2
  } catch {
    // handled by interceptor
  } finally {
    creating.value = false
  }
}

// 轮询连接状态
let pollTimer: any = null
onMounted(() => {
  // poll timer starts when step === 3
})

function startPolling() {
  if (pollTimer) return
  pollTimer = setInterval(async () => {
    if (!tunnelId.value) return
    try {
      const t: any = await getTunnel(tunnelId.value)
      if (t.status === 'healthy' || (t.connections && t.connections.length > 0)) {
        connected.value = true
        clearInterval(pollTimer)
        pollTimer = null
      }
    } catch { /* ignore */ }
  }, 5000)
}

onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
})

function copyText(text: string) {
  clipboardCopy(text, () => window.$message?.success('已复制'))
}

// watch step changes
import { watch } from 'vue'
watch(step, (v) => {
  if (v === 3) startPolling()
})
</script>
