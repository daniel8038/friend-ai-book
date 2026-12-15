# FriendBook —— 智能好友管理系统

基于 **Go** 的前后端分离项目：好友关系管理 + 数据看板 + AI 自然语言操作业务数据。

后端采用 Handler / Service / Repository 分层，HTTP、AI Tools、定时任务共用同一套业务层；接入 **Eino ReAct Agent**，支持 SSE 流式对话。

## 技术栈

**后端：** Go · Gin · GORM · MySQL · Redis · JWT · Viper · Zap · Eino · Swagger · Cron

**前端：** React · TypeScript · Vite · TailwindCSS · Zustand

## 功能

- 用户注册 / 登录（JWT + bcrypt）
- 好友 CRUD、搜索、冷淡好友、好感度调整、多平台账号
- 分组、标签、互动记录（聊天 / 见面 / 礼物等）
- 关系温度与等级；定时任务刷新温度、生成生日提醒
- 数据统计：概览、平台分布、温度分布、互动趋势（Redis 缓存）
- AI 助手：ReAct Agent + Tools 调用业务 Service；SSE 流式输出；对话历史落库
- 工程化：统一响应与错误码、Redis 限流、请求日志脱敏、Swagger 文档

## 架构

```
Client ── HTTP / SSE ──▶ Gin Middleware ──▶ Handler ──▶ Service ──▶ Repository ──▶ MySQL
                                                     ▲
                              AI Tools / Cron ───────┘
                                                     │
                                                  Redis（统计缓存 · 限流）
```

- 业务只写在 Service，HTTP / AI / Cron 多入口复用
- 统计接口 Cache-Aside；限流基于 Redis INCR
- 请求日志仅采集 JSON，限长并脱敏敏感字段

## 快速开始

### 环境

Go 1.23+ · MySQL 8 · Redis 7 · Node.js 18+（跑前端时需要）

### 后端

```bash
cd backend
# 配置 configs/config.yaml（MySQL / Redis / LLM API Key）
go mod download
go run cmd/server/main.go
```

服务默认监听 `http://localhost:8080`  
Swagger：`http://localhost:8080/swagger/index.html`  
健康检查：`GET /health`

表结构由 GORM AutoMigrate 自动创建。

### 前端

```bash
cd frontend
npm install
npm run dev
```

开发服务器默认 `http://localhost:5173`，通过 Vite 代理访问后端。

## 目录结构

```
book/
├── backend/
│   ├── cmd/server/          # 入口
│   ├── configs/             # 配置
│   ├── docs/                # Swagger
│   └── internal/
│       ├── ai/              # Agent · Tools · Persona
│       ├── handler/         # HTTP
│       ├── service/         # 业务
│       ├── repository/      # 数据访问
│       ├── middleware/      # JWT · 日志 · 限流 · Recovery
│       ├── initialize/      # DB · Redis · 依赖容器 · Cron
│       ├── model/
│       ├── router/
│       └── pkg/
└── frontend/                # React 前端
```

## License

MIT
