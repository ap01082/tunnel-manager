<template>
  <div>
    <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 16px">
      <div>
        <h2 style="margin: 0 0 4px 0; font-size: 20px">DNS 记录管理</h2>
        <span style="color: #666; font-size: 13px">管理域名 DNS 记录，配置代理和 TTL</span>
      </div>
      <n-select
        v-model:value="selectedZone"
        :options="zoneOptions"
        placeholder="选择域名"
        style="width: 220px"
        @update:value="handleZoneChange"
      />
    </div>

    <div style="display: flex; align-items: center; gap: 12px; margin-bottom: 16px">
      <n-input
        v-model:value="searchText"
        placeholder="搜索 DNS 记录..."
        style="max-width: 300px"
        clearable
      />
      <n-select
        v-model:value="typeFilter"
        :options="typeFilterOptions"
        placeholder="全部类型"
        style="width: 140px"
        clearable
      />
      <div style="flex: 1" />
      <n-button @click="loadRecords" :loading="loading">刷新</n-button>
      <n-button type="primary" @click="openAddModal">+ 添加记录</n-button>
    </div>

    <n-data-table
      :columns="columns"
      :data="filteredRecords"
      :loading="loading"
      :pagination="{ pageSize: 20 }"
      striped
    />

    <!-- 添加/编辑记录弹窗 -->
    <n-modal v-model:show="modalVisible" preset="card" :title="editingRecord ? '编辑记录' : '添加记录'" style="max-width: min(520px, 95vw)">
      <div style="font-size: 13px; color: #666; margin-bottom: 16px">
        {{ fullName || '名称' }}.{{ currentZoneName }} 指向 {{ form.content || '目标' }}{{ form.proxied && canProxy ? ' 并通过 Cloudflare 代理其流量。' : '' }}
      </div>

      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">类型</div>
        <n-select v-model:value="form.type" :options="recordTypeOptions" />
      </div>

      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">名称</div>
        <n-input v-model:value="form.name" :placeholder="form.type === 'A' || form.type === 'AAAA' ? 'root 使用 @' : '子域名前缀'">
          <template #suffix>
            <span style="color: #999; font-size: 13px">.{{ currentZoneName }}</span>
          </template>
        </n-input>
      </div>

      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">{{ contentLabel }}</div>
        <n-input v-model:value="form.content" :placeholder="contentPlaceholder">
          <template #suffix>
            <n-popover
              v-if="form.type === 'A' || form.type === 'AAAA'"
              v-model:show="ipPopover"
              trigger="click"
              placement="bottom-end"
              style="width: 380px"
            >
              <template #trigger>
                <n-button quaternary size="tiny" style="font-size: 12px; color: #1a73e8; padding: 0 4px" title="选择IP">
                  IP选择
                </n-button>
              </template>
              <n-select v-model:value="ipSelectValue" :options="localIPOptions" :render-option="renderIPOption" :to="false" size="small" @update:value="handleIPSelect" />
            </n-popover>
          </template>
        </n-input>
      </div>

      <div v-if="form.type === 'MX'" style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">优先级</div>
        <n-input-number v-model:value="form.priority" :min="0" :max="65535" placeholder="10" style="width: 100%" />
      </div>

      <div v-if="canProxy" style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">代理状态</div>
        <div style="display: flex; align-items: center; gap: 8px">
          <n-switch v-model:value="form.proxied" />
          <span style="font-size: 13px; color: #666">{{ form.proxied ? '已代理' : '仅 DNS' }}</span>
        </div>
      </div>

      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">TTL</div>
        <template v-if="form.proxied && canProxy">
          <n-input :value="'自动'" disabled />
        </template>
        <template v-else>
          <n-select v-model:value="form.ttl" :options="ttlOptions" />
        </template>
      </div>

      <div style="display: flex; gap: 12px; margin-top: 24px; padding-top: 16px; border-top: 1px solid #e0e0e0">
        <n-button type="primary" @click="handleSaveRecord" :loading="saving">保存</n-button>
        <n-button @click="modalVisible = false">取消</n-button>
      </div>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, h } from 'vue'
import { NButton, NTag, NSpace, NPopconfirm, NSwitch, NSelect, NInput, NInputNumber, NModal, NDataTable, NPopover } from 'naive-ui'
import { listZones, listDNSRecords, createDNSRecord, updateDNSRecord, deleteDNSRecord, getLocalIPs, listNodes } from '@/api/client'

interface DNSRecord {
  id: string
  type: string
  name: string
  content: string
  proxied: boolean
  ttl: number
  priority?: number
  comment?: string
}

const loading = ref(false)
const saving = ref(false)
const zones = ref<any[]>([])
const selectedZone = ref<string | null>(null)
const records = ref<DNSRecord[]>([])
const searchText = ref('')
const typeFilter = ref<string | null>(null)
const modalVisible = ref(false)
const editingRecord = ref<DNSRecord | null>(null)
const localIPs = ref<{ ipv4: string[]; ipv6: string[] }>({ ipv4: [], ipv6: [] })
const nodes = ref<any[]>([])
const ipPopover = ref(false)
const ipSelectValue = ref<string | null>(null)

function splitIPs(ipStr: string): string[] {
  if (!ipStr) return []
  return ipStr.split(',').map(s => s.trim()).filter(Boolean)
}

const form = ref({
  type: 'A',
  name: '',
  content: '',
  proxied: true,
  ttl: 1,
  priority: 10,
})

const zoneOptions = computed(() =>
  zones.value.map((z: any) => ({ label: z.name, value: z.id }))
)

const typeFilterOptions = [
  { label: '全部类型', value: null },
  { label: 'A', value: 'A' },
  { label: 'AAAA', value: 'AAAA' },
  { label: 'CNAME', value: 'CNAME' },
  { label: 'MX', value: 'MX' },
  { label: 'TXT', value: 'TXT' },
  { label: 'NS', value: 'NS' },
  { label: 'SRV', value: 'SRV' },
  { label: 'CAA', value: 'CAA' },
]

const recordTypeOptions = [
  { label: 'A', value: 'A' },
  { label: 'AAAA', value: 'AAAA' },
  { label: 'CNAME', value: 'CNAME' },
  { label: 'MX', value: 'MX' },
  { label: 'TXT', value: 'TXT' },
  { label: 'NS', value: 'NS' },
  { label: 'SRV', value: 'SRV' },
  { label: 'CAA', value: 'CAA' },
]

const ttlOptions = [
  { label: '自动', value: 1 },
  { label: '1 分钟 (60s)', value: 60 },
  { label: '2 分钟 (120s)', value: 120 },
  { label: '5 分钟 (300s)', value: 300 },
  { label: '10 分钟 (600s)', value: 600 },
  { label: '15 分钟 (900s)', value: 900 },
  { label: '30 分钟 (1800s)', value: 1800 },
  { label: '1 小时 (3600s)', value: 3600 },
  { label: '2 小时 (7200s)', value: 7200 },
  { label: '5 小时 (18000s)', value: 18000 },
  { label: '12 小时 (43200s)', value: 43200 },
  { label: '1 天 (86400s)', value: 86400 },
]

const canProxy = computed(() => ['A', 'AAAA', 'CNAME'].includes(form.value.type))

const currentZoneName = computed(() => {
  const zone = zones.value.find((z: any) => z.id === selectedZone.value)
  return zone ? zone.name : ''
})

const fullName = computed(() => {
  if (!form.value.name || form.value.name === '@') return currentZoneName.value || ''
  return form.value.name
})

const contentLabel = computed(() => {
  const map: Record<string, string> = {
    A: 'IPv4 地址',
    AAAA: 'IPv6 地址',
    CNAME: '目标域名',
    MX: '邮件服务器',
    TXT: '记录值',
    NS: '名称服务器',
    SRV: '目标',
    CAA: '值',
  }
  return map[form.value.type] || '内容'
})

const contentPlaceholder = computed(() => {
  const map: Record<string, string> = {
    A: '192.0.2.1',
    AAAA: '2001:db8::1',
    CNAME: 'example.com',
    MX: 'mail.example.com',
    TXT: 'v=spf1 ...',
    NS: 'ns1.example.com',
    SRV: 'srv.example.com',
    CAA: '0 issue "letsencrypt.org"',
  }
  return map[form.value.type] || ''
})

const localIPOptions = computed(() => {
  const isAAAA = form.value.type === 'AAAA'
  const options: any[] = []
  const localList = isAAAA ? localIPs.value.ipv6 : localIPs.value.ipv4
  for (const ip of localList) options.push({ label: `本机 ${ip}`, value: ip })
  for (const n of nodes.value) {
    if (!isAAAA) {
      for (const ip of splitIPs(n.public_ipv4)) options.push({ label: `${n.hostname} 公网 ${ip}`, value: ip })
      for (const ip of splitIPs(n.local_ipv4)) options.push({ label: `${n.hostname} 本地 ${ip}`, value: ip })
    } else {
      for (const ip of splitIPs(n.public_ipv6)) options.push({ label: `${n.hostname} 公网v6 ${ip}`, value: ip })
      for (const ip of splitIPs(n.local_ipv6)) options.push({ label: `${n.hostname} 本地v6 ${ip}`, value: ip })
    }
  }
  return options
})

function renderIPOption({ node }: { node: any }) {
  return h('div', { style: 'white-space: normal; word-break: break-all; line-height: 1.4; font-size: 12px' }, [node])
}

function handleIPSelect(val: string) {
  form.value.content = val
  ipPopover.value = false
  ipSelectValue.value = null
}

const filteredRecords = computed(() => {
  let result = records.value
  if (searchText.value) {
    const q = searchText.value.toLowerCase()
    result = result.filter(r =>
      r.name.toLowerCase().includes(q) ||
      r.content.toLowerCase().includes(q) ||
      r.type.toLowerCase().includes(q)
    )
  }
  if (typeFilter.value) {
    result = result.filter(r => r.type === typeFilter.value)
  }
  return result
})

function formatTTL(ttl: number): string {
  if (ttl === 1) return '自动'
  if (ttl < 60) return ttl + 's'
  if (ttl < 3600) return Math.floor(ttl / 60) + ' 分钟'
  if (ttl < 86400) return Math.floor(ttl / 3600) + ' 小时'
  return Math.floor(ttl / 86400) + ' 天'
}

function typeColor(type: string): string {
  const map: Record<string, string> = {
    A: 'success', AAAA: 'success', CNAME: 'info',
    MX: 'warning', TXT: 'default', NS: 'error',
    SRV: 'info', CAA: 'default',
  }
  return map[type] || 'default'
}

const columns = [
  {
    title: '名称',
    key: 'name',
    width: 220,
    render(row: DNSRecord) {
      return h('span', { style: 'font-weight: 500' }, row.name)
    },
  },
  {
    title: '类型',
    key: 'type',
    width: 90,
    render(row: DNSRecord) {
      return h(NTag, { type: typeColor(row.type) as any, size: 'small', round: true }, { default: () => row.type })
    },
  },
  {
    title: '内容',
    key: 'content',
    render(row: DNSRecord) {
      return h('span', { style: 'color: #555; word-break: break-all' }, row.content)
    },
  },
  {
    title: '代理状态',
    key: 'proxied',
    width: 120,
    render(row: DNSRecord) {
      return h(
        NSwitch,
        {
          value: row.proxied,
          onUpdateValue: (val: boolean) => handleToggleProxy(row, val),
        },
        {
          checked: () => '☁️',
          unchecked: () => '🌐',
        }
      )
    },
  },
  {
    title: 'TTL',
    key: 'ttl',
    width: 90,
    render(row: DNSRecord) {
      return h('span', { style: 'color: #999; font-size: 13px' }, formatTTL(row.ttl))
    },
  },
  {
    title: '操作',
    key: 'actions',
    width: 140,
    render(row: DNSRecord) {
      return h(NSpace, { size: 8 }, {
        default: () => [
          h(NButton, { size: 'small', quaternary: true, onClick: () => openEditModal(row) }, { default: () => '编辑' }),
          h(NPopconfirm, { onPositiveClick: () => handleDelete(row) }, {
            trigger: () => h(NButton, { size: 'small', quaternary: true, type: 'error' }, { default: () => '删除' }),
            default: () => `确定删除 ${row.name} 的 ${row.type} 记录？`,
          }),
        ],
      })
    },
  },
]

async function loadZones() {
  try {
    const data: any = await listZones()
    zones.value = data || []
    if (zones.value.length > 0 && !selectedZone.value) {
      selectedZone.value = zones.value[0].id
      await loadRecords()
    }
  } catch { /* handled by interceptor */ }
}

async function loadRecords() {
  if (!selectedZone.value) return
  loading.value = true
  try {
    const data: any = await listDNSRecords(selectedZone.value)
    records.value = data || []
  } catch {
    records.value = []
  } finally {
    loading.value = false
  }
}

function handleZoneChange() {
  records.value = []
  loadRecords()
}

async function loadLocalIPs() {
  try {
    const data: any = await getLocalIPs()
    localIPs.value = { ipv4: data.ipv4 || [], ipv6: data.ipv6 || [] }
  } catch { /* ignore */ }
}

async function loadNodes() {
  try {
    const data: any = await listNodes()
    nodes.value = Array.isArray(data) ? data : []
  } catch { /* ignore */ }
}

function resetForm() {
  form.value = { type: 'A', name: '', content: '', proxied: true, ttl: 1, priority: 10 }
}

function openAddModal() {
  editingRecord.value = null
  resetForm()
  modalVisible.value = true
  loadLocalIPs()
  loadNodes()
}

function openEditModal(row: DNSRecord) {
  editingRecord.value = row
  const zoneName = currentZoneName.value
  // 去掉 zone 后缀，只保留前缀
  let prefix = row.name
  if (zoneName && row.name.endsWith('.' + zoneName)) {
    prefix = row.name.slice(0, -(zoneName.length + 1))
  } else if (row.name === zoneName) {
    prefix = '@'
  }
  form.value = {
    type: row.type,
    name: prefix,
    content: row.content,
    proxied: row.proxied,
    ttl: row.ttl || 1,
    priority: row.priority ?? 10,
  }
  modalVisible.value = true
  loadLocalIPs()
  loadNodes()
}

async function handleSaveRecord() {
  if (!form.value.name || !form.value.content) {
    window.$message?.warning('请填写名称和内容')
    return
  }
  saving.value = true
  try {
    // 构建完整域名：前缀 + zone 名称
    const zoneName = currentZoneName.value
    let recordName: string
    if (form.value.name === '@' || form.value.name === zoneName) {
      recordName = zoneName
    } else if (form.value.name.includes('.')) {
      // 用户可能输入了完整域名，直接使用
      recordName = form.value.name
    } else {
      recordName = form.value.name + '.' + zoneName
    }

    const isProxied = canProxy.value ? form.value.proxied : false
    const payload: any = {
      type: form.value.type,
      name: recordName,
      content: form.value.content,
      proxied: isProxied,
      ttl: isProxied ? 1 : form.value.ttl, // 代理开启时强制 TTL=1(自动)
    }
    if (form.value.type === 'MX') {
      payload.priority = form.value.priority || 10
    }
    if (editingRecord.value) {
      await updateDNSRecord(selectedZone.value!, editingRecord.value.id, payload)
      window.$message?.success('记录已更新')
    } else {
      await createDNSRecord(selectedZone.value!, payload)
      window.$message?.success('记录已创建')
    }
    modalVisible.value = false
    await loadRecords()
  } finally {
    saving.value = false
  }
}

async function handleToggleProxy(row: DNSRecord, val: boolean) {
  try {
    await updateDNSRecord(selectedZone.value!, row.id, {
      type: row.type,
      name: row.name,
      content: row.content,
      proxied: val,
      ttl: row.ttl,
    })
    row.proxied = val
    window.$message?.success(val ? '已开启代理' : '已关闭代理')
  } catch { /* handled by interceptor */ }
}

async function handleDelete(row: DNSRecord) {
  try {
    await deleteDNSRecord(selectedZone.value!, row.id)
    window.$message?.success('记录已删除')
    await loadRecords()
  } catch { /* handled by interceptor */ }
}

onMounted(loadZones)
</script>
