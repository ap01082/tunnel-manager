<template>
  <div>
    <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 16px">
      <div>
        <h2 style="margin: 0 0 4px 0; font-size: 20px">EdgeOne 站点管理</h2>
        <span style="color: #666; font-size: 13px">管理腾讯云边缘安全加速平台的站点、DNS 记录和加速域名</span>
      </div>
      <n-button @click="loadZones" :loading="loadingZones" size="small">刷新站点</n-button>
    </div>

    <!-- 站点选择器 -->
    <n-grid :cols="4" :x-gap="12" style="margin-bottom: 16px">
      <n-grid-item v-for="z in zones" :key="z.ZoneId" @click="selectZone(z)">
        <n-card :bordered="true" size="small"
          :style="{ cursor: 'pointer', borderColor: selectedZone?.ZoneId === z.ZoneId ? '#1a73e8' : '#e0e0e0', background: selectedZone?.ZoneId === z.ZoneId ? '#f0f7ff' : '#fff' }">
          <div style="font-weight: 600; font-size: 15px; margin-bottom: 4px">{{ z.ZoneName }}</div>
          <div style="display: flex; gap: 8px; align-items: center; font-size: 12px; color: #888">
            <n-tag :type="z.ActiveStatus === 'online' || z.ActiveStatus === 'active' ? 'success' : z.ActiveStatus === 'offline' || z.ActiveStatus === 'inactive' ? 'error' : 'warning'" size="tiny" round>
              {{ statusLabel(z.ActiveStatus) }}
            </n-tag>
            <span>{{ areaLabel(z.Area) }}</span>
            <span>{{ z.ZoneId === selectedZone?.ZoneId ? accessLabel : (z.Type === 'full' ? 'NS接入' : z.Type === 'dnsPodAccess' ? 'DNSPod托管' : 'CNAME接入') }}</span>
          </div>
        </n-card>
      </n-grid-item>
      <n-grid-item v-if="zones.length === 0 && !loadingZones">
        <n-card size="small" style="text-align: center; color: #999; font-size: 13px">
          暂无站点，请前往腾讯云 EdgeOne 控制台添加
        </n-card>
      </n-grid-item>
    </n-grid>

    <!-- 选中站点后的管理区域 -->
    <template v-if="selectedZone">
      <!-- 站点配置信息区 -->
      <div style="display: flex; align-items: center; gap: 8px; margin-bottom: 12px">
        <span style="color: #666; font-size: 13px">接入方式:</span>
        <n-tag type="info" size="small" round>{{ accessLabel }}</n-tag>
        <n-button text type="primary" size="small" @click="switchType = selectedZone?.Type === 'dnsPodAccess' ? 'dnspod' : (selectedZone?.Type || 'partial'); switchModalVisible = true">切换</n-button>
      </div>

      <!-- NS 接入：站点未激活警告横幅 -->
      <div v-if="accessType === 'ns' && selectedZone?.ActiveStatus !== 'active'"
        style="background: #fff7e6; border: 1px solid #ffd591; border-radius: 6px; padding: 12px 16px; margin-bottom: 16px; display: flex; align-items: flex-start; gap: 8px">
        <span style="color: #fa8c16; font-size: 16px; line-height: 22px">⚠</span>
        <div style="font-size: 13px; color: #333">
          <span>您的 DNS 服务器还未修改！为正常使用 EdgeOne 服务，请修改站点的 DNS 服务器为：</span>
          <div style="margin-top: 6px; padding-left: 12px">
            <div v-for="ns in (expectedNs.length ? expectedNs : ['ns1.qeodns.com', 'ns2.qeodns.com'])" :key="ns"
              style="margin-bottom: 2px; font-family: monospace; color: #1a73e8">{{ ns }}</div>
          </div>
        </div>
      </div>

      <!-- CNAME 接入：只显示域名管理 -->
      <template v-if="accessType === 'cname'">
        <!-- CNAME 接入指引 -->
        <div v-if="hasCnamePending" style="background: #e6f4ff; border: 1px solid #91caff; border-radius: 6px; padding: 14px 18px; margin-bottom: 12px; font-size: 13px; color: #333; line-height: 2">
          <div style="font-weight: 600; margin-bottom: 4px">接入方式: CNAME</div>
          <div>在开启加速前，您需在域名 DNS 服务商处添加 CNAME 记录，以将流量引流至 EdgeOne 安全加速平台。若未及时检测到您已添加 CNAME 记录，加速域名状态可能显示为"未知"，但不影响加速服务的正常使用。</div>
          <div v-if="cnameGuideDomain" style="margin-top: 6px; display: flex; gap: 24px; align-items: center">
            <span><b>主机记录:</b> <span style="color: #1a73e8; font-family: monospace">{{ cnameGuidePrefix }}</span></span>
            <span><b>记录类型:</b> <span style="color: #1a73e8; font-family: monospace">CNAME</span></span>
            <span><b>记录值:</b> <span style="color: #1a73e8; font-family: monospace">{{ cnameGuideDomain.Cname }}</span>
              <n-button text type="primary" size="tiny" @click="copyText(cnameGuideDomain.Cname)" style="margin-left: 4px">复制</n-button>
            </span>
          </div>
        </div>

        <!-- 工具栏 -->
        <div style="display: flex; align-items: center; gap: 12px; margin-bottom: 12px">
          <n-button type="primary" size="small" @click="openDomainAddModal">添加域名</n-button>
          <div style="flex: 1" />
          <n-input v-model:value="domainSearch" placeholder="输入加速域名/源站类型/CNAME" style="max-width: 320px" clearable size="small" />
          <n-button @click="loadAccelDomains" :loading="loadingDomains" size="small">刷新</n-button>
        </div>
        <n-data-table :columns="domainColumns" :data="filteredDomains" :loading="loadingDomains" :pagination="{ pageSize: 10 }" striped />
      </template>

      <!-- NS 接入 / DNSPod 托管：显示 Tab -->
      <n-tabs v-else v-model:value="activeTab" type="line" style="margin-bottom: 16px">
        <!-- DNSPod 模式：域名配置 Tab 在前 -->
        <template v-if="accessType === 'dnspod'">
          <n-tab-pane name="domains" tab="域名配置">
            <div style="display: flex; align-items: center; gap: 12px; margin-bottom: 12px">
              <n-button type="primary" size="small" @click="openDomainAddModal">添加域名</n-button>
              <div style="flex: 1" />
              <n-input v-model:value="domainSearch" placeholder="输入加速域名/源站类型/CNAME" style="max-width: 320px" clearable size="small" />
              <n-button @click="loadAccelDomains" :loading="loadingDomains" size="small">刷新</n-button>
            </div>
            <n-data-table :columns="domainColumns" :data="filteredDomains" :loading="loadingDomains" :pagination="{ pageSize: 10 }" striped />
          </n-tab-pane>
          <n-tab-pane name="dns" tab="DNS 记录">
            <div style="background: #e6f4ff; border: 1px solid #91caff; border-radius: 6px; padding: 12px 16px; margin-bottom: 12px; font-size: 13px; color: #333; line-height: 1.8">
              <div style="margin-bottom: 4px">• 添加 DNS 记录至域名，可将 DNS 记录添加至域名解析中。</div>
              <div>• 添加加速域名后，EdgeOne 会自动生成该域名的 CNAME 记录，您可使用该 CNAME 记录来控制该域名是否将流量引流到 EdgeOne 进行加速。</div>
            </div>
            <div style="display: flex; align-items: center; gap: 12px; margin-bottom: 12px">
              <n-button type="primary" size="small" @click="openDnsAddModal">添加记录</n-button>
              <div style="flex: 1" />
              <n-input v-model:value="dnsSearch" placeholder="搜索 DNS 记录..." style="max-width: 240px" clearable size="small" />
              <n-button @click="loadDnsRecords" :loading="loadingDns" size="small">刷新</n-button>
            </div>
            <n-data-table :columns="dnsColumns" :data="filteredDnsRecords" :loading="loadingDns" :pagination="{ pageSize: 20 }" striped />
          </n-tab-pane>
        </template>
        <!-- NS 接入模式：DNS 记录在前 -->
        <template v-else>
          <n-tab-pane name="dns" tab="DNS 记录">
            <div style="background: #e6f4ff; border: 1px solid #91caff; border-radius: 6px; padding: 12px 16px; margin-bottom: 12px; font-size: 13px; color: #333; line-height: 1.8">
              <div style="margin-bottom: 4px">• 添加 DNS 记录后，可将 A/AAAA/CNAME 记录快速添加为加速域名，才能接入 EdgeOne 安全加速。</div>
              <div>• 添加加速域名后，EdgeOne 会自动生成该域名的 CNAME 记录，您可使用该 CNAME 记录来控制该域名是否将流量引流到 EdgeOne 进行加速。</div>
            </div>
            <div style="display: flex; align-items: center; gap: 12px; margin-bottom: 12px">
              <n-button type="primary" size="small" @click="openDnsAddModal">添加记录</n-button>
              <div style="flex: 1" />
              <n-input v-model:value="dnsSearch" placeholder="搜索 DNS 记录..." style="max-width: 240px" clearable size="small" />
              <n-button @click="loadDnsRecords" :loading="loadingDns" size="small">刷新</n-button>
            </div>
            <n-data-table :columns="dnsColumns" :data="filteredDnsRecords" :loading="loadingDns" :pagination="{ pageSize: 20 }" striped />
          </n-tab-pane>
          <n-tab-pane name="domains" tab="加速域名">
            <div style="display: flex; align-items: center; gap: 12px; margin-bottom: 12px">
              <n-button type="primary" size="small" @click="openDomainAddModal">添加域名</n-button>
              <div style="flex: 1" />
              <n-input v-model:value="domainSearch" placeholder="搜索加速域名..." style="max-width: 240px" clearable size="small" />
              <n-button @click="loadAccelDomains" :loading="loadingDomains" size="small">刷新</n-button>
            </div>
            <n-data-table :columns="domainColumns" :data="filteredDomains" :loading="loadingDomains" :pagination="{ pageSize: 20 }" striped />
          </n-tab-pane>
        </template>
      </n-tabs>
    </template>

    <!-- DNS 记录添加弹窗 -->
    <n-modal v-model:show="dnsModalVisible" preset="card" title="添加 DNS 记录" style="max-width: min(480px, 95vw)">
      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">记录类型</div>
        <n-select v-model:value="dnsForm.type" :options="dnsRecordTypeOptions" />
      </div>
      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">名称</div>
        <n-input v-model:value="dnsForm.name" placeholder="如 @、www、*">
          <template #suffix>
            <span style="color: #999; font-size: 13px">.{{ selectedZone?.ZoneName }}</span>
          </template>
        </n-input>
      </div>
      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">记录值</div>
        <n-input v-model:value="dnsForm.content" :placeholder="dnsValuePlaceholder">
          <template #suffix>
            <n-popover v-if="dnsForm.type === 'A' || dnsForm.type === 'AAAA'" v-model:show="dnsIPPopover" trigger="click" placement="bottom-end" style="width: 380px">
              <template #trigger>
                <n-button quaternary size="tiny" style="font-size: 12px; color: #1a73e8; padding: 0 4px">IP选择</n-button>
              </template>
              <n-select v-model:value="dnsIPSelectValue" :options="localIPOptions" :render-option="renderIPOption" :to="false" size="small" @update:value="handleDnsIPSelect" />
            </n-popover>
          </template>
        </n-input>
      </div>
      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">TTL</div>
        <n-select v-model:value="dnsForm.ttl" :options="ttlOptions" />
      </div>
      <div style="display: flex; gap: 12px; margin-top: 24px; padding-top: 16px; border-top: 1px solid #e0e0e0">
        <n-button type="primary" @click="handleDnsSave" :loading="savingDns">保存</n-button>
        <n-button @click="dnsModalVisible = false">取消</n-button>
      </div>
    </n-modal>

    <!-- DNS 记录编辑弹窗 -->
    <n-modal v-model:show="dnsEditModalVisible" preset="card" title="编辑 DNS 记录" style="max-width: min(480px, 95vw)">
      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">记录类型</div>
        <n-tag size="small">{{ dnsEditForm.type }}</n-tag>
      </div>
      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">名称</div>
        <div style="font-size: 14px; color: #333; padding: 6px 0">{{ dnsEditForm.name }}<span style="color: #999">.{{ selectedZone?.ZoneName }}</span></div>
      </div>
      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">记录值</div>
        <div style="font-size: 14px; color: #333; padding: 6px 0; word-break: break-all">{{ dnsEditForm.content }}</div>
      </div>
      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">权重</div>
        <n-input-number v-model:value="dnsEditForm.weight" :min="0" :max="100" size="small" style="width: 140px">
          <template #suffix>
            <span style="color: #999; font-size: 12px">0-100</span>
          </template>
        </n-input-number>
      </div>
      <div style="margin-bottom: 14px">
        <div style="font-size: 13px; color: #333; margin-bottom: 4px">TTL</div>
        <n-select v-model:value="dnsEditForm.ttl" :options="ttlOptions" />
      </div>
      <div style="display: flex; gap: 12px; margin-top: 24px; padding-top: 16px; border-top: 1px solid #e0e0e0">
        <n-button type="primary" @click="handleDnsEditSave" :loading="savingDns">保存</n-button>
        <n-button @click="dnsEditModalVisible = false">取消</n-button>
      </div>
    </n-modal>

    <!-- 加速域名添加弹窗 -->
    <n-modal v-model:show="domainModalVisible" preset="card" title="添加加速域名" style="max-width: min(560px, 95vw)">
      <!-- 域名配置 -->
      <div style="margin-bottom: 20px">
        <div style="font-weight: 600; font-size: 15px; margin-bottom: 12px; padding-bottom: 8px; border-bottom: 1px solid #e8e8e8">域名配置</div>
        <div style="display: flex; align-items: center; margin-bottom: 14px">
          <div style="width: 100px; color: #666; font-size: 13px; flex-shrink: 0">加速域名</div>
          <div style="flex: 1">
            <n-input v-model:value="domainForm.name" placeholder="如 www、cdn、api">
              <template #suffix>
                <span style="color: #999; font-size: 13px">.{{ selectedZone?.ZoneName }}</span>
              </template>
            </n-input>
          </div>
        </div>
        <div style="display: flex; align-items: center">
          <div style="width: 100px; color: #666; font-size: 13px; flex-shrink: 0">IPv6 访问</div>
          <div style="flex: 1">
            <n-select v-model:value="domainForm.ipv6Status" :options="ipv6AddOptions" style="max-width: 220px" />
          </div>
        </div>
      </div>

      <!-- 回源配置 -->
      <div style="margin-bottom: 20px">
        <div style="font-weight: 600; font-size: 15px; margin-bottom: 12px; padding-bottom: 8px; border-bottom: 1px solid #e8e8e8">回源配置</div>
        <div style="display: flex; align-items: center; margin-bottom: 14px">
          <div style="width: 100px; color: #666; font-size: 13px; flex-shrink: 0">源站配置</div>
          <div style="flex: 1; display: flex; gap: 8px">
            <n-select v-model:value="domainForm.originType" :options="originTypeOptions" style="width: 130px" />
            <n-input v-model:value="domainForm.origin" placeholder="支持 IPv4、IPv6 或域名">
              <template #suffix>
                <n-popover v-model:show="domainIPPopover" trigger="click" placement="bottom-end" style="width: 380px">
                  <template #trigger>
                    <n-button quaternary size="tiny" style="font-size: 12px; color: #1a73e8; padding: 0 4px">IP选择</n-button>
                  </template>
                  <n-select v-model:value="domainIPSelectValue" :options="localIPOptions" :render-option="renderIPOption" :to="false" size="small" @update:value="handleDomainIPSelect" />
                </n-popover>
              </template>
            </n-input>
          </div>
        </div>
        <div style="display: flex; align-items: center; margin-bottom: 14px">
          <div style="width: 100px; color: #666; font-size: 13px; flex-shrink: 0">回源协议</div>
          <div style="flex: 1">
            <n-select v-model:value="domainForm.originProtocol" :options="originProtocolOptions" />
          </div>
        </div>
        <div style="display: flex; align-items: center; margin-bottom: 14px">
          <div style="width: 100px; color: #666; font-size: 13px; flex-shrink: 0">回源端口</div>
          <div style="flex: 1; display: flex; gap: 12px; align-items: center">
            <span style="color: #666; font-size: 13px">HTTP</span>
            <n-input-number v-model:value="domainForm.httpPort" :min="1" :max="65535" size="small" style="width: 100px" />
            <span style="color: #666; font-size: 13px">HTTPS</span>
            <n-input-number v-model:value="domainForm.httpsPort" :min="1" :max="65535" size="small" style="width: 100px" />
          </div>
        </div>
        <div style="display: flex; align-items: center">
          <div style="width: 100px; color: #666; font-size: 13px; flex-shrink: 0">回源 HOST 头</div>
          <div style="flex: 1">
            <n-tag size="small" round>使用加速域名</n-tag>
            <span style="margin-left: 8px; color: #999; font-size: 13px">{{ domainForm.name ? domainForm.name + '.' + selectedZone?.ZoneName : '' }}</span>
          </div>
        </div>
      </div>

      <div style="display: flex; gap: 12px; padding-top: 16px; border-top: 1px solid #e0e0e0">
        <n-button type="primary" @click="handleDomainSave" :loading="savingDomain">保存</n-button>
        <n-button @click="domainModalVisible = false">取消</n-button>
      </div>
    </n-modal>

    <!-- 加速域名编辑弹窗 -->
    <n-modal v-model:show="domainEditModalVisible" preset="card" title="编辑加速域名" style="max-width: min(560px, 95vw)">
      <!-- 域名配置 -->
      <div style="margin-bottom: 20px">
        <div style="font-weight: 600; font-size: 15px; margin-bottom: 12px; padding-bottom: 8px; border-bottom: 1px solid #e8e8e8">域名配置</div>
        <div style="display: flex; margin-bottom: 10px">
          <div style="width: 100px; color: #666; font-size: 13px; flex-shrink: 0">加速域名</div>
          <div style="flex: 1; font-size: 14px; color: #333">{{ domainEditForm.name }}</div>
        </div>
        <div style="display: flex; margin-bottom: 10px">
          <div style="width: 100px; color: #666; font-size: 13px; flex-shrink: 0">CNAME</div>
          <div style="flex: 1">
            <span style="font-size: 14px; color: #333">{{ domainEditForm.cname }}</span>
            <n-button v-if="domainEditForm.cname" text type="primary" size="tiny" @click="copyText(domainEditForm.cname)" style="margin-left: 6px">复制</n-button>
          </div>
        </div>
        <div style="display: flex; align-items: center">
          <div style="width: 100px; color: #666; font-size: 13px; flex-shrink: 0">IPv6 访问</div>
          <div style="flex: 1">
            <n-select v-model:value="domainEditForm.ipv6Status" :options="ipv6Options" style="max-width: 160px" />
          </div>
        </div>
      </div>

      <!-- 回源配置 -->
      <div style="margin-bottom: 20px">
        <div style="font-weight: 600; font-size: 15px; margin-bottom: 12px; padding-bottom: 8px; border-bottom: 1px solid #e8e8e8">回源配置</div>
        <div style="display: flex; align-items: center; margin-bottom: 14px">
          <div style="width: 100px; color: #666; font-size: 13px; flex-shrink: 0">源站配置</div>
          <div style="flex: 1; display: flex; gap: 8px">
            <n-select v-model:value="domainEditForm.originType" :options="originTypeOptions" style="width: 130px" />
            <n-input v-model:value="domainEditForm.origin" placeholder="支持 IPv4、IPv6 或域名">
              <template #suffix>
                <n-popover v-model:show="domainEditIPPopover" trigger="click" placement="bottom-end" style="width: 380px">
                  <template #trigger>
                    <n-button quaternary size="tiny" style="font-size: 12px; color: #1a73e8; padding: 0 4px">IP选择</n-button>
                  </template>
                  <n-select v-model:value="domainEditIPSelectValue" :options="localIPOptions" :render-option="renderIPOption" :to="false" size="small" @update:value="handleDomainEditIPSelect" />
                </n-popover>
              </template>
            </n-input>
          </div>
        </div>
        <div style="display: flex; align-items: center; margin-bottom: 14px">
          <div style="width: 100px; color: #666; font-size: 13px; flex-shrink: 0">回源协议</div>
          <div style="flex: 1">
            <n-select v-model:value="domainEditForm.originProtocol" :options="originProtocolOptions" />
          </div>
        </div>
        <div style="display: flex; align-items: center; margin-bottom: 14px">
          <div style="width: 100px; color: #666; font-size: 13px; flex-shrink: 0">回源端口</div>
          <div style="flex: 1; display: flex; gap: 12px; align-items: center">
            <span style="color: #666; font-size: 13px">HTTP</span>
            <n-input-number v-model:value="domainEditForm.httpPort" :min="1" :max="65535" size="small" style="width: 100px" />
            <span style="color: #666; font-size: 13px">HTTPS</span>
            <n-input-number v-model:value="domainEditForm.httpsPort" :min="1" :max="65535" size="small" style="width: 100px" />
          </div>
        </div>
        <div style="display: flex; align-items: center">
          <div style="width: 100px; color: #666; font-size: 13px; flex-shrink: 0">回源 HOST 头</div>
          <div style="flex: 1">
            <n-tag size="small" round>使用加速域名</n-tag>
            <span style="margin-left: 8px; color: #999; font-size: 13px">{{ domainEditForm.name }}</span>
          </div>
        </div>
      </div>

      <div style="display: flex; gap: 12px; padding-top: 16px; border-top: 1px solid #e0e0e0">
        <n-button type="primary" @click="handleDomainEditSave" :loading="savingDomain">完成</n-button>
        <n-button @click="domainEditModalVisible = false">取消</n-button>
      </div>
    </n-modal>

    <!-- 切换接入模式弹窗 -->
    <n-modal v-model:show="switchModalVisible" preset="card" title="切换接入模式" style="max-width: min(520px, 95vw)">
      <div style="background: #f0f7ff; border: 1px solid #d0e3ff; border-radius: 6px; padding: 10px 14px; margin-bottom: 16px; font-size: 13px; color: #333">
        切换至 NS 接入或 DNSPod 托管接入，均需要前往域名注册商处修改 DNS 服务器才能生效。
      </div>

      <div style="margin-bottom: 16px; border: 1px solid #e0e0e0; border-radius: 6px; padding: 14px; cursor: pointer"
        :style="{ borderColor: switchType === 'partial' ? '#1a73e8' : '#e0e0e0', background: switchType === 'partial' ? '#f8fbff' : '#fff' }"
        @click="switchType = 'partial'">
        <div style="display: flex; align-items: center; gap: 8px; margin-bottom: 6px">
          <input type="radio" :checked="switchType === 'partial'" @click.stop="switchType = 'partial'" />
          <span style="font-weight: 600">CNAME 接入</span>
        </div>
        <div style="color: #666; font-size: 13px; padding-left: 24px">
          您可以继续维持现有 DNS 服务商，可在添加加速域名后，前往 DNS 服务商处添加指定 CNAME 记录来开启 EdgeOne 安全加速服务。
        </div>
      </div>

      <div style="margin-bottom: 16px; border: 1px solid #e0e0e0; border-radius: 6px; padding: 14px; cursor: pointer"
        :style="{ borderColor: switchType === 'dnspod' ? '#1a73e8' : '#e0e0e0', background: switchType === 'dnspod' ? '#f8fbff' : '#fff' }"
        @click="switchType = 'dnspod'">
        <div style="display: flex; align-items: center; gap: 8px; margin-bottom: 6px">
          <input type="radio" :checked="switchType === 'dnspod'" @click.stop="switchType = 'dnspod'" />
          <span style="font-weight: 600">DNSPod 托管接入</span>
        </div>
        <div style="color: #666; font-size: 13px; padding-left: 24px">
          使用 DNSPod 作为 DNS 服务商，可在 EdgeOne 内直接管理 DNS 解析记录，并支持一键快速开启安全加速服务。需先将域名 DNS 服务器修改为 DNSPod。
        </div>
      </div>

      <div style="margin-bottom: 16px; border: 1px solid #e0e0e0; border-radius: 6px; padding: 14px; cursor: pointer"
        :style="{ borderColor: switchType === 'full' ? '#1a73e8' : '#e0e0e0', background: switchType === 'full' ? '#f8fbff' : '#fff' }"
        @click="switchType = 'full'">
        <div style="display: flex; align-items: center; gap: 8px; margin-bottom: 6px">
          <input type="radio" :checked="switchType === 'full'" @click.stop="switchType = 'full'" />
          <span style="font-weight: 600">NS 接入</span>
        </div>
        <div style="color: #666; font-size: 13px; padding-left: 24px">
          支持 DNS 解析记录管理，您可以在 EdgeOne 内管理您的解析记录，并支持一键快速开启安全加速服务。
        </div>
      </div>

      <div style="display: flex; gap: 12px; padding-top: 16px; border-top: 1px solid #e0e0e0">
        <n-button type="primary" @click="handleSwitchAccess" :loading="switching">确定</n-button>
        <n-button @click="switchModalVisible = false">取消</n-button>
      </div>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, h } from 'vue'
import {
  NButton, NTag, NSpace, NPopconfirm, NPopover, NSelect, NInput, NInputNumber,
  NModal, NDataTable, NTabs, NTabPane, NGrid, NGridItem, NCard, NDropdown,
} from 'naive-ui'
import {
  edgeOneListZones, edgeOneListDnsRecords, edgeOneCreateDnsRecord, edgeOneDeleteDnsRecord,
  edgeOneUpdateDnsRecord, edgeOneToggleDnsRecord,
  edgeOneListAccelDomains, edgeOneCreateAccelDomain, edgeOneDeleteAccelDomain, edgeOneAddCname,
  edgeOneSwitchAccess, edgeOneCreateDomainFromDns, edgeOneCheckNameservers, getLocalIPs,
  edgeOneUpdateAccelDomain, edgeOneToggleAccelDomain, listNodes,
} from '@/api/client'
import { copyText as clipboardCopy } from '@/utils/clipboard'

interface EOZone {
  ZoneId: string; ZoneName: string; ActiveStatus: string; Area: string
  Type: string; Status: string; CnameStatus: string; CreatedOn: string; Paused: boolean
}
interface EODnsRecord {
  RecordId: string; Name: string; Type: string; Content: string
  Location: string; TTL: number; Weight: number | null; Status: string
}
interface EODomain {
  DomainId: string; DomainName: string; DomainStatus: string; Cname: string; ZoneId: string
  IPv6Status: string; OriginProtocol: string; CreatedOn: string
  OriginDetail: { OriginType: string; Origin: string } | null
  CnameVerified: boolean; HttpsEnabled: boolean
}

const loadingZones = ref(false)
const loadingDns = ref(false)
const loadingDomains = ref(false)
const savingDns = ref(false)
const savingDomain = ref(false)
const zones = ref<EOZone[]>([])
const selectedZone = ref<EOZone | null>(null)
const activeTab = ref('dns')
const addingCname = ref<string | null>(null)
const addingDomainFromDns = ref<string | null>(null)
const togglingDns = ref<string | null>(null)
const dnsEditModalVisible = ref(false)
const dnsEditForm = ref({ recordId: '', type: 'A', name: '', content: '', ttl: 600, weight: null as number | null })
const switchModalVisible = ref(false)
const switchType = ref('partial')
const switching = ref(false)
const localIPs = ref<{ ipv4: string[]; ipv6: string[] }>({ ipv4: [], ipv6: [] })
const nodes = ref<Array<{ hostname: string; local_ipv4: string; local_ipv6: string; public_ipv4: string; public_ipv6: string }>>([])
const isDNSPod = ref(false) // 当前选中站点是否为 DNSPod 托管
const nsVerified = ref(true) // NS 模式下 NS 记录是否已指向 EdgeOne
const expectedNs = ref<string[]>([]) // EdgeOne 分配的 NS 地址
const domainEditModalVisible = ref(false)
const domainEditForm = ref({ name: '', domainId: '', originType: 'IP_DOMAIN', origin: '', cname: '', originProtocol: 'FOLLOW', ipv6Status: 'follow', cnameVerified: true, httpPort: 80, httpsPort: 443 })
const togglingDomain = ref<string | null>(null)
const cnameGuideDomain = ref<EODomain | null>(null)
const dnsIPPopover = ref(false)
const domainIPPopover = ref(false)
const domainEditIPPopover = ref(false)
const dnsIPSelectValue = ref<string | null>(null)
const domainIPSelectValue = ref<string | null>(null)
const domainEditIPSelectValue = ref<string | null>(null)

// 接入方式判断：full=NS接入, partial+DNSPod=DNSPod托管, partial=DNAME接入
const accessType = computed(() => {
  if (!selectedZone.value) return 'cname'
  if (selectedZone.value.Type === 'full') return 'ns'
  if (selectedZone.value.Type === 'dnsPodAccess' || isDNSPod.value) return 'dnspod'
  return 'cname' // partial = CNAME 接入
})
const accessLabel = computed(() => {
  const m: Record<string, string> = { cname: 'CNAME 接入', ns: 'NS 接入', dnspod: 'DNSPod 托管接入' }
  return m[accessType.value] || accessType.value
})

// DNS
const dnsRecords = ref<EODnsRecord[]>([])
const dnsSearch = ref('')
const dnsTypeFilter = ref<string | null>(null)
const dnsModalVisible = ref(false)
const dnsForm = ref({ type: 'A', name: '', content: '', ttl: 600 })

// Domains
const accelDomains = ref<EODomain[]>([])
const domainSearch = ref('')
const domainModalVisible = ref(false)
const domainForm = ref({ name: '', originType: 'IP_DOMAIN', origin: '', originProtocol: 'FOLLOW', ipv6Status: 'follow', httpPort: 80, httpsPort: 443 })

function statusLabel(s: string) {
  return s === 'online' || s === 'active' ? '已启用' : s === 'offline' || s === 'inactive' ? '已停用' : s === 'pending' ? '待生效' : s || '-'
}
function areaLabel(a: string) {
  if (!a) return '-'
  const m: Record<string, string> = { global: '全球', mainland_china: '中国大陆', overseas: '境外' }
  return m[a] || a
}
function dnsStatusLabel(s: string) {
  return s === 'enable' ? '启用' : s === 'disable' ? '暂停' : s || '-'
}
function domainStatusLabel(s: string) {
  const m: Record<string, string> = {
    online: '已生效', offline: '已停用', deploying: '部署中', process: '部署中',
    cname_pending: '请添加 CNAME', pending_verification: '请添加 CNAME',
    pending: '请添加 CNAME', configuration: '配置中',
  }
  return m[s] || s || '-'
}
function domainStatusType(s: string): 'success' | 'warning' | 'error' | 'info' | 'default' {
  if (s === 'online') return 'success'
  if (s === 'deploying' || s === 'configuration' || s === 'process') return 'warning'
  if (s === 'offline') return 'error'
  if (s === 'cname_pending' || s === 'pending_verification' || s === 'pending') return 'info'
  return 'default'
}
function formatTTL(ttl: number) {
  if (!ttl) return '-'
  if (ttl < 60) return ttl + 's'
  if (ttl < 3600) return Math.floor(ttl / 60) + ' 分钟'
  return Math.floor(ttl / 3600) + ' 小时'
}
function typeColor(type: string): string {
  const map: Record<string, string> = { A: 'success', AAAA: 'success', CNAME: 'info', MX: 'warning', TXT: 'default', NS: 'error', SRV: 'info', CAA: 'default' }
  return map[type] || 'default'
}
function originTypeLabel(t: string) {
  const m: Record<string, string> = { IP: 'IP 地址', DOMAIN: '域名', IP_DOMAIN: 'IP/域名' }
  return m[t] || t || '-'
}

// 检查 DNS 记录是否已经是加速域名
function getAccelDomainForDns(row: EODnsRecord): EODomain | null {
  if (!selectedZone.value) return null
  // EdgeOne DNS 记录的 Name 已经是完整域名（如 bbbb.st26.cn）
  const fullName = (row.Name === '@' || row.Name === '') ? selectedZone.value.ZoneName : row.Name
  return accelDomains.value.find(d => d.DomainName === fullName) || null
}

// 打开 DNS 记录编辑弹窗
function openDnsEditModal(row: EODnsRecord) {
  dnsEditForm.value = {
    recordId: row.RecordId,
    type: row.Type,
    name: row.Name,
    content: row.Content,
    ttl: row.TTL,
    weight: row.Weight ?? null,
  }
  dnsEditModalVisible.value = true
}

async function handleDnsEditSave() {
  savingDns.value = true
  try {
    await edgeOneUpdateDnsRecord(selectedZone.value!.ZoneId, dnsEditForm.value.recordId, {
      name: dnsEditForm.value.name,
      type: dnsEditForm.value.type,
      content: dnsEditForm.value.content,
      ttl: dnsEditForm.value.ttl,
      weight: dnsEditForm.value.weight,
    })
    window.$message?.success('DNS 记录已更新')
    dnsEditModalVisible.value = false
    await loadDnsRecords()
  } finally { savingDns.value = false }
}

async function handleDnsToggle(row: EODnsRecord) {
  const newStatus = row.Status === 'enable' ? 'disable' : 'enable'
  togglingDns.value = row.RecordId
  try {
    await edgeOneToggleDnsRecord(selectedZone.value!.ZoneId, [row.RecordId], newStatus)
    window.$message?.success(newStatus === 'enable' ? '记录已恢复' : '记录已暂停')
    await loadDnsRecords()
  } catch { /* interceptor */ }
  finally { togglingDns.value = null }
}

const dnsTypeFilterOptions = [
  { label: '全部类型', value: null }, { label: 'A', value: 'A' }, { label: 'AAAA', value: 'AAAA' },
  { label: 'CNAME', value: 'CNAME' }, { label: 'MX', value: 'MX' }, { label: 'TXT', value: 'TXT' },
]
const dnsRecordTypeOptions = [
  { label: 'A', value: 'A' }, { label: 'AAAA', value: 'AAAA' }, { label: 'CNAME', value: 'CNAME' },
  { label: 'MX', value: 'MX' }, { label: 'TXT', value: 'TXT' }, { label: 'NS', value: 'NS' },
  { label: 'SRV', value: 'SRV' }, { label: 'CAA', value: 'CAA' },
]
const ttlOptions = [
  { label: '1 分钟', value: 60 }, { label: '5 分钟', value: 300 }, { label: '10 分钟', value: 600 },
  { label: '30 分钟', value: 1800 }, { label: '1 小时', value: 3600 }, { label: '1 天', value: 86400 },
]
const originTypeOptions = [
  { label: 'IP/域名', value: 'IP_DOMAIN' },
]
const originProtocolOptions = [
  { label: '协议跟随', value: 'FOLLOW' }, { label: 'HTTP', value: 'HTTP' }, { label: 'HTTPS', value: 'HTTPS' },
]
const ipv6Options = [
  { label: '开启', value: 'on' }, { label: '关闭', value: 'off' }, { label: '跟随源站', value: 'follow' },
]
const ipv6AddOptions = [
  { label: '遵循站点配置', value: 'follow' },
  { label: '关闭', value: 'off' },
  { label: '开启', value: 'on' },
]

// 辅助：拆分逗号分隔的多 IP
function splitIPs(ipStr: string): string[] {
  if (!ipStr) return []
  return ipStr.split(',').map(s => s.trim()).filter(Boolean)
}

const localIPOptions = computed(() => {
  const isDomainForm = domainModalVisible.value || domainEditModalVisible.value
  const options: any[] = []

  if (isDomainForm) {
    // 域名表单：展示所有 IPv4 + IPv6
    for (const ip of localIPs.value.ipv4) options.push({ label: `本机 ${ip}`, value: ip })
    for (const ip of localIPs.value.ipv6) options.push({ label: `本机 ${ip}`, value: ip })
    for (const n of nodes.value) {
      for (const ip of splitIPs(n.public_ipv4)) options.push({ label: `${n.hostname} 公网 ${ip}`, value: ip })
      for (const ip of splitIPs(n.local_ipv4)) options.push({ label: `${n.hostname} 本地 ${ip}`, value: ip })
      for (const ip of splitIPs(n.public_ipv6)) options.push({ label: `${n.hostname} 公网v6 ${ip}`, value: ip })
      for (const ip of splitIPs(n.local_ipv6)) options.push({ label: `${n.hostname} 本地v6 ${ip}`, value: ip })
    }
  } else {
    // DNS 表单：按记录类型过滤
    const isAAAA = dnsForm.value.type === 'AAAA'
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
  }
  return options
})

function renderIPOption({ node }: { node: any }) {
  return h('div', { style: 'white-space: normal; word-break: break-all; line-height: 1.4; font-size: 12px' }, [node])
}

const dnsValuePlaceholder = computed(() => {
  const map: Record<string, string> = { A: '192.0.2.1', AAAA: '2001:db8::1', CNAME: 'example.com', MX: 'mail.example.com', TXT: 'v=spf1 ...', NS: 'ns1.example.com' }
  return map[dnsForm.value.type] || ''
})

const filteredDnsRecords = computed(() => {
  let r = dnsRecords.value
  if (dnsSearch.value) {
    const q = dnsSearch.value.toLowerCase()
    r = r.filter(x => x.Name.toLowerCase().includes(q) || x.Content.toLowerCase().includes(q))
  }
  if (dnsTypeFilter.value) r = r.filter(x => x.Type === dnsTypeFilter.value)
  return r
})

const filteredDomains = computed(() => {
  let r = accelDomains.value
  if (domainSearch.value) {
    const q = domainSearch.value.toLowerCase()
    r = r.filter(x => x.DomainName.toLowerCase().includes(q) || (x.Cname || '').toLowerCase().includes(q))
  }
  return r
})

const hasCnamePending = computed(() => {
  const pendingStatuses = ['cname_pending', 'pending_verification', 'pending']
  return accelDomains.value.some(d =>
    pendingStatuses.includes(d.DomainStatus) ||
    (d.DomainStatus === 'online' && !d.CnameVerified)
  )
})

const cnameGuidePrefix = computed(() => {
  if (!cnameGuideDomain.value || !selectedZone.value) return ''
  const dn = cnameGuideDomain.value.DomainName
  const zn = selectedZone.value.ZoneName
  if (dn.endsWith('.' + zn)) return dn.slice(0, -(zn.length + 1))
  return dn
})

// ===== DNS 表格列（NS 模式含编辑、暂停、添加为加速域名） =====
const dnsColumns = computed(() => {
  const isDnspod = accessType.value === 'dnspod'
  const cols: any[] = [
    { title: '名称', key: 'Name', width: 200, render: (row: EODnsRecord) => {
      const displayName = row.Name
      const domain = (displayName === '@' || displayName === selectedZone.value?.ZoneName) ? (selectedZone.value?.ZoneName || displayName) : displayName
      return h('div', { style: 'display: flex; align-items: center; gap: 4px' }, [
        h('span', { style: 'font-weight: 500' }, displayName),
        h('a', {
          href: `https://${domain}`,
          target: '_blank',
          rel: 'noopener',
          style: 'display: inline-flex; color: #999; text-decoration: none; cursor: pointer;',
          onClick: (e: Event) => e.stopPropagation(),
        }, [h('svg', { width: '14', height: '14', viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
          h('path', { d: 'M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6' }),
          h('polyline', { points: '15 3 21 3 21 9' }),
          h('line', { x1: '10', y1: '14', x2: '21', y2: '3' }),
        ])])
      ])
    } },
    { title: '类型', key: 'Type', width: 90, render: (row: EODnsRecord) => h(NTag, { type: typeColor(row.Type) as any, size: 'small', round: true }, { default: () => row.Type }) },
  ]
  // DNSPod 模式增加"线路"列
  if (isDnspod) {
    cols.push({ title: '线路', key: 'Line', width: 80, render: () => h('span', { style: 'color: #555' }, '默认') })
  }
  cols.push(
    { title: '记录值', key: 'Content', render: (row: EODnsRecord) => h('span', { style: 'color: #555; word-break: break-all' }, row.Content) },
    { title: 'TTL', key: 'TTL', width: 90, render: (row: EODnsRecord) => h('span', { style: 'color: #999; font-size: 13px' }, formatTTL(row.TTL)) },
    { title: '状态', key: 'Status', width: 80, render: (row: EODnsRecord) => h(NTag, { type: row.Status === 'enable' ? 'success' : 'default', size: 'tiny', round: true }, { default: () => dnsStatusLabel(row.Status) }) },
  )
  // DNSPod 模式增加"备注"列
  if (isDnspod) {
    cols.push({ title: '备注', key: 'Remark', width: 80, render: () => h('span', { style: 'color: #999' }, '-') })
  }

  if (accessType.value === 'ns') {
    cols.push({
      title: '操作', key: 'actions', width: 420,
      render: (row: EODnsRecord) => {
        const accelDomain = getAccelDomainForDns(row)
        const isAccel = !!accelDomain
        const canAddAsDomain = ['A', 'AAAA', 'CNAME'].includes(row.Type) && !isAccel
        return h('div', [
          // 加速域名状态提示
          isAccel
            ? h('div', { style: 'font-size: 12px; color: #52c41a; margin-bottom: 4px' }, [
                '✓ 该域名已由 EdgeOne 提供安全加速服务，在开启 CNAME 加速的情况下，将默认直接解析出 A 记录，不影响您的加速服务。',
              ])
            : null,
          // 操作按钮
          h(NSpace, { size: 4 }, {
            default: () => [
              h(NButton, { size: 'small', quaternary: true, onClick: () => openDnsEditModal(row) }, { default: () => '编辑' }),
              canAddAsDomain
                ? h(NButton, {
                    size: 'small', quaternary: true, type: 'primary',
                    loading: addingDomainFromDns.value === row.RecordId,
                    onClick: () => handleDnsToDomain(row),
                  }, { default: () => '添加为加速域名' })
                : h(NButton, { size: 'small', quaternary: true, disabled: true }, { default: () => '添加为加速域名' }),
              h(NButton, {
                size: 'small', quaternary: true,
                loading: togglingDns.value === row.RecordId,
                onClick: () => handleDnsToggle(row),
              }, { default: () => row.Status === 'enable' ? '暂停' : '启动' }),
              !isAccel
                ? h(NPopconfirm, { onPositiveClick: () => handleDnsDelete(row) }, {
                    trigger: () => h(NButton, { size: 'small', quaternary: true, type: 'error' }, { default: () => '删除' }),
                    default: () => `确定删除 ${row.Name} 的 ${row.Type} 记录？`,
                  })
                : h(NButton, { size: 'small', quaternary: true, type: 'error', disabled: true }, { default: () => '删除' }),
            ]
          }),
        ])
      },
    })
  } else if (accessType.value === 'dnspod') {
    // DNSPod 模式：操作列用文字链接样式，与腾讯云控制台一致
    cols.push({
      title: '操作', key: 'actions', width: 200,
      render: (row: EODnsRecord) => {
        const accelDomain = getAccelDomainForDns(row)
        const isAccel = !!accelDomain
        const canAddAsDomain = ['A', 'AAAA', 'CNAME'].includes(row.Type) && !isAccel
        return h(NSpace, { size: 8 }, {
          default: () => [
            h(NButton, { size: 'small', text: true, type: 'primary', onClick: () => openDnsEditModal(row) }, { default: () => '编辑' }),
            canAddAsDomain
              ? h(NButton, {
                  size: 'small', text: true, type: 'primary',
                  loading: addingDomainFromDns.value === row.RecordId,
                  onClick: () => handleDnsToDomain(row),
                }, { default: () => '添加为加速域名' })
              : null,
            h(NButton, {
              size: 'small', text: true,
              type: row.Status === 'enable' ? 'warning' : 'primary',
              loading: togglingDns.value === row.RecordId,
              onClick: () => handleDnsToggle(row),
            }, { default: () => row.Status === 'enable' ? '暂停' : '启动' }),
            !isAccel
              ? h(NPopconfirm, { onPositiveClick: () => handleDnsDelete(row) }, {
                  trigger: () => h(NButton, { size: 'small', text: true, type: 'error' }, { default: () => '删除' }),
                  default: () => `确定删除 ${row.Name} 的 ${row.Type} 记录？`,
                })
              : null,
          ]
        })
      },
    })
  } else {
    cols.push({
      title: '操作', key: 'actions', width: 200,
      render: (row: EODnsRecord) => h(NSpace, { size: 4 }, {
        default: () => [
          h(NButton, { size: 'small', quaternary: true, onClick: () => openDnsEditModal(row) }, { default: () => '编辑' }),
          h(NButton, {
            size: 'small', quaternary: true,
            loading: togglingDns.value === row.RecordId,
            onClick: () => handleDnsToggle(row),
          }, { default: () => row.Status === 'enable' ? '暂停' : '启动' }),
          h(NPopconfirm, { onPositiveClick: () => handleDnsDelete(row) }, {
            trigger: () => h(NButton, { size: 'small', quaternary: true, type: 'error' }, { default: () => '删除' }),
            default: () => `确定删除 ${row.Name} 的 ${row.Type} 记录？`,
          }),
        ]
      }),
    })
  }
  return cols
})

// ===== 加速域名表格列 =====
const domainColumns = computed(() => {
  const cols: any[] = [
    { title: '加速域名', key: 'DomainName', width: 200, render: (row: EODomain) => h('div', { style: 'display: flex; align-items: center; gap: 4px' }, [
        h('span', { style: 'font-weight: 500' }, row.DomainName),
        h('a', {
          href: `https://${row.DomainName}`,
          target: '_blank',
          rel: 'noopener',
          style: 'display: inline-flex; color: #999; text-decoration: none; cursor: pointer;',
          onClick: (e: Event) => e.stopPropagation(),
        }, [h('svg', { width: '14', height: '14', viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
          h('path', { d: 'M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6' }),
          h('polyline', { points: '15 3 21 3 21 9' }),
          h('line', { x1: '10', y1: '14', x2: '21', y2: '3' }),
        ])])
      ]) },
    {
      title: '状态', key: 'DomainStatus', width: 140,
      render: (row: EODomain) => {
        // NS 接入模式下，NS 未指向 EdgeOne → 显示"请修改NS"
        const isNsUnverified = accessType.value === 'ns' && !nsVerified.value
        // CNAME 接入模式下，CNAME 未配置 → 显示"请添加 CNAME"
        const isCnameUnverified = accessType.value === 'cname' && row.DomainStatus === 'online' && !row.CnameVerified
        // DNSPod 托管模式下，CNAME 未配置 → 显示"请添加 CNAME" + 一键添加按钮
        const isDnspodUnverified = accessType.value === 'dnspod' && row.DomainStatus === 'online' && !row.CnameVerified
        let statusType: string
        let statusText: string
        if (isNsUnverified) {
          statusType = 'error'
          statusText = '请修改NS'
        } else if (isCnameUnverified || isDnspodUnverified) {
          statusType = 'warning'
          statusText = '请添加 CNAME'
        } else {
          statusType = domainStatusType(row.DomainStatus)
          statusText = domainStatusLabel(row.DomainStatus)
        }
        // DNSPod 模式：请添加 CNAME 时显示一键添加按钮
        if (isDnspodUnverified) {
          return h('div', { style: 'display: flex; align-items: center; gap: 8px' }, [
            h(NTag, { type: 'warning', size: 'small', round: true }, { default: () => '请添加 CNAME' }),
            h(NButton, {
              size: 'small', type: 'primary',
              loading: addingCname.value === row.DomainName,
              onClick: () => handleAddCname(row),
            }, { default: () => '一键添加' }),
          ])
        }
        const tag = h(NTag, {
          type: statusType as any,
          size: 'small', round: true,
          style: (isNsUnverified || isCnameUnverified) ? 'cursor: pointer' : '',
        }, { default: () => statusText })
        if (isCnameUnverified) {
          const prefix = row.DomainName.endsWith('.' + (selectedZone.value?.ZoneName || ''))
            ? row.DomainName.slice(0, -(selectedZone.value!.ZoneName.length + 1)) || '@'
            : row.DomainName
          return h(NPopover, { trigger: 'hover', placement: 'bottom', style: 'max-width: 480px' }, {
            trigger: () => tag,
            default: () => h('div', { style: 'font-size: 13px; line-height: 1.8' }, [
              h('div', { style: 'font-weight: 600; margin-bottom: 4px' }, '请添加 CNAME 记录'),
              h('div', { style: 'color: #555; margin-bottom: 8px' }, '请前往域名 DNS 服务商处添加以下 CNAME 记录，将流量引流至 EdgeOne。'),
              h('div', { style: 'display: flex; gap: 16px; flex-wrap: wrap' }, [
                h('span', [h('b', '主机记录: '), h('span', { style: 'color: #1a73e8; font-family: monospace' }, prefix)]),
                h('span', [h('b', '记录类型: '), h('span', { style: 'color: #1a73e8; font-family: monospace' }, 'CNAME')]),
                h('span', [h('b', '记录值: '), h('span', { style: 'color: #1a73e8; font-family: monospace' }, row.Cname || '')]),
              ]),
            ]),
          })
        }
        return tag
      },
    },
    {
      title: 'CNAME', key: 'Cname', width: 240,
      render: (row: EODomain) => {
        return h(NSpace, { size: 4, align: 'center' }, {
          default: () => [
            h('span', { style: 'color: #555; font-size: 13px; word-break: break-all' }, row.Cname || '-'),
            row.Cname ? h(NButton, { size: 'tiny', text: true, type: 'primary', onClick: () => copyText(row.Cname) }, { default: () => '复制' }) : null,
          ],
        })
      },
    },
    { title: '源站类型', key: 'OriginType', width: 100, render: (row: EODomain) => h('span', { style: 'color: #888' }, originTypeLabel(row.OriginDetail?.OriginType || '')) },
    {
      title: '源站配置', key: 'Origin', width: 140,
      render: (row: EODomain) => h('span', { style: 'color: #555' }, row.OriginDetail?.Origin || '-'),
    },
    {
      title: '拓展服务', key: 'ExtService', width: 120,
      render: (row: EODomain) => {
        const tags: any[] = []
        // IPv4 默认都有
        tags.push(h(NTag, { type: 'info', size: 'tiny', round: true, style: 'margin-right: 4px' }, { default: () => 'IPv4' }))
        // IPv6 状态
        if (row.IPv6Status === 'on') {
          tags.push(h(NTag, { type: 'success', size: 'tiny', round: true }, { default: () => 'IPv6' }))
        }
        return h('div', { style: 'display: flex; flex-wrap: wrap; gap: 4px' }, tags)
      },
    },
    {
      title: 'HTTPS 配置', key: 'HTTPS', width: 130,
      render: (row: EODomain) => {
        if (row.HttpsEnabled) {
          return h('div', { style: 'display: flex; align-items: center; gap: 4px' }, [
            h('span', { style: 'color: #52c41a; font-size: 13px' }, '已配置'),
            h(NButton, { size: 'tiny', text: true, type: 'primary', onClick: () => handleHttpsConfig(row) }, { default: () => '管理' }),
          ])
        }
        return h('div', { style: 'display: flex; align-items: center; gap: 4px' }, [
          h('span', { style: 'color: #999; font-size: 13px' }, '未配置'),
          h(NButton, { size: 'tiny', text: true, type: 'primary', onClick: () => handleHttpsConfig(row) }, { default: () => '配置' }),
        ])
      },
    },
  ]

  // 操作列
  cols.push({
    title: '操作', key: 'actions', width: 160,
    render: (row: EODomain) => {
      const isDeploying = row.DomainStatus === 'deploying' || row.DomainStatus === 'configuration' || row.DomainStatus === 'process'
      const isOffline = row.DomainStatus === 'offline'
      return h(NSpace, { size: 8 }, {
        default: () => [
          h(NButton, { size: 'small', text: true, type: 'primary', onClick: () => openDomainEditModal(row) }, { default: () => '编辑' }),
          (isDeploying || isOffline)
            ? h(NPopconfirm, { onPositiveClick: () => handleDomainToggle(row, 'enable') }, {
                trigger: () => h(NButton, {
                  size: 'small', text: true, type: 'primary',
                  loading: togglingDomain.value === row.DomainName,
                }, { default: () => '开启' }),
                default: () => `确定开启加速域名 ${row.DomainName}？`,
              })
            : h(NPopconfirm, { onPositiveClick: () => handleDomainToggle(row, 'disable') }, {
                trigger: () => h(NButton, {
                  size: 'small', text: true, type: 'warning',
                  loading: togglingDomain.value === row.DomainName,
                }, { default: () => '停用' }),
                default: () => `确定停用加速域名 ${row.DomainName}？`,
              }),
          h(NPopconfirm, { onPositiveClick: () => handleDomainDelete(row) }, {
            trigger: () => h(NButton, { size: 'small', text: true, type: 'error' }, { default: () => '删除' }),
            default: () => `确定删除加速域名 ${row.DomainName}？`,
          }),
        ]
      })
    },
  })

  return cols
})

// ===== 方法 =====
async function loadZones() {
  loadingZones.value = true
  try {
    const data: any = await edgeOneListZones()
    zones.value = (data || []).filter((z: EOZone) => z.Type !== 'pages')
    if (zones.value.length > 0 && !selectedZone.value) selectZone(zones.value[0])
  } catch { /* interceptor */ }
  finally { loadingZones.value = false }
}

async function selectZone(z: EOZone) {
  selectedZone.value = z
  isDNSPod.value = false
  nsVerified.value = z.Type !== 'full' // NS 模式默认未验证，显示警告；CNAME 模式不需要验证
  expectedNs.value = []

  if (z.Type === 'full') {
    // NS 接入：检测 NS 是否已指向 EdgeOne
    try {
      const nsData: any = await edgeOneCheckNameservers(z.ZoneId)
      nsVerified.value = !!nsData?.ns_verified
      expectedNs.value = nsData?.expected_ns || []
    } catch {
      nsVerified.value = false
      expectedNs.value = []
    }
    activeTab.value = 'dns'
    loadDnsRecords()
    loadAccelDomains()
  } else if (z.Type === 'dnsPodAccess') {
    // DNSPod 托管接入（API 直接返回此 Type）
    isDNSPod.value = true
    activeTab.value = 'domains'
    loadDnsRecords()
    loadAccelDomains()
  } else {
    // CNAME (partial)：检测是否为 DNSPod 托管
    try {
      const nsData: any = await edgeOneCheckNameservers(z.ZoneId)
      isDNSPod.value = !!nsData?.is_dnspod
    } catch { isDNSPod.value = false }

    if (isDNSPod.value) {
      // DNSPod 托管：显示 DNS 记录 + 加速域名（含一键 CNAME）
      activeTab.value = 'dns'
      loadDnsRecords()
      loadAccelDomains()
    } else {
      // 普通 CNAME 接入：仅显示加速域名管理
      activeTab.value = 'domains'
      loadAccelDomains()
    }
  }
}

async function loadDnsRecords() {
  if (!selectedZone.value) return
  loadingDns.value = true
  try {
    const data: any = await edgeOneListDnsRecords(selectedZone.value.ZoneId)
    dnsRecords.value = data || []
  } catch { dnsRecords.value = [] }
  finally { loadingDns.value = false }
}

async function loadAccelDomains() {
  if (!selectedZone.value) return
  loadingDomains.value = true
  try {
    const data: any = await edgeOneListAccelDomains(selectedZone.value.ZoneId)
    accelDomains.value = data || []
  } catch { accelDomains.value = [] }
  finally { loadingDomains.value = false }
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
    nodes.value = data || []
  } catch { /* ignore */ }
}

function openDnsAddModal() {
  dnsForm.value = { type: 'A', name: '', content: '', ttl: 600 }
  dnsModalVisible.value = true
  loadLocalIPs()
  loadNodes()
}

function handleDnsIPSelect(val: string) {
  dnsForm.value.content = val
  dnsIPPopover.value = false
  dnsIPSelectValue.value = null
}
function handleDomainIPSelect(val: string) {
  domainForm.value.origin = val
  domainIPPopover.value = false
  domainIPSelectValue.value = null
}
function handleDomainEditIPSelect(val: string) {
  domainEditForm.value.origin = val
  domainEditIPPopover.value = false
  domainEditIPSelectValue.value = null
}

async function handleDnsSave() {
  if (!dnsForm.value.name || !dnsForm.value.content) {
    window.$message?.warning('请填写名称和记录值'); return
  }
  savingDns.value = true
  try {
    await edgeOneCreateDnsRecord(selectedZone.value!.ZoneId, dnsForm.value)
    window.$message?.success('DNS 记录已创建')
    dnsModalVisible.value = false
    await loadDnsRecords()
  } finally { savingDns.value = false }
}

async function handleDnsDelete(row: EODnsRecord) {
  try {
    await edgeOneDeleteDnsRecord(selectedZone.value!.ZoneId, row.RecordId)
    window.$message?.success('记录已删除')
    await loadDnsRecords()
  } catch { /* interceptor */ }
}

// 从 DNS 记录快速添加为加速域名（NS 模式）
async function handleDnsToDomain(row: EODnsRecord) {
  addingDomainFromDns.value = row.RecordId
  try {
    await edgeOneCreateDomainFromDns(selectedZone.value!.ZoneId, {
      dns_name: row.Name,
      record_type: row.Type,
      content: row.Content,
    })
    const fullDomain = (row.Name === '@' || row.Name === '') ? selectedZone.value!.ZoneName : row.Name
    window.$message?.success(`已添加为加速域名: ${fullDomain}`)
    await loadAccelDomains()
  } catch { /* interceptor */ }
  finally { addingDomainFromDns.value = null }
}

function openDomainAddModal() {
  domainForm.value = { name: '', originType: 'IP_DOMAIN', origin: '', originProtocol: 'FOLLOW', ipv6Status: 'follow', httpPort: 80, httpsPort: 443 }
  domainModalVisible.value = true
  loadLocalIPs()
  loadNodes()
}

async function handleDomainSave() {
  if (!domainForm.value.name || !domainForm.value.origin) {
    window.$message?.warning('请填写域名和源站地址'); return
  }
  savingDomain.value = true
  try {
    const fullName = domainForm.value.name === '@'
      ? selectedZone.value!.ZoneName
      : domainForm.value.name + '.' + selectedZone.value!.ZoneName
    await edgeOneCreateAccelDomain(selectedZone.value!.ZoneId, {
      domain_name: fullName,
      origin_type: domainForm.value.originType,
      origin: domainForm.value.origin,
      origin_protocol: domainForm.value.originProtocol,
      ipv6_status: domainForm.value.ipv6Status,
      http_origin_port: domainForm.value.httpPort,
      https_origin_port: domainForm.value.httpsPort,
    })
    window.$message?.success('加速域名已创建')
    domainModalVisible.value = false
    await loadAccelDomains()
  } finally { savingDomain.value = false }
}

async function handleDomainDelete(row: EODomain) {
  try {
    await edgeOneDeleteAccelDomain(selectedZone.value!.ZoneId, row.DomainName)
    window.$message?.success('域名已删除')
    await loadAccelDomains()
  } catch { /* interceptor */ }
}

async function handleAddCname(row: EODomain) {
  if (!row.Cname) {
    window.$message?.warning('该域名没有 CNAME 记录可添加'); return
  }
  addingCname.value = row.DomainName
  try {
    await edgeOneAddCname(selectedZone.value!.ZoneId, row.DomainName)
    window.$message?.success(`已添加 CNAME: ${row.DomainName} → ${row.Cname}`)
    await loadAccelDomains()
  } catch { /* interceptor */ }
  finally { addingCname.value = null }
}

function openDomainEditModal(row: EODomain) {
  domainEditForm.value = {
    name: row.DomainName,
    domainId: row.DomainId,
    originType: row.OriginDetail?.OriginType || 'IP_DOMAIN',
    origin: row.OriginDetail?.Origin || '',
    cname: row.Cname || '',
    originProtocol: row.OriginProtocol || 'FOLLOW',
    ipv6Status: row.IPv6Status || 'follow',
    cnameVerified: row.CnameVerified,
    httpPort: (row as any).HttpOriginPort || 80,
    httpsPort: (row as any).HttpsOriginPort || 443,
  }
  domainEditModalVisible.value = true
  loadLocalIPs()
  loadNodes()
}

async function handleDomainEditSave() {
  if (!domainEditForm.value.origin) {
    window.$message?.warning('请填写源站地址'); return
  }
  savingDomain.value = true
  try {
    await edgeOneUpdateAccelDomain(selectedZone.value!.ZoneId, domainEditForm.value.domainId, {
      domain_name: domainEditForm.value.name,
      origin_type: domainEditForm.value.originType,
      origin: domainEditForm.value.origin,
      origin_protocol: domainEditForm.value.originProtocol,
      ipv6_status: domainEditForm.value.ipv6Status,
      http_origin_port: domainEditForm.value.httpPort,
      https_origin_port: domainEditForm.value.httpsPort,
    })
    window.$message?.success('加速域名已更新')
    domainEditModalVisible.value = false
    await loadAccelDomains()
  } finally { savingDomain.value = false }
}

async function handleDomainToggle(row: EODomain, action: 'enable' | 'disable') {
  togglingDomain.value = row.DomainName
  try {
    await edgeOneToggleAccelDomain(selectedZone.value!.ZoneId, row.DomainName, action)
    window.$message?.success(action === 'enable' ? '域名已开启' : '域名已停用')
    await loadAccelDomains()
  } catch { /* interceptor */ }
  finally { togglingDomain.value = null }
}

function handleHttpsConfig(row: EODomain) {
  window.$message?.info('HTTPS 配置功能开发中，请前往腾讯云 EdgeOne 控制台手动配置')
}

async function handleSwitchAccess() {
  if (!selectedZone.value) return
  switching.value = true
  try {
    const zoneId = selectedZone.value.ZoneId
    const apiType = switchType.value === 'dnspod' ? 'partial' : switchType.value
    await edgeOneSwitchAccess(zoneId, apiType)
    switchModalVisible.value = false

    if (switchType.value === 'dnspod') {
      window.$message?.warning('已切换为 CNAME 模式。还需前往域名注册商处将 NS 服务器修改为 DNSPod，修改后系统将自动识别为 DNSPod 托管接入。', { duration: 8000 })
    } else {
      const labelMap: Record<string, string> = { full: 'NS 接入', partial: 'CNAME 接入' }
      window.$message?.success('接入模式已切换为: ' + (labelMap[switchType.value] || switchType.value))
    }

    // 先清空选中，再重新加载，确保 selectZone 被正确触发
    selectedZone.value = null
    await loadZones()
    const updatedZone = zones.value.find(z => z.ZoneId === zoneId)
    if (updatedZone) await selectZone(updatedZone)
  } catch { /* interceptor */ }
  finally { switching.value = false }
}

function copyText(text: string) {
  clipboardCopy(text, () => window.$message?.success('已复制: ' + text))
}

onMounted(() => {
  loadZones()
  loadNodes()
})
</script>
