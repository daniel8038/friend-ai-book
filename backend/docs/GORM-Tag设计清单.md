# 设计表时如何想 GORM Tag（全面检查清单）

> 不要背 tag，按问题问字段。每个字段走一遍，该加的自然就出来。

---

## 0. 总原则

```text
先定业务含义 → 再定约束 → 最后写 gorm/json tag
```

Tag 只是把你已经想清楚的规则写出来。

---

## 1. 每个字段固定问这 8 个问题

| # | 问自己 | 若答案是「是」→ 常见 tag |
|---|--------|-------------------------|
| 1 | 是不是这一行的身份证？ | `primaryKey`（常配合自增） |
| 2 | 是不是指向别的表？ | 字段名 `XxxID`；关联用 `foreignKey` / `many2many` |
| 3 | 能不能空？ | 不能 → `not null`；文本可空常 `default:''`；时间可空用 `*time.Time` |
| 4 | 有没有默认值？ | `default:50` / `default:''` / `default:0` |
| 5 | 多长？什么 SQL 类型？ | `size:64`；枚举 `type:tinyint`；长文 `type:text`；日期 `type:date` |
| 6 | 会不会拿它当查询条件？ | 经常查 → `index` / `index:名` |
| 7 | 必须全表唯一吗？ | `uniqueIndex` / `uniqueIndex:名` |
| 8 | API 要不要返回？ | 不要（如密码）→ `json:"-"`；要 → `json:"xxx"` |

几乎所有 gorm tag，都来自这 8 问。

---

## 2. 按「字段角色」想（比死记更快）

### A. 主键

```text
问：怎么唯一找到这一行？
→ ID + primaryKey
```

### B. 归属 / 外键（逻辑）

```text
问：这条数据属于谁？
→ UserID / FriendID + not null + index
（列表几乎总按归属查，所以常加 index）
```

### C. 业务必填

```text
问：没有这个字段业务还能成立吗？
→ 不能：not null（如 Name、Username、Password）
```

### D. 可选信息

```text
问：没有填怎么表示？
→ 字符串：default:''
→ 时间：*time.Time（NULL）
→ 数字可选：指针或明确默认值
```

### E. 枚举 / 状态

```text
问：取值是不是固定几档？
→ 自定义类型 + type:tinyint + default
```

### F. 查询筛选字段

```text
问：列表/筛选会不会 WHERE 这一列？
→ 会：index（如 Temperature、Platform）
→ 不会：先不加索引
```

### G. 唯一业务键

```text
问：能不能两个人同名这个值？
→ 不能（登录名）：uniqueIndex
→ 能（好友姓名）：不要 unique
```

### H. 关联集合

```text
问：一对多还是多对多？（两边能不能都多个）
→ 一对多：[]Child + foreignKey:ParentID
→ 多对多：[]Other + many2many:中间表名
```

---

## 3. 用本项目快速对照

| 字段 | 怎么想到这些 tag |
|------|------------------|
| `ID` | 主键 → `primaryKey` |
| `User.Username` | 登录不能重复 → `uniqueIndex` + `not null` + `size:64` |
| `User.Password` | 必填、不能回传 → `not null` + `json:"-"` |
| `Friend.UserID` | 归属 + 常按用户查列表 → `not null` + `index` |
| `Friend.Name` | 核心必填 → `not null` + `size:64` |
| `Friend.Birthday` | 可空时间 → `*time.Time` + `type:date` |
| `Friend.Temperature` | 枚举 + 常筛选 → `type:tinyint` + `default` + `index` |
| `Friend.Accounts` | 一对多 → `foreignKey:FriendID` |
| `Friend.Groups` | 多对多 → `many2many:friend_groups;` |
| `Account.FriendID` | 属于哪个好友 + 常按好友查 → `not null` + `index` |

---

## 4. 设计一张新表时的顺序（照做即可）

```text
1. 列出字段（业务名词）
2. 标出：主键 / 归属外键 / 必填 / 可选
3. 标出：哪些会 WHERE 查询 → 索引
4. 标出：哪些必须唯一
5. 定类型与长度（size / tinyint / text / date）
6. 定默认值与空值策略
7. 定关联：一对多 / 多对多
8. 定 json：哪些隐藏
9. 写 struct + tag
10. AutoMigrate 后用 DESC 表名 看是否符合预期
```

---

## 5. 什么叫「想全面」？不是 tag 越多越好

全面 = **该有的约束有，不该有的不加**。

常见过度设计：

- 每个字段都加 index（写变慢、也没必要）  
- 随便 unique（业务上本可重复）  
- 滥用 not null 又不给默认，插入很痛苦  

常见想漏：

- 归属字段没 index（列表全表扫）  
- 可空时间用了 `time.Time`（零值假日期）  
- 密码没 `json:"-"`  
- 多对多忘了中间表  

---

## 6. 一句话

> 每个字段问：**身份？归属？空不空？默认？类型长度？查不查？唯一吗？返回吗？**  
> 答完，gorm tag 就齐了。
