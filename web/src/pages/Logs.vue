<template>
  <div>
    <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 16px">
      <h2 style="margin: 0; font-size: 20px">日志</h2>
      <n-space :size="8">
        <n-popconfirm @positive-click="handleClear">
          <template #trigger>
            <n-button size="small" type="error" secondary>清空</n-button>
          </template>
          确认清空所有日志？此操作不可恢复。
        </n-popconfirm>
        <n-button size="small" @click="loadData" :loading="loading">刷新</n-button>
      </n-space>
    </div>
    <n-card size="small">
      <n-data-table
        :columns="columns"
        :data="logs"
        :loading="loading"
        :pagination="{ pageSize: 20 }"
        :row-key="(row: any) => row.id"
        size="small"
        striped
      />
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { NCard, NDataTable, NButton, NTag, NPopconfirm, NSpace } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { listLogs, clearLogs } from '@/api/client'

const loading = ref(false)
const logs = ref<any[]>([])

const levelColor: Record<string, 'success' | 'warning' | 'error' | 'info'> = {
  info: 'info',
  warn: 'warning',
  error: 'error',
}

const columns: DataTableColumns = [
  {
    title: '时间', key: 'created_at', width: 180,
  },
  {
    title: '级别', key: 'level', width: 80,
    render: (row: any) => h(NTag, { size: 'small', type: levelColor[row.level] || 'default' }, { default: () => row.level }),
  },
  { title: '消息', key: 'message' },
  { title: '详情', key: 'detail' },
]

async function loadData() {
  loading.value = true
  try {
    const data: any = await listLogs(100)
    logs.value = data?.items || []
  } catch { logs.value = [] }
  finally { loading.value = false }
}

async function handleClear() {
  try {
    await clearLogs()
    window.$message?.success('日志已清空')
    logs.value = []
  } catch { /* interceptor */ }
}

onMounted(loadData)
</script>
