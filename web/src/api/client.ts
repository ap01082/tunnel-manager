import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 30000,
})

// 响应拦截器
api.interceptors.response.use(
  (res) => {
    if (res.data.code === 0) {
      return res.data.data
    }
    const msg = res.data.message || '未知错误'
    window.$message?.error(msg)
    return Promise.reject(new Error(msg))
  },
  (err) => {
    const msg = err.response?.data?.message || err.message || '网络错误'
    window.$message?.error(msg)
    return Promise.reject(err)
  }
)

export default api

// ===== Settings =====
export const getSettings = () => api.get('/settings')
export const putSettings = (data: {
  api_token?: string; account_id?: string;
  tencent_secret_id?: string; tencent_secret_key?: string;
  node_secret_key?: string;
}) => api.put('/settings', data)

// ===== ZONES =====
export const listZones = () => api.get('/zones')

// ===== DNS RECORDS =====
export const listDNSRecords = (zoneId: string) => api.get(`/dns/${zoneId}`)
export const createDNSRecord = (zoneId: string, data: any) => api.post(`/dns/${zoneId}`, data)
export const updateDNSRecord = (zoneId: string, recordId: string, data: any) => api.put(`/dns/${zoneId}/${recordId}`, data)
export const deleteDNSRecord = (zoneId: string, recordId: string) => api.delete(`/dns/${zoneId}/${recordId}`)

// ===== NETWORK =====
export const getLocalIPs = () => api.get('/network/ips')

// ===== TUNNELS =====
export const listTunnels = () => api.get('/tunnels')
export const createTunnel = (name: string) => api.post('/tunnels', { name })
export const getTunnel = (id: string) => api.get(`/tunnels/${id}`)
export const deleteTunnel = (id: string) => api.delete(`/tunnels/${id}`)
export const getTunnelToken = (id: string) => api.get(`/tunnels/${id}/token`)
export const renameTunnel = (id: string, name: string) => api.patch(`/tunnels/${id}`, { name })
export const rotateTunnelToken = (id: string) => api.post(`/tunnels/${id}/rotate-token`)

// ===== ROUTES =====
export const listRoutes = (tunnelId: string) => api.get(`/tunnels/${tunnelId}/routes`)
export const createRoute = (tunnelId: string, data: { hostname: string; path: string; service: string }) =>
  api.post(`/tunnels/${tunnelId}/routes`, data)
export const updateRoute = (tunnelId: string, index: number, data: { hostname: string; path: string; service: string }) =>
  api.put(`/tunnels/${tunnelId}/routes/${index}`, data)
export const deleteRoute = (tunnelId: string, index: number) => api.delete(`/tunnels/${tunnelId}/routes/${index}`)

// ===== LOGS =====
export const listLogs = (limit = 50, offset = 0) => api.get('/logs', { params: { limit, offset } })
export const clearLogs = () => api.delete('/logs')

// ===== DNSPod =====
export const dnsPodListZones = () => api.get('/dnspod/zones')
export const dnsPodListRecords = (domain: string) => api.get(`/dnspod/records/${domain}`)
export const dnsPodCreateRecord = (domain: string, data: any) => api.post(`/dnspod/records/${domain}`, data)
export const dnsPodModifyRecord = (domain: string, recordId: number, data: any) => api.put(`/dnspod/records/${domain}/${recordId}`, data)
export const dnsPodDeleteRecord = (domain: string, recordId: number) => api.delete(`/dnspod/records/${domain}/${recordId}`)
export const dnsPodToggleRecord = (domain: string, recordId: number, status: string) => api.put(`/dnspod/records/${domain}/${recordId}/status`, { status })

// ===== EdgeOne =====
export const edgeOneListZones = () => api.get('/edgeone/zones')
export const edgeOneListDnsRecords = (zoneId: string) => api.get(`/edgeone/dns/${zoneId}`)
export const edgeOneCreateDnsRecord = (zoneId: string, data: any) => api.post(`/edgeone/dns/${zoneId}`, data)
export const edgeOneDeleteDnsRecord = (zoneId: string, recordId: string) => api.delete(`/edgeone/dns/${zoneId}`, { data: { record_ids: [recordId] } })
export const edgeOneUpdateDnsRecord = (zoneId: string, recordId: string, data: any) => api.put(`/edgeone/dns/${zoneId}/${recordId}`, data)
export const edgeOneToggleDnsRecord = (zoneId: string, recordIds: string[], status: string) => api.put(`/edgeone/dns/${zoneId}/status`, { record_ids: recordIds, status })
export const edgeOneListAccelDomains = (zoneId: string) => api.get(`/edgeone/domains/${zoneId}`)
export const edgeOneCreateAccelDomain = (zoneId: string, data: any) => api.post(`/edgeone/domains/${zoneId}`, data)
export const edgeOneDeleteAccelDomain = (zoneId: string, domainName: string) => api.delete(`/edgeone/domains/${zoneId}`, { data: { domain_names: [domainName] } })
export const edgeOneAddCname = (zoneId: string, domainName: string) => api.post(`/edgeone/cname/${zoneId}`, { domain_name: domainName })
export const edgeOneCheckNameservers = (zoneId: string) => api.get(`/edgeone/nameservers/${zoneId}`)
export const edgeOneCreateDomainFromDns = (zoneId: string, data: { dns_name: string; record_type: string; content: string }) => api.post(`/edgeone/dns-to-domain/${zoneId}`, data)
export const edgeOneSwitchAccess = (zoneId: string, type: string) => api.put(`/edgeone/access/${zoneId}`, { type })
export const edgeOneUpdateAccelDomain = (zoneId: string, domainId: string, data: any) => api.put(`/edgeone/domains/${zoneId}/${domainId}`, data)
export const edgeOneToggleAccelDomain = (zoneId: string, domainName: string, action: string) => api.put(`/edgeone/domains/${zoneId}/toggle`, { domain_name: domainName, action })

// ===== 自动更新 =====
export const getAutoUpdateConfig = () => api.get('/auto-update')
export const listAutoUpdateRecords = (platform?: string) => api.get('/auto-update/records', { params: platform ? { platform } : {} })
export const putAutoUpdateConfig = (data: { enabled: boolean; interval: number; platforms: string[]; records?: any[] }) => api.put('/auto-update', data)
export const runAutoUpdateNow = () => api.post('/auto-update/run')
export const listAutoUpdateHistory = (limit = 50, offset = 0) => api.get('/auto-update/history', { params: { limit, offset } })
export const clearAutoUpdateHistory = () => api.delete('/auto-update/history')

// ===== 节点管理 =====
export const listNodes = () => api.get('/nodes')
export const deleteNode = (id: number) => api.delete(`/nodes/${id}`)
export const updateNode = (id: number, data: { interval: number }) => api.put(`/nodes/${id}`, data)
export const getNodeHistory = (id: number, limit = 50) => api.get(`/nodes/${id}/history`, { params: { limit } })
export const clearNodeHistory = (id: number) => api.delete(`/nodes/${id}/history`)
export const getNodeScript = (os: string) => api.get('/nodes/script', { params: { os } })
