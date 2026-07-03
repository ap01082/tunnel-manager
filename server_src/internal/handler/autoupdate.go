package handler

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"

	"tunnel-manager/internal/autoupdate"
	"tunnel-manager/internal/cfapi"
	"tunnel-manager/internal/database"
	"tunnel-manager/internal/tencentapi"
)

// GetAutoUpdateConfig 获取自动更新配置和状态
func GetAutoUpdateConfig(svc *autoupdate.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		config := svc.GetConfig()
		status := svc.GetStatus()
		writeJSON(w, map[string]interface{}{
			"config": config,
			"status": status,
		})
	}
}

// PutAutoUpdateConfig 保存自动更新配置
func PutAutoUpdateConfig(db *sql.DB, svc *autoupdate.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Enabled   bool                        `json:"enabled"`
			Interval  int                         `json:"interval"`
			Platforms []string                    `json:"platforms"`
			Records   []autoupdate.SelectedRecord `json:"records"`
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}

		// 验证间隔
		if req.Interval < 60 {
			req.Interval = 60
		}
		if req.Interval > 86400 {
			req.Interval = 86400
		}

		// 验证平台
		validPlatforms := map[string]bool{"cf_dns": true, "dnspod": true, "edgeone": true, "edgeone_accel": true}
		var platforms []string
		for _, p := range req.Platforms {
			if validPlatforms[p] {
				platforms = append(platforms, p)
			}
		}

		// 保存到 settings
		enabledStr := "false"
		if req.Enabled {
			enabledStr = "true"
		}
		database.SetSetting(db, "auto_update_enabled", enabledStr)
		database.SetSetting(db, "auto_update_interval", fmt.Sprintf("%d", req.Interval))
		platformsJSON, _ := json.Marshal(platforms)
		database.SetSetting(db, "auto_update_platforms", string(platformsJSON))

		// 保存选中的记录（含每条记录的 ipv4/ipv6 开关）
		if req.Records != nil {
			recordsJSON, _ := json.Marshal(req.Records)
			database.SetSetting(db, "auto_update_records", string(recordsJSON))
		}

		// 重启服务
		svc.Restart()

		action := "关闭"
		if req.Enabled {
			action = "开启"
		}
		database.AddLog(db, "info", "AutoUpdate 配置更新",
			fmt.Sprintf("状态: %s, 间隔: %ds, 平台: %v", action, req.Interval, platforms))

		writeJSON(w, map[string]interface{}{
			"saved": true,
		})
	}
}

// RunAutoUpdateNow 手动触发一次检测
func RunAutoUpdateNow(svc *autoupdate.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result := svc.RunOnce()
		writeJSON(w, map[string]interface{}{
			"result": result,
		})
	}
}

// ListAutoUpdateRecords 获取平台的 A/AAAA 记录供选择（?platform=xxx 可按平台过滤）
func ListAutoUpdateRecords(db *sql.DB, cf *cfapi.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		platform := r.URL.Query().Get("platform")
		var allRecords []autoupdate.SelectedRecord

		// Cloudflare DNS
		if platform == "" || platform == "cf_dns" {
			zones, err := cf.ListZones()
			if err == nil {
				for _, zone := range zones {
					records, err := cf.ListDNSRecords(zone.ID)
					if err != nil {
						continue
					}
					for _, rec := range records {
						if rec.Type == "A" || rec.Type == "AAAA" {
							allRecords = append(allRecords, autoupdate.SelectedRecord{
								Platform: "cf_dns",
								ZoneID:   zone.ID,
								RecordID: rec.ID,
								Name:     rec.Name,
								Type:     rec.Type,
								Content:  rec.Content,
							})
						}
					}
				}
			}
		}

		secretID, _ := database.GetSetting(db, "tencent_secret_id")
		secretKey, _ := database.GetSetting(db, "tencent_secret_key")

		// DNSPod
		if secretID != "" && secretKey != "" && (platform == "" || platform == "dnspod") {
			dpClient := tencentapi.NewClient(secretID, secretKey)
			domains, err := dpClient.DescribeDomainList()
			if err == nil {
				for _, domain := range domains {
					records, err := dpClient.DescribeRecordList(domain.Domain)
					if err != nil {
						continue
					}
					for _, rec := range records {
						if rec.Type == "A" || rec.Type == "AAAA" {
							fullName := rec.Name + "." + domain.Domain
							if rec.Name == "@" {
								fullName = domain.Domain
							}
							allRecords = append(allRecords, autoupdate.SelectedRecord{
								Platform: "dnspod",
								ZoneID:   domain.Domain,
								RecordID: strconv.FormatInt(rec.RecordID, 10),
								Name:     fullName,
								Type:     rec.Type,
								Content:  rec.Value,
							})
						}
					}
				}
			}
		}

		// EdgeOne DNS + 加速域名
		if secretID != "" && secretKey != "" && (platform == "" || platform == "edgeone" || platform == "edgeone_accel") {
			eoClient := tencentapi.NewEdgeOneClient(secretID, secretKey)
			eoZones, err := eoClient.DescribeZones()
			if err == nil {
				for _, zone := range eoZones {
					if zone.Type == "pages" {
						continue
					}

					// EdgeOne DNS 记录（dnsPodAccess 的 DNS 走 DNSPod，跳过）
					if zone.Type != "dnsPodAccess" && (platform == "" || platform == "edgeone") {
						records, err := eoClient.DescribeDnsRecords(zone.ZoneID)
						if err == nil {
							for _, rec := range records {
								if rec.Type == "A" || rec.Type == "AAAA" {
									allRecords = append(allRecords, autoupdate.SelectedRecord{
										Platform: "edgeone",
										ZoneID:   zone.ZoneID,
										RecordID: rec.RecordID,
										Name:     rec.Name,
										Type:     rec.Type,
										Content:  rec.Content,
									})
								}
							}
						}
					}

					// EdgeOne 加速域名（IP 源站），所有 zone 类型都检查
					if platform == "" || platform == "edgeone_accel" {
						accelDomains, err := eoClient.DescribeAccelerationDomains(zone.ZoneID)
						if err == nil {
							for _, d := range accelDomains {
								if d.OriginDetail != nil && d.OriginDetail.Origin != "" {
									ip := net.ParseIP(d.OriginDetail.Origin)
									if ip != nil {
										recType := "A"
										if ip.To4() == nil {
											recType = "AAAA"
										}
										allRecords = append(allRecords, autoupdate.SelectedRecord{
											Platform: "edgeone_accel",
											ZoneID:   zone.ZoneID,
											RecordID: d.DomainID,
											Name:     d.DomainName,
											Type:     recType,
											Content:  d.OriginDetail.Origin,
										})
									}
								}
							}
						}
					}
				}
			}
		}

		writeJSON(w, allRecords)
	}
}

// ListAutoUpdateHistory 查询自动更新历史记录
func ListAutoUpdateHistory(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		if limit <= 0 {
			limit = 50
		}
		if limit > 200 {
			limit = 200
		}

		items, total, err := database.ListAutoUpdateHistory(db, limit, offset)
		if err != nil {
			writeError(w, "查询历史记录失败: "+err.Error())
			return
		}
		if items == nil {
			items = []database.AutoUpdateHistoryEntry{}
		}
		writeJSON(w, map[string]interface{}{
			"items": items,
			"total": total,
		})
	}
}

// ClearAutoUpdateHistory 清空自动更新历史
func ClearAutoUpdateHistory(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := database.ClearAutoUpdateHistory(db); err != nil {
			writeError(w, "清空历史记录失败: "+err.Error())
			return
		}
		database.AddLog(db, "info", "AutoUpdate 历史清空", "手动清空更新历史")
		writeJSON(w, map[string]interface{}{
			"cleared": true,
		})
	}
}
