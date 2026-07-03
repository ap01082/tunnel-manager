package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"tunnel-manager/internal/database"
)

// writeJSON 写入 JSON 响应
func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"code": 0, "data": data})
}

// writeError 写入错误响应
func writeError(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"code": 1, "message": msg})
}

// readBody 读取 JSON body
func readBody(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}

// GetSettings 获取设置（返回完整 token，前端通过显示/隐藏按钮控制）
func GetSettings(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, _ := database.GetSetting(db, "cf_api_token")
		accountID, _ := database.GetSetting(db, "cf_account_id")
		tencentID, _ := database.GetSetting(db, "tencent_secret_id")
		tencentKey, _ := database.GetSetting(db, "tencent_secret_key")
		nodeKey, _ := database.GetSetting(db, "node_secret_key")

		configured := token != "" && accountID != ""
		tencentConfigured := tencentID != "" && tencentKey != ""

		writeJSON(w, map[string]interface{}{
			"configured":         configured,
			"api_token":          token,
			"account_id":         accountID,
			"tencent_configured": tencentConfigured,
			"tencent_secret_id":  tencentID,
			"tencent_secret_key": tencentKey,
			"node_secret_key":    nodeKey,
		})
	}
}

// PutSettings 保存设置
func PutSettings(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			APIToken         string `json:"api_token"`
			AccountID        string `json:"account_id"`
			TencentSecretID  string `json:"tencent_secret_id"`
			TencentSecretKey string `json:"tencent_secret_key"`
			NodeSecretKey    string `json:"node_secret_key"`
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}

		// Cloudflare 设置：Account ID 必填，token 可选（空则保留原值）
		if req.AccountID != "" {
			if req.APIToken != "" {
				if err := database.SetSetting(db, "cf_api_token", req.APIToken); err != nil {
					writeError(w, "保存 API Token 失败: "+err.Error())
					return
				}
			}
			if err := database.SetSetting(db, "cf_account_id", req.AccountID); err != nil {
				writeError(w, "保存 Account ID 失败: "+err.Error())
				return
			}
		}

		// 腾讯云设置：有值就保存
		if req.TencentSecretID != "" {
			if err := database.SetSetting(db, "tencent_secret_id", req.TencentSecretID); err != nil {
				writeError(w, "保存腾讯云 SecretId 失败: "+err.Error())
				return
			}
		}
		if req.TencentSecretKey != "" {
			if err := database.SetSetting(db, "tencent_secret_key", req.TencentSecretKey); err != nil {
				writeError(w, "保存腾讯云 SecretKey 失败: "+err.Error())
				return
			}
		}

		// 节点密钥：有值就保存（空字符串表示清除）
		if req.NodeSecretKey != "" {
			if err := database.SetSetting(db, "node_secret_key", req.NodeSecretKey); err != nil {
				writeError(w, "保存节点密钥失败: "+err.Error())
				return
			}
		}

		database.AddLog(db, "info", "设置已更新", "设置已保存")
		writeJSON(w, map[string]bool{"saved": true})
	}
}
