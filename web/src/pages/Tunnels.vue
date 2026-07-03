<template>
  <div>
    <!-- 顶部操作栏 -->
    <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; flex-wrap: wrap; gap: 12px">
      <div>
        <h2 style="margin: 0; font-size: 24px; font-weight: 600">Tunnels</h2>
        <p style="margin: 4px 0 0; color: #666; font-size: 14px">
          从您的基础设施创建到 Cloudflare 网络的安全出站隧道，无需开放入站端口。
        </p>
      </div>
      <n-button type="primary" @click="$router.push('/tunnels/create')">
        + 创建隧道
      </n-button>
    </div>

    <!-- 搜索 + 筛选 -->
    <n-space style="margin-bottom: 16px" :wrap="true">
      <n-input
        v-model:value="searchText"
        placeholder="按名称前缀搜索隧道..."
        clearable
        style="max-width: 300px; width: 100%"
      />
      <n-select
        v-model:value="statusFilter"
        :options="statusOptions"
        style="width: 150px"
        placeholder="所有状态"
        clearable
      />
      <n-button @click="loadData" :loading="loading">
        <template #icon><span>↻</span></template>
      </n-button>
    </n-space>

    <!-- 隧道表格 -->
    <n-data-table
      :columns="columns"
      :data="filteredTunnels"
      :loading="loading"
      :pagination="pagination"
      :row-key="(row: any) => row.id"
      striped
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, h } from 'vue'
import { useRouter } from 'vue-router'
import {
  NButton, NSpace, NInput, NSelect, NDataTable, NTag, NPopconfirm,
} from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { listTunnels, deleteTunnel } from '@/api/client'

const router = useRouter()
const loading = ref(false)
const tunnels = ref<any[]>([])
const searchText = ref('')
const statusFilter = ref<string | null>(null)

const statusOptions = [
  { label: '健康', value: 'healthy' },
  { label: '离线', value: 'down' },
  { label: '非活动', value: 'inactive' },
]

const pagination = ref({ page: 1, pageSize: 20 })

const filteredTunnels = computed(() => {
  let list = tunnels.value
  if (searchText.value) {
    const q = searchText.value.toLowerCase()
    list = list.filter((t: any) => t.name.toLowerCase().startsWith(q))
  }
  if (statusFilter.value) {
    list = list.filter((t: any) => {
      if (statusFilter.value === 'down') return t.status === 'degraded' || t.status === 'down'
      return t.status === statusFilter.value
    })
  }
  return list
})

function statusType(status: string): 'success' | 'warning' | 'default' {
  if (status === 'healthy') return 'success'
  if (status === 'degraded' || status === 'down') return 'warning'
  return 'default'
}

function statusLabel(status: string): string {
  switch (status) {
    case 'healthy': return '健康'
    case 'degraded':
    case 'down': return '离线'
    case 'inactive': return '非活动'
    default: return status
  }
}

const columns: DataTableColumns = [
  {
    title: '名称',
    key: 'name',
    render(row: any) {
      return h(NButton, {
        text: true,
        type: 'primary',
        onClick: () => router.push(`/tunnels/${row.id}`),
      }, { default: () => row.name })
    },
  },
  {
    title: 'ID',
    key: 'id',
    width: 280,
    render(row: any) {
      return h('code', { style: 'font-size: 12px; color: #666' }, row.id)
    },
  },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render(row: any) {
      return h(NTag, { type: statusType(row.status), size: 'small', round: true }, { default: () => statusLabel(row.status) })
    },
  },
  {
    title: '副本',
    key: 'connections',
    width: 80,
    render(row: any) {
      if (!row.connections?.length) return h('span', {}, '0')
      const clientIds = new Set(row.connections.map((c: any) => c.client_id))
      return h('span', {}, String(clientIds.size))
    },
  },
  {
    title: '路由',
    key: 'route_count',
    width: 120,
    render(row: any) {
      const count = row.route_count || 0
      if (count > 0) {
        return h(NTag, { size: 'small', round: true, type: 'info' }, { default: () => `${count} 个应用` })
      }
      return h('span', { style: 'color: #999' }, '-')
    },
  },
  {
    title: '创建时间',
    key: 'created_at',
    width: 140,
    render(row: any) {
      if (!row.created_at) return h('span', {}, '-')
      const d = new Date(row.created_at)
      return h('span', {}, `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日`)
    },
  },
  {
    title: '',
    key: 'actions',
    width: 80,
    render(row: any) {
      return h(NPopconfirm, {
        onPositiveClick: async () => {
          await deleteTunnel(row.id)
          window.$message?.success('隧道已删除')
          loadData()
        },
      }, {
        trigger: () => h(NButton, { size: 'small', quaternary: true, type: 'error' }, { default: () => '删除' }),
        default: () => '确定要删除此隧道吗？',
      })
    },
  },
]

async function loadData() {
  loading.value = true
  try {
    const data: any = await listTunnels()
    tunnels.value = Array.isArray(data) ? data : []
  } catch {
    tunnels.value = []
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>
