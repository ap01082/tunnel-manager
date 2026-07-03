<template>
  <div>
    <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 16px">
      <div>
        <h2 style="margin: 0 0 4px 0; font-size: 20px">DNSPod 记录管理</h2>
        <span style="color: #666; font-size: 13px">管理腾讯云 DNSPod 域名解析记录</span>
      </div>
      <n-select
        v-model:value="selectedDomain"
        :options="zoneOptions"
        placeholder="选择域名"
        style="width: 240px"
        @update:value="handleDomainChange"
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
        {{ form.subDomain || '名称' }}.{{ selectedDomain }} 指向 {{ form.value || '目标' }}
      </div>

      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">记录类型</div>
        <n-select v-model:value="form.recordType" :options="recordTypeOptions" />
      </div>

      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">主机记录</div>
        <n-input v-model:value="form.subDomain" placeholder="子域名前缀，如 www；根域名填 @">
          <template #suffix>
            <span style="color: #999; font-size: 13px">.{{ selectedDomain }}</span>
          </template>
        </n-input>
      </div>

      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">记录值</div>
        <n-input v-model:value="form.value" :placeholder="valuePlaceholder">
          <template #suffix>
            <n-popover
              v-if="form.recordType === 'A' || form.recordType === 'AAAA'"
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

      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">线路</div>
        <n-select v-model:value="form.recordLine" :options="lineOptions" />
      </div>

      <div v-if="form.recordType === 'MX'" style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">MX 优先级</div>
        <n-input-number v-model:value="form.mx" :min="1" :max="65535" placeholder="10" style="width: 100%" />
      </div>

      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">TTL</div>
        <n-select v-model:value="form.ttl" :options="ttlOptions" />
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
import {
  dnsPodListZones, dnsPodListRecords, dnsPodCreateRecord,
  dnsPodModifyRecord, dnsPodDeleteRecord, dnsPodToggleRecord, getLocalIPs, listNodes
} from '@/api/client'

interface DNSPodRecord {
  RecordId: number
  Name: string
  Line: string
  LineId: string
  Type: string
  Value: string
  Weight: number | null
  MX: number
  TTL: number
  Status: string
  UpdatedOn: string
}

interface ZoneInfo {
  Domain: string
  DomainId: number
  Status: string
  RecordCountInfo: number
  DNSPodType: string
}

const loading = ref(false)
const saving = ref(false)
const zones = ref<ZoneInfo[]>([])
const selectedDomain = ref<string | null>(null)
const records = ref<DNSPodRecord[]>([])
const searchText = ref('')
const typeFilter = ref<string | null>(null)
const modalVisible = ref(false)
const editingRecord = ref<DNSPodRecord | null>(null)
const localIPs = ref<{ ipv4: string[]; ipv6: string[] }>({ ipv4: [], ipv6: [] })
const nodes = ref<any[]>([])
const ipPopover = ref(false)
const ipSelectValue = ref<string | null>(null)

function splitIPs(ipStr: string): string[] {
  if (!ipStr) return []
  return ipStr.split(',').map(s => s.trim()).filter(Boolean)
}

const form = ref({
  recordType: 'A',
  subDomain: '',
  value: '',
  recordLine: '默认',
  mx: 10,
  ttl: 600,
})

const zoneOptions = computed(() =>
  zones.value.map((z: ZoneInfo) => ({
    label: z.Domain,
    value: z.Domain,
  }))
)

const typeFilterOptions = [
  { label: '全部类型', value: null },
  { label: 'A', value: 'A' }, { label: 'AAAA', value: 'AAAA' },
  { label: 'CNAME', value: 'CNAME' }, { label: 'MX', value: 'MX' },
  { label: 'TXT', value: 'TXT' }, { label: 'NS', value: 'NS' },
  { label: 'SRV', value: 'SRV' }, { label: 'CAA', value: 'CAA' },
]

const recordTypeOptions = [
  { label: 'A', value: 'A' }, { label: 'AAAA', value: 'AAAA' },
  { label: 'CNAME', value: 'CNAME' }, { label: 'MX', value: 'MX' },
  { label: 'TXT', value: 'TXT' }, { label: 'NS', value: 'NS' },
  { label: 'SRV', value: 'SRV' }, { label: 'CAA', value: 'CAA' },
  { label: '显性 URL', value: '显性URL' }, { label: '隐性 URL', value: '隐性URL' },
]

const lineOptions = [
  { label: '默认', value: '默认' },
  { label: '电信', value: '电信' },
  { label: '联通', value: '联通' },
  { label: '移动', value: '移动' },
  { label: '教育网', value: '教育网' },
  { label: '境外', value: '境外' },
  { label: '搜索引擎', value: '搜索引擎' },
]

const ttlOptions = [
  { label: '5 分钟 (300s)', value: 300 },
  { label: '10 分钟 (600s)', value: 600 },
  { label: '15 分钟 (900s)', value: 900 },
  { label: '30 分钟 (1800s)', value: 1800 },
  { label: '1 小时 (3600s)', value: 3600 },
  { label: '2 小时 (7200s)', value: 7200 },
  { label: '12 小时 (43200s)', value: 43200 },
  { label: '1 天 (86400s)', value: 86400 },
]

const valuePlaceholder = computed(() => {
  const map: Record<string, string> = {
    A: '192.0.2.1', AAAA: '2001:db8::1', CNAME: 'example.com',
    MX: 'mail.example.com', TXT: 'v=spf1 ...', NS: 'ns1.example.com',
    SRV: 'srv.example.com', CAA: '0 issue "letsencrypt.org"',
    '显性URL': 'https://example.com', '隐性URL': 'https://example.com',
  }
  return map[form.value.recordType] || ''
})

const localIPOptions = computed(() => {
  const isAAAA = form.value.recordType === 'AAAA'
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
  form.value.value = val
  ipPopover.value = false
  ipSelectValue.value = null
}

const filteredRecords = computed(() => {
  let result = records.value
  if (searchText.value) {
    const q = searchText.value.toLowerCase()
    result = result.filter(r =>
      r.Name.toLowerCase().includes(q) ||
      r.Value.toLowerCase().includes(q) ||
      r.Type.toLowerCase().includes(q) ||
      r.Line.toLowerCase().includes(q)
    )
  }
  if (typeFilter.value) {
    result = result.filter(r => r.Type === typeFilter.value)
  }
  return result
})

function formatTTL(ttl: number): string {
  if (ttl < 60) return ttl + 's'
  if (ttl < 3600) return Math.floor(ttl / 60) + ' 分钟'
  if (ttl < 86400) return Math.floor(ttl / 3600) + ' 小时'
  return Math.floor(ttl / 86400) + ' 天'
}

function typeColor(type: string): string {
  const map: Record<string, string> = {
    A: 'success', AAAA: 'success', CNAME: 'info',
    MX: 'warning', TXT: 'default', NS: 'error',
    SRV: 'info', CAA: 'default', '显性URL': 'info', '隐性URL': 'info',
  }
  return map[type] || 'default'
}

const columns = [
  {
    title: '主机记录', key: 'Name', width: 160,
    render(row: DNSPodRecord) {
      const display = row.Name === '@' || row.Name === '' ? '@' : row.Name
      return h('span', { style: 'font-weight: 500' }, display)
    },
  },
  {
    title: '类型', key: 'Type', width: 100,
    render(row: DNSPodRecord) {
      return h(NTag, { type: typeColor(row.Type) as any, size: 'small', round: true }, { default: () => row.Type })
    },
  },
  {
    title: '记录值', key: 'Value',
    render(row: DNSPodRecord) {
      return h('span', { style: 'color: #555; word-break: break-all' }, row.Value)
    },
  },
  {
    title: '线路', key: 'Line', width: 90,
    render(row: DNSPodRecord) {
      return h('span', { style: 'color: #888; font-size: 13px' }, row.Line)
    },
  },
  {
    title: 'TTL', key: 'TTL', width: 90,
    render(row: DNSPodRecord) {
      return h('span', { style: 'color: #999; font-size: 13px' }, formatTTL(row.TTL))
    },
  },
  {
    title: '状态', key: 'Status', width: 100,
    render(row: DNSPodRecord) {
      return h(
        NSwitch,
        {
          value: row.Status === 'ENABLE',
          onUpdateValue: (val: boolean) => handleToggleStatus(row, val),
        },
        {
          checked: () => '启用',
          unchecked: () => '暂停',
        }
      )
    },
  },
  {
    title: '操作', key: 'actions', width: 140,
    render(row: DNSPodRecord) {
      return h(NSpace, { size: 8 }, {
        default: () => [
          h(NButton, { size: 'small', quaternary: true, onClick: () => openEditModal(row) }, { default: () => '编辑' }),
          h(NPopconfirm, { onPositiveClick: () => handleDelete(row) }, {
            trigger: () => h(NButton, { size: 'small', quaternary: true, type: 'error' }, { default: () => '删除' }),
            default: () => `确定删除 ${row.Name} 的 ${row.Type} 记录？`,
          }),
        ],
      })
    },
  },
]

async function loadZones() {
  try {
    const data: any = await dnsPodListZones()
    zones.value = data || []
    if (zones.value.length > 0 && !selectedDomain.value) {
      selectedDomain.value = zones.value[0].Domain
      await loadRecords()
    }
  } catch { /* interceptor */ }
}

async function loadRecords() {
  if (!selectedDomain.value) return
  loading.value = true
  try {
    const data: any = await dnsPodListRecords(selectedDomain.value)
    records.value = data || []
  } catch {
    records.value = []
  } finally {
    loading.value = false
  }
}

function handleDomainChange() {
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
  form.value = { recordType: 'A', subDomain: '', value: '', recordLine: '默认', mx: 10, ttl: 600 }
}

function openAddModal() {
  editingRecord.value = null
  resetForm()
  modalVisible.value = true
  loadLocalIPs()
  loadNodes()
}

function openEditModal(row: DNSPodRecord) {
  editingRecord.value = row
  form.value = {
    recordType: row.Type,
    subDomain: row.Name,
    value: row.Value,
    recordLine: row.Line || '默认',
    mx: row.MX || 10,
    ttl: row.TTL || 600,
  }
  modalVisible.value = true
  loadLocalIPs()
  loadNodes()
}

async function handleSaveRecord() {
  if (!form.value.subDomain || !form.value.value) {
    window.$message?.warning('请填写主机记录和记录值')
    return
  }
  saving.value = true
  try {
    const payload: any = {
      sub_domain: form.value.subDomain,
      record_type: form.value.recordType,
      record_line: form.value.recordLine,
      value: form.value.value,
      ttl: form.value.ttl,
    }
    if (form.value.recordType === 'MX') {
      payload.mx = form.value.mx || 10
    }

    if (editingRecord.value) {
      await dnsPodModifyRecord(selectedDomain.value!, editingRecord.value.RecordId, payload)
      window.$message?.success('记录已更新')
    } else {
      await dnsPodCreateRecord(selectedDomain.value!, payload)
      window.$message?.success('记录已创建')
    }
    modalVisible.value = false
    await loadRecords()
  } finally {
    saving.value = false
  }
}

async function handleToggleStatus(row: DNSPodRecord, enabled: boolean) {
  try {
    const status = enabled ? 'ENABLE' : 'DISABLE'
    await dnsPodToggleRecord(selectedDomain.value!, row.RecordId, status)
    row.Status = status
    window.$message?.success(enabled ? '已启用' : '已暂停')
  } catch { /* interceptor */ }
}

async function handleDelete(row: DNSPodRecord) {
  try {
    await dnsPodDeleteRecord(selectedDomain.value!, row.RecordId)
    window.$message?.success('记录已删除')
    await loadRecords()
  } catch { /* interceptor */ }
}

onMounted(loadZones)
</script>
