<template>
  <div>
    <h2 style="margin: 0 0 20px">仪表盘</h2>

    <!-- 本机信息 -->
    <n-grid :cols="isMobile ? 1 : 3" :x-gap="16" style="margin-bottom: 24px">
      <n-grid-item>
        <n-card>
          <n-statistic label="本机名称" :value="networkInfo.hostname || '-'" />
        </n-card>
      </n-grid-item>
      <n-grid-item>
        <n-card>
          <n-statistic label="IPv4 地址数" :value="networkInfo.ipv4.length" />
        </n-card>
      </n-grid-item>
      <n-grid-item>
        <n-card>
          <n-statistic label="IPv6 地址数" :value="networkInfo.ipv6.length" />
        </n-card>
      </n-grid-item>
    </n-grid>

    <!-- IPv4 地址 -->
    <n-card title="IPv4 地址" size="small" style="margin-bottom: 16px">
      <template #header-extra>
        <n-button size="tiny" quaternary @click="copyAll(networkInfo.ipv4, 'IPv4')">复制全部</n-button>
      </template>
      <div v-if="loading" style="color: #999; font-size: 13px">加载中...</div>
      <div v-else-if="networkInfo.ipv4.length === 0" style="color: #999; font-size: 13px">未检测到 IPv4 地址</div>
      <div v-else style="display: flex; flex-direction: column; gap: 8px">
        <div v-for="ip in networkInfo.ipv4" :key="ip"
          style="display: flex; align-items: center; justify-content: space-between; padding: 8px 12px; background: #f9fafb; border-radius: 6px">
          <span style="font-family: 'Cascadia Code', 'Fira Code', Consolas, monospace; font-size: 14px; color: #333">{{ ip }}</span>
          <n-button size="tiny" quaternary @click="copyText(ip)">复制</n-button>
        </div>
      </div>
    </n-card>

    <!-- IPv6 地址 -->
    <n-card title="IPv6 地址" size="small">
      <template #header-extra>
        <n-button size="tiny" quaternary @click="copyAll(networkInfo.ipv6, 'IPv6')">复制全部</n-button>
      </template>
      <div v-if="loading" style="color: #999; font-size: 13px">加载中...</div>
      <div v-else-if="networkInfo.ipv6.length === 0" style="color: #999; font-size: 13px">未检测到 IPv6 地址</div>
      <div v-else style="display: flex; flex-direction: column; gap: 8px">
        <div v-for="ip in networkInfo.ipv6" :key="ip"
          style="display: flex; align-items: center; justify-content: space-between; padding: 8px 12px; background: #f9fafb; border-radius: 6px">
          <span style="font-family: 'Cascadia Code', 'Fira Code', Consolas, monospace; font-size: 14px; color: #333">{{ ip }}</span>
          <n-button size="tiny" quaternary @click="copyText(ip)">复制</n-button>
        </div>
      </div>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { NCard, NGrid, NGridItem, NStatistic, NButton } from 'naive-ui'
import { getLocalIPs } from '@/api/client'
import { copyText as clipboardCopy } from '@/utils/clipboard'

const loading = ref(false)
const isMobile = ref(false)
const networkInfo = ref<{ hostname: string; ipv4: string[]; ipv6: string[] }>({
  hostname: '',
  ipv4: [],
  ipv6: [],
})

async function loadNetworkInfo() {
  loading.value = true
  try {
    const data: any = await getLocalIPs()
    networkInfo.value = {
      hostname: data.hostname || '',
      ipv4: data.ipv4 || [],
      ipv6: data.ipv6 || [],
    }
  } catch { /* handled by interceptor */ }
  finally { loading.value = false }
}

function copyText(text: string) {
  clipboardCopy(text, () => window.$message?.success('已复制: ' + text))
}

function copyAll(list: string[], label: string) {
  if (list.length === 0) return
  clipboardCopy(list.join('\n'), () => window.$message?.success(`已复制全部 ${label} 地址`))
}

function checkMobile() {
  isMobile.value = window.innerWidth < 768
}

onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
  loadNetworkInfo()
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
})
</script>
