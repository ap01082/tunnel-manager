import { createRouter, createWebHistory } from 'vue-router'
import AppLayout from '@/components/AppLayout.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      component: AppLayout,
      children: [
        { path: '', redirect: '/dashboard' },
        {
          path: 'dashboard',
          name: 'Dashboard',
          component: () => import('@/pages/Dashboard.vue'),
          meta: { title: '仪表盘' },
        },
        {
          path: 'tunnels',
          name: 'Tunnels',
          component: () => import('@/pages/Tunnels.vue'),
          meta: { title: '隧道列表' },
        },
        {
          path: 'tunnels/create',
          name: 'TunnelCreate',
          component: () => import('@/pages/TunnelCreate.vue'),
          meta: { title: '创建隧道' },
        },
        {
          path: 'tunnels/:id',
          name: 'TunnelDetail',
          component: () => import('@/pages/TunnelDetail.vue'),
          meta: { title: '隧道详情' },
        },
        {
          path: 'dns',
          name: 'DnsManager',
          component: () => import('@/pages/DnsManager.vue'),
          meta: { title: 'DNS 管理' },
        },
        {
          path: 'dnspod',
          name: 'DnsPodManager',
          component: () => import('@/pages/DnsPodManager.vue'),
          meta: { title: 'DNSPod 管理' },
        },
        {
          path: 'edgeone',
          name: 'EdgeOneManager',
          component: () => import('@/pages/EdgeOneManager.vue'),
          meta: { title: 'EdgeOne 管理' },
        },
        {
          path: 'nodes',
          name: 'Nodes',
          component: () => import('@/pages/Nodes.vue'),
          meta: { title: '节点管理' },
        },
        {
          path: 'auto-update',
          name: 'AutoUpdate',
          component: () => import('@/pages/AutoUpdate.vue'),
          meta: { title: '自动更新' },
        },
        {
          path: 'settings',
          name: 'Settings',
          component: () => import('@/pages/Settings.vue'),
          meta: { title: '设置' },
        },
        {
          path: 'logs',
          name: 'Logs',
          component: () => import('@/pages/Logs.vue'),
          meta: { title: '日志' },
        },
      ],
    },
  ],
})

router.beforeEach((to) => {
  document.title = (to.meta.title as string) || '穿透助手'
})

export default router
