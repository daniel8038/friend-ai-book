# SQL 学习手册（后端达标版）

> 目标：公司业务后端能**独立写对、读懂、基本优化** SQL。  
> 不求成为 DBA，但要脱离 ORM 也能把数据查对、写对、排得了常见慢查询。  
> 适合：Go/Java + MySQL + GORM/MyBatis 一类技术栈。

---

## 学习路线（建议顺序）

1. 库表与基础语法（SELECT / INSERT / UPDATE / DELETE）
2. WHERE 条件组合、排序分页
3. 主键 / 外键 / 唯一约束 / 索引直觉
4. JOIN 与一对多、多对多
5. 聚合 GROUP BY
6. 事务
7. EXPLAIN 与慢查询入门
8. 安全与多租户隔离（`user_id` 等）

每学一块：**手写 SQL → 对照 ORM 生成的 SQL → 自己再改一版**。

---

## 0. 先建立心智模型

```
应用代码 (Go Handler/Service/Repo)
        ↓
   ORM / 手写 SQL
        ↓
      MySQL
   ┌────┴────┐
   库 database
     └ 表 table
         └ 行 row / 列 column
```

- **库**：一个项目常对应一个 library（如 `friendbook`）
- **表**：一类实体（`users`、`friends`、`accounts`）
- **行**：一条记录
- **列**：一个字段
- **主键 primary key**：唯一标识一行（常见 `id`）
- **外键 / 逻辑外键**：别的表通过某列引用这张表（如 `accounts.friend_id → friends.id`）

ORM 只是帮你拼 SQL；**最终执行的仍是 SQL**。

---

## 1. 基础查询 SELECT

```sql
SELECT id, name, phone
FROM friends
WHERE user_id = 1
ORDER BY favorability DESC
LIMIT 10 OFFSET 0;
```

| 子句 | 作用 |
|------|------|
| `SELECT` | 要哪些列（`*` 表示全部，生产慎用） |
| `FROM` | 哪张表 |
| `WHERE` | 过滤条件 |
| `ORDER BY` | 排序，`ASC` 升序 / `DESC` 降序 |
| `LIMIT n` | 最多 n 条 |
| `OFFSET m` | 跳过前 m 条（分页常用） |

### 分页公式

第 `page` 页、每页 `pageSize` 条（page 从 1 开始）：

```sql
LIMIT pageSize OFFSET (page - 1) * pageSize
```

### 别名

```sql
SELECT f.name AS friend_name
FROM friends AS f;
```

---

## 2. WHERE：条件组合（每天都用）

```sql
WHERE user_id = 1
  AND temperature = 2
  AND name LIKE '%张%'
  AND favorability BETWEEN 60 AND 100
  AND id IN (1, 2, 3)
  AND deleted_at IS NULL;
```

| 写法 | 含义 |
|------|------|
| `=` `!=` `<>` `>` `>=` `<` `<=` | 比较 |
| `AND` / `OR` | 并且 / 或者（注意括号） |
| `LIKE '%x%'` | 模糊匹配（前导 `%` 往往难走索引） |
| `IN (...)` | 在列表中 |
| `BETWEEN a AND b` | 闭区间范围 |
| `IS NULL` / `IS NOT NULL` | 判空（不能用 `= NULL`） |
| `NOT` | 取反 |

**公司要点**：条件写错比语法错更常见。多租户/属主数据几乎总要带：

```sql
WHERE id = ? AND user_id = ?
```

只按 `id` 删改，可能误伤别人的数据（越权）。

---

## 3. 增删改

### INSERT

```sql
INSERT INTO friends (user_id, name, favorability)
VALUES (1, '张三', 50);

-- 批量
INSERT INTO accounts (friend_id, platform, account)
VALUES
  (10, 'wechat', 'wx_abc'),
  (10, 'qq', '123456');
```

### UPDATE

```sql
UPDATE friends
SET remark = '大学同学', favorability = 80
WHERE id = 10 AND user_id = 1;
```

**永远带 WHERE**（或确保 WHERE 能精确命中）。没有 WHERE 的 UPDATE/DELETE 是事故。

### DELETE

```sql
DELETE FROM accounts
WHERE friend_id = 10;
```

软删除常见写法（表有 `deleted_at`）：

```sql
UPDATE friends SET deleted_at = NOW()
WHERE id = 10 AND user_id = 1;
```

查询时记得：

```sql
WHERE deleted_at IS NULL
```

---

## 4. 表关系（业务建模核心）

### 一对多（1:N）

一个好友多个账号：

```
friends (1) ──< accounts (N)
friends.id  =  accounts.friend_id
```

### 多对多（N:N）

好友与分组：中间表 `friend_groups`

```
friends (N) ──< friend_groups >── (N) groups
              friend_id, group_id
```

### 查询时怎么想

- 要「好友的账号」→ 按 `friend_id` 查 `accounts`，或 `JOIN`
- 要「某分组下的好友」→ 经中间表关联

---

## 5. JOIN（公司达标必会）

### INNER JOIN：两边都有才返回

```sql
SELECT f.id, f.name, a.platform, a.account
FROM friends f
INNER JOIN accounts a ON a.friend_id = f.id
WHERE f.user_id = 1;
```

### LEFT JOIN：左表全保留，右表没有则 NULL

```sql
SELECT f.id, f.name, a.account
FROM friends f
LEFT JOIN accounts a ON a.friend_id = f.id
WHERE f.user_id = 1;
```

用途：列出所有好友，即使还没有账号。

### 多对多示例

```sql
SELECT f.id, f.name, g.name AS group_name
FROM friends f
INNER JOIN friend_groups fg ON fg.friend_id = f.id
INNER JOIN groups g ON g.id = fg.group_id
WHERE f.user_id = 1 AND g.id = 3;
```

### 选型直觉

| 场景 | 常用 |
|------|------|
| 只要匹配上的 | `INNER JOIN` |
| 主表全要，附表可空 | `LEFT JOIN` |
| 过滤「没有关联」的 | `LEFT JOIN ... WHERE 右表.id IS NULL` |

先画表关系，再写 `ON`，少靠感觉盲连。

---

## 6. 聚合与 GROUP BY

```sql
-- 总数
SELECT COUNT(*) FROM friends WHERE user_id = 1;

-- 按温度统计人数
SELECT temperature, COUNT(*) AS cnt
FROM friends
WHERE user_id = 1
GROUP BY temperature
ORDER BY temperature;
```

常用聚合函数：

| 函数 | 含义 |
|------|------|
| `COUNT(*)` | 行数 |
| `COUNT(col)` | 非 NULL 的 col 数量 |
| `SUM(col)` | 求和 |
| `AVG(col)` | 平均 |
| `MAX` / `MIN` | 最大 / 最小 |

规则：**`SELECT` 里非聚合列，一般要出现在 `GROUP BY` 中**。

过滤聚合结果用 `HAVING`（先 `GROUP BY`，再筛组）：

```sql
SELECT user_id, COUNT(*) AS cnt
FROM friends
GROUP BY user_id
HAVING cnt > 100;
```

`WHERE` 筛行，`HAVING` 筛组。

---

## 7. 子查询（会读、能写简单的）

```sql
-- 好感度高于平均值的好友
SELECT id, name, favorability
FROM friends
WHERE user_id = 1
  AND favorability > (
    SELECT AVG(favorability) FROM friends WHERE user_id = 1
  );
```

很多子查询可改写成 JOIN；先求正确，再谈好看和性能。

---

## 8. 索引（公司里的加分/保命项）

### 为什么要索引

没有索引：可能 **全表扫描**（一行行找）。  
有索引：像书的目录，按关键词快速定位。

### 常见索引类型

| 类型 | 作用 |
|------|------|
| 主键索引 | `id`，唯一且非空 |
| 唯一索引 | 如 `username` 不能重复 |
| 普通索引 | 加速 WHERE/JOIN/ORDER BY |
| 联合索引 | 多列一起建，如 `(user_id, temperature)` |

### 联合索引最左前缀

索引 `(user_id, created_at)`：

- 能较好使用：`WHERE user_id = ?`
- 能较好使用：`WHERE user_id = ? AND created_at > ?`
- 通常不能很好用到整索引：`WHERE created_at > ?`（没带最左列）

### 建索引直觉

- 经常出现在 `WHERE` / `JOIN ON` 的列
- 区分度高的列更值得建（如 `user_id`，而不是「性别」这种就几个值）
- 不是越多越好：索引加速读、拖慢写，占空间

```sql
CREATE INDEX idx_user_temperature ON friends (user_id, temperature);
```

---

## 9. 事务（多表同成同败）

```sql
START TRANSACTION;   -- 或 BEGIN;

INSERT INTO friends (...) VALUES (...);
INSERT INTO accounts (...) VALUES (...);

COMMIT;     -- 全部生效
-- 或
ROLLBACK;   -- 全部撤销
```

| 概念 | 含义 |
|------|------|
| 提交 Commit | 全部生效 |
| 回滚 Rollback | 全部当作没发生 |
| 原子性 | 一组操作不可只成功一半 |

**何时用**：跨表写入且必须一致（建好友+账号、下单+扣库存）。  
**何时不用**：单表一步更新、纯查询。

ORM 里常见：`db.Transaction(func(tx) error { ... })`  
`return err` → 回滚；`return nil` → 提交。

### 隔离级别（先混个脸熟）

从低到高大致：读未提交 → 读已提交 → 可重复读（MySQL 默认常近此）→ 串行化。  
入门只要知道：**并发下可能读到别的事务未提交/中间态的数据，事务与隔离级别用来控制可见性**。深挖等遇到并发 bug 再学。

---

## 10. EXPLAIN 与慢查询入门

查出一条 SQL 的执行计划：

```sql
EXPLAIN SELECT * FROM friends
WHERE user_id = 1 AND name LIKE '%张%';
```

先看这几列（MySQL）：

| 字段 | 大致含义 |
|------|----------|
| `type` | 访问方式。`ALL` 全表扫（常危险）；`ref`/`range`/`const` 通常更好 |
| `key` | 实际用了哪个索引；`NULL` 可能没走索引 |
| `rows` | 估计扫描行数，越大越可疑 |
| `Extra` | 额外信息。出现 `Using filesort` / `Using temporary` 要警惕 |

排查套路：

1. 复现慢 SQL（日志 / ORM 打印）
2. `EXPLAIN` 看是否全表扫、是否用错索引
3. 检查 WHERE 是否对索引友好（避免对索引列包函数、乱加前导 `%`）
4. 必要时补联合索引或改写法

---

## 11. 安全与规范（公司红线）

1. **参数绑定**：用 `?` 占位，禁止字符串拼接用户输入  
   - 好：`Where("id = ?", id)`  
   - 坏：`Where("id = " + id)`（注入风险）
2. **写操作必须有精确 WHERE**
3. **属主隔离**：`user_id` / `tenant_id` 条件不要丢
4. **最小列**：不需要就别 `SELECT *`
5. **大分页小心**：超大 `OFFSET` 很慢，业务上可考虑「上一页最后 id」翻页
6. **删除关联数据**：先想清楚外键/中间表/级联，常用事务一起删

---

## 12. 和 ORM（GORM）对照

| 你想做的事 | SQL | GORM 常见 |
|------------|-----|-----------|
| 条件查询 | `WHERE ...` | `Where("user_id = ?", id)` |
| 分页 | `LIMIT/OFFSET` | `Limit().Offset()` |
| 插入 | `INSERT` | `Create` |
| 更新 | `UPDATE` | `Updates` |
| 删除 | `DELETE` | `Delete` |
| 事务 | `BEGIN/COMMIT` | `Transaction(func(tx)... )` |
| 原生整句 | 完整 SQL | `Exec` / `Raw` |
| 预加载关联 | `JOIN` 或二次查 | `Preload` |

学习法：打开 SQL 日志，对照每次 `Create`/`Find` 实际发出的语句。

---

## 13. 公司场景速查

### 列表 + 筛选 + 分页

```sql
SELECT id, name, favorability, temperature
FROM friends
WHERE user_id = ?
  AND (? = 0 OR temperature = ?)
  AND (? = '' OR name LIKE CONCAT('%', ?, '%'))
ORDER BY favorability DESC
LIMIT ? OFFSET ?;
```

### 存在性 / 属主校验

```sql
SELECT COUNT(*) FROM friends
WHERE id = ? AND user_id = ?;
-- count = 0 → 不存在或不属于你
```

### 删除主表 + 清理从表（事务内）

```sql
BEGIN;
DELETE FROM friends WHERE id = ? AND user_id = ?;
DELETE FROM accounts WHERE friend_id = ?;
DELETE FROM friend_groups WHERE friend_id = ?;
COMMIT;
```

### 统计

```sql
SELECT temperature, COUNT(*) AS cnt
FROM friends
WHERE user_id = ?
GROUP BY temperature;
```

---

## 14. 达标自测清单

能独立完成下面这些，就算「公司业务 SQL 达标」：

- [ ] 手写带多条件的分页列表 SQL
- [ ] 解释一对多、多对多，并写出对应 JOIN
- [ ] 写出 GROUP BY 统计，并知道 HAVING 和 WHERE 差别
- [ ] 说清事务何时用；能读懂 ORM 事务回调
- [ ] 知道联合索引最左前缀
- [ ] 会 `EXPLAIN`，能指出 `type=ALL` / `key=NULL` 可疑
- [ ] 坚持参数绑定；写更新删除必带属主条件
- [ ] 能看懂项目里 `Exec("DELETE FROM ...")` 整句 SQL

---

## 15. 先不用深挖（用到再学）

- 窗口函数（`ROW_NUMBER` / `RANK` 等）
- 存储过程 / 触发器
- 分区表、分库分表详细设计
- 锁类型细节、MVCC 源码级原理
- 复杂优化器 Hint、执行计划死磕

这些是进阶/专项，不是入职第一周必会。

---

## 16. 推荐练习方式

1. 对着本项目表结构，把 Repo 里每个方法改写成纯 SQL 写在本手册旁  
2. 本地 MySQL 执行，看结果对不对  
3. 打开 GORM SQL 日志，对比差异  
4. 故意去掉索引或 `user_id` 条件，用 `EXPLAIN` 看变化  
5. 准备一页「错题本」：慢 SQL、写错 JOIN、忘事务的案例

---

## 17. 一句话总纲

**CRUD 要熟，JOIN/聚合要会，索引有直觉，事务懂同成同败，EXPLAIN 能入门，写操作永不忘属主条件。**

够你在公司做业务后端；其余遇到再查、再补。
