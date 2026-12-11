# book

## 项目结构

> 企业级目录架构，按职责分层，做到职责分离。

```
book/
└── backend/                         # Go 后端
    ├── cmd/                         # 一个项目可能有多个入口 多个 server
    │   └── server/                  # 程序入口：启动与编排
    ├── configs/                     # 配置文件
    ├── docs/                        # Swagger 生成物（docs.go / swagger.json / yaml）
    ├── sdocs/                       # 学习笔记与说明（含 swagger使用.md）
    └── internal/                    # 私有业务代码（不可被外部 import）
        ├── ai/                      # AI Agent 能力
        ├── config/                  # 配置加载
        ├── handler/                 # HTTP 处理层（入参校验 → 调 Service）
        ├── initialize/              # 初始化（DB / Redis / 依赖注入等）
        ├── mcpserver/               # MCP Server（工具协议对外暴露）
        ├── middleware/              # 中间件（鉴权 / 日志 / 限流等）
        ├── model/                   # 数据模型
        ├── pkg/                     # 通用基础包
        │   ├── logger/              # 日志封装
        │   └── response/            # 统一响应格式
        ├── repository/              # 数据访问层（只与数据库交互）
        ├── router/                  # 路由注册
        └── service/                 # 业务逻辑层
```
