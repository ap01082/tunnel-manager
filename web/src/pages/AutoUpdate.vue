<template>
  <div style="max-width: 960px">
    <h2 style="margin: 0 0 4px 0; font-size: 20px">自动更新 IP</h2>
    <p style="color: #666; font-size: 13px; margin-bottom: 20px">
      定时检测本机 IPv4/IPv6 变化，自动更新 DNS 记录指向新 IP
    </p>

    <!-- 配置卡片 -->
    <n-card title="更新配置" size="small" style="margin-bottom: 16px">
      <n-form label-placement="top">
        <n-form-item label="启用自动更新">
          <n-switch v-model:value="form.enabled" />
        </n-form-item>

        <n-form-item label="检测间隔">
          <n-select v-model:value="form.interval" :options="intervalOptions" :disabled="!form.enabled" />
        </n-form-item>

        <n-form-item label="跟踪记录">
          <n-button @click="openRecordSelector" :disabled="!form.enabled" size="small">
            选择记录
          </n-button>
        </n-form-item>
      </n-form>

      <n-data-table v-if="form.records.length > 0" :columns="summaryColumns" :data="form.records"
        :row-key="recordRowKey" size="small" :bordered="false" style="margin-top: 8px" />

      <div style="display: flex; justify-content: flex-end; gap: 12px; margin-top: 16px; padding-top: 16px; border-top: 1px solid #e0e0e0">
        <n-button @click="loadConfig" :loading="loading">刷新</n-button>
        <n-button type="primary" @click="handleSave" :loading="saving">保存配置</n-button>
      </div>
    </n-card>

    <!-- 状态卡片 -->
    <n-card title="当前状态" size="small" style="margin-bottom: 16px">
      <n-descriptions :column="1" label-placement="left" bordered size="small">
        <n-descriptions-item label="服务状态">
          <n-tag :type="status.running ? 'success' : 'default'" size="small" round>
            {{ status.running ? '运行中' : '已停止' }}
          </n-tag>
        </n-descriptions-item>
        <n-descriptions-item label="当前 IPv4">
          <span style="font-family: monospace; color: #1a73e8">{{ status.current_ipv4 || '未检测到' }}</span>
        </n-descriptions-item>
        <n-descriptions-item label="当前 IPv6">
          <span style="font-family: monospace; color: #1a73e8; word-break: break-all">{{ status.current_ipv6 || '未检测到' }}</span>
        </n-descriptions-item>
        <n-descriptions-item label="上次记录 IPv4">
          <span style="font-family: monospace">{{ status.last_ipv4 || '-' }}</span>
        </n-descriptions-item>
        <n-descriptions-item label="上次记录 IPv6">
          <span style="font-family: monospace; word-break: break-all">{{ status.last_ipv6 || '-' }}</span>
        </n-descriptions-item>
        <n-descriptions-item label="上次检测时间">
          {{ status.last_check || '-' }}
        </n-descriptions-item>
      </n-descriptions>

      <div style="display: flex; justify-content: flex-end; margin-top: 16px">
        <n-button type="info" @click="handleRunNow" :loading="running">立即检测</n-button>
      </div>
    </n-card>

    <!-- 更新历史卡片 -->
    <n-card title="更新历史" size="small" style="margin-bottom: 16px">
      <template #header-extra>
        <n-space :size="8">
          <n-popconfirm @positive-click="handleClearHistory">
            <template #trigger>
              <n-button size="small" type="error" secondary :loading="clearingHistory">清空</n-button>
            </template>
            确认清空所有更新历史？此操作不可恢复。
          </n-popconfirm>
          <n-button size="small" @click="loadHistory" :loading="historyLoading">刷新</n-button>
        </n-space>
      </template>
      <n-data-table
        :columns="historyColumns"
        :data="historyItems"
        :loading="historyLoading"
        :pagination="{ pageSize: 15 }"
        :row-key="(row: any) => row.id"
        size="small"
        striped
      />
    </n-card>

    <!-- 说明卡片 -->
    <n-card title="使用说明" size="small">
      <div style="font-size: 13px; color: #555; line-height: 1.8">
        <p>• 启用后，系统会按设定间隔定时检测本机公网 IPv4/IPv6 地址。</p>
        <p>• 当检测到 IP 变化时，自动更新已选中的 DNS 记录指向新 IP。</p>
        <p>• 所有变更记录可在下方「更新历史」中查看。</p>
        <p>• 首次启用时会记录当前 IP 作为基准，不会触发更新。</p>
      </div>
    </n-card>

    <!-- 记录选择弹窗 -->
    <n-modal v-model:show="recordModalVisible" preset="dialog" title="选择跟踪记录" positive-text="确定"
      negative-text="取消" style="width: min(860px, 95vw)" @positive-click="confirmRecordSelection">
      <div style="margin-bottom: 12px; display: flex; align-items: center; gap: 8px">
        <n-select v-model:value="platformFilter" :options="platformFilterOptions" style="width: 220px" size="small"
          placeholder="选择平台加载" />
        <n-button size="small" @click="loadRecords" :loading="recordsLoading" :disabled="!platformFilter">加载</n-button>
        <span v-if="recordsLoading" style="color: #999; font-size: 12px">加载中...</span>
        <span v-else-if="displayRecords.length > 0" style="color: #999; font-size: 12px">{{ displayRecords.length }} 条记录</span>
      </div>
      <n-alert v-if="platformFilter === 'edgeone_accel'" type="warning" style="margin-bottom: 8px" :show-icon="true">
        EdgeOne 加速域名不支持 192.168.x.x 等内网地址作为源站，已自动过滤。其他地址可正常选择。
      </n-alert>
      <n-data-table v-if="displayRecords.length > 0 || recordsLoading" :columns="recordColumns" :data="displayRecords"
        :row-key="recordRowKey" :checked-row-keys="tempCheckedKeys" @update:checked-row-keys="handleCheck" size="small"
        :max-height="400" :min-height="120" :loading="recordsLoading" />
      <n-empty v-else description="请选择平台后点击加载" style="padding: 32px 0" />
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, h } from 'vue'
import {
  NCard, NForm, NFormItem, NSwitch, NSelect,
  NButton, NTag, NDescriptions, NDescriptionsItem,
  NModal, NDataTable, NEmpty, NCheckbox, NAlert,
  NPopconfirm, NSpace,
} from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import {
  getAutoUpdateConfig, putAutoUpdateConfig, runAutoUpdateNow,
  listAutoUpdateRecords, listNodes, listAutoUpdateHistory, getLocalIPs,
  clearAutoUpdateHistory,
} from '@/api/client'

interface SelectedRecord {
  platform: string
  zone_id: string
  record_id: string
  name: string
  type: string
  content: string
  ipv4_enabled: boolean
  ipv6_enabled: boolean
  node_id: number
  ip_source: string
  ip: string
}

const loading = ref(false)
const saving = ref(false)
const running = ref(false)

// ===== 更新历史 =====
const historyLoading = ref(false)
const historyItems = ref<any[]>([])
const clearingHistory = ref(false)

const historyColumns: DataTableColumns = [
  { title: '时间', key: 'created_at', width: 160 },
  {
    title: '平台', key: 'platform', width: 120,
    render: (row: any) => h(NTag, { size: 'small', bordered: false }, { default: () => platformLabel[row.platform] || row.platform }),
  },
  { title: '域名', key: 'record_name', ellipsis: { tooltip: true } },
  {
    title: '类型', key: 'record_type', width: 60,
    render: (row: any) => h(NTag, { size: 'tiny', type: row.record_type === 'A' ? 'info' : 'warning', bordered: false }, { default: () => row.record_type }),
  },
  {
    title: '旧值', key: 'old_value', width: 130, ellipsis: { tooltip: true },
    render: (row: any) => h('span', { style: 'font-family: monospace; color: #999' }, row.old_value || '-'),
  },
  {
    title: '新值', key: 'new_value', width: 130, ellipsis: { tooltip: true },
    render: (row: any) => h('span', { style: 'font-family: monospace; color: #1a73e8' }, row.new_value || '-'),
  },
  {
    title: '状态', key: 'status', width: 70,
    render: (row: any) => h(NTag, {
      size: 'small', type: row.status === 'success' ? 'success' : 'error', round: true,
    }, { default: () => row.status === 'success' ? '成功' : '失败' }),
  },
]

const form = ref({
  enabled: false,
  interval: 300,
  records: [] as SelectedRecord[],
})

const status = ref({
  running: false,
  current_ipv4: '',
  current_ipv6: '',
  last_ipv4: '',
  last_ipv6: '',
  last_check: '',
})

const intervalOptions = [
  { label: '1 分钟', value: 60 },
  { label: '5 分钟', value: 300 },
  { label: '10 分钟', value: 600 },
  { label: '30 分钟', value: 1800 },
  { label: '1 小时', value: 3600 },
]

// ===== 记录选择 =====
const recordModalVisible = ref(false)
const platformFilter = ref<string | null>(null)
const displayRecords = ref<SelectedRecord[]>([])
const accumulatedRecords = ref<SelectedRecord[]>([])
const selectedRecordsMap = ref(new Map<string, SelectedRecord>())
const selectedIPLabels = ref(new Map<string, string>())
const ipOpenKey = ref<string | null>(null)
const tempCheckedKeys = ref<string[]>([])
const recordsLoading = ref(false)

// 节点数据
const nodes = ref<Array<{ id: number; hostname: string; local_ipv4: string; public_ipv4: string; local_ipv6: string; public_ipv6: string }>>([])

async function loadNodes() {
  try {
    const data: any = await listNodes()
    nodes.value = data || []
  } catch { /* ignore */ }
}

// 本机 IP
const localIPs = ref<{ ipv4: string[]; ipv6: string[] }>({ ipv4: [], ipv6: [] })

async function loadLocalIPs() {
  try {
    const data: any = await getLocalIPs()
    localIPs.value = data || { ipv4: [], ipv6: [] }
  } catch { /* ignore */ }
}

// 取第一个 IP 用于标签显示
const firstIP = (ips: string) => ips?.split(',')[0]?.trim() || ''

// 根据 IPv4/IPv6 勾选状态生成 IP 来源选项
function getIpSourceOptions(ipv4Enabled: boolean, ipv6Enabled: boolean) {
  // 默认都显示（未勾选时）
  const showV4 = !ipv6Enabled || ipv4Enabled
  const showV6 = !ipv4Enabled || ipv6Enabled
  const opts: Array<{ label: string; value: string }> = []
  // 本机
  const localList = localIPs.value
  const localIPv4 = showV4 ? firstIP(localList.ipv4?.join(',') || '') : ''
  const localIPv6 = showV6 ? firstIP(localList.ipv6?.join(',') || '') : ''
  const localLabel = [localIPv4, localIPv6].filter(Boolean).join(' / ') || '本机'
  opts.push({ label: `本机 (${localLabel})`, value: 'local:0' })
  for (const n of nodes.value) {
    const locIPv4 = showV4 ? firstIP(n.local_ipv4) : ''
    const locIPv6 = showV6 ? firstIP(n.local_ipv6) : ''
    const locLabel = [locIPv4, locIPv6].filter(Boolean).join(' / ')
    if (locLabel) opts.push({ label: `${n.hostname} 本地 (${locLabel})`, value: `local:${n.id}` })
    const pubIPv4 = showV4 ? firstIP(n.public_ipv4) : ''
    const pubIPv6 = showV6 ? firstIP(n.public_ipv6) : ''
    const pubLabel = [pubIPv4, pubIPv6].filter(Boolean).join(' / ')
    if (pubLabel) opts.push({ label: `${n.hostname} 公网 (${pubLabel})`, value: `public:${n.id}` })
  }
  return opts
}

// EdgeOne 加速域名：过滤掉 192.168 开头的 IP，同样根据协议显示
function getAccelIpSourceOptions(ipv4Enabled: boolean, ipv6Enabled: boolean) {
  const showV4 = !ipv6Enabled || ipv4Enabled
  const showV6 = !ipv4Enabled || ipv6Enabled
  const opts: Array<{ label: string; value: string }> = []
  for (const n of nodes.value) {
    const locIPv4 = showV4 ? firstIP(n.local_ipv4) : ''
    const locIPv6 = showV6 ? firstIP(n.local_ipv6) : ''
    const validLocIPv4 = (locIPv4 && !locIPv4.startsWith('192.168')) ? locIPv4 : ''
    const locLabel = [validLocIPv4, locIPv6].filter(Boolean).join(' / ')
    if (locLabel) opts.push({ label: `${n.hostname} 本地 (${locLabel})`, value: `local:${n.id}` })
    const pubIPv4 = showV4 ? firstIP(n.public_ipv4) : ''
    const pubIPv6 = showV6 ? firstIP(n.public_ipv6) : ''
    const pubLabel = [pubIPv4, pubIPv6].filter(Boolean).join(' / ')
    if (pubLabel) opts.push({ label: `${n.hostname} 公网 (${pubLabel})`, value: `public:${n.id}` })
  }
  if (opts.length === 0) {
    opts.push({ label: '无可用节点', value: '', disabled: true })
  }
  return opts
}

const platformFilterOptions = [
  { label: 'Cloudflare DNS', value: 'cf_dns' },
  { label: 'DNSPod', value: 'dnspod' },
  { label: 'EdgeOne DNS', value: 'edgeone' },
  { label: 'EdgeOne 加速域名', value: 'edgeone_accel' },
]

const platformLabel: Record<string, string> = {
  cf_dns: 'Cloudflare DNS',
  dnspod: 'DNSPod',
  edgeone: 'EdgeOne DNS',
  edgeone_accel: 'EdgeOne 加速',
}

function recordRowKey(row: SelectedRecord): string {
  return `${row.platform}:${row.record_id}`
}

const summaryColumns: DataTableColumns<SelectedRecord> = [
  {
    title: '平台', key: 'platform', width: 110,
    render: (row) => h(NTag, { size: 'small', bordered: false }, { default: () => platformLabel[row.platform] || row.platform }),
  },
  { title: '域名', key: 'name', ellipsis: { tooltip: true } },
  {
    title: 'IPv4', key: 'ipv4', width: 55, align: 'center',
    render: (row) => h(NCheckbox, {
      checked: row.ipv4_enabled,
      size: 'small',
      onUpdateChecked: (val: boolean) => {
        row.ipv4_enabled = val
      },
    }),
  },
  {
    title: 'IPv6', key: 'ipv6', width: 55, align: 'center',
    render: (row) => h(NCheckbox, {
      checked: row.ipv6_enabled,
      size: 'small',
      onUpdateChecked: (val: boolean) => {
        row.ipv6_enabled = val
      },
    }),
  },
  {
    title: 'IP来源', key: 'ip_source', width: 200,
    render: (row) => {
      const isAccel = row.platform === 'edgeone_accel'
      const options = buildRecordIPOptions(row.ipv4_enabled, row.ipv6_enabled, isAccel)
      const k = recordRowKey(row)
      const savedLabel = selectedIPLabels.value.get(k) || getIPLabel(row.node_id || 0, row.ip_source || 'local', row.ip)
      const borderNone = {
        border: '1px solid transparent',
        borderHover: '1px solid #e0e0e0',
        borderActive: '1px solid transparent',
        borderFocus: '1px solid transparent',
        boxShadowFocus: 'none',
        boxShadowActive: 'none',
      }
      return h(NSelect, {
        value: null,
        options,
        size: 'small',
        fitInput: false,
        placeholder: savedLabel,
        style: 'width: 100%',
        menuProps: { style: 'min-width: 480px' },
        themeOverrides: borderNone,
        renderOption: ({ node }: { node: any }) =>
          h('div', {
            style: 'white-space: normal; word-break: break-all; line-height: 1.4; font-size: 12px',
          }, [node]),
        onUpdateValue: (val: string) => {
          if (!val) return
          const parts = val.split(':')
          const source = parts[0]
          const nodeId = parseInt(parts[1]) || 0
          const ip = parts.slice(2).join(':') // IPv6 contains colons
          row.node_id = nodeId
          row.ip_source = source
          row.ip = ip
          selectedIPLabels.value.set(k, getIPLabel(nodeId, source, ip))
        },
      })
    },
  },
  {
    title: '操作', key: 'actions', width: 60, align: 'center',
    render: (row) => h(NPopconfirm, {
      onPositiveClick: () => {
        form.value.records = form.value.records.filter(r => recordRowKey(r) !== recordRowKey(row))
      },
    }, {
      trigger: () => h(NButton, { size: 'tiny', type: 'error', quaternary: true }, { default: () => '删除' }),
      default: () => `确认移除 ${row.name} 的自动更新跟踪？`,
    }),
  },
]

// 仿 DNS 页 IP 选择：列出所有可用 IP，本机与节点分区显示
function buildRecordIPOptions(ipv4Enabled: boolean, ipv6Enabled: boolean, isAccel: boolean) {
  const showV4 = !ipv6Enabled || ipv4Enabled
  const showV6 = !ipv4Enabled || ipv6Enabled
  const opts: Array<{ label: string; value: string }> = []

  // === 本机 IP（始终显示，确保节点卸载后仍有可选 IP） ===
  if (showV4) for (const ip of (localIPs.value.ipv4 || [])) opts.push({ label: `📍 本机 ${ip}`, value: `local:0:${ip}` })
  if (showV6) for (const ip of (localIPs.value.ipv6 || [])) opts.push({ label: `📍 本机 ${ip}`, value: `local:0:${ip}` })

  // === 节点 IP ===
  for (const n of nodes.value) {
    if (showV4) {
      for (const ip of (n.public_ipv4 || '').split(',').map(s => s.trim()).filter(Boolean))
        opts.push({ label: `🖥 ${n.hostname} 公网 ${ip}`, value: `public:${n.id}:${ip}` })
      for (const ip of (n.local_ipv4 || '').split(',').map(s => s.trim()).filter(Boolean)) {
        if (isAccel && ip.startsWith('192.168.')) continue
        opts.push({ label: `🖥 ${n.hostname} 本地 ${ip}`, value: `local:${n.id}:${ip}` })
      }
    }
    if (showV6) {
      for (const ip of (n.public_ipv6 || '').split(',').map(s => s.trim()).filter(Boolean))
        opts.push({ label: `🖥 ${n.hostname} 公网 ${ip}`, value: `public:${n.id}:${ip}` })
      for (const ip of (n.local_ipv6 || '').split(',').map(s => s.trim()).filter(Boolean))
        opts.push({ label: `🖥 ${n.hostname} 本地 ${ip}`, value: `local:${n.id}:${ip}` })
    }
  }
  return opts
}

// 根据 node_id + ip_source 还原显示标签
function getIPLabel(nodeId: number, ipSource: string, ip?: string): string {
  const ipSuffix = ip ? ` ${ip}` : ''
  if (!nodeId) return `📍 本机${ipSuffix}`
  const node = nodes.value.find(n => n.id === nodeId)
  const name = node ? node.hostname : `节点${nodeId}`
  const type = ipSource === 'public' ? '公网' : '本地'
  return `🖥 ${name} ${type}${ipSuffix}`
}

const recordColumns: DataTableColumns<SelectedRecord> = [
  { type: 'selection' },
  {
    title: '平台', key: 'platform', width: 120,
    render: (row) => h(NTag, { size: 'small', bordered: false }, { default: () => platformLabel[row.platform] || row.platform }),
  },
  { title: '域名', key: 'name', ellipsis: { tooltip: true } },
  {
    title: '类型', key: 'type', width: 55,
    render: (row) => h(NTag, { size: 'tiny', type: row.type === 'A' ? 'info' : 'warning', bordered: false }, { default: () => row.type }),
  },
  { title: '当前值', key: 'content', width: 120, ellipsis: { tooltip: true } },
  {
    title: 'IPv4', key: 'ipv4', width: 50, align: 'center',
    render: (row) => h(NCheckbox, {
      checked: row.ipv4_enabled,
      onUpdateChecked: (val: boolean) => {
        row.ipv4_enabled = val
        const k = recordRowKey(row)
        if (selectedRecordsMap.value.has(k)) {
          selectedRecordsMap.value.get(k)!.ipv4_enabled = val
        }
      }
    }),
  },
  {
    title: 'IPv6', key: 'ipv6', width: 50, align: 'center',
    render: (row) => h(NCheckbox, {
      checked: row.ipv6_enabled,
      onUpdateChecked: (val: boolean) => {
        row.ipv6_enabled = val
        const k = recordRowKey(row)
        if (selectedRecordsMap.value.has(k)) {
          selectedRecordsMap.value.get(k)!.ipv6_enabled = val
        }
      }
    }),
  },
  {
    title: 'IP来源', key: 'ip_source', width: 200,
    render: (row) => {
      const isAccel = row.platform === 'edgeone_accel'
      const options = buildRecordIPOptions(row.ipv4_enabled, row.ipv6_enabled, isAccel)
      const k = recordRowKey(row)
      const savedLabel = selectedIPLabels.value.get(k)
      const placeholderText = savedLabel || 'IP 选择'
      const borderNone = {
        border: '1px solid transparent',
        borderHover: '1px solid #e0e0e0',
        borderActive: '1px solid transparent',
        borderFocus: '1px solid transparent',
        boxShadowFocus: 'none',
        boxShadowActive: 'none',
      }
      return h(NSelect, {
        value: null,
        options,
        size: 'small',
        fitInput: false,
        placeholder: placeholderText,
        style: 'width: 100%',
        menuProps: { style: 'min-width: 480px' },
        themeOverrides: borderNone,
        renderOption: ({ node }: { node: any }) =>
          h('div', {
            style: 'white-space: normal; word-break: break-all; line-height: 1.4; font-size: 12px',
          }, [node]),
        onUpdateValue: (val: string) => {
          if (!val) return
          const parts = val.split(':')
          const source = parts[0]
          const nodeId = parseInt(parts[1]) || 0
          const ip = parts.slice(2).join(':')
          row.node_id = nodeId
          row.ip_source = source
          row.ip = ip
          const displayLabel = getIPLabel(nodeId, source, ip)
          selectedIPLabels.value.set(k, displayLabel)
          if (selectedRecordsMap.value.has(k)) {
            const rec = selectedRecordsMap.value.get(k)!
            rec.node_id = nodeId
            rec.ip_source = source
            rec.ip = ip
          }
        },
      })
    },
  },
]

function handleCheck(keys: string[]) {
  tempCheckedKeys.value = keys
  // 更新 selectedRecordsMap
  const keySet = new Set(keys)
  for (const rec of displayRecords.value) {
    const k = recordRowKey(rec)
    if (keySet.has(k)) {
      selectedRecordsMap.value.set(k, rec)
    } else {
      selectedRecordsMap.value.delete(k)
    }
  }
}

async function loadRecords() {
  if (!platformFilter.value) return
  recordsLoading.value = true
  try {
    const data: any = await listAutoUpdateRecords(platformFilter.value)
    const records: SelectedRecord[] = Array.isArray(data) ? data : []
    // 为每条记录设置默认 ipv4/ipv6（如已从 form.records 保存过则恢复）
    for (const rec of records) {
      if (rec.ipv4_enabled === undefined) rec.ipv4_enabled = true
      if (rec.ipv6_enabled === undefined) rec.ipv6_enabled = false
      if (rec.node_id === undefined) rec.node_id = 0
      if (!rec.ip_source) rec.ip_source = 'local'
      // 如果已在 form.records 中有旧设置，恢复
      const existing = form.value.records.find(
        r => r.platform === rec.platform && r.record_id === rec.record_id
      )
      if (existing) {
        rec.ipv4_enabled = existing.ipv4_enabled ?? true
        rec.ipv6_enabled = existing.ipv6_enabled ?? false
        rec.node_id = existing.node_id ?? 0
        rec.ip_source = existing.ip_source || 'local'
        const k = recordRowKey(rec)
        selectedIPLabels.value.set(k, getIPLabel(rec.node_id, rec.ip_source, existing.ip))
      }
    }
    displayRecords.value = records

    // 合并到 accumulatedRecords（去重）
    const existingKeys = new Set(accumulatedRecords.value.map(r => recordRowKey(r)))
    for (const rec of records) {
      const k = recordRowKey(rec)
      if (!existingKeys.has(k)) {
        accumulatedRecords.value.push(rec)
        existingKeys.add(k)
      }
    }

    // 恢复当前平台的勾选状态
    tempCheckedKeys.value = records
      .map(r => recordRowKey(r))
      .filter(k => selectedRecordsMap.value.has(k))
  } catch { /* interceptor */ }
  finally { recordsLoading.value = false }
}

function openRecordSelector() {
  // 从 form.records 恢复已选记录
  selectedRecordsMap.value = new Map(
    form.value.records.map(r => [`${r.platform}:${r.record_id}`, r])
  )
  // 恢复 IP 来源显示标签
  selectedIPLabels.value = new Map(
    form.value.records.map(r => [`${r.platform}:${r.record_id}`, getIPLabel(r.node_id || 0, r.ip_source || 'local', r.ip)])
  )
  platformFilter.value = null
  displayRecords.value = []
  accumulatedRecords.value = [...form.value.records]
  tempCheckedKeys.value = form.value.records.map(r => `${r.platform}:${r.record_id}`)
  recordModalVisible.value = true
}

function confirmRecordSelection() {
  // 从 selectedRecordsMap 获取所有选中的记录
  form.value.records = Array.from(selectedRecordsMap.value.values())
}

// ===== 配置加载/保存 =====

async function loadConfig() {
  loading.value = true
  try {
    const data: any = await getAutoUpdateConfig()
    if (data.config) {
      form.value.enabled = data.config.enabled
      form.value.interval = data.config.interval || 300
      form.value.records = data.config.records || []
      // 初始化 IP 来源显示标签
      selectedIPLabels.value = new Map(
        form.value.records.map(r => [
          `${r.platform}:${r.record_id}`,
          getIPLabel(r.node_id || 0, r.ip_source || 'local', r.ip),
        ])
      )
    }
    if (data.status) {
      status.value = data.status
    }
  } catch { /* interceptor */ }
  finally { loading.value = false }
}

async function handleSave() {
  saving.value = true
  try {
    // 从选中记录自动推导需要启用的平台
    const platforms = [...new Set(form.value.records.map(r => r.platform))]
    await putAutoUpdateConfig({
      enabled: form.value.enabled,
      interval: form.value.interval,
      platforms,
      records: form.value.records,
    })
    window.$message?.success('配置已保存')
    await loadConfig()
  } catch { /* interceptor */ }
  finally { saving.value = false }
}

async function handleRunNow() {
  running.value = true
  try {
    const data: any = await runAutoUpdateNow()
    window.$message?.success(data.result || '检测完成')
    await loadConfig()
    await loadHistory()
  } catch { /* interceptor */ }
  finally { running.value = false }
}

async function loadHistory() {
  historyLoading.value = true
  try {
    const data: any = await listAutoUpdateHistory(100)
    historyItems.value = data?.items || []
  } catch { historyItems.value = [] }
  finally { historyLoading.value = false }
}

async function handleClearHistory() {
  clearingHistory.value = true
  try {
    await clearAutoUpdateHistory()
    window.$message?.success('更新历史已清空')
    await loadHistory()
  } catch { /* interceptor */ }
  finally { clearingHistory.value = false }
}

onMounted(() => {
  loadConfig()
  loadNodes()
  loadLocalIPs()
  loadHistory()
})
</script>
