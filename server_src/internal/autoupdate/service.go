package autoupdate

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
	"time"

	"tunnel-manager/internal/cfapi"
	"tunnel-manager/internal/database"
	"tunnel-manager/internal/tencentapi"
)

// Config 自动更新配置
type Config struct {
	Enabled   bool             `json:"enabled"`
	Interval  int              `json:"interval"`  // 秒
	Platforms []string         `json:"platforms"` // cf_dns, dnspod, edgeone
	Records   []SelectedRecord `json:"records"`   // 选中的记录
}

// SelectedRecord 选中的 DNS 记录
type SelectedRecord struct {
	Platform    string `json:"platform"`      // cf_dns / dnspod / edgeone
	ZoneID      string `json:"zone_id"`       // zone id 或 domain name
	RecordID    string `json:"record_id"`
	Name        string `json:"name"`          // 完整域名
	Type        string `json:"type"`          // A / AAAA
	Content     string `json:"content"`
	IPv4Enabled bool   `json:"ipv4_enabled"`  // 更新 IPv4（A）
	IPv6Enabled bool   `json:"ipv6_enabled"`  // 更新 IPv6（AAAA），可转换类型
	NodeID      int    `json:"node_id"`       // 绑定的节点 ID（0 = 本机）
	IPSource    string `json:"ip_source"`     // "local" / "public" 使用本地还是公网 IP
	IP          string `json:"ip,omitempty"`  // 选中的具体 IP 地址（用于前端标签显示）
}

// Status 自动更新状态
type Status struct {
	LastIPv4   string `json:"last_ipv4"`
	LastIPv6   string `json:"last_ipv6"`
	LastCheck  string `json:"last_check"`
	CurrentIPv4 string `json:"current_ipv4"`
	CurrentIPv6 string `json:"current_ipv6"`
	Running    bool   `json:"running"`
}

// Service 自动更新后台服务
type Service struct {
	db        *sql.DB
	mu        sync.Mutex
	config    Config
	status    Status
	stopCh    chan struct{}
	running   bool
	forceNext bool // 下次检测时强制同步一次
}

// NewService 创建自动更新服务
func NewService(db *sql.DB) *Service {
	s := &Service{
		db:     db,
		stopCh: make(chan struct{}),
	}
	s.loadConfig()
	return s
}

func (s *Service) loadConfig() {
	enabled, _ := database.GetSetting(s.db, "auto_update_enabled")
	intervalStr, _ := database.GetSetting(s.db, "auto_update_interval")
	platformsStr, _ := database.GetSetting(s.db, "auto_update_platforms")
	recordsStr, _ := database.GetSetting(s.db, "auto_update_records")
	lastIPv4, _ := database.GetSetting(s.db, "auto_update_last_ipv4")
	lastIPv6, _ := database.GetSetting(s.db, "auto_update_last_ipv6")
	lastCheck, _ := database.GetSetting(s.db, "auto_update_last_check")

	s.mu.Lock()
	defer s.mu.Unlock()

	s.config.Enabled = enabled == "true"
	s.config.Interval = 300
	if intervalStr != "" {
		fmt.Sscanf(intervalStr, "%d", &s.config.Interval)
	}
	if platformsStr != "" {
		json.Unmarshal([]byte(platformsStr), &s.config.Platforms)
	}
	if recordsStr != "" {
		json.Unmarshal([]byte(recordsStr), &s.config.Records)
	}
	s.status.LastIPv4 = lastIPv4
	s.status.LastIPv6 = lastIPv6
	s.status.LastCheck = lastCheck
}

// Start 启动后台定时任务
func (s *Service) Start() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.stopCh = make(chan struct{})
	s.mu.Unlock()

	go s.run()
	log.Println("[AutoUpdate] 服务已启动")
}

// Stop 停止后台定时任务
func (s *Service) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.running = false
	close(s.stopCh)
	s.mu.Unlock()
	log.Println("[AutoUpdate] 服务已停止")
}

// Restart 重新加载配置并重启
func (s *Service) Restart() {
	s.Stop()
	s.loadConfig()
	if s.config.Enabled {
		s.forceNext = true // 保存配置后立即做一次强制同步
		s.Start()
	}
}

// GetConfig 返回当前配置
func (s *Service) GetConfig() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := Config{
		Enabled:   s.config.Enabled,
		Interval:  s.config.Interval,
		Platforms: make([]string, len(s.config.Platforms)),
		Records:   make([]SelectedRecord, len(s.config.Records)),
	}
	copy(c.Platforms, s.config.Platforms)
	copy(c.Records, s.config.Records)
	return c
}

// GetStatus 返回当前状态
func (s *Service) GetStatus() Status {
	s.mu.Lock()
	defer s.mu.Unlock()

	ipv4, ipv6 := detectLocalIPs()
	st := Status{
		LastIPv4:    s.status.LastIPv4,
		LastIPv6:    s.status.LastIPv6,
		LastCheck:   s.status.LastCheck,
		CurrentIPv4: ipv4,
		CurrentIPv6: ipv6,
		Running:     s.running,
	}
	return st
}

// RunOnce 手动触发一次检测
func (s *Service) RunOnce() string {
	s.loadConfig()
	return s.checkAndUpdate()
}

func (s *Service) run() {
	s.mu.Lock()
	interval := s.config.Interval
	s.mu.Unlock()

	if interval < 60 {
		interval = 60
	}
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	// 启动时立即检测一次
	s.checkAndUpdate()

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.checkAndUpdate()
		}
	}
}

// firstIP returns the first IP from a comma-separated list
func firstIP(ips string) string {
	if idx := strings.Index(ips, ","); idx >= 0 {
		return ips[:idx]
	}
	return ips
}

// resolveRecordIPs returns the IPv4 and IPv6 for a specific record based on its IP source.
// Returns only the first IP when multiple IPs are stored (comma-separated).
func resolveRecordIPs(sel SelectedRecord, localIPv4, localIPv6 string, nodeIPs map[int][4]string) (string, string) {
	var ipv4, ipv6 string
	if sel.NodeID == 0 {
		ipv4, ipv6 = localIPv4, localIPv6
	} else if ips, ok := nodeIPs[sel.NodeID]; ok {
		if sel.IPSource == "public" {
			ipv4, ipv6 = ips[2], ips[3]
		} else {
			ipv4, ipv6 = ips[0], ips[1]
		}
	} else {
		ipv4, ipv6 = localIPv4, localIPv6
	}
	return firstIP(ipv4), firstIP(ipv6)
}

// collectNodeIDs extracts unique node IDs from selected records
func collectNodeIDs(records []SelectedRecord) []int {
	seen := make(map[int]bool)
	var ids []int
	for _, r := range records {
		if r.NodeID > 0 && !seen[r.NodeID] {
			seen[r.NodeID] = true
			ids = append(ids, r.NodeID)
		}
	}
	return ids
}

// loadStoredNodeIPs loads the last known node IPs from settings (JSON map: nodeID -> [4]string)
func loadStoredNodeIPs(db *sql.DB) map[int][4]string {
	storedStr, _ := database.GetSetting(db, "auto_update_node_ips")
	result := make(map[int][4]string)
	if storedStr != "" {
		var stored map[string][4]string
		if err := json.Unmarshal([]byte(storedStr), &stored); err == nil {
			for k, v := range stored {
				var id int
				fmt.Sscanf(k, "%d", &id)
				result[id] = v
			}
		}
	}
	return result
}

// saveStoredNodeIPs persists node IPs to settings
func saveStoredNodeIPs(db *sql.DB, ips map[int][4]string) {
	stored := make(map[string][4]string)
	for k, v := range ips {
		stored[fmt.Sprintf("%d", k)] = v
	}
	data, _ := json.Marshal(stored)
	database.SetSetting(db, "auto_update_node_ips", string(data))
}

// fetchNodeIPs queries the database for current IPs of specified node IDs
func fetchNodeIPs(db *sql.DB, nodeIDs []int) map[int][4]string {
	result := make(map[int][4]string)
	for _, id := range nodeIDs {
		l4, l6, p4, p6, err := database.GetNodeIPs(db, id)
		if err == nil {
			result[id] = [4]string{l4, l6, p4, p6}
		}
	}
	return result
}

// recordOldIPs returns the old IPv4/IPv6 for a record (stored node IPs for node-bound, stored local for local)
func recordOldIPs(sel SelectedRecord, oldLocalIPv4, oldLocalIPv6 string, storedNodeIPs map[int][4]string) (string, string) {
	if sel.NodeID == 0 {
		return oldLocalIPv4, oldLocalIPv6
	}
	ips, ok := storedNodeIPs[sel.NodeID]
	if !ok {
		return "", ""
	}
	if sel.IPSource == "public" {
		return ips[2], ips[3]
	}
	return ips[0], ips[1]
}

// recordIPChanged checks if a record's IP source has changed compared to stored state
func recordIPChanged(sel SelectedRecord, oldLocalIPv4, oldLocalIPv6, newLocalIPv4, newLocalIPv6 string, storedNodeIPs, currentNodeIPs map[int][4]string) bool {
	if sel.NodeID == 0 {
		// Local: compare stored local IPs vs current
		old4, old6 := oldLocalIPv4, oldLocalIPv6
		if old4 == "" && old6 == "" {
			return false // first run
		}
		return (old4 != "" && newLocalIPv4 != "" && old4 != newLocalIPv4) ||
			(old6 != "" && newLocalIPv6 != "" && old6 != newLocalIPv6)
	}
	// Node-bound: compare stored node IPs vs current node IPs
	curIPs, curOK := currentNodeIPs[sel.NodeID]
	storedIPs, storedOK := storedNodeIPs[sel.NodeID]
	if !curOK {
		return false
	}
	if !storedOK {
		return false // first time seeing this node
	}
	if sel.IPSource == "public" {
		return (storedIPs[2] != "" && curIPs[2] != "" && storedIPs[2] != curIPs[2]) ||
			(storedIPs[3] != "" && curIPs[3] != "" && storedIPs[3] != curIPs[3])
	}
	return (storedIPs[0] != "" && curIPs[0] != "" && storedIPs[0] != curIPs[0]) ||
		(storedIPs[1] != "" && curIPs[1] != "" && storedIPs[1] != curIPs[1])
}

func (s *Service) checkAndUpdate() string {
	newIPv4, newIPv6 := detectLocalIPs()
	now := time.Now().Format("2006-01-02 15:04:05")

	s.mu.Lock()
	oldIPv4 := s.status.LastIPv4
	oldIPv6 := s.status.LastIPv6
	platforms := make([]string, len(s.config.Platforms))
	copy(platforms, s.config.Platforms)
	allRecords := make([]SelectedRecord, len(s.config.Records))
	copy(allRecords, s.config.Records)
	s.mu.Unlock()

	// Fetch current node IPs for all bound nodes
	nodeIDs := collectNodeIDs(allRecords)
	currentNodeIPs := fetchNodeIPs(s.db, nodeIDs)
	storedNodeIPs := loadStoredNodeIPs(s.db)

	// Update stored state
	database.SetSetting(s.db, "auto_update_last_check", now)
	if newIPv4 != "" {
		database.SetSetting(s.db, "auto_update_last_ipv4", newIPv4)
	}
	if newIPv6 != "" {
		database.SetSetting(s.db, "auto_update_last_ipv6", newIPv6)
	}
	if len(currentNodeIPs) > 0 {
		saveStoredNodeIPs(s.db, currentNodeIPs)
	}

	s.mu.Lock()
	s.status.LastCheck = now
	s.status.LastIPv4 = newIPv4
	s.status.LastIPv6 = newIPv6
	s.mu.Unlock()

	// Check if any record needs updating (local or node-bound)
	forced := s.forceNext
	if forced {
		s.forceNext = false
	}

	anyChange := forced
	if !forced {
		for _, rec := range allRecords {
			if recordIPChanged(rec, oldIPv4, oldIPv6, newIPv4, newIPv6, storedNodeIPs, currentNodeIPs) {
				anyChange = true
				break
			}
		}
	}

	// 额外检查：记录内容是否与当前源 IP 一致（修复之前更新失败导致的记录不同步）
	contentMismatch := false
	if !anyChange {
		for _, rec := range allRecords {
			rIPv4, rIPv6 := resolveRecordIPs(rec, newIPv4, newIPv6, currentNodeIPs)
			var targetIP string
			if rec.IPv6Enabled && rIPv6 != "" {
				targetIP = rIPv6
			} else if rec.IPv4Enabled && rIPv4 != "" {
				targetIP = rIPv4
			} else if !rec.IPv4Enabled && !rec.IPv6Enabled {
				if rec.Type == "AAAA" {
					targetIP = rIPv6
				} else {
					targetIP = rIPv4
				}
			}
			// 对加速域名，192.168 内网 IP 更新会被 API 拒绝，不做 contentMismatch 触发
			if rec.Platform == "edgeone_accel" && targetIP != "" {
				if parsed := net.ParseIP(targetIP); parsed != nil && parsed.To4() != nil && strings.HasPrefix(targetIP, "192.168.") {
					continue
				}
			}
			if targetIP != "" && targetIP != rec.Content {
				contentMismatch = true
				break
			}
		}
	}
	if contentMismatch {
		anyChange = true
	}

	if !anyChange {
		if oldIPv4 == "" && oldIPv6 == "" && len(storedNodeIPs) == 0 {
			msg := fmt.Sprintf("首次检测 IP: IPv4=%s, IPv6=%s", newIPv4, newIPv6)
			database.AddLog(s.db, "info", "AutoUpdate 首次检测", msg)
			return msg
		}
		return fmt.Sprintf("IP 未变化 (IPv4=%s, IPv6=%s)", newIPv4, newIPv6)
	}

	// Log changes
	var logMsg string
	if forced {
		logMsg = fmt.Sprintf("强制同步: IPv4=%s, IPv6=%s", newIPv4, newIPv6)
		database.AddLog(s.db, "info", "AutoUpdate 强制同步", logMsg)
	} else if contentMismatch {
		logMsg = fmt.Sprintf("记录内容不一致，重新同步: IPv4=%s, IPv6=%s", newIPv4, newIPv6)
		database.AddLog(s.db, "info", "AutoUpdate 记录同步", logMsg)
	} else {
		logParts := []string{fmt.Sprintf("本机 IPv4: %s→%s, IPv6: %s→%s", oldIPv4, newIPv4, oldIPv6, newIPv6)}
		for _, id := range nodeIDs {
			curIPs, curOK := currentNodeIPs[id]
			storedIPs, storedOK := storedNodeIPs[id]
			if curOK && storedOK && curIPs != storedIPs {
				logParts = append(logParts, fmt.Sprintf("节点%d IPv4: %s→%s", id, storedIPs[0], curIPs[0]))
			}
		}
		logMsg = strings.Join(logParts, "; ")
		database.AddLog(s.db, "info", "AutoUpdate 检测到IP变化", logMsg)
	}

	var results []string
	results = append(results, logMsg)

	for _, p := range platforms {
		var platformRecords []SelectedRecord
		for _, rec := range allRecords {
			if rec.Platform == p {
				platformRecords = append(platformRecords, rec)
			}
		}
		if len(platformRecords) == 0 {
			continue
		}

		// Check if any record in this platform has changed (skip check during forced sync)
		hasChange := forced
		if !forced {
			for _, rec := range platformRecords {
				if recordIPChanged(rec, oldIPv4, oldIPv6, newIPv4, newIPv6, storedNodeIPs, currentNodeIPs) {
					hasChange = true
					break
				}
				// 也检查记录内容是否与源 IP 一致
				rIPv4, rIPv6 := resolveRecordIPs(rec, newIPv4, newIPv6, currentNodeIPs)
				var targetIP string
				if rec.IPv6Enabled && rIPv6 != "" {
					targetIP = rIPv6
				} else if rec.IPv4Enabled && rIPv4 != "" {
					targetIP = rIPv4
				} else if !rec.IPv4Enabled && !rec.IPv6Enabled {
					if rec.Type == "AAAA" {
						targetIP = rIPv6
					} else {
						targetIP = rIPv4
					}
				}
				// 加速域名的 192.168 内网 IP 会被 API 拒绝，不触发更新
				if p == "edgeone_accel" && targetIP != "" {
					if parsed := net.ParseIP(targetIP); parsed != nil && parsed.To4() != nil && strings.HasPrefix(targetIP, "192.168.") {
						continue
					}
				}
				if targetIP != "" && targetIP != rec.Content {
					hasChange = true
					break
				}
			}
		}
		if !hasChange {
			continue
		}

		// Resolve per-record IPs and call update
		// We pass local IPs and node IPs to the update function for per-record resolution
		switch p {
		case "cf_dns":
			if r := s.updateCloudflareDNS(newIPv4, newIPv6, currentNodeIPs, platformRecords); r != "" {
				results = append(results, r)
			}
		case "dnspod":
			if r := s.updateDNSPod(newIPv4, newIPv6, currentNodeIPs, platformRecords); r != "" {
				results = append(results, r)
			}
		case "edgeone", "edgeone_accel":
			if r := s.updateEdgeOne(newIPv4, newIPv6, currentNodeIPs, platformRecords); r != "" {
				results = append(results, r)
			}
		}
	}

	return strings.Join(results, "\n")
}

// ===== 辅助函数 =====

// determineTarget 根据 ipv4/ipv6 开关和记录当前类型，决定目标类型和 IP
func determineTarget(selType, oldIPv4, newIPv4, oldIPv6, newIPv6 string, ipv4On, ipv6On bool) (targetType, newIP string) {
	// 向后兼容：旧记录两个字段都是 false，默认当 IPv4 开启处理
	if !ipv4On && !ipv6On {
		ipv4On = true
	}
	if ipv6On && !ipv4On {
		return "AAAA", newIPv6
	}
	if ipv4On && !ipv6On {
		return "A", newIPv4
	}
	// 两个都开：保持原类型，更新对应 IP
	if selType == "A" && newIPv4 != "" {
		return "A", newIPv4
	}
	if selType == "AAAA" && newIPv6 != "" {
		return "AAAA", newIPv6
	}
	return "", ""
}

// saveUpdatedRecords 将更新后的记录持久化回 settings
func (s *Service) saveUpdatedRecords(records []SelectedRecord) {
	s.mu.Lock()
	s.config.Records = records
	s.mu.Unlock()
	recordsJSON, _ := json.Marshal(records)
	database.SetSetting(s.db, "auto_update_records", string(recordsJSON))
}

// ===== Cloudflare DNS 更新 =====

func (s *Service) updateCloudflareDNS(localIPv4, localIPv6 string, nodeIPs map[int][4]string, records []SelectedRecord) string {
	cf := cfapi.NewClient(s.db)
	updated := 0
	updatedRecords := make([]SelectedRecord, len(records))
	copy(updatedRecords, records)

	for i, sel := range records {
		newIPv4, newIPv6 := resolveRecordIPs(sel, localIPv4, localIPv6, nodeIPs)

		// 纯原地更新：A 用 IPv4，AAAA 用 IPv6，不做类型转换
		var newIP string
		if sel.Type == "A" && sel.IPv4Enabled && newIPv4 != "" {
			newIP = newIPv4
		} else if sel.Type == "AAAA" && sel.IPv6Enabled && newIPv6 != "" {
			newIP = newIPv6
		} else if !sel.IPv4Enabled && !sel.IPv6Enabled {
			// 向后兼容：两个都 false 时按 IPv4 处理
			if sel.Type == "A" && newIPv4 != "" {
				newIP = newIPv4
			} else if sel.Type == "AAAA" && newIPv6 != "" {
				newIP = newIPv6
			}
		}
		if newIP == "" || newIP == sel.Content {
			continue
		}

		req := cfapi.DNSRecordRequest{Type: sel.Type, Name: sel.Name, Content: newIP}
		if _, err := cf.UpdateDNSRecord(sel.ZoneID, sel.RecordID, req); err != nil {
			database.AddLog(s.db, "error", "AutoUpdate CF DNS",
				fmt.Sprintf("更新 %s %s 失败: %s", sel.Name, sel.Type, err.Error()))
			database.AddAutoUpdateHistory(s.db, "cf_dns", sel.Name, sel.Type, sel.Content, newIP, "failed", err.Error())
		} else {
			updatedRecords[i].Content = newIP
			updated++
			database.AddLog(s.db, "info", "AutoUpdate CF DNS",
				fmt.Sprintf("更新 %s %s: %s → %s", sel.Name, sel.Type, sel.Content, newIP))
			database.AddAutoUpdateHistory(s.db, "cf_dns", sel.Name, sel.Type, sel.Content, newIP, "success", "")
		}
	}

	if updated > 0 {
		s.saveUpdatedRecords(updatedRecords)
		return fmt.Sprintf("Cloudflare DNS: 更新了 %d 条记录", updated)
	}
	return ""
}

// ===== DNSPod 更新 =====

func (s *Service) updateDNSPod(localIPv4, localIPv6 string, nodeIPs map[int][4]string, records []SelectedRecord) string {
	secretID, _ := database.GetSetting(s.db, "tencent_secret_id")
	secretKey, _ := database.GetSetting(s.db, "tencent_secret_key")
	if secretID == "" || secretKey == "" {
		return ""
	}
	client := tencentapi.NewClient(secretID, secretKey)
	updated := 0
	updatedRecords := make([]SelectedRecord, len(records))
	copy(updatedRecords, records)

	for i, sel := range records {
		newIPv4, newIPv6 := resolveRecordIPs(sel, localIPv4, localIPv6, nodeIPs)

		// 纯原地更新：A 用 IPv4，AAAA 用 IPv6
		var newIP string
		if sel.Type == "A" && sel.IPv4Enabled && newIPv4 != "" {
			newIP = newIPv4
		} else if sel.Type == "AAAA" && sel.IPv6Enabled && newIPv6 != "" {
			newIP = newIPv6
		} else if !sel.IPv4Enabled && !sel.IPv6Enabled {
			if sel.Type == "A" && newIPv4 != "" {
				newIP = newIPv4
			} else if sel.Type == "AAAA" && newIPv6 != "" {
				newIP = newIPv6
			}
		}
		if newIP == "" || newIP == sel.Content {
			continue
		}

		subDomain := strings.TrimSuffix(sel.Name, "."+sel.ZoneID)
		if subDomain == sel.Name || subDomain == "" {
			subDomain = "@"
		}
		var recordID int64
		fmt.Sscanf(sel.RecordID, "%d", &recordID)

		err := client.ModifyRecord(tencentapi.RecordRequest{
			Domain: sel.ZoneID, SubDomain: subDomain,
			RecordType: sel.Type, RecordLine: "默认", RecordID: recordID, Value: newIP,
		})
		if err != nil {
			database.AddLog(s.db, "error", "AutoUpdate DNSPod",
				fmt.Sprintf("更新 %s %s 失败: %s", sel.Name, sel.Type, err.Error()))
			database.AddAutoUpdateHistory(s.db, "dnspod", sel.Name, sel.Type, sel.Content, newIP, "failed", err.Error())
		} else {
			updatedRecords[i].Content = newIP
			updated++
			database.AddLog(s.db, "info", "AutoUpdate DNSPod",
				fmt.Sprintf("更新 %s %s: %s → %s", sel.Name, sel.Type, sel.Content, newIP))
			database.AddAutoUpdateHistory(s.db, "dnspod", sel.Name, sel.Type, sel.Content, newIP, "success", "")
		}
	}

	if updated > 0 {
		s.saveUpdatedRecords(updatedRecords)
		return fmt.Sprintf("DNSPod: 更新了 %d 条记录", updated)
	}
	return ""
}

// ===== EdgeOne 更新 =====

func (s *Service) updateEdgeOne(localIPv4, localIPv6 string, nodeIPs map[int][4]string, records []SelectedRecord) string {
	secretID, _ := database.GetSetting(s.db, "tencent_secret_id")
	secretKey, _ := database.GetSetting(s.db, "tencent_secret_key")
	if secretID == "" || secretKey == "" {
		return ""
	}
	client := tencentapi.NewEdgeOneClient(secretID, secretKey)
	updated := 0
	updatedRecords := make([]SelectedRecord, len(records))
	copy(updatedRecords, records)

	for i, sel := range records {
		newIPv4, newIPv6 := resolveRecordIPs(sel, localIPv4, localIPv6, nodeIPs)

		// 纯原地更新
		var newIP string
		if sel.Platform == "edgeone_accel" {
			// 加速域名：用 IPv4（或 IPv6，取决于启用的）
			if sel.IPv4Enabled && newIPv4 != "" {
				newIP = newIPv4
			} else if sel.IPv6Enabled && newIPv6 != "" {
				newIP = newIPv6
			} else if !sel.IPv4Enabled && !sel.IPv6Enabled && newIPv4 != "" {
				newIP = newIPv4
			}
		} else {
			// DNS 记录：A 用 IPv4，AAAA 用 IPv6
			if sel.Type == "A" && sel.IPv4Enabled && newIPv4 != "" {
				newIP = newIPv4
			} else if sel.Type == "AAAA" && sel.IPv6Enabled && newIPv6 != "" {
				newIP = newIPv6
			} else if !sel.IPv4Enabled && !sel.IPv6Enabled {
				if sel.Type == "A" && newIPv4 != "" {
					newIP = newIPv4
				} else if sel.Type == "AAAA" && newIPv6 != "" {
					newIP = newIPv6
				}
			}
		}
		if newIP == "" || newIP == sel.Content {
			continue
		}

		// EdgeOne 加速域名不支持 192.168.x.x 内网 IP
		if sel.Platform == "edgeone_accel" {
			if parsed := net.ParseIP(newIP); parsed != nil && parsed.To4() != nil && strings.HasPrefix(newIP, "192.168.") {
				msg := fmt.Sprintf("跳过 %s %s: IP %s 是内网地址，EdgeOne 加速域名不支持", sel.Name, sel.Type, newIP)
				database.AddLog(s.db, "warning", "AutoUpdate EdgeOne 加速域名", msg)
				database.AddAutoUpdateHistory(s.db, sel.Platform, sel.Name, sel.Type, sel.Content, newIP, "failed", "内网IP不支持")
				continue
			}
		}

		var err error
		if sel.Platform == "edgeone_accel" {
			err = client.ModifyAccelerationDomain(sel.ZoneID, sel.Name, map[string]interface{}{
				"OriginInfo": &tencentapi.AccelOriginInfo{OriginType: "IP_DOMAIN", Origin: newIP},
			})
		} else {
			req := tencentapi.EdgeOneDnsRecordRequest{
				ZoneID: sel.ZoneID, Name: sel.Name, Type: sel.Type, Content: newIP,
			}
			err = client.ModifyDnsRecord(req, sel.RecordID)
		}

		label := "AutoUpdate EdgeOne"
		if sel.Platform == "edgeone_accel" {
			label = "AutoUpdate EdgeOne 加速域名"
		}
		if err != nil {
			database.AddLog(s.db, "error", label,
				fmt.Sprintf("更新 %s %s 失败: %s", sel.Name, sel.Type, err.Error()))
			database.AddAutoUpdateHistory(s.db, sel.Platform, sel.Name, sel.Type, sel.Content, newIP, "failed", err.Error())
		} else {
			updatedRecords[i].Content = newIP
			updated++
			database.AddLog(s.db, "info", label,
				fmt.Sprintf("更新 %s %s: %s → %s", sel.Name, sel.Type, sel.Content, newIP))
			database.AddAutoUpdateHistory(s.db, sel.Platform, sel.Name, sel.Type, sel.Content, newIP, "success", "")
		}
	}

	if updated > 0 {
		s.saveUpdatedRecords(updatedRecords)
		return fmt.Sprintf("EdgeOne: 更新了 %d 条记录", updated)
	}
	return ""
}

// ===== 工具函数 =====

func detectLocalIPs() (ipv4 string, ipv6 string) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", ""
	}
	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok || ipNet.IP.IsLoopback() || ipNet.IP.IsLinkLocalUnicast() || ipNet.IP.IsLinkLocalMulticast() {
			continue
		}
		if ipNet.IP.To4() != nil {
			if ipv4 == "" {
				ipv4 = ipNet.IP.String()
			}
		} else if ipNet.IP.To16() != nil {
			if ipv6 == "" {
				ipv6 = ipNet.IP.String()
			}
		}
	}
	return ipv4, ipv6
}
