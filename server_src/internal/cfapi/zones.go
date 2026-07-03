package cfapi

import (
	"encoding/json"
	"fmt"
)

// Zone Cloudflare Zone 信息
type Zone struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

// DNSRecord DNS 记录
type DNSRecord struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Content  string `json:"content"`
	Proxied  bool   `json:"proxied"`
	TTL      int    `json:"ttl"`
	Priority *int   `json:"priority,omitempty"`
	Comment  string `json:"comment,omitempty"`
}

// DNSRecordRequest 创建/更新 DNS 记录的请求体
type DNSRecordRequest struct {
	Type     string `json:"type"`
	Name     string `json:"name"`
	Content  string `json:"content"`
	Proxied  bool   `json:"proxied"`
	TTL      int    `json:"ttl,omitempty"`
	Priority *int   `json:"priority,omitempty"`
	Comment  string `json:"comment,omitempty"`
}

// ListDNSRecords 列出 zone 下所有 DNS 记录
func (c *Client) ListDNSRecords(zoneID string) ([]DNSRecord, error) {
	path := fmt.Sprintf("/zones/%s/dns_records?per_page=100", zoneID)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var records []DNSRecord
	if err := json.Unmarshal(resp.Result, &records); err != nil {
		return nil, fmt.Errorf("解析 DNS 记录失败: %w", err)
	}
	return records, nil
}

// CreateDNSRecord 创建 DNS 记录
func (c *Client) CreateDNSRecord(zoneID string, req DNSRecordRequest) (*DNSRecord, error) {
	path := fmt.Sprintf("/zones/%s/dns_records", zoneID)
	resp, err := c.doRequest("POST", path, req)
	if err != nil {
		return nil, err
	}
	var record DNSRecord
	if err := json.Unmarshal(resp.Result, &record); err != nil {
		return nil, fmt.Errorf("解析 DNS 记录失败: %w", err)
	}
	return &record, nil
}

// UpdateDNSRecord 更新 DNS 记录
func (c *Client) UpdateDNSRecord(zoneID, recordID string, req DNSRecordRequest) (*DNSRecord, error) {
	path := fmt.Sprintf("/zones/%s/dns_records/%s", zoneID, recordID)
	resp, err := c.doRequest("PUT", path, req)
	if err != nil {
		return nil, err
	}
	var record DNSRecord
	if err := json.Unmarshal(resp.Result, &record); err != nil {
		return nil, fmt.Errorf("解析 DNS 记录失败: %w", err)
	}
	return &record, nil
}

// DeleteDNSRecord 删除 DNS 记录
func (c *Client) DeleteDNSRecord(zoneID, recordID string) error {
	path := fmt.Sprintf("/zones/%s/dns_records/%s", zoneID, recordID)
	_, err := c.doRequest("DELETE", path, nil)
	return err
}

// ListZones 列出账户下的 zones
func (c *Client) ListZones() ([]Zone, error) {
	_, accountID, err := c.getCredentials()
	if err != nil {
		return nil, err
	}

	path := fmt.Sprintf("/zones?account.id=%s&per_page=50", accountID)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var zones []Zone
	if err := json.Unmarshal(resp.Result, &zones); err != nil {
		return nil, fmt.Errorf("解析 zones 失败: %w", err)
	}
	return zones, nil
}

// CreateTunnelCNAME 创建指向隧道的 CNAME 记录
func (c *Client) CreateTunnelCNAME(zoneID, hostname, tunnelID string) error {
	body := map[string]interface{}{
		"type":    "CNAME",
		"name":    hostname,
		"content": fmt.Sprintf("%s.cfargotunnel.com", tunnelID),
		"proxied": true,
	}

	path := fmt.Sprintf("/zones/%s/dns_records", zoneID)
	_, err := c.doRequest("POST", path, body)
	return err
}

// DeleteTunnelCNAME 删除指向隧道的 CNAME 记录
func (c *Client) DeleteTunnelCNAME(zoneID, hostname, tunnelID string) error {
	// 先查找对应的 DNS 记录
	path := fmt.Sprintf("/zones/%s/dns_records?type=CNAME&name=%s", zoneID, hostname)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return err
	}

	var records []DNSRecord
	if err := json.Unmarshal(resp.Result, &records); err != nil {
		return err
	}

	target := fmt.Sprintf("%s.cfargotunnel.com", tunnelID)
	for _, r := range records {
		if r.Content == target {
			delPath := fmt.Sprintf("/zones/%s/dns_records/%s", zoneID, r.ID)
			_, err := c.doRequest("DELETE", delPath, nil)
			return err
		}
	}
	return nil // 没找到就不删
}

// FindZoneForHostname 根据主机名找到最匹配的 zone
func (c *Client) FindZoneForHostname(hostname string) (*Zone, error) {
	zones, err := c.ListZones()
	if err != nil {
		return nil, err
	}

	// 最长后缀匹配
	var best *Zone
	for i := range zones {
		z := &zones[i]
		if len(z.Name) > 0 && (hostname == z.Name || len(hostname) > len(z.Name)+1 && hostname[len(hostname)-len(z.Name)-1:] == "."+z.Name) {
			if best == nil || len(z.Name) > len(best.Name) {
				best = z
			}
		}
	}

	if best == nil {
		return nil, fmt.Errorf("未找到匹配的 Zone，主机名: %s", hostname)
	}
	return best, nil
}
