package cfapi

import (
	"encoding/json"
	"fmt"
)

// IngressRule 隧道 ingress 规则
type IngressRule struct {
	Hostname string `json:"hostname,omitempty"`
	Path     string `json:"path,omitempty"`
	Service  string `json:"service"`
}

// TunnelConfig 隧道配置
type TunnelConfig struct {
	Ingress []IngressRule `json:"ingress"`
}

// RouteInfo 前端使用的路由信息（包含 zone 信息）
type RouteInfo struct {
	Hostname string `json:"hostname"`
	Path     string `json:"path"`
	Service  string `json:"service"`
	Index    int    `json:"index"`
}

// GetTunnelConfig 获取隧道的 ingress 配置
func (c *Client) GetTunnelConfig(tunnelID string) ([]IngressRule, error) {
	path := fmt.Sprintf("/cfd_tunnel/%s/configurations", tunnelID)
	resp, _, err := c.doRequestWithAccount("GET", path, nil)
	if err != nil {
		return nil, err
	}

	// 响应格式: {"config": {"ingress": [...]}}
	var wrapper struct {
		Config TunnelConfig `json:"config"`
	}
	if err := json.Unmarshal(resp.Result, &wrapper); err != nil {
		// 尝试直接解析
		var config TunnelConfig
		if err2 := json.Unmarshal(resp.Result, &config); err2 != nil {
			return nil, fmt.Errorf("解析隧道配置失败: %w", err)
		}
		return filterCatchAll(config.Ingress), nil
	}

	return filterCatchAll(wrapper.Config.Ingress), nil
}

// SetTunnelConfig 更新隧道的 ingress 配置
func (c *Client) SetTunnelConfig(tunnelID string, ingress []IngressRule) error {
	// 自动在末尾添加 catch-all 规则
	fullIngress := append(ingress, IngressRule{Service: "http_status:404"})

	body := map[string]interface{}{
		"config": TunnelConfig{Ingress: fullIngress},
	}

	path := fmt.Sprintf("/cfd_tunnel/%s/configurations", tunnelID)
	_, _, err := c.doRequestWithAccount("PUT", path, body)
	return err
}

// filterCatchAll 移除末尾的 catch-all 规则
func filterCatchAll(ingress []IngressRule) []IngressRule {
	if len(ingress) == 0 {
		return ingress
	}
	last := ingress[len(ingress)-1]
	if last.Hostname == "" && last.Path == "" && (last.Service == "http_status:404" || last.Service == "http_status:503") {
		return ingress[:len(ingress)-1]
	}
	return ingress
}

// GetRoutes 获取隧道路由列表（带 index）
func (c *Client) GetRoutes(tunnelID string) ([]RouteInfo, error) {
	rules, err := c.GetTunnelConfig(tunnelID)
	if err != nil {
		return nil, err
	}

	routes := make([]RouteInfo, len(rules))
	for i, r := range rules {
		routes[i] = RouteInfo{
			Hostname: r.Hostname,
			Path:     r.Path,
			Service:  r.Service,
			Index:    i,
		}
	}
	return routes, nil
}
