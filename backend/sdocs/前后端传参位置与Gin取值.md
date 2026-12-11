# 前后端传参：数据带在哪、后端从哪取

一次 HTTP 请求可以拆成几块：**URL、请求头、请求体**。  
前端把不同用途的数据放在不同位置；Gin 用不同 API 取出来。

```
前端请求
├── URL
│   ├── 路径参数   /users/:id          → 资源身份
│   └── 查询参数   ?page=1&size=10     → 过滤、分页
├── Header（请求头）
│   └── Authorization: Bearer <token>  → 鉴权凭证
└── Body（请求体）
    └── JSON { username, password }    → 业务数据
```

---

## 1. 请求体 Body（最常见：JSON）

**前端怎么带**  
登录、注册这类业务字段放在 body 里，一般 `Content-Type: application/json`。

**带在哪**  
HTTP 报文的「正文」部分，不在 URL，也不在 Header。

**后端从哪取**  
Gin 读请求 body，按 JSON 反序列化进结构体。

**Gin 怎么取**

| 写法 | 含义 |
|------|------|
| `c.ShouldBindJSON(&req)` | 把 JSON body 绑到 `req`，校验失败返回 error（本项目常用） |
| `c.ShouldBind(&req)` | 按 Content-Type 自动选绑定方式 |

本项目例子：注册/登录的 `username`、`password` 都走这条路。

---

## 2. 请求头 Header（鉴权 Token）

**前端怎么带**  
登录成功后拿到 JWT，之后访问需要登录的接口时，在请求头里加上：

`Authorization: Bearer <token字符串>`

**带在哪**  
请求头键值对里的 `Authorization`，**不是** body，也**不是** URL。

**后端从哪取**  
中间件读 Header 名 `Authorization`，再拆出 Bearer 后面的 token 做校验。

**Gin 怎么取**

| 写法 | 含义 |
|------|------|
| `c.GetHeader("Authorization")` | 取指定请求头（本项目 JWT 中间件用这个） |
| `c.Request.Header.Get("xxx")` | 底层标准库写法，效果类似 |

校验通过后，中间件通常会：

- `c.Set("user_id", ...)` —— 把解析出的用户信息塞进 **Gin 上下文**
- Handler 里用 `c.Get("user_id")` / `c.GetUint("user_id")` 等取出

注意：这里的「上下文」是本次请求在内存里的临时字典，**不是** HTTP Header。  
前端没有直接传 `user_id`，是后端验完 token 后自己注入的。

---

## 3. 路径参数 Path（资源 ID）

**前端怎么带**  
写在 URL 路径里，例如访问 `/api/friends/42`，路由定义为 `/friends/:id`。

**带在哪**  
URL 路径的某一段。

**后端从哪取**  
Gin 根据路由占位符匹配那段字符串。

**Gin 怎么取**

| 写法 | 含义 |
|------|------|
| `c.Param("id")` | 取路径里 `:id` 的值，结果是字符串 |

适合：某个具体资源的身份（用户 id、好友 id）。

---

## 4. 查询参数 Query（过滤、分页）

**前端怎么带**  
拼在 URL `?` 后面：`/api/friends?page=1&keyword=张`

**带在哪**  
URL 的 query string。

**后端从哪取**  
解析 URL 问号后面的键值对。

**Gin 怎么取**

| 写法 | 含义 |
|------|------|
| `c.Query("page")` | 取查询参数，没有则为空字符串 |
| `c.DefaultQuery("page", "1")` | 没有时用默认值 |
| `c.ShouldBindQuery(&q)` | 批量绑到结构体 |

适合：分页、搜索关键字、可选筛选条件。

---

## 对照一览

| 数据用途 | 前端放哪 | Gin 取值 |
|----------|----------|----------|
| 登录账号密码、提交表单 | Body（JSON） | `ShouldBindJSON` |
| JWT 登录态 | Header `Authorization` | `GetHeader` |
| 某个资源的 id | URL 路径 `/xxx/:id` | `Param` |
| 分页、搜索 | URL `?a=1&b=2` | `Query` / `ShouldBindQuery` |
| 验 token 后的当前用户 | （前端不传）中间件 `c.Set` | Handler 里 `c.Get` |

---

## 和本项目 JWT 的关系（串起来）

1. 前端登录 → body 带账号密码 → Handler `ShouldBindJSON` 取出。  
2. 后端签发 JWT，放在响应 body 里返回给前端。  
3. 前端之后请求受保护接口 → Header 带 `Authorization: Bearer ...`。  
4. `JwtAuth` 中间件 `GetHeader` 取出 → 验签 → `c.Set("user_id", ...)`。  
5. Handler 用 `c.Get` 拿当前用户，再查业务数据。

一句话：**业务数据多在 body / query / path；身份凭证在 Header；当前用户身份是中间件验完 token 后写进上下文的。**
