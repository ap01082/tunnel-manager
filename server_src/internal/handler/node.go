package handler

import (
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"

	"tunnel-manager/internal/database"

	"github.com/go-chi/chi/v5"
)

// NodeReport 节点上报 IP
func NodeReport(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 校验全局密钥
		key := r.Header.Get("X-Node-Key")
		storedKey, _ := database.GetSetting(db, "node_secret_key")
		if storedKey == "" {
			writeError(w, "服务器未配置节点密钥，请先在设置页配置")
			return
		}
		if key != storedKey {
			writeError(w, "密钥错误")
			return
		}

		var req struct {
			Hostname   string `json:"hostname"`
			OS         string `json:"os"`
			LocalIPv4  string `json:"local_ipv4"`
			LocalIPv6  string `json:"local_ipv6"`
			PublicIPv4 string `json:"public_ipv4"`
			PublicIPv6 string `json:"public_ipv6"`
			Interval   int    `json:"interval"`
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}
		if req.Hostname == "" {
			writeError(w, "hostname 不能为空")
			return
		}
		if req.Interval < 30 {
			req.Interval = 30
		}

		// 过滤 IPv6 字段中误混入的 IPv4 地址
		req.PublicIPv6 = filterIPv6Only(req.PublicIPv6)
		req.LocalIPv6 = filterIPv6Only(req.LocalIPv6)

		// 查旧 IP 用于判断变化
		var oldNode database.Node
		oldNodes, _ := database.ListNodes(db)
		for _, n := range oldNodes {
			if n.Hostname == req.Hostname {
				oldNode = n
				break
			}
		}

		nodeID, isNew, err := database.UpsertNode(db, req.Hostname, req.OS,
			req.LocalIPv4, req.LocalIPv6, req.PublicIPv4, req.PublicIPv6, req.Interval)
		if err != nil {
			writeError(w, "保存节点失败: "+err.Error())
			return
		}

		// 判断 IP 是否变化
		ipChanged := isNew ||
			oldNode.LocalIPv4 != req.LocalIPv4 || oldNode.LocalIPv6 != req.LocalIPv6 ||
			oldNode.PublicIPv4 != req.PublicIPv4 || oldNode.PublicIPv6 != req.PublicIPv6

		if ipChanged {
			database.AddNodeIPHistory(db, nodeID, req.LocalIPv4, req.LocalIPv6, req.PublicIPv4, req.PublicIPv6)
		}

		// 仅在新注册或IP变化时写日志，避免重复心跳刷屏
		if isNew || ipChanged {
			action := "更新"
			if isNew {
				action = "注册"
			}
			database.AddLog(db, "info", fmt.Sprintf("节点%s", action),
				fmt.Sprintf("%s (%s) IPv4=%s/%s IPv6=%s/%s",
					req.Hostname, req.OS, req.LocalIPv4, req.PublicIPv4, req.LocalIPv6, req.PublicIPv6))
		}

		writeJSON(w, map[string]interface{}{
			"node_id":    nodeID,
			"is_new":     isNew,
			"ip_changed": ipChanged,
		})
	}
}

// NodeSelfDelete 节点自注销（卸载脚本调用）
func NodeSelfDelete(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-Node-Key")
		storedKey, _ := database.GetSetting(db, "node_secret_key")
		if storedKey == "" || key != storedKey {
			writeError(w, "密钥错误")
			return
		}

		var req struct {
			Hostname string `json:"hostname"`
		}
		if err := readBody(r, &req); err != nil || req.Hostname == "" {
			writeError(w, "缺少 hostname")
			return
		}

		if err := database.DeleteNodeByHostname(db, req.Hostname); err != nil {
			writeError(w, "注销失败: "+err.Error())
			return
		}
		writeJSON(w, map[string]interface{}{"deleted": true})
	}
}

// ListNodes 列出所有节点
func ListNodes(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		nodes, err := database.ListNodes(db)
		if err != nil {
			writeError(w, "查询节点失败: "+err.Error())
			return
		}
		if nodes == nil {
			nodes = []database.Node{}
		}
		writeJSON(w, nodes)
	}
}

// DeleteNode 删除节点
func DeleteNode(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			writeError(w, "无效的节点 ID")
			return
		}
		if err := database.DeleteNode(db, id); err != nil {
			writeError(w, "删除失败: "+err.Error())
			return
		}
		database.AddLog(db, "info", "节点已删除", fmt.Sprintf("node_id=%d", id))
		writeJSON(w, map[string]bool{"deleted": true})
	}
}

// UpdateNode 更新节点设置
func UpdateNode(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			writeError(w, "无效的节点 ID")
			return
		}

		var req struct {
			Interval int `json:"interval"`
		}
		if err := readBody(r, &req); err != nil {
			writeError(w, "请求格式错误")
			return
		}
		if req.Interval < 30 {
			req.Interval = 30
		}
		if err := database.UpdateNodeInterval(db, id, req.Interval); err != nil {
			writeError(w, "更新失败: "+err.Error())
			return
		}
		writeJSON(w, map[string]bool{"updated": true})
	}
}

// NodeHistory 查看节点 IP 历史
func NodeHistory(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			writeError(w, "无效的节点 ID")
			return
		}

		limit := 50
		if l := r.URL.Query().Get("limit"); l != "" {
			if v, e := strconv.Atoi(l); e == nil && v > 0 && v <= 200 {
				limit = v
			}
		}

		history, err := database.ListNodeIPHistory(db, id, limit)
		if err != nil {
			writeError(w, "查询历史失败: "+err.Error())
			return
		}
		if history == nil {
			history = []database.NodeIPHistory{}
		}
		writeJSON(w, history)
	}
}

// ClearNodeHistory 清空节点 IP 历史
func ClearNodeHistory(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			writeError(w, "无效的节点 ID")
			return
		}

		if err := database.ClearNodeIPHistory(db, id); err != nil {
			writeError(w, "清空历史失败: "+err.Error())
			return
		}
		writeJSON(w, map[string]string{"status": "ok"})
	}
}

// GetNodeScript 生成安装脚本
func GetNodeScript(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		osType := r.URL.Query().Get("os")
		if osType == "" {
			osType = "linux"
		}

		// 认证：支持 X-Node-Key header 或 ?key= 查询参数
		key, _ := database.GetSetting(db, "node_secret_key")
		if key == "" {
			writeError(w, "请先在设置页配置节点密钥")
			return
		}
		providedKey := r.Header.Get("X-Node-Key")
		if providedKey == "" {
			providedKey = r.URL.Query().Get("key")
		}
		if providedKey != key {
			writeError(w, "密钥错误")
			return
		}

		// 使用请求的 Host 作为服务器地址
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		// 优先用 X-Forwarded-Host 或 Host header
		serverURL := fmt.Sprintf("%s://%s", scheme, r.Host)

		var script string
		switch osType {
		case "windows":
			script = generateWindowsScript(serverURL, key)
		default:
			script = generateLinuxScript(serverURL, key)
		}

		// text/plain for curl | bash, JSON for frontend
		if strings.Contains(r.Header.Get("Accept"), "text/plain") {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			fmt.Fprint(w, script)
			return
		}

		writeJSON(w, map[string]interface{}{
			"script": script,
			"os":     osType,
		})
	}
}

func generateLinuxScript(serverURL, key string) string {
	var b strings.Builder
	b.WriteString("#!/bin/bash\n")
	b.WriteString("# 穿透助手 - 节点上报脚本 (Linux/macOS)\n")
	b.WriteString("# 用法:\n")
	b.WriteString("#   直接运行:  curl ... | bash\n")
	b.WriteString("#   开机自启:  curl ... | bash -s install\n")
	b.WriteString("#   卸载:      curl ... | bash -s uninstall\n")
	b.WriteString("#   自定义间隔: curl ... | bash -s 60\n")
	b.WriteString(fmt.Sprintf("SERVER=\"%s\"\n", serverURL))
	b.WriteString(fmt.Sprintf("KEY=\"%s\"\n", key))
	b.WriteString("INTERVAL=${1:-300}\n")
	b.WriteString("SCRIPT_PATH=\"$HOME/.tunnel-node-agent.sh\"\n\n")

	b.WriteString(`install() {
  if [ -f "$SCRIPT_PATH" ] && crontab -l 2>/dev/null | grep -q 'tunnel-node-agent.sh'; then
    echo "Already installed. Uninstall first: bash $SCRIPT_PATH uninstall"
    exit 0
  fi
  cp "$0" "$SCRIPT_PATH" 2>/dev/null || cp /dev/stdin "$SCRIPT_PATH"
  chmod +x "$SCRIPT_PATH"
  (crontab -l 2>/dev/null | grep -v 'tunnel-node-agent.sh'; echo "@reboot $SCRIPT_PATH") | crontab -
  nohup "$SCRIPT_PATH" > /dev/null 2>&1 &
  echo "Installed (cron @reboot, PID: $!)"
  echo "Uninstall: bash $SCRIPT_PATH uninstall"
  exit 0
}

uninstall() {
  hn=$(hostname)
  curl -s -X POST "$SERVER/api/nodes/self-delete" \
    -H "Content-Type: application/json" \
    -H "X-Node-Key: $KEY" \
    -d "{\"hostname\":\"$hn\"}" > /dev/null 2>&1
  rm -f "$SCRIPT_PATH"
  (crontab -l 2>/dev/null | grep -v 'tunnel-node-agent.sh') | crontab -
  # 杀掉正在运行的上报进程
  pkill -f 'tunnel-node-agent\.sh' 2>/dev/null
  echo "Uninstalled."
  exit 0
}

if [ "$1" = "install" ]; then install; fi
if [ "$1" = "uninstall" ]; then uninstall; fi
[[ "$1" =~ ^[0-9]+$ ]] && INTERVAL=$1 || INTERVAL=300

while true; do
  hn=$(hostname)
  os=$(uname -s | tr '[:upper:]' '[:lower:]')

  # 本地 IP（收集所有，逗号分隔）
  lip4=$(ip -4 addr show scope global 2>/dev/null | grep -oP '(?<=inet\s)\d+(\.\d+){3}' | paste -sd, -)
  if [ -z "$lip4" ]; then
    lip4=$(ifconfig 2>/dev/null | grep 'inet ' | grep -v '127.0.0.1' | awk '{print $2}' | paste -sd, -)
  fi
  lip6=$(ip -6 addr show scope global 2>/dev/null | grep -oP '(?<=inet6\s)[\da-f:]+' | paste -sd, -)
  if [ -z "$lip6" ]; then
    lip6=$(ifconfig 2>/dev/null | grep 'inet6 ' | grep -v '::1\|fe80' | awk '{print $2}' | paste -sd, -)
  fi

  # 公网 IP
  pip4=$(curl -s4 --max-time 5 https://ip.sb 2>/dev/null)
  if [ -z "$pip4" ]; then pip4=$(curl -s4 --max-time 5 https://ifconfig.me 2>/dev/null); fi
  pip6=$(curl -s6 --max-time 5 https://ip.sb 2>/dev/null)

  curl -s -X POST "$SERVER/api/nodes/report" \
    -H "Content-Type: application/json" \
    -H "X-Node-Key: $KEY" \
    -d "{\"hostname\":\"$hn\",\"os\":\"$os\",\"local_ipv4\":\"$lip4\",\"local_ipv6\":\"$lip6\",\"public_ipv4\":\"$pip4\",\"public_ipv6\":\"$pip6\",\"interval\":$INTERVAL}"

  echo "[$(date '+%Y-%m-%d %H:%M:%S')] $hn reported (interval=${INTERVAL}s)"
  sleep $INTERVAL
done
`)
	return b.String()
}

func generateWindowsScript(serverURL, key string) string {
	var b strings.Builder
	b.WriteString("# 穿透助手 - 节点上报脚本 (Windows PowerShell)\n")
	b.WriteString("# 用法:\n")
	b.WriteString("#   直接运行:  iwr ... | iex\n")
	b.WriteString("#   开机自启:  iwr ... | iex; install\n")
	b.WriteString("#   卸载:      iwr ... | iex; uninstall\n")
	b.WriteString("[Console]::OutputEncoding = [System.Text.Encoding]::UTF8\n")
	b.WriteString(fmt.Sprintf("$Server = \"%s\"\n", serverURL))
	b.WriteString(fmt.Sprintf("$Key = \"%s\"\n", key))
	b.WriteString("$Interval = if ($args[0] -and $args[0] -match '^[0-9]+$') { [int]$args[0] } else { 300 }\n\n")

	// Install/Uninstall — 不使用反引号，bat 启动器 + 无参数
	b.WriteString(`function Install {
    $task = Get-ScheduledTask -TaskName "TunnelNodeAgent" -ErrorAction SilentlyContinue
    if ($task) {
        Write-Host "Already installed. Uninstall first to reinstall."
        return
    }
    $batPath = "$env:LOCALAPPDATA\tunnel-node-agent.bat"
    $psPath = "$env:LOCALAPPDATA\tunnel-node-agent.ps1"
    $batLines = @()
    $batLines += '@echo off'
    $batLines += ('powershell.exe -WindowStyle Hidden -ExecutionPolicy Bypass -File "' + $psPath + '"')
    $batLines += ''
    [IO.File]::WriteAllLines($batPath, $batLines)
    $s = @()
    $s += '$Server = "' + $Server + '"'
    $s += '$Key = "' + $Key + '"'
    $s += 'while ($true) {'
    $s += '    $hn = [System.Net.Dns]::GetHostName()'
    $s += '    $addrs = [System.Net.Dns]::GetHostAddresses($hn) | Where-Object { $_.IPAddressToString -notmatch ''^127\.|^169\.|^::1$|^fe80'' }'
    $s += '    $lip4 = ($addrs | Where-Object { $_.AddressFamily -eq ''InterNetwork'' } | ForEach-Object { $_.IPAddressToString }) -join '','''
    $s += '    $lip6 = ($addrs | Where-Object { $_.AddressFamily -eq ''InterNetworkV6'' } | ForEach-Object { $_.IPAddressToString }) -join '','''
    $s += '    $pip4 = ""; try { $pip4 = (Invoke-WebRequest -Uri "https://ip.sb" -UseBasicParsing -TimeoutSec 5).Content.Trim() } catch {}'
    $s += '    $pip6 = ""; try { $pip6 = (Invoke-WebRequest -Uri "https://api6.ipify.org" -UseBasicParsing -TimeoutSec 5).Content.Trim() } catch {}'
    $s += '    $body = @{hostname=$hn;os="windows";local_ipv4=$lip4;local_ipv6=$lip6;public_ipv4=$pip4;public_ipv6=$pip6;interval=300} | ConvertTo-Json'
    $s += '    try { Invoke-WebRequest -Uri "$Server/api/nodes/report" -Method POST -Headers @{"X-Node-Key"=$Key;"Content-Type"="application/json"} -Body ([System.Text.Encoding]::UTF8.GetBytes($body)) -UseBasicParsing | Out-Null } catch {}'
    $s += '    Start-Sleep 300'
    $s += '}'
    [IO.File]::WriteAllLines($psPath, $s)
    $action = New-ScheduledTaskAction -Execute "cmd.exe" -Argument ("/c " + $batPath)
    $trigger = New-ScheduledTaskTrigger -AtLogOn
    $principal = New-ScheduledTaskPrincipal -UserId $env:USERNAME -RunLevel Limited
    Register-ScheduledTask -TaskName "TunnelNodeAgent" -Action $action -Trigger $trigger -Principal $principal -Force | Out-Null
    Start-ScheduledTask -TaskName "TunnelNodeAgent"
    Write-Host "Installed. Path: $psPath"
    Write-Host "Uninstall: iwr ... | iex; uninstall"
}

function Uninstall {
    $hn = [System.Net.Dns]::GetHostName()
    try {
        $body = @{hostname=$hn} | ConvertTo-Json
        Invoke-WebRequest -Uri "$Server/api/nodes/self-delete" -Method POST -Headers @{"X-Node-Key"=$Key;"Content-Type"="application/json"} -Body ([System.Text.Encoding]::UTF8.GetBytes($body)) -UseBasicParsing | Out-Null
    } catch {}
    Stop-ScheduledTask -TaskName "TunnelNodeAgent" -ErrorAction SilentlyContinue
    Unregister-ScheduledTask -TaskName "TunnelNodeAgent" -Confirm:$false -ErrorAction SilentlyContinue
    # 用 WMI 查找并杀掉上报进程（Get-Process 拿不到 CommandLine）
    Get-WmiObject Win32_Process -Filter "Name='powershell.exe'" -ErrorAction SilentlyContinue | Where-Object { $_.CommandLine -like '*tunnel-node-agent*' } | ForEach-Object { $_.Terminate() | Out-Null }
    Remove-Item "$env:LOCALAPPDATA\tunnel-node-agent.ps1" -ErrorAction SilentlyContinue
    Remove-Item "$env:LOCALAPPDATA\tunnel-node-agent.bat" -ErrorAction SilentlyContinue
    Remove-Item "$env:LOCALAPPDATA\tunnel-node-agent-loop.ps1" -ErrorAction SilentlyContinue
    Write-Host "Uninstalled."
}

function Main {
`)

	b.WriteString(`
    # 前台运行上报循环（临时模式，关闭终端即停止）
    Write-Host "Node agent running (Ctrl+C to stop)"
    while ($true) {
        $hn = [System.Net.Dns]::GetHostName()
        $addrs = [System.Net.Dns]::GetHostAddresses($hn) | Where-Object {
            $_.IPAddressToString -notmatch '^127\.|^169\.|^::1$|^fe80'
        }
        $lip4 = ($addrs | Where-Object { $_.AddressFamily -eq 'InterNetwork' } | ForEach-Object { $_.IPAddressToString }) -join ','
        $lip6 = ($addrs | Where-Object { $_.AddressFamily -eq 'InterNetworkV6' } | ForEach-Object { $_.IPAddressToString }) -join ','
        $pip4 = ""; try { $pip4 = (Invoke-WebRequest -Uri "https://ip.sb" -UseBasicParsing -TimeoutSec 5).Content.Trim() } catch {}
        $pip6 = ""; try { $pip6 = (Invoke-WebRequest -Uri "https://api6.ipify.org" -UseBasicParsing -TimeoutSec 5).Content.Trim() } catch {}
        $body = @{hostname=$hn;os="windows";local_ipv4=$lip4;local_ipv6=$lip6;public_ipv4=$pip4;public_ipv6=$pip6;interval=$Interval} | ConvertTo-Json
        try {
            Invoke-WebRequest -Uri "$Server/api/nodes/report" -Method POST -Headers @{"X-Node-Key"=$Key;"Content-Type"="application/json"} -Body ([System.Text.Encoding]::UTF8.GetBytes($body)) -UseBasicParsing | Out-Null
            Write-Host "[$(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')] $hn reported (interval=${Interval}s)"
        } catch {
            Write-Host "[$(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')] report failed: $_"
        }
        Start-Sleep $Interval
    }
}

if ($args -contains 'install') { Install }
elseif ($args -contains 'uninstall') { Uninstall }
else { Main }
`)
	return b.String()
}

// filterIPv6Only 从逗号分隔的 IP 列表中过滤掉 IPv4 地址，只保留 IPv6
func filterIPv6Only(ipStr string) string {
	if ipStr == "" {
		return ""
	}
	parts := strings.Split(ipStr, ",")
	var keep []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		ip := net.ParseIP(p)
		if ip != nil && ip.To4() == nil {
			keep = append(keep, p)
		}
	}
	return strings.Join(keep, ",")
}
