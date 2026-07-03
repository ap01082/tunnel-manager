package cfapi

import (
	"encoding/json"
	"fmt"
	"time"
)

// Tunnel Cloudflare Tunnel 信息
type Tunnel struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	Status     string         `json:"status"`     // healthy, degraded, down, inactive
	CreatedAt  time.Time      `json:"created_at"`
	DeletedAt  *time.Time     `json:"deleted_at"`
	Connections []TunnelConn  `json:"connections"`
	Metadata   map[string]any `json:"metadata"`
	TunnelType string         `json:"tun_type"` // cloudflared
	RemoteConfig bool         `json:"remote_config"`
}

// TunnelConn 隧道连接信息
type TunnelConn struct {
	ColoName    string    `json:"colo_name"`
	ID          string    `json:"id"`
	IsPendingReconnect bool `json:"is_pending_reconnect"`
	OriginIP    string    `json:"origin_ip"`
	OpenedAt    time.Time `json:"opened_at"`
	ClientID    string    `json:"client_id"`
	ClientVersion string  `json:"client_version"`
}

// TunnelTokenResponse 创建隧道时的 token 响应
type TunnelTokenResponse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Token string `json:"token"`
}

// ListTunnels 列出所有隧道
func (c *Client) ListTunnels() ([]Tunnel, error) {
	resp, _, err := c.doRequestWithAccount("GET", "/cfd_tunnel?is_deleted=false", nil)
	if err != nil {
		return nil, err
	}

	var tunnels []Tunnel
	if err := json.Unmarshal(resp.Result, &tunnels); err != nil {
		return nil, fmt.Errorf("解析隧道列表失败: %w", err)
	}
	return tunnels, nil
}

// CreateTunnel 创建隧道，返回隧道信息和 token
func (c *Client) CreateTunnel(name string) (*Tunnel, string, error) {
	body := map[string]string{"name": name}
	resp, _, err := c.doRequestWithAccount("POST", "/cfd_tunnel", body)
	if err != nil {
		return nil, "", err
	}

	// 创建响应包含 token
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(resp.Result, &raw); err != nil {
		return nil, "", err
	}

	var tunnel Tunnel
	if err := json.Unmarshal(resp.Result, &tunnel); err != nil {
		return nil, "", fmt.Errorf("解析隧道信息失败: %w", err)
	}

	var token string
	if t, ok := raw["token"]; ok {
		json.Unmarshal(t, &token)
	}

	return &tunnel, token, nil
}

// GetTunnel 获取单个隧道详情
func (c *Client) GetTunnel(tunnelID string) (*Tunnel, error) {
	path := fmt.Sprintf("/cfd_tunnel/%s", tunnelID)
	resp, _, err := c.doRequestWithAccount("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var tunnel Tunnel
	if err := json.Unmarshal(resp.Result, &tunnel); err != nil {
		return nil, fmt.Errorf("解析隧道信息失败: %w", err)
	}
	return &tunnel, nil
}

// DeleteTunnel 删除隧道
func (c *Client) DeleteTunnel(tunnelID string) error {
	path := fmt.Sprintf("/cfd_tunnel/%s", tunnelID)
	_, _, err := c.doRequestWithAccount("DELETE", path, nil)
	return err
}

// GetTunnelToken 获取隧道的 token（用于安装 cloudflared）
func (c *Client) GetTunnelToken(tunnelID string) (string, error) {
	path := fmt.Sprintf("/cfd_tunnel/%s/token", tunnelID)
	resp, _, err := c.doRequestWithAccount("GET", path, nil)
	if err != nil {
		return "", err
	}

	var token string
	if err := json.Unmarshal(resp.Result, &token); err != nil {
		return "", fmt.Errorf("解析 token 失败: %w", err)
	}
	return token, nil
}

// RenameTunnel 重命名隧道
func (c *Client) RenameTunnel(tunnelID, name string) error {
	path := fmt.Sprintf("/cfd_tunnel/%s", tunnelID)
	body := map[string]string{"name": name}
	_, _, err := c.doRequestWithAccount("PATCH", path, body)
	return err
}

// RotateTunnelToken 轮换隧道令牌，返回新令牌
func (c *Client) RotateTunnelToken(tunnelID string) (string, error) {
	path := fmt.Sprintf("/cfd_tunnel/%s/token", tunnelID)
	resp, _, err := c.doRequestWithAccount("POST", path, nil)
	if err != nil {
		return "", err
	}

	var token string
	if err := json.Unmarshal(resp.Result, &token); err != nil {
		return "", fmt.Errorf("解析新 token 失败: %w", err)
	}
	return token, nil
}

// MapStatus 将 CF 状态映射为中文
func MapStatus(status string) string {
	switch status {
	case "healthy":
		return "健康"
	case "degraded", "down":
		return "离线"
	case "inactive":
		return "非活动"
	default:
		return status
	}
}
