package database

import (
	"database/sql"
	"time"

	_ "modernc.org/sqlite"
)

// Init 初始化 SQLite 数据库，创建 settings 和 logs 表
func Init(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	// 开启 WAL 模式
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		return nil, err
	}

	// settings 表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS settings (
			key   TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)
	`)
	if err != nil {
		return nil, err
	}

	// logs 表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS logs (
			id        INTEGER PRIMARY KEY AUTOINCREMENT,
			level     TEXT NOT NULL DEFAULT 'info',
			message   TEXT NOT NULL,
			detail    TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, err
	}

	// nodes 表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS nodes (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			hostname    TEXT UNIQUE NOT NULL,
			os          TEXT DEFAULT '',
			local_ipv4  TEXT DEFAULT '',
			local_ipv6  TEXT DEFAULT '',
			public_ipv4 TEXT DEFAULT '',
			public_ipv6 TEXT DEFAULT '',
			interval    INTEGER DEFAULT 300,
			last_report DATETIME DEFAULT '',
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, err
	}

	// node_ip_history 表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS node_ip_history (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			node_id     INTEGER NOT NULL,
			local_ipv4  TEXT DEFAULT '',
			local_ipv6  TEXT DEFAULT '',
			public_ipv4 TEXT DEFAULT '',
			public_ipv6 TEXT DEFAULT '',
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (node_id) REFERENCES nodes(id) ON DELETE CASCADE
		)
	`)
	if err != nil {
		return nil, err
	}
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_node_history ON node_ip_history(node_id, created_at DESC)`)

	// auto_update_history 表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS auto_update_history (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			platform    TEXT NOT NULL,
			record_name TEXT NOT NULL,
			record_type TEXT NOT NULL,
			old_value   TEXT DEFAULT '',
			new_value   TEXT DEFAULT '',
			status      TEXT NOT NULL DEFAULT 'success',
			message     TEXT DEFAULT '',
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, err
	}
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_au_history ON auto_update_history(created_at DESC)`)

	return db, nil
}

// GetSetting 获取设置值
func GetSetting(db *sql.DB, key string) (string, error) {
	var value string
	err := db.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return value, err
}

// SetSetting 设置键值
func SetSetting(db *sql.DB, key, value string) error {
	_, err := db.Exec(`
		INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value
	`, key, value)
	return err
}

// AddLog 添加日志
func AddLog(db *sql.DB, level, message, detail string) error {
	_, err := db.Exec(
		"INSERT INTO logs (level, message, detail, created_at) VALUES (?, ?, ?, ?)",
		level, message, detail, time.Now().Format("2006-01-02 15:04:05"),
	)
	return err
}

// ClearLogs 清空所有日志
func ClearLogs(db *sql.DB) error {
	_, err := db.Exec("DELETE FROM logs")
	return err
}

// LogEntry 日志条目
type LogEntry struct {
	ID        int    `json:"id"`
	Level     string `json:"level"`
	Message   string `json:"message"`
	Detail    string `json:"detail"`
	CreatedAt string `json:"created_at"`
}

// ListLogs 查询最近日志
func ListLogs(db *sql.DB, limit, offset int) ([]LogEntry, int, error) {
	var total int
	db.QueryRow("SELECT COUNT(*) FROM logs").Scan(&total)

	rows, err := db.Query("SELECT id, level, message, detail, created_at FROM logs ORDER BY id DESC LIMIT ? OFFSET ?", limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []LogEntry
	for rows.Next() {
		var l LogEntry
		if err := rows.Scan(&l.ID, &l.Level, &l.Message, &l.Detail, &l.CreatedAt); err != nil {
			return nil, 0, err
		}
		logs = append(logs, l)
	}
	return logs, total, nil
}

// ===== 节点管理 =====

// Node 节点
type Node struct {
	ID         int    `json:"id"`
	Hostname   string `json:"hostname"`
	OS         string `json:"os"`
	LocalIPv4  string `json:"local_ipv4"`
	LocalIPv6  string `json:"local_ipv6"`
	PublicIPv4 string `json:"public_ipv4"`
	PublicIPv6 string `json:"public_ipv6"`
	Interval   int    `json:"interval"`
	LastReport string `json:"last_report"`
	CreatedAt  string `json:"created_at"`
}

// NodeIPHistory 节点 IP 变化历史
type NodeIPHistory struct {
	ID         int    `json:"id"`
	NodeID     int    `json:"node_id"`
	LocalIPv4  string `json:"local_ipv4"`
	LocalIPv6  string `json:"local_ipv6"`
	PublicIPv4 string `json:"public_ipv4"`
	PublicIPv6 string `json:"public_ipv6"`
	CreatedAt  string `json:"created_at"`
}

// UpsertNode 创建或更新节点（按 hostname 匹配），返回 nodeID 和是否新建
func UpsertNode(db *sql.DB, hostname, os, localIPv4, localIPv6, publicIPv4, publicIPv6 string, interval int) (int, bool, error) {
	now := time.Now().Format("2006-01-02 15:04:05")

	// 尝试查已有节点
	var existingID int
	err := db.QueryRow("SELECT id FROM nodes WHERE hostname = ?", hostname).Scan(&existingID)
	if err == sql.ErrNoRows {
		// 新建
		res, err := db.Exec(
			"INSERT INTO nodes (hostname, os, local_ipv4, local_ipv6, public_ipv4, public_ipv6, interval, last_report, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
			hostname, os, localIPv4, localIPv6, publicIPv4, publicIPv6, interval, now, now,
		)
		if err != nil {
			return 0, false, err
		}
		id, _ := res.LastInsertId()
		return int(id), true, nil
	} else if err != nil {
		return 0, false, err
	}

	// 更新已有节点
	_, err = db.Exec(
		"UPDATE nodes SET os=?, local_ipv4=?, local_ipv6=?, public_ipv4=?, public_ipv6=?, interval=?, last_report=? WHERE id=?",
		os, localIPv4, localIPv6, publicIPv4, publicIPv6, interval, now, existingID,
	)
	return existingID, false, err
}

// ListNodes 列出所有节点
func ListNodes(db *sql.DB) ([]Node, error) {
	rows, err := db.Query("SELECT id, hostname, os, local_ipv4, local_ipv6, public_ipv4, public_ipv6, interval, last_report, created_at FROM nodes ORDER BY last_report DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []Node
	for rows.Next() {
		var n Node
		if err := rows.Scan(&n.ID, &n.Hostname, &n.OS, &n.LocalIPv4, &n.LocalIPv6, &n.PublicIPv4, &n.PublicIPv6, &n.Interval, &n.LastReport, &n.CreatedAt); err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}

// DeleteNode 删除节点（级联删除历史）
func DeleteNode(db *sql.DB, id int) error {
	_, err := db.Exec("DELETE FROM nodes WHERE id = ?", id)
	return err
}

// DeleteNodeByHostname 节点自注销（卸载时调用）
func DeleteNodeByHostname(db *sql.DB, hostname string) error {
	_, err := db.Exec("DELETE FROM nodes WHERE hostname = ?", hostname)
	return err
}

// UpdateNodeInterval 更新节点上报间隔
func UpdateNodeInterval(db *sql.DB, id, interval int) error {
	_, err := db.Exec("UPDATE nodes SET interval = ? WHERE id = ?", interval, id)
	return err
}

// GetNodeIPs 获取节点最新 IP（供自动更新使用）
func GetNodeIPs(db *sql.DB, nodeID int) (localIPv4, localIPv6, publicIPv4, publicIPv6 string, err error) {
	err = db.QueryRow(
		"SELECT local_ipv4, local_ipv6, public_ipv4, public_ipv6 FROM nodes WHERE id = ?", nodeID,
	).Scan(&localIPv4, &localIPv6, &publicIPv4, &publicIPv6)
	return
}

// AddNodeIPHistory 记录 IP 变化（自动去重 + 7天清理）
func AddNodeIPHistory(db *sql.DB, nodeID int, localIPv4, localIPv6, publicIPv4, publicIPv6 string) error {
	// 去重：与最近一条记录对比，IP 完全相同则跳过
	var lastLocal4, lastLocal6, lastPub4, lastPub6 string
	err := db.QueryRow(
		"SELECT local_ipv4, local_ipv6, public_ipv4, public_ipv6 FROM node_ip_history WHERE node_id = ? ORDER BY created_at DESC LIMIT 1",
		nodeID,
	).Scan(&lastLocal4, &lastLocal6, &lastPub4, &lastPub6)
	if err == nil && lastLocal4 == localIPv4 && lastLocal6 == localIPv6 && lastPub4 == publicIPv4 && lastPub6 == publicIPv6 {
		return nil // IP 未变化，跳过
	}

	_, err = db.Exec(
		"INSERT INTO node_ip_history (node_id, local_ipv4, local_ipv6, public_ipv4, public_ipv6, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		nodeID, localIPv4, localIPv6, publicIPv4, publicIPv6, time.Now().Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		return err
	}

	// 自动清理 7 天前的记录
	_, _ = db.Exec("DELETE FROM node_ip_history WHERE created_at < datetime('now', '-7 days')")
	return nil
}

// ClearNodeIPHistory 清空节点 IP 历史
func ClearNodeIPHistory(db *sql.DB, nodeID int) error {
	_, err := db.Exec("DELETE FROM node_ip_history WHERE node_id = ?", nodeID)
	return err
}

// ListNodeIPHistory 查询节点 IP 历史
func ListNodeIPHistory(db *sql.DB, nodeID, limit int) ([]NodeIPHistory, error) {
	rows, err := db.Query(
		"SELECT id, node_id, local_ipv4, local_ipv6, public_ipv4, public_ipv6, created_at FROM node_ip_history WHERE node_id = ? ORDER BY created_at DESC LIMIT ?",
		nodeID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []NodeIPHistory
	for rows.Next() {
		var h NodeIPHistory
		if err := rows.Scan(&h.ID, &h.NodeID, &h.LocalIPv4, &h.LocalIPv6, &h.PublicIPv4, &h.PublicIPv6, &h.CreatedAt); err != nil {
			return nil, err
		}
		history = append(history, h)
	}
	return history, nil
}

// ===== 自动更新历史 =====

// AutoUpdateHistoryEntry 自动更新历史记录
type AutoUpdateHistoryEntry struct {
	ID         int    `json:"id"`
	Platform   string `json:"platform"`
	RecordName string `json:"record_name"`
	RecordType string `json:"record_type"`
	OldValue   string `json:"old_value"`
	NewValue   string `json:"new_value"`
	Status     string `json:"status"`
	Message    string `json:"message"`
	CreatedAt  string `json:"created_at"`
}

// AddAutoUpdateHistory 记录一条自动更新历史
func AddAutoUpdateHistory(db *sql.DB, platform, name, typ, oldVal, newVal, status, message string) {
	_, _ = db.Exec(
		"INSERT INTO auto_update_history (platform, record_name, record_type, old_value, new_value, status, message, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		platform, name, typ, oldVal, newVal, status, message, time.Now().Format("2006-01-02 15:04:05"),
	)
}

// ListAutoUpdateHistory 查询自动更新历史
func ListAutoUpdateHistory(db *sql.DB, limit, offset int) ([]AutoUpdateHistoryEntry, int, error) {
	var total int
	if err := db.QueryRow("SELECT COUNT(*) FROM auto_update_history").Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := db.Query(
		"SELECT id, platform, record_name, record_type, old_value, new_value, status, message, created_at FROM auto_update_history ORDER BY id DESC LIMIT ? OFFSET ?",
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []AutoUpdateHistoryEntry
	for rows.Next() {
		var h AutoUpdateHistoryEntry
		if err := rows.Scan(&h.ID, &h.Platform, &h.RecordName, &h.RecordType, &h.OldValue, &h.NewValue, &h.Status, &h.Message, &h.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, h)
	}
	return items, total, nil
}

// ClearAutoUpdateHistory 清空自动更新历史
func ClearAutoUpdateHistory(db *sql.DB) error {
	_, err := db.Exec("DELETE FROM auto_update_history")
	return err
}
