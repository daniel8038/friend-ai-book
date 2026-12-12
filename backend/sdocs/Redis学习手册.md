# Redis 学习手册（学习者路径）

> 目标：你现在**还不会 Redis、项目里也还没写相关代码**。  
> 读完本文应能回答：**是什么 → 何时用 → 怎么本地跑起来 → 在 FriendBook 里怎么接 → 读代码时看哪里 → 做到哪算结束**。  
> 读完再对照示例 `FriendBook-AI-main` 的 Stats / 限流代码动手。

相关代码位置（示例项目，先读不急抄）：

| 文件 | 作用 |
|------|------|
| `initialize/redis.go` | 创建连接 + Ping |
| `service/stats_service.go` | 统计结果缓存（Get → 回源 → Set） |
| `service/reminder_service.go` | 提醒列表缓存 |
| `middleware/ratelimit.go` | 用 INCR 做接口限流 |
| `cmd/server/main.go` | 启动时 InitRedis，注入 Container |

你的学习清单 `study.md` 里对应项：**控制台接口 · Gorm 聚合查询 · 统计结果 Redis 缓存**。

---

## 0. 你这一路怎么走（总地图）

按顺序，不要跳：

```text
第 1 步  建立概念：Redis 是什么、和 MySQL 差在哪
第 2 步  判断场景：什么时候该用 / 不该用
第 3 步  本地跑起来：Docker 起一个 Redis，用 redis-cli 玩 10 分钟
第 4 步  记住 4 个命令：SET / GET / EXPIRE / DEL（外加 INCR）
第 5 步  对照示例：只看 Stats 里「先 Get 再查库再 Set」那 15 行
第 6 步  在 book 项目接线：配置 → InitRedis → 注入 StatsService
第 7 步  给 Overview 加上缓存；用两次请求验证「第二次更快/少打 SQL」
第 8 步  （可选）限流中间件；提醒缓存
第 9 步  收工标准：能讲清流程 + 知道缓存过期/击穿等基础风险
```

**结束标准**见文末第 10 节。没达到就不要急着学 Cluster、Lua、布隆过滤器。

---

## 1. Redis 是什么（先建立图像）

### 1.1 一句话

**Redis = 内存里的超快键值数据库**，常用来做：

- **缓存**（把算过的结果暂存一会儿）  
- **计数 / 限流**（谁访问了多少次）  
- **分布式锁、会话、排行榜**（本项目暂不涉及）

### 1.2 和 MySQL 怎么分工（本项目）

| | MySQL（你已经会的） | Redis（接下来学的） |
|--|---------------------|---------------------|
| 存哪 | 磁盘为主 | **内存**为主 |
| 存什么 | 好友、互动等**正式业务数据** | 统计结果、限流计数等**临时数据** |
| 会丢吗 | 正常关机也在 | 进程没了内存数据可能没了（可配置持久化，入门先当「可丢的加速层」） |
| 查询 | SQL、多表、事务 | 按 **key** 读写，极简单 |
| 在本项目角色 | **主存**（Source of Truth） | **加速 / 保护**（没有也能跑，只是更慢或没限流） |

口诀：

> **真数据在 MySQL；Redis 只是「先看看有没有现成答案」。**

### 1.3 最小心智模型

```text
key（字符串名字）  →  value（字符串内容，常是 JSON）
还可选：TTL（多少秒后自动删掉）
```

例子（统计概览缓存）：

```text
key:   stats:overview:3          ← 用户 3 的概览
value: {"total":12,"cold_count":2,...}   ← JSON 文本
TTL:   300 秒（5 分钟后自动没）
```

Go 里对应：

```go
rdb.Set(ctx, "stats:overview:3", jsonBytes, 5*time.Minute)
rdb.Get(ctx, "stats:overview:3")
```

---

## 2. 何时用 / 何时不用

### 2.1 适合用（本项目会出现的）

| 场景 | 为什么适合 | 示例位置 |
|------|------------|----------|
| 统计看板 | 多次聚合 SQL 重，结果短时间不变也没关系 | `StatsService` |
| 今日提醒列表 | 一天内重复打开，可缓存到当晚 | `ReminderService` |
| 接口限流 | 需要跨请求计数，单机内存不够（多实例） | `RateLimit` 中间件 |

共同特征：**读多、算贵或要跨请求计数、允许短暂旧数据**。

### 2.2 先别用 Redis 存

- 好友主数据、互动记录（继续 MySQL）  
- 需要强事务「扣库存式」一致性的主流程（入门阶段）  
- 「写一次就再也不读」的数据  

### 2.3 决策口诀

```text
1. 没有 Redis，功能还能正确吗？
   - 能 → 多半是缓存/限流 → 适合 Redis
   - 不能 → 你在把 Redis 当主库 → 本阶段不要这么干
2. 数据脏几分钟可以接受吗？
   - 可以 → 上缓存 + TTL
   - 不行 → 别缓存，或写时主动删缓存（进阶）
```

---

## 3. 怎么开始：本地把 Redis 跑起来

### 3.1 用 Docker（推荐，和学 MySQL 一样）

```bash
docker run -d --name book-redis -p 6379:6379 redis:7
```

检查：

```bash
docker ps | grep book-redis
docker exec -it book-redis redis-cli ping
# 应返回 PONG
```

停 / 再开：

```bash
docker stop book-redis
docker start book-redis
```

### 3.2 用 redis-cli 玩熟「键值 + 过期」（必做 10 分钟）

进入：

```bash
docker exec -it book-redis redis-cli
```

按顺序敲：

```text
SET hello world
GET hello                 → "world"

SET stats:demo "{\"total\":1}" EX 10
GET stats:demo            → JSON
TTL stats:demo            → 剩余秒数；过期后变 -2

INCR ratelimit:test
INCR ratelimit:test       → 2
EXPIRE ratelimit:test 60

DEL hello
```

你要建立的感觉只有三句：

1. **SET/GET** = 存/取  
2. **EX / EXPIRE** = 多久自动消失  
3. **INCR** = 原子 +1（限流会用）

---

## 4. Go 里怎么用（概念，仍先不写业务）

本项目用官方客户端：`github.com/redis/go-redis/v9`。

### 4.1 连接（对应 `InitRedis`）

```go
rdb := redis.NewClient(&redis.Options{
    Addr:     "127.0.0.1:6379",
    Password: "",
    DB:       0,
})
err := rdb.Ping(ctx).Err()  // 通不通
```

### 4.2 缓存读写（对应 Stats）

```go
// 读
val, err := rdb.Get(ctx, key).Result()
if err == redis.Nil {
    // key 不存在 → 去查 MySQL
} else if err != nil {
    // Redis 挂了 → 本项目策略：当没缓存，继续查库（降级）
}

// 写（带 5 分钟过期）
rdb.Set(ctx, key, jsonBytes, 5*time.Minute)
```

### 4.3 为何 Service 里直接拿 `*redis.Client`

缓存场景操作少（Get/Set），不必先做 `user_redis.go`。  
详见你之前的问题结论：**直注 Client = 当工具；复杂了再抽 Cache 接口。**

---

## 5. 本项目核心模式：Cache-Aside（旁路缓存）

统计接口用的就是这个，**必须画进脑子**：

```text
请求过来
   │
   ▼
① GET key  ──命中──► JSON 反序列化 ──► 直接返回（不打聚合 SQL）
   │
   │未命中 / 解析失败 / Redis 出错（当未命中）
   ▼
② 查 MySQL（GORM 聚合）得到结果
   │
   ▼
③ SET key + TTL（写失败可忽略，只影响下次是否加速）
   │
   ▼
④ 返回结果
```

对应示例伪代码结构：

```go
cacheKey := fmt.Sprintf("stats:overview:%d", userID)

// ①
if cached, err := s.rdb.Get(ctx, cacheKey).Result(); err == nil {
    var data StatsOverview
    if json.Unmarshal([]byte(cached), &data) == nil {
        return &data, nil
    }
}

// ② 一大段 GORM Count / Group ...
data := ...

// ③
if b, err := json.Marshal(data); err == nil {
    _ = s.rdb.Set(ctx, cacheKey, b, 5*time.Minute).Err()
}
return data, nil
```

要点：

- **key 要带 userID**：`stats:overview:3`，避免用户之间串数据  
- **TTL 必加**：否则内存只增不减  
- **写缓存失败用 `_`**：主流程以 MySQL 为准，缓存是锦上添花  

---

## 6. 动手顺序（结合你的 book 项目）

下面每一步做完再进入下一步。

### 步骤 A — 环境（今天就能做完）

1. `docker run` 起 Redis，`PING` 通过  
2. `redis-cli` 练完 SET/GET/EX/INCR  
3. 在 `configs` 里准备 redis 配置段（host/port/db/password/pool_size），与示例对齐  

**检查点：** CLI 能 SET/GET，配置项你知道填什么。

### 步骤 B — 接线（还不做业务缓存）

1. `go get github.com/redis/go-redis/v9`  
2. 写 `initialize/redis.go`（抄示例：NewClient + Ping 重试）  
3. `main`：`InitRedis` → 失败直接 Fatal（和 DB 一样）  
4. Container / `NewStatsService(..., rdb)` 把客户端传下去  
5. 先打一行日志：`Ping OK`，证明进程连上了  

**检查点：** 服务能启动；Redis 挂掉时启动失败（或按你策略降级，入门建议先严格 Fail）。

### 步骤 C — 先实现「无缓存」的统计（纯 MySQL）

1. 写齐 Stats 的聚合查询（Overview 等）  
2. Handler + 路由通了，Swagger / 前端能出数  

**检查点：** 没有 Redis 也能出正确统计。  
（这保证你理解：**Redis 不是功能本身**。）

### 步骤 D — 给 Overview 套上 Cache-Aside

1. 定 key：`stats:overview:{userID}`  
2. 定 TTL：如 `5 * time.Minute`  
3. 按第 5 节三段式改 `GetOverview`  
4. 验证：  
   - 第一次请求：慢一点，MySQL 有聚合 SQL  
   - 第二次请求（5 分钟内）：应走缓存；可用 `redis-cli MONITOR` 或看是否还有同样重 SQL  
   - `TTL stats:overview:你的用户id` 能看到倒计时  

**检查点：** 你能向别人讲清「两次请求分别发生了什么」。

### 步骤 E —（可选）其它统计接口同样套路

`stats:platform:{uid}`、`stats:temp:{uid}`、`stats:trend:{uid}`……  
复制同一模式，只换 key 与数据结构。

### 步骤 F —（可选）限流中间件

读懂 `ratelimit.go`：

```text
key = ratelimit:{IP}:{path}
INCR key
若 count==1 → EXPIRE window
若 count > limit → 拒绝
Redis 报错 → 放行（降级）
```

挂到 `/api/v1` 上。  
**检查点：** 疯狂刷新同一接口会触发限流码。

### 步骤 G — 收工

对照第 10 节清单打勾；把心得补进 `study.md` 一行即可。

---

## 7. 结合示例代码怎么「读」

不要整文件硬啃 300 行。按问题读：

### 7.1 只关心缓存时

打开 `stats_service.go` 的 `GetOverview`：

1. 找 `cacheKey :=`  
2. 找 `rdb.Get`  
3. 跳过中间所有 SQL（你已知 GORM）  
4. 找 `rdb.Set` + `statsCacheTTL`  

问自己三句：

- 未命中时会怎样？  
- 命中时还会打那些 Count 吗？  
- Set 失败会影响返回吗？  

### 7.2 只关心启动时

读 `redis.go` + `main.go` 里 InitRedis 那几行：  
**配置 → Client → Ping → 注入。**

### 7.3 只关心限流时

读 `ratelimit.go` 约 30 行：INCR / EXPIRE / 超限 Abort。

---

## 8. Key 设计与基本规范（早点养成）

```text
推荐：业务:对象:维度
例：
  stats:overview:12
  stats:platform:12
  ratelimit:127.0.0.1:/api/v1/friends
  reminder:today:12
```

规则：

1. **带业务前缀**，避免和别的项目/模块撞 key  
2. **带 userID**（用户数据）  
3. **禁止**用超大 value 当永久存储  
4. **必须有 TTL**（缓存类）  

---

## 9. 入门阶段要知道的风险（知道即可，不必先解）

| 现象 | 含义 | 本项目态度 |
|------|------|------------|
| 缓存穿透 | 查不存在的数据，每次打到 DB | 用户维度统计一般有默认空结果；先了解 |
| 缓存雪崩 | 大量 key 同时过期 | TTL 都 5 分钟可能扎堆；入门可接受 |
| 缓存击穿 | 热点 key 过期瞬间打爆 DB | 单用户统计压力通常不大 |
| 数据不一致 | 好友变了，缓存还是旧的 | **接受最多 5 分钟旧数据**；或写好友时删对应 key（进阶） |
| Redis 挂了 | Get/Set 失败 | 统计：当无缓存继续查库；限流：示例选择放行 |

你现在只要记住：

> **缓存可以错一会儿；主库才是真相。**

---

## 10. 走到哪算结束（验收清单）

全部能勾上，这一章就可以收：

- [ ] 能用自己的话说明 Redis 和 MySQL 在本项目的分工  
- [ ] 本地 Docker Redis `PING` 成功，CLI 会 SET/GET/TTL/INCR  
- [ ] 画得出 Cache-Aside 四步（Get → 回源 → Set → 返回）  
- [ ] book 项目能 InitRedis 并注入 StatsService  
- [ ] Overview（或至少一个统计接口）带缓存，能解释两次请求差异  
- [ ] 知道 key 为何要带 `userID`、为何要 TTL  
- [ ] 知道 Redis 挂了时统计仍应尽量可用（降级思路）  

**不要**在这一章强求：

- Redis Cluster / Sentinel  
- 持久化 RDB/AOF 细节  
- Lua 脚本原子限流  
- 布隆过滤器  

那些是后面的选修。

---

## 11. 建议学习日程（可压缩）

| 时段 | 做什么 |
|------|--------|
| 第 1 天 | 本文 §1–§4 + Docker + CLI 练习 |
| 第 2 天 | 读示例 GetOverview 缓存段；book 完成 InitRedis 接线 |
| 第 3 天 | 统计接口无缓存版跑通 |
| 第 4 天 | 套上 Cache-Aside，自测两次请求 |
| 第 5 天 | （可选）限流；对照清单收工 |

---

## 12. 一句话收束

> **开始：** 起 Redis，玩会 GET/SET。  
> **过程：** 统计先保证 MySQL 正确，再套「先缓存后回源」。  
> **结束：** 能讲清命中/未命中，并接受「短暂旧数据换速度」。  

读完本文 → 打开示例 `stats_service.go` 的 `GetOverview` → 只盯 Get/Set 两段 → 再回 book 按 §6 步骤 A→D 写。
