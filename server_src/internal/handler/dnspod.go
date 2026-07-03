package handler

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"

	"tunnel-manager/internal/database"
	"tunnel-manager/internal/tencentapi"

	"github.com/go-chi/chi/v5"
)

// newDNSPodClient 从数据库读取凭证，构造 DNSPod 客户端
func newDNSPodClient(db *sql.DB) (*tencentapi.Client, error) {
	secretID, _ := database.GetSetting(db, "tencent_secret_id")
	secretKey, _ := database.GetSetting(db, "tencent_secret_key")
	if secretID == "" || secretKey == "" {
		return nil, fmt.Errorf("请先在设置中配置腾讯云 SecretId 和 SecretKey")
	}
	return tencentapi.NewClient(secretID, secretKey), nil
}

// DNSPodListZones 列出 DNSPod 域名
func DNSPodListZones(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		client, err := newDNSPodClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		zones, err := client.DescribeDomainList()
		if err != nil {
			writeError(w, err.Error())
			return
		}
		writeJSON(w, zones)
	}
}

// DNSPodListRecords 列出域名的 DNS 记录
func DNSPodListRecords(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		domain := chi.URLParam(r, "domain")
		client, err := newDNSPodClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		records, err := client.DescribeRecordList(domain)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		writeJSON(w, records)
	}
}

// DNSPodCreateRecord 创建 DNS 记录
func DNSPodCreateRecord(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		domain := chi.URLParam(r, "domain")
		var req struct {
			SubDomain  string `json:"sub_domain"`
			RecordType string `json:"record_type"`
			RecordLine string `json:"record_line"`
			Value      string `json:"value"`
			MX         int    `json:"mx"`
			TTL        int    `json:"ttl"`
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}
		if req.RecordLine == "" {
			req.RecordLine = "默认"
		}

		client, err := newDNSPodClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}

		recordID, err := client.CreateRecord(tencentapi.RecordRequest{
			Domain:     domain,
			SubDomain:  req.SubDomain,
			RecordType: req.RecordType,
			RecordLine: req.RecordLine,
			Value:      req.Value,
			MX:         req.MX,
			TTL:        req.TTL,
		})
		if err != nil {
			writeError(w, err.Error())
			return
		}

		database.AddLog(db, "info", "DNSPod 创建记录", fmt.Sprintf("%s.%s %s -> %s", req.SubDomain, domain, req.RecordType, req.Value))
		writeJSON(w, map[string]interface{}{"record_id": recordID})
	}
}

// DNSPodModifyRecord 修改 DNS 记录
func DNSPodModifyRecord(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		domain := chi.URLParam(r, "domain")
		recordIDStr := chi.URLParam(r, "recordID")
		recordID, err := strconv.ParseInt(recordIDStr, 10, 64)
		if err != nil {
			writeError(w, "记录 ID 格式错误")
			return
		}

		var req struct {
			SubDomain  string `json:"sub_domain"`
			RecordType string `json:"record_type"`
			RecordLine string `json:"record_line"`
			Value      string `json:"value"`
			MX         int    `json:"mx"`
			TTL        int    `json:"ttl"`
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}
		if req.RecordLine == "" {
			req.RecordLine = "默认"
		}

		client, err := newDNSPodClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}

		err = client.ModifyRecord(tencentapi.RecordRequest{
			Domain:     domain,
			SubDomain:  req.SubDomain,
			RecordType: req.RecordType,
			RecordLine: req.RecordLine,
			Value:      req.Value,
			MX:         req.MX,
			TTL:        req.TTL,
			RecordID:   recordID,
		})
		if err != nil {
			writeError(w, err.Error())
			return
		}

		database.AddLog(db, "info", "DNSPod 修改记录", fmt.Sprintf("%s.%s %s -> %s", req.SubDomain, domain, req.RecordType, req.Value))
		writeJSON(w, map[string]bool{"updated": true})
	}
}

// DNSPodDeleteRecord 删除 DNS 记录
func DNSPodDeleteRecord(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		domain := chi.URLParam(r, "domain")
		recordIDStr := chi.URLParam(r, "recordID")
		recordID, err := strconv.ParseInt(recordIDStr, 10, 64)
		if err != nil {
			writeError(w, "记录 ID 格式错误")
			return
		}

		client, err := newDNSPodClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}

		if err := client.DeleteRecord(domain, recordID); err != nil {
			writeError(w, err.Error())
			return
		}

		database.AddLog(db, "info", "DNSPod 删除记录", fmt.Sprintf("%s RecordID: %s", domain, recordIDStr))
		writeJSON(w, map[string]bool{"deleted": true})
	}
}

// DNSPodToggleRecord 切换记录状态（启用/暂停）
func DNSPodToggleRecord(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		domain := chi.URLParam(r, "domain")
		recordIDStr := chi.URLParam(r, "recordID")
		recordID, err := strconv.ParseInt(recordIDStr, 10, 64)
		if err != nil {
			writeError(w, "记录 ID 格式错误")
			return
		}

		var req struct {
			Status string `json:"status"` // ENABLE / DISABLE
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}

		client, err := newDNSPodClient(db)
		if err != nil {
			writeError(w, err.Error())
			return
		}

		if err := client.ModifyRecordStatus(domain, recordID, req.Status); err != nil {
			writeError(w, err.Error())
			return
		}

		statusLabel := "启用"
		if req.Status == "DISABLE" {
			statusLabel = "暂停"
		}
		database.AddLog(db, "info", "DNSPod "+statusLabel+"记录", fmt.Sprintf("%s RecordID: %s", domain, recordIDStr))
		writeJSON(w, map[string]bool{"updated": true})
	}
}
