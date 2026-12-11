# GORM 事务：同成同败

事务 = 一组数据库操作当成**一件事**：要么全部成功提交，要么全部失败回滚。  
本项目典型场景：创建好友时同时写入平台账号（见 `repository/friend_repo.go` 的 `CreateFriend`）。

---

## 1. 为什么需要事务？

好友（`friends`）和账号（`accounts`）是**一主多从**：

- 账号表有外键 `FriendID`，必须先有好友主键，再挂账号
- 若「插好友成功 → 插账号失败」，库里会留下半成品好友
- 业务上这两步应视为一次「创建好友」操作

```
无事务：
  INSERT friends  ✓
  INSERT accounts ✗   → 好友留下了，数据不一致

有事务：
  BEGIN
  INSERT friends  ✓
  INSERT accounts ✗
  ROLLBACK          → 好友也被撤销，库保持干净
```

一句话：**跨表、有先后依赖、必须一起成功时，用事务。**

---

## 2. GORM 怎么写？

常用写法：`db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { ... })`

| 你在回调里 | GORM / 数据库做什么 |
|------------|---------------------|
| 全程用 `tx` 做增删改 | 这些操作都在同一事务里 |
| `return nil` | `COMMIT` 提交 |
| `return err`（非 nil） | `ROLLBACK` 回滚 |
| 回调里 panic | 也会回滚（GORM 会处理） |

注意：

- 事务内必须用回调参数 **`tx`**，不要再用外面的 `r.db`，否则操作跑到事务外
- `WithContext(ctx)` 把请求上下文带进 DB：超时、取消时查询也能跟着停

---

## 3. 对照本项目：创建好友 + 账号

流程拆成三步（都在同一个 `Transaction` 里）：

1. **`tx.Create(friend)`**  
   先插好友。自增主键由数据库生成，成功后 GORM 把 ID **回写**到 `friend.ID`。

2. **回填 `accounts[i].FriendID = friend.ID`**  
   账号必须挂到刚生成的好友上。  
   用 `for i := range` 改切片元素；`for _, a := range` 改的是副本，写不回去。

3. **有账号再 `tx.Create(&accounts)`**  
   `len == 0` 时跳过（允许只建好友）。  
   批量 Create 一次插多行。  
   这里若失败 `return err` → 步骤 1 的好友插入一并回滚。

```
请求进来
   │
   ▼
Transaction 开始
   │
   ├─ Create(friend)     → 拿到 friend.ID
   ├─ 回填 FriendID
   ├─ Create(accounts)   → 失败则整单回滚
   │
   ▼
return nil → 提交
```

---

## 4. 什么时候不用事务？

- 只动一张表、一步写入（例如单独改昵称）
- 只读查询（`Find` / `First`），没有「多步必须一致」的问题
- 两步彼此独立、失败互不影响（少见，要想清楚业务）

滥用事务会拉长锁持有时间；**该用才用**。

---

## 5. 和分层的关系

事务通常放在 **Repository**（或明确的「工作单元」）里：

- Handler / Service 描述「要创建好友和账号」
- Repo 负责「怎么在库里同成同败」

Service 里一般不要自己拼 `BEGIN/COMMIT`，避免 SQL 细节泄漏到业务层。

---

## 6. 速记

| 概念 | 含义 |
|------|------|
| 提交 Commit | 全部生效，别人能读到 |
| 回滚 Rollback | 全部当没发生过 |
| `tx` | 事务专用连接，组内操作都走它 |
| `return nil` | 提交 |
| `return err` | 回滚 |
| 先主后从 | 先有主表 ID，再写从表外键 |

本项目口诀：**先好友拿 ID → 回填账号 → 同事务提交；一步失败整单撤销。**
