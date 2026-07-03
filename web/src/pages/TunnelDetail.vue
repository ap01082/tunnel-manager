<template>
  <div>
    <n-spin :show="loading">
      <!-- 顶部返回 + 标题 -->
      <div style="display: flex; align-items: center; gap: 12px; margin-bottom: 20px">
        <n-button text @click="$router.push('/tunnels')">← 返回</n-button>
        <h2 style="margin: 0">{{ tunnel?.name || '隧道详情' }}</h2>
        <n-tag v-if="tunnel" :type="statusType(tunnel.status)" size="small" round>{{ statusLabel(tunnel.status) }}</n-tag>
      </div>

      <!-- 标签页 -->
      <n-tabs type="line" v-model:value="activeTab">
        <!-- 概览 Tab -->
        <n-tab-pane name="overview" tab="概览">
          <div style="display: flex; gap: 24px; flex-wrap: wrap">
            <!-- 左侧 -->
            <div style="flex: 1">
              <!-- 指标卡片 -->
              <n-grid :cols="4" :x-gap="12" style="margin-bottom: 24px">
                <n-grid-item>
                  <n-card size="small">
                    <n-statistic label="活动副本" :value="groupedReplicas.length" />
                  </n-card>
                </n-grid-item>
                <n-grid-item>
                  <n-card size="small">
                    <n-statistic label="路由" :value="routes.length" />
                  </n-card>
                </n-grid-item>
                <n-grid-item>
                  <n-card size="small">
                    <n-statistic label="状态" :value="statusLabel(tunnel?.status || '')" />
                  </n-card>
                </n-grid-item>
                <n-grid-item>
                  <n-card size="small">
                    <n-statistic label="运行时间" :value="uptimeDisplay" />
                  </n-card>
                </n-grid-item>
              </n-grid>

              <!-- 副本表格（有副本数据时显示） -->
              <template v-if="groupedReplicas.length > 0">
                <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px">
                  <h3 style="margin: 0">副本</h3>
                  <n-button type="primary" size="small" @click="replicaModalVisible = true">+ 添加副本</n-button>
                </div>
                <n-data-table
                  :columns="connectionColumns"
                  :data="groupedReplicas"
                  :row-key="(row: any) => row.client_id"
                  striped
                  size="small"
                  style="margin-bottom: 24px"
                />
              </template>

              <!-- 活跃隧道但无副本数据时，显示添加副本按钮 -->
              <template v-else-if="tunnel?.status !== 'inactive'">
                <div style="margin-bottom: 24px">
                  <n-button type="primary" size="small" @click="replicaModalVisible = true">+ 添加副本</n-button>
                </div>
              </template>

              <!-- 路由可视化（仅有路由时显示） -->
              <template v-if="routes.length > 0">
                <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px">
                  <h3 style="margin: 0">路由</h3>
                  <n-button size="small" @click="activeTab = 'routes'">查看全部 →</n-button>
                </div>
                <div ref="routeVisRef" style="position: relative; background: #fafafa; background-image: radial-gradient(circle, #e0e0e0 1px, transparent 1px); background-size: 20px 20px; border: 1px solid #e8e8e8; border-radius: 12px; padding: 32px 24px; margin-bottom: 24px; overflow: hidden">
                  <!-- SVG 曲线层 -->
                  <svg v-if="curvePaths.length" style="position: absolute; top: 0; left: 0; width: 100%; height: 100%; pointer-events: none; z-index: 0">
                    <path v-for="(d, i) in curvePaths" :key="'curve-' + i"
                      :d="d" fill="none" stroke="#b0b0b0" stroke-width="1.5" />
                  </svg>

                  <div style="display: flex; align-items: center; position: relative; z-index: 1">
                    <!-- 左侧域名列表 -->
                    <div ref="domainColRef" style="flex: 0 0 auto; display: flex; flex-direction: column; gap: 12px">
                      <div v-for="(r, i) in routes.slice(0, 10)" :key="i"
                        :ref="el => { if (el) domainPillRefs[i] = el as HTMLElement }"
                        style="display: flex; align-items: center; gap: 10px">
                        <span style="display: inline-flex; align-items: center; gap: 6px; background: #e8f4fd; border: 1px solid #b8ddf5; border-radius: 20px; padding: 5px 14px; font-size: 13px">
                          <a :href="'https://' + r.hostname" target="_blank" style="color: #1a73e8; text-decoration: underline; cursor: pointer">{{ r.hostname }}</a>
                        </span>
                        <span style="color: #888; font-size: 12px; white-space: nowrap">已发布的应用程序</span>
                      </div>
                    </div>

                    <!-- 中间弹性空间 -->
                    <div style="flex: 1; min-width: 60px"></div>

                    <!-- 右侧服务节点 -->
                    <div ref="serviceNodeRef" style="flex: 0 0 auto; text-align: center">
                      <div style="display: inline-flex; align-items: center; gap: 6px; background: #fff; border: 2px solid #d0d0d0; border-radius: 24px; padding: 10px 18px; font-weight: 500; font-size: 14px">
                        <span style="font-size: 16px">🖥️</span>
                        {{ tunnel?.name || 'service' }}
                      </div>
                    </div>
                  </div>

                  <!-- 底部添加路由按钮 -->
                  <div style="text-align: center; margin-top: 24px; position: relative; z-index: 1">
                    <n-button type="primary" secondary @click="openAddRoute">+ 添加路由</n-button>
                  </div>
                </div>
              </template>

              <!-- 安装连接器（仅非活动隧道显示） -->
              <n-card v-if="tunnel?.status === 'inactive'" title="安装 cloudflared 连接器" size="small">
                <p style="color: #666; font-size: 13px; margin-bottom: 12px">
                  每个连接器创建 4 个连接到 Cloudflare 网络以实现高可用性。对于大多数配置，我们建议安装在受保护网络中的冗余服务器或 VM 上。
                </p>

                <div style="font-weight: 500; margin-bottom: 8px">选择您的操作系统</div>
                <n-space style="margin-bottom: 16px">
                  <n-button v-for="os in osList" :key="os.value"
                    size="small" :type="selectedOS === os.value ? 'primary' : 'default'"
                    @click="selectedOS = os.value"
                  >{{ os.label }}</n-button>
                </n-space>

                <div v-if="needsArchSelection(selectedOS)" style="font-weight: 500; margin-bottom: 8px">架构</div>
                <n-space v-if="needsArchSelection(selectedOS)" style="margin-bottom: 16px">
                  <n-button v-for="arch in filteredArchList" :key="arch"
                    size="small" :type="selectedArch === arch ? 'primary' : 'default'"
                    @click="selectedArch = arch"
                  >{{ arch }}</n-button>
                </n-space>

                <!-- 安装命令列表 -->
                <div v-for="(cmd, i) in installCommands" :key="i" style="margin-bottom: 12px">
                  <div style="font-size: 13px; margin-bottom: 4px">
                    <span style="color: #333">{{ i + 1 }}. </span>
                    <!-- 链接类型：显示可点击下载链接 -->
                    <template v-if="cmd.isLink">
                      <span style="color: #333">{{ cmd.label.split(' ')[0] }} <a :href="cmd.display" target="_blank" style="color: #1a73e8; text-decoration: underline">{{ cmd.label.split(' ').slice(1).join(' ') }}</a></span>
                    </template>
                    <!-- 纯文本类型：只显示文字 -->
                    <template v-else-if="cmd.isText">
                      <span style="color: #333">{{ cmd.label }}</span>
                    </template>
                    <!-- 命令类型：显示标签 -->
                    <template v-else>
                      <span style="color: #333">{{ cmd.label }}</span>
                    </template>
                  </div>
                  <!-- 命令类型：显示代码框 + 复制按钮 -->
                  <div v-if="!cmd.isLink && !cmd.isText && cmd.display"
                    style="background: #f5f5f5; border: 1px solid #e0e0e0; border-radius: 8px; padding: 10px 14px; font-family: monospace; font-size: 13px; display: flex; align-items: flex-start; justify-content: space-between; gap: 8px; word-break: break-all; white-space: pre-wrap">
                    <code style="flex: 1">{{ cmd.display }}</code>
                    <n-button size="tiny" quaternary style="flex-shrink: 0" @click="copyText(cmd.copy)">📋</n-button>
                  </div>
                </div>
              </n-card>
            </div>

            <!-- 右侧信息面板 -->
            <div style="width: 280px; min-width: 250px; flex-shrink: 0">
              <n-card title="隧道详情" size="small" style="margin-bottom: 12px">
                <n-descriptions :column="1" label-placement="left" size="small">
                  <n-descriptions-item label="名称">
                    <template v-if="!editingName">
                      <span style="display: flex; align-items: center; gap: 6px">
                        {{ tunnel?.name }}
                        <n-button size="tiny" quaternary @click="startEditName" :disabled="!tunnel">
                          <template #icon>✏️</template>
                        </n-button>
                      </span>
                    </template>
                    <template v-else>
                      <span style="display: flex; align-items: center; gap: 4px">
                        <n-input v-model:value="editNameValue" size="tiny" style="width: 120px" @keyup.enter="saveEditName" />
                        <n-button size="tiny" type="primary" @click="saveEditName" :loading="renameSaving">确定</n-button>
                        <n-button size="tiny" @click="editingName = false">取消</n-button>
                      </span>
                    </template>
                  </n-descriptions-item>
                  <n-descriptions-item label="隧道 ID">
                    <code style="font-size: 12px">{{ tunnel?.id }}</code>
                  </n-descriptions-item>
                  <n-descriptions-item label="类型">{{ tunnel?.tun_type || 'cloudflared' }}</n-descriptions-item>
                </n-descriptions>
              </n-card>

              <n-card title="刷新令牌" size="small" style="margin-bottom: 12px">
                <p style="color: #666; font-size: 13px; margin-bottom: 12px">
                  刷新隧道令牌以使当前令牌失效并生成新令牌。这需要使用新令牌更新所有副本实例。
                </p>
                <n-button size="small" secondary @click="rotateModalVisible = true" :loading="rotatingToken">
                  <template #icon>🔄</template>
                  轮换令牌
                </n-button>
              </n-card>

            </div>
          </div>
        </n-tab-pane>

        <!-- 路由 Tab -->
        <n-tab-pane name="routes" tab="路由">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px">
            <div>
              <h3 style="margin: 0">路由</h3>
              <p style="color: #666; font-size: 13px; margin: 4px 0 0">
                配置流量如何通过此隧道路由到您的应用程序和服务
              </p>
            </div>
            <n-button type="primary" @click="openAddRoute">+ 添加路由</n-button>
          </div>

          <!-- 空状态 -->
          <n-empty v-if="routes.length === 0 && !routesLoading" description="未配置路由。添加路由以开始通过此隧道路由流量。" style="padding: 60px 0" />

          <!-- 路由表格 -->
          <n-data-table
            v-else
            :columns="routeColumns"
            :data="routes"
            :loading="routesLoading"
            :row-key="(row: any) => row.index"
            striped
          />
        </n-tab-pane>
      </n-tabs>
    </n-spin>

    <!-- 安装新副本弹窗 -->
    <n-modal v-model:show="replicaModalVisible" preset="card" title="安装新副本" style="max-width: min(560px, 95vw)">
      <p style="color: #666; font-size: 13px; margin-bottom: 16px">
        高可用性内置于 Cloudflare Tunnel 中。通过在额外服务器上运行这些命令来水平扩展，以部署更多副本。
      </p>

      <div style="font-weight: 500; margin-bottom: 8px">选择操作系统</div>
      <n-space style="margin-bottom: 16px">
        <n-button v-for="os in osList" :key="os.value"
          size="small" :type="replicaOS === os.value ? 'primary' : 'default'"
          @click="replicaOS = os.value"
        >{{ os.label }}</n-button>
      </n-space>

      <div v-if="needsArchSelection(replicaOS)" style="font-weight: 500; margin-bottom: 8px">选择架构</div>
      <n-space v-if="needsArchSelection(replicaOS)" style="margin-bottom: 20px">
        <n-button v-for="arch in replicaFilteredArchList" :key="arch"
          size="small" :type="replicaArch === arch ? 'primary' : 'default'"
          @click="replicaArch = arch"
        >{{ arch }}</n-button>
      </n-space>

      <!-- 安装指令 -->
      <div v-for="(cmd, i) in replicaInstallCommands" :key="i" style="margin-bottom: 12px">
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

      <div style="display: flex; justify-content: flex-end; margin-top: 24px; padding-top: 16px; border-top: 1px solid #e0e0e0">
        <n-button @click="replicaModalVisible = false">关闭</n-button>
      </div>
    </n-modal>

    <!-- 添加/编辑路由弹窗 -->
    <n-modal v-model:show="routeModalVisible" preset="card" :title="editingRoute !== null ? '编辑已发布的应用程序' : '添加已发布应用程序'" style="max-width: min(640px, 95vw)">
      <p style="color: #666; font-size: 13px; margin-bottom: 16px">
        通过公共主机名将本地应用程序发布到互联网。DNS 将自动配置。
      </p>

      <n-form :model="routeForm" label-placement="top">
        <div style="font-weight: 500; margin-bottom: 8px">主机名</div>
        <n-grid :cols="12" :x-gap="8">
          <n-grid-item :span="6">
            <n-form-item label="子域（可选）">
              <n-input v-model:value="routeForm.subdomain" placeholder="www" />
            </n-form-item>
          </n-grid-item>
          <n-grid-item :span="6">
            <n-form-item label="域 *">
              <n-select v-model:value="routeForm.domain" :options="zoneOptions" placeholder="选择域" />
            </n-form-item>
          </n-grid-item>
        </n-grid>

        <div v-if="routeForm.subdomain || routeForm.domain"
          style="background: #f9f9f9; border: 1px solid #e0e0e0; border-radius: 6px; padding: 8px 12px; margin-bottom: 16px; font-family: monospace">
          完整主机名：<strong>{{ fullHostname }}</strong>
        </div>

        <n-form-item label="路径（可选）">
          <n-input v-model:value="routeForm.path" placeholder="^/blog" />
        </n-form-item>

        <n-alert type="info" style="margin-bottom: 16px">
          <strong>路径匹配的工作原理</strong><br>
          路径字段使用正则表达式模式。常见示例：<br>
          • 匹配所有路径：留空<br>
          • 匹配路径前缀：^/api<br>
          • 匹配路径中的任何位置：blog
        </n-alert>

        <n-form-item label="服务 URL *">
          <n-input v-model:value="routeForm.service" placeholder="https://localhost:8080" />
        </n-form-item>
      </n-form>

      <div style="display: flex; justify-content: flex-end; gap: 12px; margin-top: 24px; padding-top: 16px; border-top: 1px solid #e0e0e0">
        <n-button @click="routeModalVisible = false">取消</n-button>
        <n-button type="primary" @click="handleSaveRoute" :loading="routeSaving">
          {{ editingRoute !== null ? '保存更改' : '添加路由' }}
        </n-button>
      </div>
    </n-modal>

    <!-- 轮换令牌确认弹窗 -->
    <n-modal v-model:show="rotateModalVisible" preset="card" title="轮换隧道令牌" style="max-width: min(520px, 95vw)">
      <p style="color: #666; font-size: 14px; margin-bottom: 16px">
        刷新隧道令牌以使当前令牌失效并生成新令牌。这将需要使用新令牌更新所有副本实例。
      </p>
      <div style="border: 1px solid #f0c040; border-radius: 8px; padding: 12px 16px; background: #fffbe6; margin-bottom: 24px; font-size: 13px; color: #666">
        所有现有副本都需要使用新令牌进行更新。使用旧令牌的副本将失去连接。
      </div>
      <div style="display: flex; justify-content: flex-end; gap: 12px; padding-top: 16px; border-top: 1px solid #e0e0e0">
        <n-button @click="rotateModalVisible = false">取消</n-button>
        <n-button type="error" @click="handleRotateToken" :loading="rotatingToken">轮换令牌</n-button>
      </div>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, h, nextTick, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NButton, NCard, NTag, NTabs, NTabPane, NGrid, NGridItem,
  NStatistic, NDescriptions, NDescriptionsItem, NDataTable,
  NEmpty, NSpin, NModal, NForm, NFormItem, NInput, NSelect, NAlert,
  NPopconfirm, NSpace,
} from 'naive-ui'
import type { DataTableColumns, SelectOption } from 'naive-ui'
import {
  getTunnel, getTunnelToken, renameTunnel, rotateTunnelToken, listRoutes, createRoute, updateRoute, deleteRoute, listZones,
} from '@/api/client'
import { copyText as clipboardCopy } from '@/utils/clipboard'

const route = useRoute()
const router = useRouter()
const tunnelId = computed(() => route.params.id as string)

const loading = ref(false)
const tunnel = ref<any>(null)
const tunnelToken = ref('')
const maskedToken = computed(() => {
  const t = tunnelToken.value
  return t ? t.slice(0, 8) + '******' + t.slice(-4) : '***'
})

// 编辑名称
const editingName = ref(false)
const editNameValue = ref('')
const renameSaving = ref(false)

function startEditName() {
  editNameValue.value = tunnel.value?.name || ''
  editingName.value = true
}

async function saveEditName() {
  if (!editNameValue.value.trim()) {
    window.$message?.warning('隧道名称不能为空')
    return
  }
  renameSaving.value = true
  try {
    await renameTunnel(tunnelId.value, editNameValue.value.trim())
    tunnel.value.name = editNameValue.value.trim()
    editingName.value = false
    window.$message?.success('隧道已重命名')
  } finally {
    renameSaving.value = false
  }
}

// 轮换令牌
const rotateModalVisible = ref(false)
const rotatingToken = ref(false)

async function handleRotateToken() {
  rotatingToken.value = true
  try {
    const data: any = await rotateTunnelToken(tunnelId.value)
    tunnelToken.value = data.token || ''
    rotateModalVisible.value = false
    window.$message?.success('令牌已轮换')
    // 重新加载隧道信息以刷新令牌显示
    await loadTunnel()
  } finally {
    rotatingToken.value = false
  }
}

const activeTab = ref('overview')
const routes = ref<any[]>([])
const routesLoading = ref(false)
const zones = ref<any[]>([])
const zoneOptions = ref<SelectOption[]>([])

// 路由弹窗
const routeModalVisible = ref(false)
const editingRoute = ref<number | null>(null)
const routeSaving = ref(false)
const routeForm = ref({ subdomain: '', domain: '', path: '', service: '' })

// 安装副本弹窗
const replicaModalVisible = ref(false)
const replicaOS = ref('windows')
const replicaArch = ref('64-bit')

// OS/架构选择（概览区域）
const osList = [
  { label: 'Windows', value: 'windows' },
  { label: 'macOS', value: 'macos' },
  { label: 'Debian', value: 'debian' },
  { label: 'Red Hat', value: 'redhat' },
  { label: 'Docker', value: 'docker' },
]
const archList = ['64-bit', '32-bit', 'arm64', 'arm32']
const selectedOS = ref('windows')
const selectedArch = ref('64-bit')

// Docker/macOS 不需要选架构，Windows 只有 64/32-bit
const needsArchSelection = (os: string) => os !== 'docker' && os !== 'macos'
const filteredArchList = computed(() => {
  if (selectedOS.value === 'windows') return ['64-bit', '32-bit']
  return archList
})
const replicaFilteredArchList = computed(() => {
  if (replicaOS.value === 'windows') return ['64-bit', '32-bit']
  return archList
})

// 运行时间显示
const uptimeDisplay = computed(() => {
  if (!tunnel.value?.connections?.length) return '-'
  // 取最早连接的 opened_at 计算
  const times = tunnel.value.connections.map((c: any) => new Date(c.opened_at).getTime()).filter(Boolean)
  if (!times.length) return '-'
  const oldest = Math.min(...times)
  const diff = Date.now() - oldest
  const days = Math.floor(diff / 86400000)
  if (days > 0) return `${days} 天`
  const hours = Math.floor(diff / 3600000)
  if (hours > 0) return `${hours} 小时`
  return '< 1 小时'
})

// 安装命令生成（共享函数）
function buildInstallCommands(os: string, archLabel: string, masked: string, realToken: string) {
  const archMap: Record<string, string> = { '64-bit': 'amd64', '32-bit': '386', 'arm64': 'arm64', 'arm32': 'arm' }
  const arch = archMap[archLabel] || 'amd64'

  if (os === 'windows') {
    const file = `cloudflared-windows-${arch}.msi`
    const url = `https://github.com/cloudflare/cloudflared/releases/latest/download/${file}`
    return [
      { label: `Download ${file}`, display: url, copy: url, isLink: true },
      { label: 'Run the installer', display: '', copy: '', isText: true },
      { label: 'Open Command Prompt as Administrator', display: '', copy: '', isText: true },
      { label: 'Run the following command:', display: `cloudflared.exe service install ${masked}`, copy: realToken ? `cloudflared.exe service install ${realToken}` : '' },
    ]
  }

  if (os === 'macos') {
    return [
      { label: 'Install cloudflared', display: 'brew install cloudflared &&', copy: 'brew install cloudflared' },
      { label: 'Install as service', display: `sudo cloudflared service install ${masked}`, copy: realToken ? `sudo cloudflared service install ${realToken}` : '' },
      { label: 'Or, run tunnel (manual)', display: `cloudflared tunnel run --token ${masked}`, copy: realToken ? `cloudflared tunnel run --token ${realToken}` : '' },
    ]
  }

  if (os === 'debian') {
    const installCmd = `# Add cloudflare gpg key\nsudo mkdir -p --mode=0755 /usr/share/keyrings\ncurl -fsSL https://pkg.cloudflare.com/cloudflare-main.gpg | sudo tee /usr/share/keyrings/cloudflare-main.gpg >/dev/null\n\n# Add this repo to your apt repositories\necho 'deb [signed-by=/usr/share/keyrings/cloudflare-main.gpg] https://pkg.cloudflare.com/cloudflared any main' | sudo tee /etc/apt/sources.list.d/cloudflared.list\n\n# install cloudflared\nsudo apt-get update && sudo apt-get install cloudflared`
    return [
      { label: 'Install cloudflared', display: installCmd, copy: installCmd },
      { label: 'Install as service', display: `sudo cloudflared service install ${masked}`, copy: realToken ? `sudo cloudflared service install ${realToken}` : '' },
      { label: 'Or, run tunnel (manual)', display: `cloudflared tunnel run --token ${masked}`, copy: realToken ? `cloudflared tunnel run --token ${realToken}` : '' },
    ]
  }

  if (os === 'redhat') {
    const installCmd = `# Add cloudflared.repo to /etc/yum.repos.d/\ncurl -fsSl https://pkg.cloudflare.com/cloudflared-ascii.repo | sudo tee /etc/yum.repos.d/cloudflared.repo\n\n# update repo\nsudo yum update\n\n# install cloudflared\nsudo yum install cloudflared`
    return [
      { label: 'Install cloudflared', display: installCmd, copy: installCmd },
      { label: 'Install as service', display: `sudo cloudflared service install ${masked}`, copy: realToken ? `sudo cloudflared service install ${realToken}` : '' },
      { label: 'Or, run tunnel (manual)', display: `cloudflared tunnel run --token ${masked}`, copy: realToken ? `cloudflared tunnel run --token ${realToken}` : '' },
    ]
  }

  // docker
  const dockerCmd = `docker run cloudflare/cloudflared:latest tunnel --no-autoupdate run --token ${masked}`
  const dockerCmdReal = realToken ? `docker run cloudflare/cloudflared:latest tunnel --no-autoupdate run --token ${realToken}` : ''
  return [
    { label: 'Run tunnel with Docker', display: dockerCmd, copy: dockerCmdReal },
  ]
}

// 安装命令（概览区域）
const installCommands = computed(() => {
  return buildInstallCommands(selectedOS.value, selectedArch.value, maskedToken.value, tunnelToken.value || '')
})

// 副本弹窗安装命令
const replicaInstallCommands = computed(() => {
  return buildInstallCommands(replicaOS.value, replicaArch.value, maskedToken.value, tunnelToken.value || '')
})

// 副本按 client_id 分组
const groupedReplicas = computed(() => {
  if (!tunnel.value?.connections?.length) return []
  const map = new Map<string, any>()
  for (const conn of tunnel.value.connections) {
    const cid = conn.client_id
    if (!map.has(cid)) {
      map.set(cid, {
        client_id: cid,
        origin_ip: conn.origin_ip,
        colos: [] as string[],
        earliest: new Date(conn.opened_at).getTime(),
        version: conn.client_version || '',
        arch: '',
      })
    }
    const entry = map.get(cid)!
    if (conn.colo_name) entry.colos.push(conn.colo_name)
    const t = new Date(conn.opened_at).getTime()
    if (t < entry.earliest) entry.earliest = t
  }
  return Array.from(map.values()).map(r => ({
    ...r,
    colo_display: r.colos.join(', '),
  }))
})

// 副本（连接）表格列
const connectionColumns: DataTableColumns = [
  { title: '副本 ID', key: 'client_id', render: (row: any) => h('code', { style: 'font-size: 12px' }, row.client_id) },
  { title: '源 IP', key: 'origin_ip' },
  { title: '边缘位置', key: 'colo_display' },
  { title: '版本', key: 'version', render: (row: any) => row.version || '-' },
  { title: '架构', key: 'arch', render: (row: any) => row.arch || '-' },
  {
    title: '运行时间', key: 'earliest',
    render: (row: any) => {
      if (!row.earliest) return '-'
      const diff = Date.now() - row.earliest
      const days = Math.floor(diff / 86400000)
      if (days > 0) return `${days} 天`
      const hours = Math.floor(diff / 3600000)
      return hours > 0 ? `${hours} 小时` : '< 1 小时'
    }
  },
]

const fullHostname = computed(() => {
  if (routeForm.value.subdomain && routeForm.value.domain) {
    return `${routeForm.value.subdomain}.${routeForm.value.domain}`
  }
  return routeForm.value.domain || ''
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
    default: return status || '-'
  }
}

const routeColumns: DataTableColumns = [
  {
    title: '目标', key: 'hostname',
    render: (row: any) => h('span', { style: 'display: flex; align-items: center; gap: 6px' }, [
      h('span', {}, row.hostname),
      h(NButton, { size: 'tiny', quaternary: true, onClick: () => openLink(row.hostname) }, { default: () => '🔗' }),
    ]),
  },
  { title: '类型', key: 'type', render: () => h(NTag, { size: 'small', type: 'info', round: true }, { default: () => '已发布的应用程序' }) },
  { title: '服务', key: 'service' },
  { title: '路径', key: 'path', render: (row: any) => row.path || '-' },
  {
    title: '操作', key: 'actions', width: 140,
    render: (row: any) => h(NSpace, { size: 'small' }, {
      default: () => [
        h(NButton, { size: 'small', quaternary: true, type: 'primary', onClick: () => openEditRoute(row) }, { default: () => '编辑' }),
        h(NPopconfirm, {
          onPositiveClick: async () => {
            await deleteRoute(tunnelId.value, row.index)
            window.$message?.success('路由已删除')
            loadRoutes()
          },
        }, {
          trigger: () => h(NButton, { size: 'small', quaternary: true, type: 'error' }, { default: () => '删除' }),
          default: () => '确定要删除此路由吗？',
        }),
      ],
    }),
  },
]

async function loadTunnel() {
  loading.value = true
  try {
    const data: any = await getTunnel(tunnelId.value)
    tunnel.value = data
    // 同时获取 token 用于安装命令
    try {
      const tokenData: any = await getTunnelToken(tunnelId.value)
      tunnelToken.value = tokenData.token || ''
    } catch { /* token 获取失败不阻塞页面 */ }
  } finally {
    loading.value = false
  }
}

async function loadRoutes() {
  routesLoading.value = true
  try {
    const data: any = await listRoutes(tunnelId.value)
    routes.value = Array.isArray(data) ? data : []
    await nextTick()
    computeCurves()
  } catch {
    routes.value = []
  } finally {
    routesLoading.value = false
  }
}

async function loadZones() {
  try {
    const data: any = await listZones()
    zones.value = Array.isArray(data) ? data : []
    zoneOptions.value = zones.value.map((z: any) => ({ label: z.name || z.Name, value: z.name || z.Name }))
  } catch { /* ignore */ }
}

function openAddRoute() {
  editingRoute.value = null
  routeForm.value = { subdomain: '', domain: zoneOptions.value[0]?.value as string || '', path: '', service: '' }
  routeModalVisible.value = true
}

function openEditRoute(row: any) {
  editingRoute.value = row.index
  const parts = (row.hostname || '').split('.')
  if (parts.length >= 3) {
    routeForm.value.subdomain = parts[0]
    routeForm.value.domain = parts.slice(1).join('.')
  } else {
    routeForm.value.subdomain = ''
    routeForm.value.domain = row.hostname || ''
  }
  routeForm.value.path = row.path || ''
  routeForm.value.service = row.service || ''
  routeModalVisible.value = true
}

async function handleSaveRoute() {
  if (!fullHostname.value || !routeForm.value.service) {
    window.$message?.warning('请填写完整主机名和服务 URL')
    return
  }
  routeSaving.value = true
  try {
    const payload = {
      hostname: fullHostname.value,
      path: routeForm.value.path,
      service: routeForm.value.service,
    }
    if (editingRoute.value !== null) {
      await updateRoute(tunnelId.value, editingRoute.value, payload)
      window.$message?.success('路由已更新')
    } else {
      await createRoute(tunnelId.value, payload)
      window.$message?.success('路由已添加')
    }
    routeModalVisible.value = false
    loadRoutes()
  } finally {
    routeSaving.value = false
  }
}

function copyText(text: string) {
  clipboardCopy(text, () => window.$message?.success('已复制'))
}

function openLink(hostname: string) {
  window.open(`https://${hostname}`, '_blank')
}

// 路由可视化 - ref 测量 DOM 位置来画曲线
const routeVisRef = ref<HTMLElement | null>(null)
const domainColRef = ref<HTMLElement | null>(null)
const serviceNodeRef = ref<HTMLElement | null>(null)
const domainPillRefs = ref<HTMLElement[]>([])
const curvePaths = ref<string[]>([])

function computeCurves() {
  const container = routeVisRef.value
  const serviceNode = serviceNodeRef.value
  if (!container || !serviceNode) return

  const containerRect = container.getBoundingClientRect()
  const serviceRect = serviceNode.getBoundingClientRect()

  // 服务节点中心 y（相对于容器）
  const endX = serviceRect.left - containerRect.left
  const endY = serviceRect.top - containerRect.top + serviceRect.height / 2

  const pills = domainPillRefs.value.filter(Boolean)
  const paths: string[] = []
  for (let i = 0; i < pills.length; i++) {
    const pillRect = pills[i].getBoundingClientRect()
    const startX = pillRect.right - containerRect.left
    const startY = pillRect.top - containerRect.top + pillRect.height / 2
    // 贝塞尔：水平出发 → 平滑汇聚到服务节点
    const cp1X = startX + (endX - startX) * 0.5
    const cp2X = startX + (endX - startX) * 0.5
    paths.push(`M ${startX} ${startY} C ${cp1X} ${startY}, ${cp2X} ${endY}, ${endX} ${endY}`)
  }
  curvePaths.value = paths
}

// 切换 OS 时，如果当前架构不在新列表中则重置
watch(selectedOS, (os) => {
  const list = os === 'windows' ? ['64-bit', '32-bit'] : archList
  if (!list.includes(selectedArch.value)) {
    selectedArch.value = '64-bit'
  }
})
watch(replicaOS, (os) => {
  const list = os === 'windows' ? ['64-bit', '32-bit'] : archList
  if (!list.includes(replicaArch.value)) {
    replicaArch.value = '64-bit'
  }
})

onMounted(async () => {
  await Promise.all([loadTunnel(), loadZones()])
  await loadRoutes()
  window.addEventListener('resize', computeCurves)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', computeCurves)
})
</script>
