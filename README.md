# 穿透助手 (Tunnel Manager)

一站式内网穿透与 DNS 管理工具，支持 Cloudflare Tunnel、Cloudflare DNS、腾讯云 DNSPod、腾讯云 EdgeOne，并提供节点 IP 上报与 DNS 记录自动更新功能。

## 功能概览

| 模块 | 说明 |
|------|------|
| **仪表盘** | 系统概况、服务状态一览 |
| **Cloudflare Tunnel** | 隧道创建/删除、路由管理、Token 轮换、状态监控 |
| **Cloudflare DNS** | DNS 记录增删改查、代理状态切换 |
| **腾讯云 DNSPod** | DNSPod 域名解析管理 |
| **腾讯云 EdgeOne** | EdgeOne DNS 记录 + 加速域名管理、CNAME 接入 |
| **节点管理** | 远程节点 IP 上报、历史 IP 记录查看 |
| **自动更新 IP** | 定时检测 IP 变化，自动更新 DNS 记录指向新 IP |
| **设置** | API Token / SecretKey 等凭据配置 |
| **日志** | 操作日志查看与清空 |

## 技术栈

- **后端**: Go + [chi](https://github.com/go-chi/chi) 路由 + SQLite
- **前端**: Vue 3 + [Naive UI](https://www.naiveui.com/) + TypeScript + Vite
- **数据库**: SQLite（零配置，数据文件存储在 `data/tunnel.db`）

## 项目结构

```
tunnel-manager/
├── server_src/           # Go 后端源码
│   ├── main.go           # 入口，路由注册
│   ├── go.mod / go.sum
│   └── internal/
│       ├── autoupdate/   # 自动更新 IP 服务
│       ├── cfapi/        # Cloudflare API 封装
│       ├── database/     # SQLite 数据库操作
│       ├── handler/      # HTTP 路由处理器
│       └── tencentapi/   # 腾讯云 API 封装
├── web/                  # Vue 前端
│   ├── src/
│   │   ├── api/          # API 客户端
│   │   ├── components/   # 公共组件
│   │   ├── pages/        # 页面（各功能模块）
│   │   ├── router/       # 路由配置
│   │   └── stores/       # Pinia 状态管理
│   ├── public/           # 静态资源
│   ├── index.html
│   ├── package.json
│   └── vite.config.ts
├── server/               # 编译产物（exe 运行目录）
│   └── tunnel-manager.exe
├── data/                 # 运行时数据（SQLite）
│   └── tunnel.db
├── ICON.PNG              # 应用图标
└── README.md
```

## 快速开始

### 环境要求

- Go 1.21+
- Node.js 18+
- npm 或 pnpm

### 1. 构建前端

```bash
cd web
npm install
npm run build
```

构建产物输出到 `web/dist/`。

### 2. 编译后端

```bash
cd server_src
go build -o ../server/tunnel-manager.exe .
```

### 3. 运行

将 `tunnel-manager.exe` 放在 `server/` 目录下，确保项目根目录结构如下：

```
项目根目录/
├── server/
│   └── tunnel-manager.exe
├── web/
│   └── dist/          # 前端构建产物
└── data/              # 自动创建
```

双击 `tunnel-manager.exe` 即可启动，服务默认监听 `http://localhost:9080`。

### 4. 配置凭据

首次启动后访问 `http://localhost:9080`，进入 **设置** 页面填写：

- **Cloudflare**: API Token、Account ID
- **腾讯云**: SecretId、SecretKey

所有凭据保存在本地 SQLite 数据库中，不会上传到任何外部服务。

## 开发模式

前端开发服务器支持热更新，自动代理 API 请求到后端：

```bash
cd web
npm run dev
```

## 自动更新 IP

支持定时检测本机或远程节点的 IPv4/IPv6 变化，自动更新 DNS 记录：

1. 在 **节点管理** 中部署节点上报脚本（支持 Windows / Linux）
2. 在 **自动更新** 页面选择要跟踪的 DNS 记录
3. 配置 IP 来源（本机 / 节点公网 / 节点本地）
4. 设置检测间隔，启用自动更新

## 许可证

本项目仅供个人学习使用。
