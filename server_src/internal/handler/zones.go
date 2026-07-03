package handler

import (
	"database/sql"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"

	"tunnel-manager/internal/cfapi"
	"tunnel-manager/internal/database"
)

// ListZones 列出 zones
func ListZones(cf *cfapi.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zones, err := cf.ListZones()
		if err != nil {
			writeError(w, err.Error())
			return
		}
		writeJSON(w, zones)
	}
}

// ListLogs 获取日志列表
func ListLogs(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limitStr := r.URL.Query().Get("limit")
		offsetStr := r.URL.Query().Get("offset")

		limit, _ := strconv.Atoi(limitStr)
		offset, _ := strconv.Atoi(offsetStr)
		if limit <= 0 {
			limit = 50
		}

		logs, total, err := database.ListLogs(db, limit, offset)
		if err != nil {
			writeError(w, err.Error())
			return
		}

		writeJSON(w, map[string]interface{}{
			"items": logs,
			"total": total,
		})
	}
}

// ClearLogs 清空日志
func ClearLogs(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := database.ClearLogs(db); err != nil {
			writeError(w, "清空日志失败: "+err.Error())
			return
		}
		writeJSON(w, map[string]bool{"cleared": true})
	}
}

// ReverseProxy 创建反向代理（如果以后需要代理 CF API 调试用）
func ReverseProxy(target string) http.HandlerFunc {
	u, _ := url.Parse(target)
	proxy := httputil.NewSingleHostReverseProxy(u)
	return func(w http.ResponseWriter, r *http.Request) {
		proxy.ServeHTTP(w, r)
	}
}
