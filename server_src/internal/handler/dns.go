package handler

import (
	"database/sql"
	"net"
	"net/http"
	"os"

	"tunnel-manager/internal/cfapi"
	"tunnel-manager/internal/database"

	"github.com/go-chi/chi/v5"
)

// ListDNSRecords 列出 zone 的 DNS 记录
func ListDNSRecords(cf *cfapi.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		records, err := cf.ListDNSRecords(zoneID)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		writeJSON(w, records)
	}
}

// CreateDNSRecord 创建 DNS 记录
func CreateDNSRecord(cf *cfapi.Client, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		var req cfapi.DNSRecordRequest
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}
		record, err := cf.CreateDNSRecord(zoneID, req)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		database.AddLog(db, "info", "创建 DNS 记录", req.Type+" "+req.Name+" -> "+req.Content)
		writeJSON(w, record)
	}
}

// UpdateDNSRecord 更新 DNS 记录
func UpdateDNSRecord(cf *cfapi.Client, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		recordID := chi.URLParam(r, "recordID")
		var req cfapi.DNSRecordRequest
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}
		record, err := cf.UpdateDNSRecord(zoneID, recordID, req)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		database.AddLog(db, "info", "更新 DNS 记录", req.Type+" "+req.Name+" -> "+req.Content)
		writeJSON(w, record)
	}
}

// DeleteDNSRecord 删除 DNS 记录
func DeleteDNSRecord(cf *cfapi.Client, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := chi.URLParam(r, "zoneID")
		recordID := chi.URLParam(r, "recordID")
		if err := cf.DeleteDNSRecord(zoneID, recordID); err != nil {
			writeError(w, err.Error())
			return
		}
		database.AddLog(db, "info", "删除 DNS 记录", "ID: "+recordID)
		writeJSON(w, map[string]bool{"deleted": true})
	}
}

// GetLocalIPs 获取本机 IPv4、IPv6 地址和主机名
func GetLocalIPs() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var ipv4s []string
		var ipv6s []string

		hostname, _ := os.Hostname()

		addrs, err := net.InterfaceAddrs()
		if err != nil {
			writeError(w, "获取网络接口失败: "+err.Error())
			return
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP.IsLoopback() || ipNet.IP.IsLinkLocalUnicast() || ipNet.IP.IsLinkLocalMulticast() {
				continue
			}
			if ipNet.IP.To4() != nil {
				ipv4s = append(ipv4s, ipNet.IP.String())
			} else if ipNet.IP.To16() != nil {
				ipv6s = append(ipv6s, ipNet.IP.String())
			}
		}

		writeJSON(w, map[string]interface{}{
			"ipv4":     ipv4s,
			"ipv6":     ipv6s,
			"hostname": hostname,
		})
	}
}
