package handler

import (
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"strings"

	"tunnel-manager/internal/database"
	"tunnel-manager/internal/tencentapi"

	"github.com/go-chi/chi/v5"
)

// newEdgeOneClient 从数据库读取凭证，构造 EdgeOne 客户端
func newEdgeOneClient(db *sql.DB) (*tencentapi.Client, error) {
	secretID, _ := database.GetSetting(db, "tencent_secret_id")
	secretKey, _ := database.GetSetting(db, "tencent_secret_key")
	if secretID == "" || secretKey == "" {
		return nil, fmt.Errorf("请先在设置中配置腾讯云 SecretId 和 SecretKey")
	}
	return tencentapi.NewEdgeOneClient(secretID, secretKey), nil
}

// EdgeOneSwitchAccess 切换接入模式（CNAME / NS）
func EdgeOneSwitchAccess(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		var req struct {
			Type string `json:"type"` // partial = CNAME, full = NS
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}
		if req.Type != "partial" && req.Type != "full" {
			writeError(w, "接入模式只能是 partial(CNAME) 或 full(NS)")
			return
		}
		client, err := newEdgeOneClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		if err := client.ModifyZone(zoneID, req.Type); err != nil {
			writeError(w, "切换接入模式失败: "+err.Error())
			return
		}
		modeLabel := "CNAME 接入"
		if req.Type == "full" {
			modeLabel = "NS 接入"
		}
		database.AddLog(db, "info", "EdgeOne 切换接入模式",
			fmt.Sprintf("ZoneId: %s → %s", zoneID, modeLabel))
		writeJSON(w, map[string]interface{}{
			"success": true,
			"type":    req.Type,
		})
	}
}

// EdgeOneListZones 列出 EdgeOne 站点
func EdgeOneListZones(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		client, err := newEdgeOneClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		zones, err := client.DescribeZones()
		if err != nil {
			writeError(w, err.Error())
			return
		}
		writeJSON(w, zones)
	}
}

// EdgeOneListDnsRecords 列出站点 DNS 记录
func EdgeOneListDnsRecords(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		client, err := newEdgeOneClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}

		// 检查站点类型：DNSPod 托管需要走 DNSPod API
		zones, err := client.DescribeZones()
		if err != nil {
			writeError(w, "查询站点失败: "+err.Error())
			return
		}
		var zoneType, zoneName string
		for _, z := range zones {
			if z.ZoneID == zoneID {
				zoneType = z.Type
				zoneName = z.ZoneName
				break
			}
		}

		if zoneType == "dnsPodAccess" {
			// DNSPod 托管：走 DNSPod API 获取记录
			dnsClient, err := newDNSPodClient(db)
			if err != nil {
				writeError(w, err.Error())
				return
			}
			dpRecords, err := dnsClient.DescribeRecordList(zoneName)
			if err != nil {
				writeError(w, "查询 DNSPod 记录失败: "+err.Error())
				return
			}
			// 转换为 EdgeOneDnsRecord 格式
			var records []tencentapi.EdgeOneDnsRecord
			for _, rec := range dpRecords {
				fullName := rec.Name + "." + zoneName
				if rec.Name == "@" || rec.Name == "" {
					fullName = zoneName
				}
				status := "enable"
				if rec.Status == "DISABLE" {
					status = "disable"
				}
				records = append(records, tencentapi.EdgeOneDnsRecord{
					RecordID: fmt.Sprintf("%d", rec.RecordID),
					Name:     fullName,
					Type:     rec.Type,
					Content:  rec.Value,
					Location: rec.Line,
					TTL:      rec.TTL,
					Weight:   rec.Weight,
					Status:   status,
				})
			}
			writeJSON(w, records)
			return
		}

		// NS / CNAME 接入：走 EdgeOne API
		records, err := client.DescribeDnsRecords(zoneID)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		writeJSON(w, records)
	}
}

// EdgeOneCreateDnsRecord 创建 DNS 记录
func EdgeOneCreateDnsRecord(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		var req struct {
			Name     string `json:"name"`
			Type     string `json:"type"`
			Content  string `json:"content"`
			Location string `json:"location"`
			TTL      int    `json:"ttl"`
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}
		client, err := newEdgeOneClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		recordID, err := client.CreateDnsRecord(tencentapi.EdgeOneDnsRecordRequest{
			ZoneID:   zoneID,
			Name:     req.Name,
			Type:     req.Type,
			Content:  req.Content,
			Location: req.Location,
			TTL:      req.TTL,
		})
		if err != nil {
			writeError(w, err.Error())
			return
		}
		database.AddLog(db, "info", "EdgeOne 创建 DNS 记录", fmt.Sprintf("%s %s -> %s", req.Name, req.Type, req.Content))
		writeJSON(w, map[string]string{"record_id": recordID})
	}
}

// EdgeOneDeleteDnsRecords 删除 DNS 记录
func EdgeOneDeleteDnsRecords(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		var req struct {
			RecordIDs []string `json:"record_ids"`
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}
		client, err := newEdgeOneClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		if err := client.DeleteDnsRecords(zoneID, req.RecordIDs); err != nil {
			writeError(w, err.Error())
			return
		}
		database.AddLog(db, "info", "EdgeOne 删除 DNS 记录", fmt.Sprintf("ZoneId: %s, Records: %v", zoneID, req.RecordIDs))
		writeJSON(w, map[string]bool{"deleted": true})
	}
}

// EdgeOneUpdateDnsRecord 编辑 DNS 记录
func EdgeOneUpdateDnsRecord(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		recordID := chi.URLParam(r, "recordID")
		var req struct {
			Name    string `json:"name"`
			Type    string `json:"type"`
			Content string `json:"content"`
			TTL     int    `json:"ttl"`
			Weight  *int   `json:"weight"`
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}
		client, err := newEdgeOneClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		if err := client.ModifyDnsRecord(tencentapi.EdgeOneDnsRecordRequest{
			ZoneID:  zoneID,
			Name:    req.Name,
			Type:    req.Type,
			Content: req.Content,
			TTL:     req.TTL,
			Weight:  req.Weight,
		}, recordID); err != nil {
			writeError(w, "修改 DNS 记录失败: "+err.Error())
			return
		}
		database.AddLog(db, "info", "EdgeOne 修改 DNS 记录",
			fmt.Sprintf("%s %s -> %s", req.Name, req.Type, req.Content))
		writeJSON(w, map[string]bool{"updated": true})
	}
}

// EdgeOneToggleDnsRecord 暂停/恢复 DNS 记录
func EdgeOneToggleDnsRecord(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		var req struct {
			RecordIDs []string `json:"record_ids"`
			Status    string   `json:"status"` // enable / disable
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}
		client, err := newEdgeOneClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		if err := client.ModifyDnsRecordsStatus(zoneID, req.RecordIDs, req.Status); err != nil {
			action := "暂停"
			if req.Status == "enable" {
				action = "恢复"
			}
			writeError(w, action+" DNS 记录失败: "+err.Error())
			return
		}
		action := "暂停"
		if req.Status == "enable" {
			action = "恢复"
		}
		database.AddLog(db, "info", "EdgeOne "+action+" DNS 记录",
			fmt.Sprintf("ZoneId: %s, Records: %v", zoneID, req.RecordIDs))
		writeJSON(w, map[string]bool{"updated": true})
	}
}

// EdgeOneCheckNameservers 检测站点 NS 记录，判断是否为 DNSPod 托管 / NS 是否已指向 EdgeOne
func EdgeOneCheckNameservers(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		client, err := newEdgeOneClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		zones, err := client.DescribeZones()
		if err != nil {
			writeError(w, "查询站点失败: "+err.Error())
			return
		}
		var zoneName string
		var expectedNS []string
		for _, z := range zones {
			if z.ZoneID == zoneID {
				zoneName = z.ZoneName
				expectedNS = z.NameServers
				break
			}
		}
		if zoneName == "" {
			writeError(w, "找不到站点 "+zoneID)
			return
		}

		nss, lookupErr := net.LookupNS(zoneName)
		var nsList []string
		isDNSPod := false
		nsVerified := false
		errMsg := ""
		if lookupErr != nil {
			errMsg = lookupErr.Error()
		}
		for _, ns := range nss {
			host := strings.TrimSuffix(ns.Host, ".")
			nsList = append(nsList, host)
			lower := strings.ToLower(host)
			if strings.Contains(lower, "dnspod") {
				isDNSPod = true
			}
		}

		// 精确比对：实际 NS 是否包含 EdgeOne 分配的所有 NS
		if len(expectedNS) > 0 && len(nsList) > 0 {
			expectedSet := make(map[string]bool)
			for _, e := range expectedNS {
				expectedSet[strings.ToLower(strings.TrimSuffix(e, "."))] = true
			}
			matchCount := 0
			for _, actual := range nsList {
				if expectedSet[strings.ToLower(actual)] {
					matchCount++
				}
			}
			// 至少匹配一个 EdgeOne 分配的 NS 就视为已验证
			nsVerified = matchCount > 0
		}

		writeJSON(w, map[string]interface{}{
			"nameservers":  nsList,
			"expected_ns":  expectedNS,
			"is_dnspod":    isDNSPod,
			"ns_verified":  nsVerified,
			"lookup_error": errMsg,
		})
	}
}

// EdgeOneAddCname 一键添加 CNAME：在 DNSPod 中创建 CNAME 记录指向 EdgeOne CNAME 地址
func EdgeOneAddCname(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		var req struct {
			DomainName string `json:"domain_name"` // 如 aaaa.st26.cn
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}

		// 创建 EdgeOne 客户端，查询站点名和加速域名的 CNAME
		eoClient, err := newEdgeOneClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}

		// 获取站点名
		zones, err := eoClient.DescribeZones()
		if err != nil {
			writeError(w, "查询站点失败: "+err.Error())
			return
		}
		var zoneName string
		for _, z := range zones {
			if z.ZoneID == zoneID {
				zoneName = z.ZoneName
				break
			}
		}
		if zoneName == "" {
			writeError(w, "找不到站点 "+zoneID)
			return
		}

		// 获取加速域名的 CNAME 目标
		domains, err := eoClient.DescribeAccelerationDomains(zoneID)
		if err != nil {
			writeError(w, "查询加速域名失败: "+err.Error())
			return
		}
		var cnameTarget string
		for _, d := range domains {
			if d.DomainName == req.DomainName {
				cnameTarget = d.Cname
				break
			}
		}
		if cnameTarget == "" {
			writeError(w, "找不到加速域名 "+req.DomainName+" 的 CNAME 记录")
			return
		}

		// 计算子域名前缀（如 aaaa.st26.cn → aaaa）
		subDomain := strings.TrimSuffix(req.DomainName, "."+zoneName)
		if subDomain == zoneName {
			subDomain = "@"
		}

		// 创建 DNSPod 客户端，添加 CNAME 记录
		dnsClient, err := newDNSPodClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}

		recordID, err := dnsClient.CreateRecord(tencentapi.RecordRequest{
			Domain:     zoneName,
			SubDomain:  subDomain,
			RecordType: "CNAME",
			RecordLine: "默认",
			Value:      cnameTarget,
		})
		if err != nil {
			writeError(w, "创建 CNAME 记录失败: "+err.Error())
			return
		}

		database.AddLog(db, "info", "EdgeOne 一键添加 CNAME",
			fmt.Sprintf("%s → %s (RecordId: %d)", req.DomainName, cnameTarget, recordID))
		writeJSON(w, map[string]interface{}{
			"created": true,
			"cname":   cnameTarget,
		})
	}
}

// EdgeOneCreateAccelDomainFromDns 从 DNS 记录快速创建加速域名
func EdgeOneCreateAccelDomainFromDns(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		var req struct {
			DnsName    string `json:"dns_name"`    // 主机记录，如 bbbb、aaaa
			RecordType string `json:"record_type"` // A / AAAA / CNAME
			Content    string `json:"content"`     // 记录值，如 12.5.6.44 或 aaaa.st26.cn.eo.dnse1.com
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}

		client, err := newEdgeOneClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}

		// 获取站点名，拼接完整域名
		zones, err := client.DescribeZones()
		if err != nil {
			writeError(w, "查询站点失败: "+err.Error())
			return
		}
		var zoneName string
		for _, z := range zones {
			if z.ZoneID == zoneID {
				zoneName = z.ZoneName
				break
			}
		}
		if zoneName == "" {
			writeError(w, "找不到站点 "+zoneID)
			return
		}

		fullDomain := req.DnsName
		if req.DnsName == "@" || req.DnsName == "" {
			fullDomain = zoneName
		}

		// EdgeOne OriginType 统一用 IP_DOMAIN
		accelReq := tencentapi.AccelDomainRequest{
			ZoneID:     zoneID,
			DomainName: fullDomain,
			OriginInfo: &tencentapi.AccelOriginInfo{
				OriginType: "IP_DOMAIN",
				Origin:     req.Content,
			},
		}
		if err := client.CreateAccelerationDomain(accelReq, nil); err != nil {
			writeError(w, "创建加速域名失败: "+err.Error())
			return
		}
		database.AddLog(db, "info", "EdgeOne 从 DNS 记录创建加速域名",
			fmt.Sprintf("%s (%s) -> %s", fullDomain, req.RecordType, req.Content))
		writeJSON(w, map[string]interface{}{"created": true, "domain": fullDomain})
	}
}

// EdgeOneListAccelDomains 列出加速域名
func EdgeOneListAccelDomains(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		client, err := newEdgeOneClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		domains, err := client.DescribeAccelerationDomains(zoneID)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		writeJSON(w, domains)
	}
}

// EdgeOneListAccelDomainsRaw 列出加速域名（原始 JSON，调试用）
func EdgeOneListAccelDomainsRaw(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		client, err := newEdgeOneClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		raw, err := client.DescribeAccelerationDomainsRaw(zoneID)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(raw)
	}
}

// EdgeOneCreateAccelDomain 创建加速域名
func EdgeOneCreateAccelDomain(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		var req struct {
			DomainName      string `json:"domain_name"`
			OriginType      string `json:"origin_type"`
			Origin          string `json:"origin"`
			OriginProtocol  string `json:"origin_protocol"`
			IPv6Status      string `json:"ipv6_status"`
			HttpOriginPort  int    `json:"http_origin_port"`
			HttpsOriginPort int    `json:"https_origin_port"`
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}
		client, err := newEdgeOneClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}

		accelReq := tencentapi.AccelDomainRequest{
			ZoneID:     zoneID,
			DomainName: req.DomainName,
		}
		if req.Origin != "" {
			originType := req.OriginType
			if originType == "IP" || originType == "DOMAIN" || originType == "" {
				originType = "IP_DOMAIN"
			}
			accelReq.OriginInfo = &tencentapi.AccelOriginInfo{
				OriginType: originType,
				Origin:     req.Origin,
			}
		}

		opts := map[string]interface{}{}
		if req.OriginProtocol != "" {
			opts["OriginProtocol"] = req.OriginProtocol
		}
		if req.IPv6Status != "" {
			opts["IPv6Status"] = req.IPv6Status
		}
		if req.HttpOriginPort > 0 {
			opts["HttpOriginPort"] = req.HttpOriginPort
		}
		if req.HttpsOriginPort > 0 {
			opts["HttpsOriginPort"] = req.HttpsOriginPort
		}

		if err := client.CreateAccelerationDomain(accelReq, opts); err != nil {
			writeError(w, err.Error())
			return
		}
		database.AddLog(db, "info", "EdgeOne 创建加速域名", fmt.Sprintf("%s -> %s (%s)", req.DomainName, req.Origin, req.OriginType))
		writeJSON(w, map[string]bool{"created": true})
	}
}

// EdgeOneDeleteAccelDomains 删除加速域名
func EdgeOneDeleteAccelDomains(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		var req struct {
			DomainNames []string `json:"domain_names"`
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}
		client, err := newEdgeOneClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		if err := client.DeleteAccelerationDomains(zoneID, req.DomainNames); err != nil {
			writeError(w, err.Error())
			return
		}
		database.AddLog(db, "info", "EdgeOne 删除加速域名", fmt.Sprintf("ZoneId: %s, Domains: %v", zoneID, req.DomainNames))
		writeJSON(w, map[string]bool{"deleted": true})
	}
}

// EdgeOneUpdateAccelDomain 编辑加速域名配置（源站、协议、IPv6、端口等）
func EdgeOneUpdateAccelDomain(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		_ = chi.URLParam(r, "domainID") // domainID in URL, but we use domain_name from body
		var req struct {
			DomainName      string `json:"domain_name"`
			OriginType      string `json:"origin_type"`
			Origin          string `json:"origin"`
			OriginProtocol  string `json:"origin_protocol"`
			IPv6Status      string `json:"ipv6_status"`
			HttpOriginPort  int    `json:"http_origin_port"`
			HttpsOriginPort int    `json:"https_origin_port"`
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}
		client, err := newEdgeOneClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}

		originType := req.OriginType
		if originType == "IP" || originType == "DOMAIN" || originType == "" {
			originType = "IP_DOMAIN"
		}

		opts := map[string]interface{}{}
		// 源站配置
		if req.Origin != "" {
			opts["OriginInfo"] = &tencentapi.AccelOriginInfo{
				OriginType: originType,
				Origin:     req.Origin,
			}
		}
		// 回源协议
		if req.OriginProtocol != "" {
			opts["OriginProtocol"] = req.OriginProtocol
		}
		// IPv6
		if req.IPv6Status != "" {
			opts["IPv6Status"] = req.IPv6Status
		}
		// 回源端口
		if req.HttpOriginPort > 0 {
			opts["HttpOriginPort"] = req.HttpOriginPort
		}
		if req.HttpsOriginPort > 0 {
			opts["HttpsOriginPort"] = req.HttpsOriginPort
		}

		if err := client.ModifyAccelerationDomain(zoneID, req.DomainName, opts); err != nil {
			writeError(w, "修改加速域名失败: "+err.Error())
			return
		}
		database.AddLog(db, "info", "EdgeOne 修改加速域名",
			fmt.Sprintf("%s -> %s (%s), protocol=%s, ipv6=%s, http_port=%d, https_port=%d",
				req.DomainName, req.Origin, originType,
				req.OriginProtocol, req.IPv6Status,
				req.HttpOriginPort, req.HttpsOriginPort))
		writeJSON(w, map[string]bool{"updated": true})
	}
}

// EdgeOneToggleAccelDomain 启用/停用加速域名
func EdgeOneToggleAccelDomain(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		var req struct {
			DomainName string `json:"domain_name"`
			Action     string `json:"action"` // enable / disable
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}
		if req.Action != "enable" && req.Action != "disable" {
			writeError(w, "操作只能是 enable 或 disable")
			return
		}
		client, err := newEdgeOneClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}

		action := "启用"
		status := "online"
		if req.Action == "disable" {
			action = "停用"
			status = "offline"
		}
		err = client.ModifyAccelerationDomainStatuses(zoneID, []string{req.DomainName}, status)
		if err != nil {
			writeError(w, action+"加速域名失败: "+err.Error())
			return
		}
		database.AddLog(db, "info", "EdgeOne "+action+"加速域名",
			fmt.Sprintf("ZoneId: %s, Domain: %s", zoneID, req.DomainName))
		writeJSON(w, map[string]bool{"updated": true})
	}
}
