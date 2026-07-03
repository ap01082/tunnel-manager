<template>
  <!-- 桌面端：侧栏布局 -->
  <n-layout v-if="!isMobile" has-sider style="height: 100vh">
    <n-layout-sider
      bordered
      :width="220"
      :collapsed-width="64"
      collapse-mode="width"
      show-trigger
      v-model:collapsed="siderCollapsed"
      :native-scrollbar="false"
      style="height: 100vh"
    >
      <!-- Logo + 名称 -->
      <div :style="siderCollapsed ? 'padding: 16px 0; display: flex; justify-content: center' : 'padding: 16px 16px 12px; display: flex; align-items: center; gap: 10px'">
        <img src="/logo.png" style="width: 36px; height: 36px; border-radius: 8px; flex-shrink: 0" alt="logo" />
        <div v-if="!siderCollapsed">
          <div style="font-size: 15px; font-weight: 600; color: #333; line-height: 1.2">DNS 穿透助手</div>
          <div style="font-size: 11px; color: #999; line-height: 1.4">内网穿透 · CDN 解析</div>
        </div>
      </div>
      <!-- 导航菜单 -->
      <n-menu
        :value="activeKey"
        :options="menuOptions"
        :default-expanded-keys="['tunnel-group', 'dns-group']"
        :collapsed="siderCollapsed"
        :collapsed-width="64"
        :collapsed-icon-size="20"
        @update:value="handleMenuClick"
      />
      <!-- 版权 + 版本号（折叠时隐藏） -->
      <div v-if="!siderCollapsed" style="position: absolute; bottom: 0; left: 0; right: 0; padding: 12px 16px; border-top: 1px solid #e0e0e0; font-size: 11px; color: #bbb; line-height: 1.6">
        <div>v{{ appVersion }}</div>
        <div>© 2026 纪年 . All Rights Reserved.</div>
      </div>
    </n-layout-sider>
    <n-layout>
      <n-layout-header bordered style="height: 56px; display: flex; align-items: center; padding: 0 24px">
        <n-breadcrumb>
          <n-breadcrumb-item>穿透助手</n-breadcrumb-item>
          <n-breadcrumb-item>{{ currentTitle }}</n-breadcrumb-item>
        </n-breadcrumb>
      </n-layout-header>
      <n-layout-content content-style="padding: 24px;" style="height: calc(100vh - 56px); overflow-y: auto">
        <router-view />
      </n-layout-content>
    </n-layout>
  </n-layout>

  <!-- 移动端：顶部导航 + 抽屉菜单 -->
  <n-layout v-else style="height: 100vh">
    <n-layout-header bordered style="height: 48px; display: flex; align-items: center; padding: 0 12px; gap: 8px">
      <n-button quaternary circle size="small" @click="drawerVisible = true">
        <template #icon>
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
            <line x1="3" y1="6" x2="21" y2="6" />
            <line x1="3" y1="12" x2="21" y2="12" />
            <line x1="3" y1="18" x2="21" y2="18" />
          </svg>
        </template>
      </n-button>
      <span style="font-size: 15px; font-weight: 600; color: #333">{{ currentTitle }}</span>
    </n-layout-header>
    <n-layout-content content-style="padding: 12px;" style="height: calc(100vh - 48px); overflow-y: auto">
      <router-view />
    </n-layout-content>
    <n-drawer v-model:show="drawerVisible" :width="260" placement="left">
      <!-- Logo + 名称 -->
      <div style="padding: 16px 16px 12px; display: flex; align-items: center; gap: 10px; border-bottom: 1px solid #e0e0e0">
        <img src="/logo.png" style="width: 36px; height: 36px; border-radius: 8px; flex-shrink: 0" alt="logo" />
        <div>
          <div style="font-size: 15px; font-weight: 600; color: #333; line-height: 1.2">DNS 穿透助手</div>
          <div style="font-size: 11px; color: #999; line-height: 1.4">内网穿透 · CDN 解析</div>
        </div>
      </div>
      <div style="flex: 1; overflow-y: auto">
        <n-menu
          :value="activeKey"
          :options="menuOptions"
          :default-expanded-keys="['tunnel-group', 'dns-group']"
          @update:value="handleMobileMenuClick"
        />
      </div>
      <!-- 版权 -->
      <div style="padding: 12px 16px; border-top: 1px solid #e0e0e0; font-size: 11px; color: #bbb; line-height: 1.6">
        <div>v{{ appVersion }}</div>
        <div>© 2026 纪年 . All Rights Reserved.</div>
      </div>
    </n-drawer>
  </n-layout>
</template>

<script setup lang="ts">
import { computed, h, ref, onMounted, onUnmounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import {
  NLayout, NLayoutSider, NLayoutHeader, NLayoutContent,
  NMenu, NBreadcrumb, NBreadcrumbItem, NDrawer, NButton,
} from 'naive-ui'
import type { MenuOption } from 'naive-ui'

const router = useRouter()
const route = useRoute()
const appVersion = '0.1.43'

// ===== 菜单图标（emoji） =====
function emojiIcon(emoji: string) {
  return () => h('span', { style: 'font-size: 16px; line-height: 1' }, emoji)
}

// ===== 响应式断点 =====
const isMobile = ref(false)
const drawerVisible = ref(false)
const siderCollapsed = ref(false)

function checkMobile() {
  isMobile.value = window.innerWidth < 768
}

onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
})

// 路由变化时自动关闭抽屉
watch(() => route.path, () => {
  drawerVisible.value = false
})

const activeKey = computed(() => {
  const path = route.path
  if (path.startsWith('/tunnels')) return 'cf-tunnel'
  if (path.startsWith('/edgeone')) return 'edgeone'
  if (path.startsWith('/dnspod')) return 'tencent-dns'
  if (path.startsWith('/dns')) return 'cf-dns'
  if (path.startsWith('/nodes')) return 'nodes'
  if (path.startsWith('/auto-update')) return 'auto-update'
  if (path.startsWith('/settings')) return 'settings'
  if (path.startsWith('/logs')) return 'logs'
  return 'dashboard'
})

const currentTitle = computed(() => {
  return (route.meta.title as string) || '首页'
})

const menuOptions: MenuOption[] = [
  { label: '首页', key: 'dashboard', icon: emojiIcon('🏠') },
  {
    label: '穿透管理',
    key: 'tunnel-group',
    icon: emojiIcon('🔀'),
    children: [
      { label: 'Cloudflare Tunnel', key: 'cf-tunnel', icon: emojiIcon('☁️') },
      { label: 'EdgeOne', key: 'edgeone', icon: emojiIcon('🌐') },
    ],
  },
  {
    label: 'DNS 管理',
    key: 'dns-group',
    icon: emojiIcon('🔗'),
    children: [
      { label: 'Cloudflare DNS', key: 'cf-dns', icon: emojiIcon('☁️') },
      { label: '腾讯云DNS', key: 'tencent-dns', icon: emojiIcon('🐧') },
    ],
  },
  { label: '节点管理', key: 'nodes', icon: emojiIcon('🖥️') },
  { label: '自动更新', key: 'auto-update', icon: emojiIcon('🔄') },
  { label: '日志', key: 'logs', icon: emojiIcon('📋') },
  { label: '设置', key: 'settings', icon: emojiIcon('⚙️') },
]

const routeMap: Record<string, string> = {
  'dashboard': '/dashboard',
  'cf-tunnel': '/tunnels',
  'edgeone': '/edgeone',
  'cf-dns': '/dns',
  'tencent-dns': '/dnspod',
  'nodes': '/nodes',
  'auto-update': '/auto-update',
  'logs': '/logs',
  'settings': '/settings',
}

function handleMenuClick(key: string) {
  const path = routeMap[key]
  if (path) {
    router.push(path)
  }
}

function handleMobileMenuClick(key: string) {
  const path = routeMap[key]
  if (path) {
    router.push(path)
    drawerVisible.value = false
  }
}
</script>
