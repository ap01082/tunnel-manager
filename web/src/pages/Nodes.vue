<template>
  <div style="max-width: 960px">
    <h2 style="margin: 0 0 4px 0; font-size: 20px">节点管理</h2>
    <p style="color: #666; font-size: 13px; margin-bottom: 20px">
      远程设备运行脚本定时上报 IP，支持 Linux / macOS / Windows
    </p>

    <!-- 安装脚本 -->
    <n-card title="安装脚本" size="small" style="margin-bottom: 16px">
      <div v-if="nodeKeyConfigured">
        <!-- Linux / macOS -->
        <div style="margin-bottom: 16px">
          <div style="font-size: 13px; color: #666; margin-bottom: 6px">Linux / macOS</div>
          <div style="display: flex; align-items: center; gap: 8px; margin-bottom: 4px">
            <code style="flex: 1; background: #f5f5f5; padding: 8px 12px; border-radius: 4px; font-size: 12px; word-break: break-all; color: #333">{{ linuxCmd }}</code>
            <n-button size="small" @click="copyText(linuxCmd)">复制</n-button>
          </div>
          <div v-if="showLinuxUninstall" style="display: flex; align-items: center; gap: 8px">
            <code style="flex: 1; background: #fff7f0; padding: 6px 12px; border-radius: 4px; font-size: 12px; word-break: break-all; color: #e8820c">{{ linuxUninstallCmd }}</code>
            <n-button size="small" quaternary @click="copyText(linuxUninstallCmd)">复制</n-button>
          </div>
        </div>

        <!-- Windows -->
        <div style="margin-bottom: 12px">
          <div style="font-size: 13px; color: #666; margin-bottom: 6px">Windows (PowerShell)</div>
          <div style="display: flex; align-items: center; gap: 8px; margin-bottom: 4px">
            <code style="flex: 1; background: #f5f5f5; padding: 8px 12px; border-radius: 4px; font-size: 12px; word-break: break-all; color: #333">{{ windowsCmd }}</code>
            <n-button size="small" @click="copyText(windowsCmd)">复制</n-button>
          </div>
          <div v-if="showWindowsUninstall" style="display: flex; align-items: center; gap: 8px">
            <code style="flex: 1; background: #fff7f0; padding: 6px 12px; border-radius: 4px; font-size: 12px; word-break: break-all; color: #e8820c">{{ windowsUninstallCmd }}</code>
            <n-button size="small" quaternary @click="copyText(windowsUninstallCmd)">复制</n-button>
          </div>
        </div>

        <!-- 选项 -->
        <div style="display: flex; align-items: center; gap: 16px; padding-top: 8px; border-top: 1px solid #f0f0f0">
          <label style="display: flex; align-items: center; gap: 6px; cursor: pointer; font-size: 13px">
            <input type="checkbox" v-model="autoStartLinux" /> 开机自启 (Linux)
          </label>
          <label style="display: flex; align-items: center; gap: 6px; cursor: pointer; font-size: 13px">
            <input type="checkbox" v-model="autoStartWindows" /> 开机自启 (Windows)
          </label>
        </div>
        <div style="font-size: 12px; color: #999; margin-top: 6px">
          默认上报间隔 300 秒。开机自启会将脚本注册为系统服务，重启后自动运行。
        </div>
      </div>
      <div v-else style="color: #e8820c; font-size: 13px">
        请先在「设置」页面配置节点密钥
      </div>
    </n-card>

    <!-- 节点列表 -->
    <n-card title="已注册节点" size="small">
      <div style="display: flex; justify-content: flex-end; margin-bottom: 8px">
        <n-button size="small" @click="loadNodes" :loading="loading">刷新</n-button>
      </div>
      <n-data-table
        :columns="columns"
        :data="nodes"
        :row-key="(row: any) => row.id"
        size="small"
        :loading="loading"
        :scroll-x="1010"
      />
    </n-card>

    <!-- IP 历史弹窗 -->
    <n-modal v-model:show="historyVisible" preset="dialog" title="IP 变化历史" style="width: min(960px, 95vw)">
      <div style="display: flex; align-items: center; gap: 12px; margin-bottom: 12px; flex-wrap: wrap">
        <div style="display: flex; align-items: center; gap: 6px; font-size: 13px; color: #666">
          <n-switch v-model:value="historyOnly7Days" size="small" />
          <span>只显示 7 日</span>
        </div>
        <div style="flex: 1" />
        <n-popconfirm @positive-click="handleClearHistory">
          <template #trigger>
            <n-button size="small" type="error" secondary :loading="clearingHistory">清空</n-button>
          </template>
          确认清空该节点的所有 IP 变化历史？此操作不可恢复。
        </n-popconfirm>
        <n-button size="small" @click="reloadHistory" :loading="historyLoading">刷新</n-button>
      </div>
      <n-data-table
        :columns="historyColumns"
        :data="filteredHistoryData"
        size="small"
        :loading="historyLoading"
        :max-height="400"
        :scroll-x="830"
      />
    </n-modal>

    <!-- 编辑间隔弹窗 -->
    <n-modal v-model:show="editVisible" preset="dialog" title="编辑上报间隔" positive-text="保存" negative-text="取消"
      @positive-click="handleEditSave">
      <n-form-item label="上报间隔（秒）">
        <n-input-number v-model:value="editInterval" :min="30" :max="86400" :step="30" style="width: 100%" />
      </n-form-item>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, h } from 'vue'
import {
  NCard, NSelect, NButton, NDataTable, NModal, NInput,
  NTag, NSpace, NFormItem, NInputNumber, NPopconfirm, NSwitch,
} from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { listNodes, deleteNode, updateNode, getNodeHistory, clearNodeHistory } from '@/api/client'
import { useSettingsStore } from '@/stores/settings'
import { copyText as clipboardCopy } from '@/utils/clipboard'

const settings = useSettingsStore()

// ===== 一行命令 =====
const nodeKeyConfigured = ref(false)
const autoStartLinux = ref(false)
const autoStartWindows = ref(false)

const serverBase = computed(() => window.location.origin)
const nodeKey = computed(() => settings.nodeSecretKey || '')

const linuxCmd = computed(() => {
  const base = `${serverBase.value}/api/nodes/script?os=linux&key=${nodeKey.value}`
  const cmd = `curl -s -H "Accept: text/plain" "${base}" | bash`
  return autoStartLinux.value ? `${cmd} -s install` : cmd
})
const windowsCmd = computed(() => {
  const base = `${serverBase.value}/api/nodes/script?os=windows&key=${nodeKey.value}`
  if (autoStartWindows.value) {
    return `$s=(iwr "${base}" -H @{"Accept"="text/plain"} -UseBasicParsing).Content; & ([scriptblock]::Create($s)) install`
  }
  return `iwr "${base}" -H @{"Accept"="text/plain"} -UseBasicParsing | iex`
})

const showLinuxUninstall = computed(() => autoStartLinux.value)
const showWindowsUninstall = computed(() => autoStartWindows.value)

const linuxUninstallCmd = computed(() =>
  `curl -s -H "Accept: text/plain" "${serverBase.value}/api/nodes/script?os=linux&key=${nodeKey.value}" | bash -s uninstall`
)
const windowsUninstallCmd = computed(() =>
  `$s=(iwr "${serverBase.value}/api/nodes/script?os=windows&key=${nodeKey.value}" -H @{"Accept"="text/plain"} -UseBasicParsing).Content; & ([scriptblock]::Create($s)) uninstall`
)

function copyText(text: string) {
  clipboardCopy(text, () => window.$message?.success('已复制到剪贴板'))
}

// ===== 节点列表 =====
const loading = ref(false)
const nodes = ref<any[]>([])

const osColors: Record<string, string> = {
  linux: 'info', darwin: 'success', windows: 'warning', freebsd: 'default',
}

function isOffline(row: any): boolean {
  if (!row.last_report) return true
  const last = new Date(row.last_report).getTime()
  const now = Date.now()
  return (now - last) > (row.interval || 300) * 2 * 1000
}

function offlineDuration(row: any): string {
  if (!row.last_report) return ''
  const last = new Date(row.last_report).getTime()
  const diff = Date.now() - last
  if (diff < 60000) return '刚刚'
  if (diff < 3600000) return `${Math.floor(diff / 60000)} 分钟`
  if (diff < 86400000) return `${Math.floor(diff / 3600000)} 小时`
  return `${Math.floor(diff / 86400000)} 天`
}

// 自动刷新（30 秒）保持状态准确
let refreshTimer: ReturnType<typeof setInterval> | null = null
onUnmounted(() => { if (refreshTimer) clearInterval(refreshTimer) })

// ===== 多 IP 显示辅助 =====
function renderIPCell(ipStr: string, style: string, color?: string) {
  if (!ipStr) return h('span', { style: 'font-family: monospace; font-size: 12px; color: #999' }, '-')
  const ips = ipStr.split(',').map(s => s.trim()).filter(Boolean)
  if (ips.length === 1) {
    const s: any = { style: `font-family: monospace; font-size: 12px${color ? '; color: ' + color : ''}` }
    return h('span', s, ips[0])
  }
  // 多个 IP：显示第一个 + 数量标签，tooltip 显示全部
  const main = ips[0]
  const badge = ` +${ips.length - 1}`
  return h('span', { style: 'display: inline-flex; align-items: center; gap: 4px' }, [
    h('span', { style: 'font-family: monospace; font-size: 12px' + (color ? `; color: ${color}` : '') }, main),
    h(NTag, { size: 'tiny', type: 'info', bordered: false, round: true }, { default: () => badge }),
  ])
}

const columns: DataTableColumns<any> = [
  { title: '主机名', key: 'hostname', width: 140, ellipsis: { tooltip: true } },
  {
    title: '状态', key: 'status', width: 110,
    render: (row) => {
      const offline = isOffline(row)
      const dot = h('span', {
        style: `display: inline-block; width: 8px; height: 8px; border-radius: 50%; margin-right: 6px; background: ${offline ? '#e53935' : '#43a047'}`,
      })
      const label = offline
        ? `离线 ${offlineDuration(row)}`
        : '在线'
      return h('span', { style: 'display: inline-flex; align-items: center; font-size: 13px; color: ' + (offline ? '#e53935' : '#43a047') }, [dot, label])
    },
  },
  {
    title: '系统', key: 'os', width: 80,
    render: (row) => h(NTag, {
      size: 'small', type: osColors[row.os] || 'default', bordered: false,
    }, { default: () => row.os || '-' }),
  },
  {
    title: '本地 IPv4', key: 'local_ipv4', width: 150,
    render: (row) => renderIPCell(row.local_ipv4, 'font-family: monospace; font-size: 12px'),
  },
  {
    title: '公网 IPv4', key: 'public_ipv4', width: 150,
    render: (row) => renderIPCell(row.public_ipv4, 'font-family: monospace; font-size: 12px', '#1a73e8'),
  },
  {
    title: '本地 IPv6', key: 'local_ipv6', width: 180,
    render: (row) => renderIPCell(row.local_ipv6, 'font-family: monospace; font-size: 11px; word-break: break-all'),
  },
  {
    title: '公网 IPv6', key: 'public_ipv6', width: 180,
    render: (row) => renderIPCell(row.public_ipv6, 'font-family: monospace; font-size: 11px; word-break: break-all', '#1a73e8'),
  },
  {
    title: '间隔', key: 'interval', width: 60,
    render: (row) => h('span', {}, `${row.interval}s`),
  },
  {
    title: '最后上报', key: 'last_report', width: 150,
    render: (row) => h(NTag, {
      size: 'small', type: isOffline(row) ? 'error' : 'success', bordered: false,
    }, { default: () => row.last_report || '从未' }),
  },
  {
    title: '操作', key: 'actions', width: 160, fixed: 'right',
    render: (row) => h(NSpace, { size: 4 }, {
      default: () => [
        h(NButton, { size: 'tiny', onClick: () => openHistory(row) }, { default: () => '历史' }),
        h(NButton, { size: 'tiny', onClick: () => openEdit(row) }, { default: () => '编辑' }),
        h(NPopconfirm, { onPositiveClick: () => handleDelete(row) }, {
          trigger: () => h(NButton, { size: 'tiny', type: 'error' }, { default: () => '删除' }),
          default: () => `确认删除节点 ${row.hostname}？`,
        }),
      ],
    }),
  },
]

async function loadNodes() {
  loading.value = true
  try {
    const data: any = await listNodes()
    nodes.value = Array.isArray(data) ? data : []
  } catch {
    nodes.value = []
  } finally {
    loading.value = false
  }
}

async function handleDelete(row: any) {
  try {
    await deleteNode(row.id)
    window.$message?.success(`节点 ${row.hostname} 已删除`)
    await loadNodes()
  } catch { /* interceptor */ }
}

// ===== 编辑间隔 =====
const editVisible = ref(false)
const editInterval = ref(300)
const editNodeId = ref(0)

function openEdit(row: any) {
  editNodeId.value = row.id
  editInterval.value = row.interval || 300
  editVisible.value = true
}

async function handleEditSave() {
  try {
    await updateNode(editNodeId.value, { interval: editInterval.value })
    window.$message?.success('间隔已更新')
    await loadNodes()
  } catch { /* interceptor */ }
}

// ===== IP 历史 =====
const historyVisible = ref(false)
const historyLoading = ref(false)
const historyData = ref<any[]>([])
const currentHistoryNodeId = ref<number | null>(null)
const historyOnly7Days = ref(false)
const clearingHistory = ref(false)

const filteredHistoryData = computed(() => {
  if (!historyOnly7Days.value) return historyData.value
  const cutoff = new Date()
  cutoff.setDate(cutoff.getDate() - 7)
  return historyData.value.filter((row: any) => new Date(row.created_at) >= cutoff)
})

const historyColumns: DataTableColumns<any> = [
  { title: '时间', key: 'created_at', width: 160 },
  {
    title: '本地 IPv4', key: 'local_ipv4', width: 150,
    render: (row) => renderIPCell(row.local_ipv4, 'font-family: monospace; font-size: 12px'),
  },
  {
    title: '公网 IPv4', key: 'public_ipv4', width: 150,
    render: (row) => renderIPCell(row.public_ipv4, 'font-family: monospace; font-size: 12px', '#1a73e8'),
  },
  {
    title: '本地 IPv6', key: 'local_ipv6', width: 180,
    render: (row) => renderIPCell(row.local_ipv6, 'font-family: monospace; font-size: 11px; word-break: break-all'),
  },
  {
    title: '公网 IPv6', key: 'public_ipv6', width: 180,
    render: (row) => renderIPCell(row.public_ipv6, 'font-family: monospace; font-size: 11px; word-break: break-all', '#1a73e8'),
  },
]

async function openHistory(row: any) {
  currentHistoryNodeId.value = row.id
  historyVisible.value = true
  await reloadHistory()
}

async function reloadHistory() {
  if (!currentHistoryNodeId.value) return
  historyLoading.value = true
  try {
    const data: any = await getNodeHistory(currentHistoryNodeId.value)
    historyData.value = Array.isArray(data) ? data : []
  } catch {
    historyData.value = []
  } finally {
    historyLoading.value = false
  }
}

async function handleClearHistory() {
  if (!currentHistoryNodeId.value) return
  clearingHistory.value = true
  try {
    await clearNodeHistory(currentHistoryNodeId.value)
    historyData.value = []
    window.$message?.success('IP 历史已清空')
  } catch { /* interceptor */ }
  finally { clearingHistory.value = false }
}

// ===== 初始化 =====
onMounted(async () => {
  await settings.fetch()
  nodeKeyConfigured.value = !!settings.nodeSecretKey
  await loadNodes()
  refreshTimer = setInterval(() => loadNodes(), 300000)
})
</script>
