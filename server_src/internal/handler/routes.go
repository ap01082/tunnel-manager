package handler

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"

	"tunnel-manager/internal/cfapi"
	"tunnel-manager/internal/database"

	"github.com/go-chi/chi/v5"
)

// ListRoutes 获取隧道路由列表
func ListRoutes(cf *cfapi.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		routes, err := cf.GetRoutes(id)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		writeJSON(w, routes)
	}
}

// CreateRoute 添加路由
func CreateRoute(cf *cfapi.Client, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tunnelID := chi.URLParam(r, "id")

		var req struct {
			Hostname string `json:"hostname"`
			Path     string `json:"path"`
			Service  string `json:"service"`
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}
		if req.Hostname == "" || req.Service == "" {
			writeError(w, "主机名和服务 URL 为必填项")
			return
		}

		// 获取当前 ingress 规则
		rules, err := cf.GetTunnelConfig(tunnelID)
		if err != nil {
			writeError(w, "获取隧道配置失败: "+err.Error())
			return
		}

		// 添加新规则
		rules = append(rules, cfapi.IngressRule{
			Hostname: req.Hostname,
			Path:     req.Path,
			Service:  req.Service,
		})

		// 更新配置
		if err := cf.SetTunnelConfig(tunnelID, rules); err != nil {
			writeError(w, "更新隧道配置失败: "+err.Error())
			return
		}

		// 自动创建 CNAME（失败静默跳过）
		zone, zErr := cf.FindZoneForHostname(req.Hostname)
		if zErr == nil {
			cf.CreateTunnelCNAME(zone.ID, req.Hostname, tunnelID)
		}

		database.AddLog(db, "info", "添加路由",
			fmt.Sprintf("隧道: %s, 主机名: %s, 服务: %s", tunnelID, req.Hostname, req.Service))
		writeJSON(w, map[string]bool{"created": true})
	}
}

// UpdateRoute 编辑路由
func UpdateRoute(cf *cfapi.Client, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tunnelID := chi.URLParam(r, "id")
		indexStr := chi.URLParam(r, "index")
		index, err := strconv.Atoi(indexStr)
		if err != nil {
			writeError(w, "无效的路由索引")
			return
		}

		var req struct {
			Hostname string `json:"hostname"`
			Path     string `json:"path"`
			Service  string `json:"service"`
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}

		rules, err := cf.GetTunnelConfig(tunnelID)
		if err != nil {
			writeError(w, "获取隧道配置失败: "+err.Error())
			return
		}

		if index < 0 || index >= len(rules) {
			writeError(w, "路由索引超出范围")
			return
		}

		oldHostname := rules[index].Hostname

		rules[index] = cfapi.IngressRule{
			Hostname: req.Hostname,
			Path:     req.Path,
			Service:  req.Service,
		}

		if err := cf.SetTunnelConfig(tunnelID, rules); err != nil {
			writeError(w, "更新隧道配置失败: "+err.Error())
			return
		}

		// 域名变更时：删旧 CNAME + 创新 CNAME
		if oldHostname != req.Hostname {
			if zone, zErr := cf.FindZoneForHostname(oldHostname); zErr == nil {
				cf.DeleteTunnelCNAME(zone.ID, oldHostname, tunnelID)
			}
			if zone, zErr := cf.FindZoneForHostname(req.Hostname); zErr == nil {
				cf.CreateTunnelCNAME(zone.ID, req.Hostname, tunnelID)
			}
		}

		database.AddLog(db, "info", "编辑路由",
			fmt.Sprintf("隧道: %s, 索引: %d, 主机名: %s", tunnelID, index, req.Hostname))
		writeJSON(w, map[string]bool{"updated": true})
	}
}

// DeleteRoute 删除路由
func DeleteRoute(cf *cfapi.Client, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tunnelID := chi.URLParam(r, "id")
		indexStr := chi.URLParam(r, "index")
		index, err := strconv.Atoi(indexStr)
		if err != nil {
			writeError(w, "无效的路由索引")
			return
		}

		rules, err := cf.GetTunnelConfig(tunnelID)
		if err != nil {
			writeError(w, "获取隧道配置失败: "+err.Error())
			return
		}

		if index < 0 || index >= len(rules) {
			writeError(w, "路由索引超出范围")
			return
		}

		hostname := rules[index].Hostname

		// 移除该规则
		rules = append(rules[:index], rules[index+1:]...)

		if err := cf.SetTunnelConfig(tunnelID, rules); err != nil {
			writeError(w, "更新隧道配置失败: "+err.Error())
			return
		}

		// 自动删除 CNAME（失败静默跳过）
		if zone, zErr := cf.FindZoneForHostname(hostname); zErr == nil {
			cf.DeleteTunnelCNAME(zone.ID, hostname, tunnelID)
		}

		database.AddLog(db, "info", "删除路由",
			fmt.Sprintf("隧道: %s, 主机名: %s", tunnelID, hostname))
		writeJSON(w, map[string]bool{"deleted": true})
	}
}
