package cfapi

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"tunnel-manager/internal/database"
)

const baseURL = "https://api.cloudflare.com/client/v4"

// Client Cloudflare API 客户端
type Client struct {
	db         *sql.DB
	httpClient *http.Client
}

// NewClient 创建客户端
func NewClient(db *sql.DB) *Client {
	return &Client{
		db:         db,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// CFResponse Cloudflare API 通用响应
type CFResponse struct {
	Success  bool              `json:"success"`
	Errors   []CFError         `json:"errors"`
	Messages []string          `json:"messages"`
	Result   json.RawMessage   `json:"result"`
	ResultInfo *CFResultInfo   `json:"result_info,omitempty"`
}

// CFError Cloudflare 错误
type CFError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// CFResultInfo 分页信息
type CFResultInfo struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	TotalPages int `json:"total_pages"`
	Count      int `json:"count"`
	TotalCount int `json:"total_count"`
}

// getCredentials 从数据库读取 API Token 和 Account ID
func (c *Client) getCredentials() (token string, accountID string, err error) {
	token, err = database.GetSetting(c.db, "cf_api_token")
	if err != nil || token == "" {
		return "", "", fmt.Errorf("API Token 未配置，请先在设置页面填写")
	}
	accountID, err = database.GetSetting(c.db, "cf_account_id")
	if err != nil || accountID == "" {
		return "", "", fmt.Errorf("Account ID 未配置，请先在设置页面填写")
	}
	return token, accountID, nil
}

// doRequest 发起 API 请求
func (c *Client) doRequest(method, path string, body interface{}) (*CFResponse, error) {
	token, _, err := c.getCredentials()
	if err != nil {
		return nil, err
	}

	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("序列化请求体失败: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, baseURL+path, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求 Cloudflare API 失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var cfResp CFResponse
	if err := json.Unmarshal(respBody, &cfResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %s", string(respBody))
	}

	if !cfResp.Success {
		msg := "未知错误"
		if len(cfResp.Errors) > 0 {
			msg = cfResp.Errors[0].Message
		}
		return nil, fmt.Errorf("Cloudflare API 错误: %s", msg)
	}

	return &cfResp, nil
}

// doRequestWithAccount 带 account_id 的请求
func (c *Client) doRequestWithAccount(method, path string, body interface{}) (*CFResponse, string, error) {
	_, accountID, err := c.getCredentials()
	if err != nil {
		return nil, "", err
	}
	fullPath := fmt.Sprintf("/accounts/%s%s", accountID, path)
	resp, err := c.doRequest(method, fullPath, body)
	return resp, accountID, err
}

// GetAccountID 获取 account ID
func (c *Client) GetAccountID() (string, error) {
	_, accountID, err := c.getCredentials()
	return accountID, err
}
