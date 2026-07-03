package tencentapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// Client 腾讯云 API 客户端（支持 DNSPod 和 EdgeOne）
type Client struct {
	SecretID  string
	SecretKey string
	Host      string // 如 dnspod.tencentcloudapi.com
	Service   string // 如 dnspod, teo
	Version   string // 如 2021-03-23, 2022-09-01
}

// NewClient 创建 DNSPod 客户端
func NewClient(secretID, secretKey string) *Client {
	return &Client{
		SecretID:  secretID,
		SecretKey: secretKey,
		Host:      "dnspod.tencentcloudapi.com",
		Service:   "dnspod",
		Version:   "2021-03-23",
	}
}

// NewEdgeOneClient 创建 EdgeOne 客户端
func NewEdgeOneClient(secretID, secretKey string) *Client {
	return &Client{
		SecretID:  secretID,
		SecretKey: secretKey,
		Host:      "teo.tencentcloudapi.com",
		Service:   "teo",
		Version:   "2022-09-01",
	}
}

// ===== DNSPod 数据结构 =====

// Zone DNSPod 域名
type Zone struct {
	Domain      string `json:"Domain"`
	Name        string `json:"Name,omitempty"` // API 返回域名在 Name 字段
	DomainID    int64  `json:"DomainId"`
	Status      string `json:"Status"`
	RecordCount int    `json:"RecordCountInfo"`
	DNSPodType  string `json:"DNSPodType"`
}

// Record DNSPod 记录
type Record struct {
	RecordID  int64  `json:"RecordId"`
	Name      string `json:"Name"` // 子域名前缀
	Line      string `json:"Line"`
	LineID    string `json:"LineId"`
	Type      string `json:"Type"`
	Value     string `json:"Value"`
	Weight    *int   `json:"Weight"`
	MX        int    `json:"MX"`
	TTL       int    `json:"TTL"`
	Status    string `json:"Status"` // ENABLE / DISABLE
	UpdatedOn string `json:"UpdatedOn"`
}

// RecordRequest DNSPod 创建/修改记录请求
type RecordRequest struct {
	Domain       string `json:"Domain"`
	DomainID     int64  `json:"DomainId,omitempty"`
	SubDomain    string `json:"SubDomain"`
	RecordType   string `json:"RecordType"`
	RecordLine   string `json:"RecordLine"`
	RecordLineID string `json:"RecordLineId,omitempty"`
	Value        string `json:"Value"`
	MX           int    `json:"MX,omitempty"`
	TTL          int    `json:"TTL,omitempty"`
	Weight       *int   `json:"Weight,omitempty"`
	Status       string `json:"Status,omitempty"`
	RecordID     int64  `json:"RecordId,omitempty"`
}

// ===== EdgeOne 数据结构 =====

// EdgeOneZone EdgeOne 站点
type EdgeOneZone struct {
	ZoneID       string   `json:"ZoneId"`
	ZoneName     string   `json:"ZoneName"`
	ActiveStatus string   `json:"ActiveStatus"` // online / offline / pending
	Area         string   `json:"Area"`         // global / mainland_china / overseas
	Status       string   `json:"Status"`       // active / pending / moved / offline
	Type         string   `json:"Type"`         // partial / full
	CnameStatus  string   `json:"CnameStatus"`
	NameServers  []string `json:"NameServers"`  // EdgeOne 分配的 NS 地址
	CreatedOn    string   `json:"CreatedOn"`
	Paused       bool     `json:"Paused"`
}

// EdgeOneDnsRecord EdgeOne DNS 记录
type EdgeOneDnsRecord struct {
	RecordID string `json:"RecordId"`
	Name     string `json:"Name"`
	Type     string `json:"Type"`
	Content  string `json:"Content"`
	Location string `json:"Location"` // 线路
	TTL      int    `json:"TTL"`
	Weight   *int   `json:"Weight"`
	Status   string `json:"Status"` // enable / disable
}

// EdgeOneDnsRecordRequest EdgeOne 创建 DNS 记录请求
type EdgeOneDnsRecordRequest struct {
	ZoneID   string `json:"ZoneId"`
	Name     string `json:"Name"`
	Type     string `json:"Type"`
	Content  string `json:"Content"`
	Location string `json:"Location,omitempty"`
	TTL      int    `json:"TTL,omitempty"`
	Weight   *int   `json:"Weight,omitempty"`
	Status   string `json:"Status,omitempty"`
}

// AccelerationDomain EdgeOne 加速域名
type AccelerationDomain struct {
	DomainID       string              `json:"DomainId"`
	DomainName     string              `json:"DomainName"`
	DomainStatus   string              `json:"DomainStatus"` // online / offline / deploying
	Cname          string              `json:"Cname"`
	ZoneID         string              `json:"ZoneId"`
	IPv6Status     string              `json:"IPv6Status"`
	OriginProtocol string              `json:"OriginProtocol"`
	OriginDetail   *AccelOriginDetail  `json:"OriginDetail,omitempty"`
	CreatedOn      string              `json:"CreatedOn"`
	Certificate    *AccelCertificate   `json:"Certificate,omitempty"`
	CnameVerified  bool                `json:"CnameVerified"`  // DNS 查询验证 CNAME 是否已配置
	HttpsEnabled   bool                `json:"HttpsEnabled"`   // 是否配置了 HTTPS
}

// AccelCertificate HTTPS 证书信息
type AccelCertificate struct {
	Mode string           `json:"Mode"` // disable / enable
	List []interface{}    `json:"List"`
}

// AccelOriginDetail 源站详情
type AccelOriginDetail struct {
	OriginType string `json:"OriginType"` // IP_DOMAIN / DOMAIN
	Origin     string `json:"Origin"`
}

// AccelDomainRequest 创建加速域名请求
type AccelDomainRequest struct {
	ZoneID       string            `json:"ZoneId"`
	DomainName   string            `json:"DomainName"`
	OriginInfo   *AccelOriginInfo  `json:"OriginInfo,omitempty"`
}

// AccelOriginInfo 加速域名源站信息
type AccelOriginInfo struct {
	OriginType string `json:"OriginType"` // IP_DOMAIN / DOMAIN
	Origin     string `json:"Origin"`
}

// ===== DNSPod API 方法 =====

func (c *Client) DescribeDomainList() ([]Zone, error) {
	raw, err := c.call("DescribeDomainList", map[string]interface{}{
		"Type": "ALL", "Limit": 100,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		DomainList []Zone `json:"DomainList"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("解析域名列表失败: %w", err)
	}
	for i := range result.DomainList {
		if result.DomainList[i].Domain == "" {
			result.DomainList[i].Domain = result.DomainList[i].Name
		}
	}
	return result.DomainList, nil
}

func (c *Client) DescribeRecordList(domain string) ([]Record, error) {
	raw, err := c.call("DescribeRecordList", map[string]interface{}{
		"Domain": domain, "Limit": 500,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		RecordList []Record `json:"RecordList"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("解析记录列表失败: %w", err)
	}
	return result.RecordList, nil
}

func (c *Client) CreateRecord(req RecordRequest) (int64, error) {
	params := map[string]interface{}{
		"Domain": req.Domain, "SubDomain": req.SubDomain,
		"RecordType": req.RecordType, "RecordLine": req.RecordLine, "Value": req.Value,
	}
	if req.RecordLineID != "" { params["RecordLineId"] = req.RecordLineID }
	if req.MX > 0 { params["MX"] = req.MX }
	if req.TTL > 0 { params["TTL"] = req.TTL }

	raw, err := c.call("CreateRecord", params)
	if err != nil { return 0, err }
	var result struct{ RecordId int64 `json:"RecordId"` }
	if err := json.Unmarshal(raw, &result); err != nil { return 0, err }
	return result.RecordId, nil
}

func (c *Client) ModifyRecord(req RecordRequest) error {
	params := map[string]interface{}{
		"Domain": req.Domain, "SubDomain": req.SubDomain,
		"RecordType": req.RecordType, "RecordLine": req.RecordLine,
		"Value": req.Value, "RecordId": req.RecordID,
	}
	if req.RecordLineID != "" { params["RecordLineId"] = req.RecordLineID }
	if req.MX > 0 { params["MX"] = req.MX }
	if req.TTL > 0 { params["TTL"] = req.TTL }
	_, err := c.call("ModifyRecord", params)
	return err
}

func (c *Client) DeleteRecord(domain string, recordID int64) error {
	_, err := c.call("DeleteRecord", map[string]interface{}{
		"Domain": domain, "RecordId": recordID,
	})
	return err
}

func (c *Client) ModifyRecordStatus(domain string, recordID int64, status string) error {
	_, err := c.call("ModifyRecordStatus", map[string]interface{}{
		"Domain": domain, "RecordId": recordID, "Status": status,
	})
	return err
}

// ===== EdgeOne API 方法 =====

// DescribeZones 查询 EdgeOne 站点列表
func (c *Client) DescribeZones() ([]EdgeOneZone, error) {
	raw, err := c.call("DescribeZones", map[string]interface{}{
		"Offset": 0, "Limit": 100,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		Zones      []EdgeOneZone `json:"Zones"`
		TotalCount int           `json:"TotalCount"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("解析站点列表失败: %w", err)
	}
	return result.Zones, nil
}

// DescribeDnsRecords 查询 EdgeOne DNS 记录
func (c *Client) DescribeDnsRecords(zoneID string) ([]EdgeOneDnsRecord, error) {
	raw, err := c.call("DescribeDnsRecords", map[string]interface{}{
		"ZoneId": zoneID, "Offset": 0, "Limit": 200,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		DnsRecords []EdgeOneDnsRecord `json:"DnsRecords"`
		TotalCount int                `json:"TotalCount"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("解析 DNS 记录失败: %w", err)
	}
	return result.DnsRecords, nil
}

// CreateDnsRecord 创建 EdgeOne DNS 记录
func (c *Client) CreateDnsRecord(req EdgeOneDnsRecordRequest) (string, error) {
	params := map[string]interface{}{
		"ZoneId": req.ZoneID, "Name": req.Name,
		"Type": req.Type, "Content": req.Content,
	}
	if req.Location != "" { params["Location"] = req.Location }
	if req.TTL > 0 { params["TTL"] = req.TTL }
	if req.Status != "" { params["Status"] = req.Status }

	raw, err := c.call("CreateDnsRecord", params)
	if err != nil { return "", err }
	var result struct{ RecordId string `json:"RecordId"` }
	if err := json.Unmarshal(raw, &result); err != nil { return "", err }
	return result.RecordId, nil
}

// DeleteDnsRecords 批量删除 EdgeOne DNS 记录
func (c *Client) DeleteDnsRecords(zoneID string, recordIDs []string) error {
	_, err := c.call("DeleteDnsRecords", map[string]interface{}{
		"ZoneId":    zoneID,
		"RecordIds": recordIDs,
	})
	return err
}

// ModifyDnsRecordsStatus 批量修改 DNS 记录状态（用 RecordsToEnable / RecordsToDisable）
func (c *Client) ModifyDnsRecordsStatus(zoneID string, recordIDs []string, status string) error {
	params := map[string]interface{}{
		"ZoneId": zoneID,
	}
	if status == "enable" {
		params["RecordsToEnable"] = recordIDs
	} else {
		params["RecordsToDisable"] = recordIDs
	}
	_, err := c.call("ModifyDnsRecordsStatus", params)
	return err
}

// ModifyDnsRecord 修改单条 DNS 记录
func (c *Client) ModifyDnsRecord(req EdgeOneDnsRecordRequest, recordID string) error {
	params := map[string]interface{}{
		"ZoneId":   req.ZoneID,
		"RecordId": recordID,
		"Name":     req.Name,
		"Type":     req.Type,
		"Content":  req.Content,
	}
	if req.TTL > 0 {
		params["TTL"] = req.TTL
	}
	if req.Weight != nil {
		params["Weight"] = *req.Weight
	}
	if req.Location != "" {
		params["Location"] = req.Location
	}
	_, err := c.call("ModifyDnsRecord", params)
	return err
}

// DescribeAccelerationDomains 查询加速域名列表
func (c *Client) DescribeAccelerationDomains(zoneID string) ([]AccelerationDomain, error) {
	raw, err := c.call("DescribeAccelerationDomains", map[string]interface{}{
		"ZoneId": zoneID, "Offset": 0, "Limit": 200,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		Domains    []AccelerationDomain `json:"AccelerationDomains"`
		TotalCount int                  `json:"TotalCount"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("解析加速域名失败: %w", err)
	}
	// 对每个域名做 DNS CNAME 验证 + HTTPS 检测
	for i := range result.Domains {
		d := &result.Domains[i]
		// DNS CNAME 验证：沿 CNAME 链检查是否经过 EdgeOne
		if d.DomainStatus == "online" && d.Cname != "" {
			d.CnameVerified = verifyCnameChain(d.DomainName, d.Cname)
		} else {
			d.CnameVerified = false
		}
		// HTTPS 检测
		if d.Certificate != nil && d.Certificate.Mode != "disable" && len(d.Certificate.List) > 0 {
			d.HttpsEnabled = true
		}
	}
	return result.Domains, nil
}

// verifyCnameChain 沿 CNAME 链检查是否经过 EdgeOne（最多 5 跳）
func verifyCnameChain(domain, expectedCname string) bool {
	current := domain
	seen := map[string]bool{domain: true}
	for i := 0; i < 5; i++ {
		cname, err := net.LookupCNAME(current)
		if err != nil || cname == "" {
			return false
		}
		cname = strings.TrimSuffix(cname, ".")
		if cname == "" || cname == current {
			return false
		}
		// 精确匹配 EdgeOne 期望的 CNAME
		if cname == expectedCname {
			return true
		}
		lower := strings.ToLower(cname)
		// 链中任意一跳包含 EdgeOne 关键字也视为已配置
		if strings.Contains(lower, "edgeone") || strings.Contains(lower, "qeo") || strings.Contains(lower, "tencent") {
			return true
		}
		if seen[cname] {
			break // 防止循环
		}
		seen[cname] = true
		current = cname
	}
	return false
}

// DescribeAccelerationDomainsRaw 返回原始 JSON（调试用）
func (c *Client) DescribeAccelerationDomainsRaw(zoneID string) (json.RawMessage, error) {
	return c.call("DescribeAccelerationDomains", map[string]interface{}{
		"ZoneId": zoneID, "Offset": 0, "Limit": 200,
	})
}

// CreateAccelerationDomain 创建加速域名
func (c *Client) CreateAccelerationDomain(req AccelDomainRequest, opts map[string]interface{}) error {
	params := map[string]interface{}{
		"ZoneId":     req.ZoneID,
		"DomainName": req.DomainName,
	}
	if req.OriginInfo != nil {
		params["OriginInfo"] = req.OriginInfo
	}
	for k, v := range opts {
		if v != nil && v != "" && v != 0 {
			params[k] = v
		}
	}
	_, err := c.call("CreateAccelerationDomain", params)
	return err
}

// DeleteAccelerationDomains 批量删除加速域名
func (c *Client) DeleteAccelerationDomains(zoneID string, domainNames []string) error {
	_, err := c.call("DeleteAccelerationDomains", map[string]interface{}{
		"ZoneId":      zoneID,
		"DomainNames": domainNames,
	})
	return err
}

// ModifyAccelerationDomain 修改加速域名配置（源站、协议、IPv6、端口等）
func (c *Client) ModifyAccelerationDomain(zoneID string, domainName string, opts map[string]interface{}) error {
	params := map[string]interface{}{
		"ZoneId":     zoneID,
		"DomainName": domainName,
	}
	for k, v := range opts {
		if v != nil && v != "" && v != 0 {
			params[k] = v
		}
	}
	_, err := c.call("ModifyAccelerationDomain", params)
	return err
}

// ModifyAccelerationDomainStatuses 批量修改加速域名状态（Status: "online"=启用, "offline"=停用）
func (c *Client) ModifyAccelerationDomainStatuses(zoneID string, domainNames []string, status string) error {
	_, err := c.call("ModifyAccelerationDomainStatuses", map[string]interface{}{
		"ZoneId":      zoneID,
		"DomainNames": domainNames,
		"Status":      status,
		"Force":       false,
	})
	return err
}

// ModifyZone 修改站点配置（切换接入模式：partial=CNAME, full=NS）
func (c *Client) ModifyZone(zoneID string, zoneType string) error {
	_, err := c.call("ModifyZone", map[string]interface{}{
		"ZoneId": zoneID,
		"Type":   zoneType,
	})
	return err
}

// ===== TC3 签名核心（泛化版） =====

func (c *Client) call(action string, payload map[string]interface{}) (json.RawMessage, error) {
	payloadJSON, _ := json.Marshal(payload)
	payloadStr := string(payloadJSON)

	timestamp := time.Now().Unix()
	date := time.Unix(timestamp, 0).UTC().Format("2006-01-02")

	// 1. 规范请求串
	headers := map[string]string{
		"content-type": "application/json; charset=utf-8",
		"host":         c.Host,
		"x-tc-action":  strings.ToLower(action),
	}
	signedHeaderKeys := make([]string, 0, len(headers))
	for k := range headers {
		signedHeaderKeys = append(signedHeaderKeys, k)
	}
	sort.Strings(signedHeaderKeys)

	var canonicalHeaders strings.Builder
	for _, k := range signedHeaderKeys {
		canonicalHeaders.WriteString(k)
		canonicalHeaders.WriteByte(':')
		canonicalHeaders.WriteString(headers[k])
		canonicalHeaders.WriteByte('\n')
	}

	canonicalRequest := "POST\n/\n\n" +
		canonicalHeaders.String() + "\n" +
		strings.Join(signedHeaderKeys, ";") + "\n" +
		sha256Hex(payloadStr)

	// 2. 待签名字符串
	credentialScope := date + "/" + c.Service + "/tc3_request"
	stringToSign := "TC3-HMAC-SHA256\n" +
		fmt.Sprintf("%d", timestamp) + "\n" +
		credentialScope + "\n" +
		sha256Hex(canonicalRequest)

	// 3. 派生签名密钥 + 计算签名
	signingKey := hmacSHA256(hmacSHA256(hmacSHA256([]byte("TC3"+c.SecretKey), date), c.Service), "tc3_request")
	signature := hex.EncodeToString(hmacSHA256(signingKey, stringToSign))

	// 4. Authorization
	authorization := fmt.Sprintf(
		"TC3-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		c.SecretID, credentialScope, strings.Join(signedHeaderKeys, ";"), signature,
	)

	// 发送请求
	req, _ := http.NewRequest("POST", "https://"+c.Host, strings.NewReader(payloadStr))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("Host", c.Host)
	req.Header.Set("X-TC-Action", action)
	req.Header.Set("X-TC-Version", c.Version)
	req.Header.Set("X-TC-Timestamp", fmt.Sprintf("%d", timestamp))
	req.Header.Set("Authorization", authorization)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求 %s 失败: %w", c.Service, err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	// 手动解析，先检测 Error
	var rawResp map[string]interface{}
	if err := json.Unmarshal(body, &rawResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %s", string(body))
	}

	respObj, ok := rawResp["Response"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("无效响应格式: %s", string(body))
	}

	if errObj, ok := respObj["Error"].(map[string]interface{}); ok {
		code, _ := errObj["Code"].(string)
		msg, _ := errObj["Message"].(string)
		return nil, fmt.Errorf("[%s] %s", code, msg)
	}

	innerJSON, _ := json.Marshal(respObj)
	return json.RawMessage(innerJSON), nil
}

// ===== 辅助函数 =====

func sha256Hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func hmacSHA256(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return h.Sum(nil)
}

func URLEncode(params map[string]string) string {
	vals := url.Values{}
	for k, v := range params {
		vals.Set(k, v)
	}
	return vals.Encode()
}
