# 🐼 Feedoo (RSS 阅读器)

Feedoo 是一个基于 **无头 (Headless)** 和 **零内容存储 (Zero Content Storage)** 架构的现代 RSS 阅读器。作为 Moovie/Pockoo 产品矩阵的一部分，Feedoo 专注于极致的阅读体验与轻量化的后端服务。

## ✨ 核心特性

- **零内容存储**: 服务器仅存储订阅关系与已读状态，不存储文章正文，降低存储成本与法律风险。
- **实时代理 (Real-time Proxy)**: RSS 解析与全文提取均由后端实时代理，确保内容的新鲜度。
- **智能全文提取**: 基于 `go-readability` 的清洗引擎，自动提取文章核心内容，去除广告与杂乱元素。
- **乐观 UI (Optimistic UI)**: 前端状态即时响应，后台异步同步，提供丝滑的操作体验。
- **熊猫主题 (Panda Theme)**: 极简黑白灰配色，辅以竹子绿点缀，支持深色模式。

## 🛠 技术栈

### 后端 (Server)
- **语言**: Golang
- **框架**: Gin Web Framework
- **数据库**: SQLite + GORM
- **核心库**: `mmcdole/gofeed` (RSS解析), `go-shiori/go-readability` (全文提取)

### 前端 (Client)
- **框架**: Vue 3 + TypeScript
- **构建**: Vite
- **状态管理**: Pinia
- **样式**: Native CSS Variables + CSS Grid (无 CSS 框架)
- **图标**: Lucide Vue

## 🚀 快速开始

### 环境要求
- Go 1.20+
- Node.js 18+

### 1. 启动后端服务

```bash
cd server

# 安装依赖
go mod tidy

# 启动 (自动创建数据库 feedoo.db)
go run main.go
```

后端服务将运行在 `http://localhost:8080`。

### 2. 启动前端服务

```bash
cd client

# 安装依赖
npm install

# 启动开发服务器
npm run dev
```

打开浏览器访问 `http://localhost:5173` 即可开始使用。

## 📂 项目结构

```text
Feedoo/
├── server/                 # Golang 后端
│   ├── config/             # 数据库配置
│   ├── handlers/           # HTTP 接口处理 (Feed, Mark)
│   ├── models/             # GORM 数据模型 (User, Feed, Subscription)
│   ├── services/           # 核心业务 (RSS Fetcher, Readability)
│   └── main.go             # 入口文件
│
├── client/                 # Vue 3 前端
│   ├── src/
│   │   ├── api/            # Axios 请求封装
│   │   ├── assets/         # CSS 变量与重置样式
│   │   ├── components/     # UI 组件 (Sidebar, List, Reader)
│   │   ├── layout/         # CSS Grid 布局组件
│   │   ├── stores/         # Pinia 状态管理
│   │   └── App.vue
│   └── vite.config.ts
└── README.md
```

## 📝 接口文档简述

- `GET /api/feeds`: 获取订阅列表
- `POST /api/feeds`: 添加订阅 `{ url: "..." }`
- `GET /api/proxy/stream?feed_id={id}`: 获取实时 RSS 流（含已读状态注入）
- `GET /api/proxy/readability?url={url}`: 代理提取全文
- `POST /api/mark/read`: 标记单篇已读
- `POST /api/mark/all-read`: 标记全部已读

---
License: MIT
