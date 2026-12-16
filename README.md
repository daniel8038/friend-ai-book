# FriendBook

基于 Go 的智能好友管理系统：关系管理、数据看板，以及可自然语言操作业务数据的 AI 助手。

前后端分离。后端采用分层架构，HTTP、AI Tools、定时任务共用同一套业务层。

注意AI有幻觉，越差的AI 幻觉越大，很可能会编造数据，要么换好的AI模型，要么继续优化角色的提示词。不然，即使Tools工具给了正常数据，还是有可能瞎编。

## 技术亮点

**分层与多入口复用**  
Handler → Service → Repository，依赖容器统一注入。HTTP 接口、Eino Tools、Cron 任务调用同一 Service，业务逻辑不双份维护。

**AI Agent 接入真实业务**  
基于 CloudWeGo Eino 实现 ReAct Agent，Tools 覆盖好友、互动、统计、提醒等能力；提示词通过 `embed` 打入二进制。支持 SSE 流式对话与历史落库。

**Redis 缓存与限流**  
统计接口 Cache-Aside；按 IP + 路径的 Redis 限流（可配置开关与阈值）。

**定时任务**  
定时刷新关系温度、生成生日等提醒，与提醒查询 API 配合。

**日志脱敏**  
请求日志只采集 JSON body，单条有长度上限。`password`、`token`、`api_key`、手机号、证件号等字段写入日志前替换为 `***`，超大 body 只记长度，不把原文打进去。

**容器化一键部署**  
多阶段 Dockerfile 编译静态二进制。`backend/Makefile` 用一条命令构建并后台启动 app、MySQL、Redis；密钥走 `.env`，不写进 compose。

**工程化**  
JWT 鉴权、统一响应与错误码、Swagger；GitHub Actions 做前后端 CI，基于 `VERSION` 自动打 Tag / Release。

```
Client ── HTTP / SSE ──▶ Middleware ──▶ Handler ──▶ Service ──▶ Repository ──▶ MySQL
                                              ▲
                       AI Tools / Cron ───────┘
                                              │
                                           Redis
```

## 技术栈

**后端：** Go · Gin · GORM · MySQL · Redis · JWT · Viper · Zap · Eino · Cron · Swagger

**前端：** React · TypeScript · Vite · TailwindCSS · Zustand · React Query

---

## 项目描述

面向「好友关系维护」的全栈应用：管理好友与互动，用温度量化关系亲疏，用看板观察趋势，并用 AI 助手完成常见操作。

### 功能

- 用户注册 / 登录（JWT + bcrypt）
- 好友 CRUD、搜索、冷淡好友、好感度、多平台账号
- 分组、标签、互动记录
- 关系温度；定时刷新与提醒
- 数据统计（概览、分布、趋势）
- AI 对话（同步 + SSE）与历史

### 快速开始

```bash
# 本机直接跑后端
cd backend
cp .env.example .env   # 填 APP_ENV、JWT_SECRET、MYSQL_PASSWORD、OPENAI_API_KEY
# config.yaml：非敏感默认 + 密钥占位；.env / 环境变量覆盖
# APP_ENV=local|dev|beta|prod → Gin mode / 日志；prod 关闭 Swagger
go mod download && go run cmd/server/main.go

# 一键容器（在 backend 目录）
make docker-up       # 构建并后台启动 app + MySQL + Redis
make docker-logs     # 看 app 日志
make docker-down     # 停掉容器，数据卷保留

# 前端
cd frontend && npm install && npm run dev
```

|         |                                            |
| ------- | ------------------------------------------ |
| API     | `http://localhost:8080`                    |
| Swagger | `http://localhost:8080/swagger/index.html` |
| 前端    | `http://localhost:5173`                    |

需要：Go 1.23+ · MySQL 8 · Redis 7 · Node.js 18+

### 目录

```
book/
├── .github/workflows/
├── VERSION / RELEASE
├── backend/          # Go API
└── frontend/         # React
```

## License

MIT
