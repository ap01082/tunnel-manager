package handler

import (
	"database/sql"
	"net/http"
	"sync"

	"tunnel-manager/internal/cfapi"
	"tunnel-manager/internal/database"

	"github.com/go-chi/chi/v5"
)

// tunnelWithRoutes 隧道列表响应（含路由数）
type tunnelWithRoutes struct {
	cfapi.Tunnel
	RouteCount int `json:"route_count"`
}

// ListTunnels 列出所有隧道（含路由数）
func ListTunnels(cf *cfapi.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tunnels, err := cf.ListTunnels()
		if err != nil {
			writeError(w, err.Error())
			return
		}

		// 并发获取每个隧道的路由数量
		result := make([]tunnelWithRoutes, len(tunnels))
		var wg sync.WaitGroup
		for i, t := range tunnels {
			wg.Add(1)
			go func(idx int, tun cfapi.Tunnel) {
				defer wg.Done()
				routes, err := cf.GetRoutes(tun.ID)
				count := 0
				if err == nil {
					count = len(routes)
				}
				result[idx] = tunnelWithRoutes{
					Tunnel:     tun,
					RouteCount: count,
				}
			}(i, t)
		}
		wg.Wait()

		writeJSON(w, result)
	}
}

// CreateTunnel 创建隧道
func CreateTunnel(cf *cfapi.Client, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name string `json:"name"`
		}
		if err := readBody(r, &req); err != nil || req.Name == "" {
			writeError(w, "隧道名称为必填项")
			return
		}

		tunnel, token, err := cf.CreateTunnel(req.Name)
		if err != nil {
			writeError(w, err.Error())
			return
		}

		database.AddLog(db, "info", "创建隧道", "名称: "+req.Name+", ID: "+tunnel.ID)

		writeJSON(w, map[string]interface{}{
			"tunnel": tunnel,
			"token":  token,
		})
	}
}

// GetTunnel 获取隧道详情
func GetTunnel(cf *cfapi.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		tunnel, err := cf.GetTunnel(id)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		writeJSON(w, tunnel)
	}
}

// DeleteTunnel 删除隧道
func DeleteTunnel(cf *cfapi.Client, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if err := cf.DeleteTunnel(id); err != nil {
			writeError(w, err.Error())
			return
		}

		database.AddLog(db, "info", "删除隧道", "ID: "+id)
		writeJSON(w, map[string]bool{"deleted": true})
	}
}

// GetTunnelToken 获取隧道 token
func GetTunnelToken(cf *cfapi.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		token, err := cf.GetTunnelToken(id)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		writeJSON(w, map[string]string{"token": token})
	}
}

// RenameTunnel 重命名隧道
func RenameTunnel(cf *cfapi.Client, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		var req struct {
			Name string `json:"name"`
		}
		if err := readBody(r, &req); err != nil || req.Name == "" {
			writeError(w, "隧道名称为必填项")
			return
		}
		if err := cf.RenameTunnel(id, req.Name); err != nil {
			writeError(w, err.Error())
			return
		}
		database.AddLog(db, "info", "重命名隧道", "ID: "+id+", 新名称: "+req.Name)
		writeJSON(w, map[string]bool{"renamed": true})
	}
}

// RotateTunnelToken 轮换隧道令牌
func RotateTunnelToken(cf *cfapi.Client, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		newToken, err := cf.RotateTunnelToken(id)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		database.AddLog(db, "info", "轮换隧道令牌", "ID: "+id)
		writeJSON(w, map[string]string{"token": newToken})
	}
}
