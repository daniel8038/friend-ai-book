# FriendBook

Go + React 前后端分离的智能好友管理系统。

## 技术亮点（面试可讲）

### 1. 分层架构 + 多入口复用同一套业务

Handler → Service → Repository；通过依赖容器注入。  
**HTTP、Eino Tools、Cron 定时任务都调用同一 Service**，避免「接口一套逻辑、AI 再写一套」。

```
Client ──HTTP / SSE──▶ Middleware ──▶ Handler ──▶ Service ──▶ Repository ──▶ MySQL
                                           ▲
                    AI Tools / Cron ───────┘
                                           │
                                        Redis（缓存 · 限流）
```

### 2. AI Agent（Eino ReAct）落地到真实业务

- 基于字节 **Eino** 搭建 ReAct Agent，注册好友 / 互动 / 统计 / 提醒等 Tools
- Tool 内复用 Service，自然语言可完成查改业务数据
- Persona 提示词用 Go `embed` 打进二进制，部署不丢文件

### 3. SSE 流式对话与历史

- `/ai/chat-sse` 服务端推流；前端 `fetch` + 事件解析消费（非一次性 JSON）
- 对话历史落库、拉取、清空，和流式接口分层清晰

### 4. Redis：缓存与限流

- 统计类接口 **Cache-Aside**（看板读多写少）
- 按 IP + 路径的 **INCR + TTL** 限流，可配置开关与阈值

### 5. 定时任务

Cron 批量刷新关系温度、生成生日等提醒；与提醒查询 API 配合，体现「后台任务 + 在线接口」协作。

### 6. 工程化中间件与可观测

- 中间件链：Recovery → 请求日志 →（可选 CORS）→ 限流 → JWT
- 请求日志：**仅采集 JSON**、硬上限截断、password / token / 手机号等字段脱敏
- 统一响应体与错误码；Swagger 文档；`/health` 健康检查

### 7. CI / 发版

- GitHub Actions：前后端同仓分 Job（Go vet/build、前端 build）
- `VERSION` + Tag and release：改版本号合入后自动打 Git Tag / Release（交付记账，非自动部署生产）

---

## 技术栈

| 后端 | 前端 |
|------|------|
| Go · Gin · GORM · MySQL · Redis | React · TypeScript · Vite |
| JWT · Viper · Zap · Eino · Cron · Swagger | TailwindCSS · Zustand · React Query |

---

## 项目描述

好友关系管理后台：账号鉴权、好友 / 分组 / 标签 / 互动、关系温度、数据看板、提醒，并提供 AI 助手用自然语言操作上述能力。

**主要功能**

- 用户注册登录（JWT + bcrypt）、资料与改密
- 好友 CRUD、搜索、冷淡好友、好感度、多平台账号
- 分组、标签、互动记录（聊天 / 见面 / 礼物等）
- 关系温度与等级；定时刷新与生日提醒
- 统计概览、平台 / 温度分布、互动趋势
- AI 对话（同步 + SSE）、历史记录

**快速开始**

```bash
# 后端
cd backend
# 编辑 configs/config.yaml（MySQL / Redis / LLM Key）
go mod download && go run cmd/server/main.go
# http://localhost:8080  ·  Swagger: /swagger/index.html

# 前端
cd frontend && npm install && npm run dev
# http://localhost:5173（Vite 代理后端）
```

环境：Go 1.23+ · MySQL 8 · Redis 7 · Node.js 18+

**目录**

```
book/
├── .github/workflows/     # CI · Tag and release
├── VERSION / RELEASE      # 发版版本与说明
├── backend/
│   ├── cmd/server/
│   ├── configs/
│   └── internal/          # ai · handler · service · repository · middleware …
└── frontend/
```

## License

MIT
