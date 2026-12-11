# Go / GORM / MySQL 类型对照

> 写 model 时想清楚三层：  
> **Go 类型**（代码里怎么用）→ **GORM tag**（怎么告诉 ORM）→ **MySQL 列类型**（库里实际长什么样）。

相关文档：`GORM-Tag设计清单.md`（何时加哪些约束 tag）、`Go结构体Tag入门.md`（tag 语法）。

---

## 1. 总原则

```text
1. 多数情况：只写 Go 类型即可，GORM 会猜出合理的 SQL 类型
2. 猜得不对、或语义特殊时：用 gorm:"type:xxx" 或 size:N 钉死
3. AutoMigrate 后用 DESC 表名 核对真实列类型
```

| 手段 | 作用 |
|------|------|
| Go 类型本身 | GORM 推断的主依据 |
| `size:N` | 主要管 `string` → `varchar(N)` |
| `type:xxx` | 强制指定 SQL 类型（覆盖默认推断） |
| `default:` / `not null` | 约束与默认值，不是「类型」本身 |

---

## 2. 常用对照表（本项目够用）

| Go 类型 | 常见 GORM 写法 | MySQL 常见结果 | 什么时候用 |
|---------|----------------|----------------|------------|
| `uint` / `uint64` | （可省略 type） | `bigint unsigned` | 主键、外键 ID |
| `int` / `int64` | （可省略） | `bigint` | 一般整数 |
| `int8` | 可选 `type:tinyint` | `tinyint` | 小范围整数、枚举底层 |
| 自定义 `type X int8`（如 Gender） | `type:tinyint;default:N` | `tinyint` | 业务枚举（推荐） |
| `bool` | `default:false` | `tinyint(1)` / boolean | 开关字段 |
| `string` | `size:64` | `varchar(64)` | 短文本（名、备注） |
| `string` | `type:text` | `text` | 长文本（内容摘要） |
| `string` | `type:json` | `json` | 存 JSON 字符串（如照片列表） |
| `float64` | 可选 `type:decimal(10,2)` | `double` 或 `decimal` | 金额建议用 decimal |
| `time.Time` | （可省略） | `datetime` | 创建/更新时间、完整时间点 |
| `*time.Time` | `type:date` | `date`（可 NULL） | 可空日期（如生日） |
| `[]byte` | 可选 `type:blob` | `blob` / `longblob` | 二进制 |

> 具体 MySQL 类型名可能因 GORM/驱动版本略有差异，以 `DESC 表名` 为准。

---

## 3. `size` vs `type`：别混

| 写法 | 含义 | 例子 |
|------|------|------|
| `size:64` | 字符串长度 → varchar(64) | `Name string \`gorm:"size:64"\`` |
| `type:varchar(255)` | 显式指定 varchar | 和 `size:255` 效果接近，二选一即可 |
| `type:text` | 强制长文本 | 内容可能很长时用 |
| `type:json` | 强制 JSON 列 | 存 `[]` / 对象序列化字符串 |
| `type:tinyint` | 强制小整型 | 枚举、状态档 |
| `type:date` | 只要日期 | 生日 |

**口诀：**

- 短字符串 → 优先 `size:N`  
- 特殊 SQL 类型（text / json / date / decimal）→ 用 `type:`  
- 默认已经对了 → **不要写 type**

---

## 4. 什么时候必须（或强烈建议）写 `type`

| 场景 | 推荐 | 原因 |
|------|------|------|
| 长文内容 | `type:text` | 默认 varchar 太短 |
| JSON 列 | `type:json` | 必须是 JSON 类型，且空值常用 `"[]"` |
| 只要年月日 | `type:date` | 默认 datetime 带时分秒 |
| 业务枚举 | `type:tinyint` | 钉死小整型，和自定义 `int8` 一致 |
| 金额精度 | `type:decimal(10,2)` | float/double 有精度问题 |

**不必写 type 的常见字段：**

- `ID`、`UserID`、`FriendID`（整数外键）  
- `bool` 开关  
- 普通 `time.Time` 时间戳  
- 已用 `size:N` 的短字符串  

---

## 5. 本项目字段速查

| 字段 | Go | GORM 关键片段 | MySQL |
|------|-----|----------------|-------|
| `User.ID` | `uint` | `primaryKey` | 整型主键 |
| `User.Username` | `string` | `size:64;uniqueIndex;not null` | `varchar(64)` |
| `User.Password` | `string` | `size:128;not null` + `json:"-"` | `varchar(128)` |
| `Friend.Gender` | `Gender`（int8） | `type:tinyint;default:0` | `tinyint` |
| `Friend.Birthday` | `*time.Time` | `type:date` | `date` NULL |
| `Friend.Temperature` | `Temperature` | `type:tinyint;default:2;index` | `tinyint` |
| `Interaction.Type` | `InteractionType` | `type:tinyint;default:1` | `tinyint` |
| `Interaction.Content` | `string` | `type:text` | `text` |
| `Interaction.PhotoURLs` | `string`（JSON 文本） | `type:json` | `json` |
| `Interaction.IsMemory` | `bool` | `default:false` | `tinyint(1)` |

### 照片列表为什么用 `string` 而不是 `[]string`？

本项目约定：**库里是 JSON 列，Go 里用 `string` 存序列化后的文本**（如 `"[]"`、`["a.jpg"]`）。

- 空列表务必写 `"[]"`，不要写 `""`（MySQL JSON 不接受空字符串）  
- Handler/Service 层再 `json.Marshal` / `Unmarshal` 和前端的数组互转  
- 直接 `[]string` + `type:json` 在 GORM 里容易踩坑，学习阶段不推荐

---

## 6. 自定义枚举类型（推荐写法）

```go
// enums.go
type InteractionType int8

const (
	InteractChat  InteractionType = 1
	InteractMeet  InteractionType = 2
	// ...
)

// model
Type InteractionType `gorm:"type:tinyint;default:1" json:"type"`
```

| 层 | 实际是什么 |
|----|------------|
| Go | 具名整型，可读、可挂 `String()` |
| GORM/MySQL | 仍是数字 tinyint |
| JSON API | 仍是数字 `1`，不是 `"聊天"` |

非法值（如 `99`）编译器拦不住，仍要在 Service/Handler 做范围校验。

---

## 7. 推断失败时怎么查

```sql
DESC interactions;
SHOW CREATE TABLE interactions;
```

或看 GORM 日志里的建表/改表 SQL，对照上面表格修正 tag 后重新 AutoMigrate。

---

## 8. 一句话

> **Go 定语义，GORM tag 定落库细节，MySQL 看 DESC 验真。**  
> 默认推断够用就不写 `type`；长文 / JSON / 日期 / 枚举 / 金额这些特殊语义再钉死。
