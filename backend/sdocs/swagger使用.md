# Swagger 使用指南（swaggo + Gin）

本项目用 [swaggo/swag](https://github.com/swaggo/swag) 从 Handler 注释生成 OpenAPI，再用 [gin-swagger](https://github.com/swaggo/gin-swagger) 挂到 `/swagger/index.html`。

生成物在 `backend/docs/`（勿手改；学习笔记在 `backend/sdocs/`）：

- `docs/docs.go`
- `docs/swagger.json`
- `docs/swagger.yaml`

---

## 1. 一次性安装

```bash
# CLI（生成文档）
go install github.com/swaggo/swag/cmd/swag@latest

# 运行时依赖（在 backend 模块下）
go get github.com/swaggo/gin-swagger
go get github.com/swaggo/files
go get github.com/swaggo/swag
```

确认 `swag` 在 PATH：`which swag`（Go 的 `$(go env GOPATH)/bin` 需加入 PATH）。

---

## 2. 项目接入清单（新项目照抄）

### 2.1 `cmd/server/main.go` 顶部元信息

```go
//	@title						Your API
//	@version					1.0.0
//	@description				接口说明
//	@BasePath					/
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description				JWT，格式：Bearer {token}
package main

import (
	_ "your/module/docs" // 生成后的包；改注解后重新 make swag
)
```

### 2.2 路由挂载（无需鉴权）

```go
import (
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
```

### 2.3 Makefile

```makefile
swag:
	swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal
```

### 2.4 Handler 注释模板

**公开接口：**

```go
// CreateXxx 一句话说明
// @Summary 简短标题
// @Tags 业务分组名
// @Accept json
// @Produce json
// @Param body body CreateXxxReq true "请求体说明"
// @Success 200 {object} response.Response{data=model.Xxx}
// @Failure 400 {object} response.Response
// @Router /api/v1/xxx [post]
func (h *XxxHandler) Create(c *gin.Context) { ... }
```

**需登录接口（本项目写法，与示例一致）：**

```go
// @Param Authorization header string true "Bearer <token>"
```

路径 / Query：

```go
// @Param id path int true "资源ID"
// @Param page query int false "页码" default(1)
// @Param keyword query string false "关键词"
```

---

## 3. 日常工作流

```text
1. 写/改 Handler + Req 结构体（json / binding tag）
2. 给每个对外方法补齐 // @Summary ... @Router
3. 在 backend 目录执行：make swag
4. 启动服务，打开 http://localhost:8080/swagger/index.html
5. 需要鉴权：先调登录拿 token，再在 Authorize 或每个接口填 Bearer <token>
6. 接口变更后务必重新 make swag，再提交 docs.go / swagger.json / swagger.yaml
```

注意：

- `@Router` 路径必须与 `router` 注册一致（含 `/api/v1` 前缀）。
- `{id}` 对应 `c.Param("id")`；query 名对应 `c.Query(...)`。
- `@Success` 里若写 `response.Response{data=model.Friend}`，**该 Handler 文件必须 import `model` 包**（否则 `swag init` 报 cannot find type）。拿不准时写成 `@Success 200 {object} response.Response` 即可。
- 注释必须紧挨在 `func` 上方；中间不要插无关声明。
- 本仓库当前注解统一用 `response.Response`，保证生成稳定；需要展开 data schema 时再按上一规则加 import。

---

## 4. 注解速查

| 注解 | 作用 |
|------|------|
| `@Summary` | 列表里的短标题 |
| `@Tags` | 分组（Swagger UI 左侧） |
| `@Accept` / `@Produce` | 如 `json` |
| `@Param` | body / path / query / header |
| `@Success` / `@Failure` | 响应说明 |
| `@Router` | 路径 + 方法 `[get]`/`[post]`/`[put]`/`[delete]` |
| `@securityDefinitions.apikey` | 全局 Bearer（写在 main） |

`@Param` 形态：

```text
@Param 名字 位置 类型 是否必须 "说明" [额外]
位置：body | path | query | header | formData
```

---

## 5. 通用「生成/补全 Swagger」提示词（跨项目可复制）

把下面整段复制给 AI；按项目改掉「占位」即可。

```text
你是资深 Go / Gin 工程师。请为当前仓库补全或修正 Swagger（swaggo/swag）文档，要求可直接 `swag init` 生成并在 /swagger 访问。

【项目约定】
- Web 框架：Gin
- 文档工具：github.com/swaggo/swag + gin-swagger + swaggo/files
- 模块名：<MODULE_PATH，如 book>
- 入口文件：<ENTRY，如 cmd/server/main.go>
- 文档输出目录：<DOCS_DIR，如 docs>
- 统一响应类型：<RESPONSE_TYPE，如 response.Response>
- 路由前缀：<API_PREFIX，如 /api/v1>
- 鉴权：JWT，请求头 Authorization: Bearer <token>
- 鉴权在文档中的写法：每个需登录接口增加
  // @Param Authorization header string true "Bearer <token>"
  （若项目已配置 @securityDefinitions.apikey，也可同时使用 @Security）

【你要做的事】
1. 检查 main 是否有 @title/@version/@description/@BasePath；没有则补上。
2. 检查是否 blank import _ "<MODULE_PATH>/<DOCS_DIR>"；是否路由挂了 /swagger/*any。
3. 扫描 router 注册的所有对外 HTTP 接口，与 Handler 方法一一对应。
4. 对每个 Handler 方法（仅对外 HTTP）：
   - 在 func 正上方写完整 swag 注释：@Summary @Tags @Accept @Produce @Param… @Success @Router
   - @Router 路径/方法必须与 router 完全一致
   - body 指向同文件或可解析的 Req 结构体；path/query 名称与代码取值一致
   - @Tags 按业务域分组（用户/订单/…），同一资源用同一 Tag
   - @Success 优先 {object} <RESPONSE_TYPE>{data=具体类型}；不清楚 data 时可用 <RESPONSE_TYPE>
5. 不要给未暴露的私有函数、中间件、仅内部调用的方法写 @Router。
6. 不要手改已生成的 docs.go / swagger.json / swagger.yaml；改注释后给出应执行的命令：
   swag init -g <ENTRY> -o <DOCS_DIR> --parseDependency --parseInternal
7. 若缺少 go.mod 依赖或 Makefile 的 swag 目标，一并补上。
8. 输出：改动文件列表 + 如何本地打开 Swagger UI 验证。

【注解风格示例】
// Create 创建资源
// @Summary 创建资源
// @Tags 资源管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param body body CreateReq true "创建内容"
// @Success 200 {object} response.Response{data=model.Resource}
// @Router /api/v1/resources [post]

【禁止】
- 编造未实现的接口
- 修改业务逻辑（除非为导出类型所必需的极小改动，并说明）
- 把学习笔记 md 删掉或覆盖（本仓库学习笔记在 sdocs/，与 docs/ 生成物分离）
```

---

## 6. 本仓库快速命令

```bash
cd book/backend
make swag
go run ./cmd/server/
# 浏览器打开 http://localhost:8080/swagger/index.html
```

登录拿 token 后，在接口的 `Authorization` 填：`Bearer eyJ...`。

Swagger 使用说明本文：`sdocs/swagger使用.md`。

---

## 7. 一句话

> **注释写在 Handler，命令生成 docs，路由挂 /swagger；改接口就改注释再 `make swag`。**
