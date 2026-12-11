# Go 结构体 Tag 入门

> 写给初学者：为什么到处都是 `json` / `mapstructure` / `gorm` / `bson` tag？原理是什么？加上之后整条链路怎么走？

---

## 1. Tag 到底是什么？

Tag 是**贴在结构体字段后面的元数据字符串**，给**别的库**看，不是给 Go 语法本身执行的。

```go
type User struct {
    Name string `json:"name" gorm:"column:name" mapstructure:"name"`
    Age  int    `json:"age"`
}
```

可以把它理解成：

> 字段旁边贴了几张小纸条：  
> - 给 JSON 库看：对外叫 `name`  
> - 给 GORM 看：数据库列叫 `name`  
> - 给 mapstructure/Viper 看：配置键叫 `name`

**重要：**  
写了 tag，程序不会自动多出功能。必须有对应的库在运行时**读这个 tag 并按规则做事**。

---

## 2. 为什么到处都是 Tag？

因为 Go 的结构体字段名（`Name`）和「外界名字」经常不一致：

| 场景 | 外界习惯 | Go 习惯 |
|------|----------|---------|
| HTTP JSON | `user_name` | `UserName` |
| YAML 配置 | `port` | `Port` |
| MySQL 列 | `created_at` | `CreatedAt` |
| MongoDB | `user_id` | `UserID` |

如果每个库都要求你手写转换函数，会非常烦。  
于是大家约定：**在字段上贴标签，库自己去读、自己去映射。**

一句话：

> Tag = 字段在「某个协议 / 某个存储」里的别名和规则说明。

不同库用不同 tag 名，互不抢戏：

| Tag | 谁在用 | 干什么 |
|-----|--------|--------|
| `json` | `encoding/json`、Gin | JSON 序列化 / 反序列化 |
| `mapstructure` | Viper / mapstructure | 配置 map → 结构体 |
| `yaml` | yaml 库 | YAML 读写（Viper 更常用 mapstructure） |
| `gorm` | GORM | 表名、列名、主键、索引等 |
| `bson` | MongoDB 驱动 | 文档字段映射 |
| `form` / `uri` / `binding` | Gin | 表单、路径参数、校验 |

同一个字段可以贴多个 tag，各管各的。

---

## 3. 原理是什么？（反射）

核心就一个词：**反射（reflect）**。

流程大致是：

```
1. 库拿到你的结构体类型（或指针）
2. 用 reflect 遍历每个字段
3. 读出字段的 Tag 字符串
4. 解析出自己关心的那一段（如 json:"name"）
5. 按规则做映射 / 生成 SQL / 编码输出
```

示意：

```go
// 伪代码：库内部在干的事
t := reflect.TypeOf(user)
field := t.Field(0)           // Name
tag := field.Tag.Get("json")  // "name"
// 然后用 "name" 作为 JSON 的键
```

所以：

- Tag **编译期只是字符串**，挂在类型信息上
- **运行期**被库通过反射读出来
- Go 语言本身不会因为你写了 `json:"name"` 就自动变 JSON

这也解释了为什么「到处都是 tag」：  
每个库都需要一点「字段额外信息」，Go 官方提供的标准扩展点就是 struct tag。

---

## 4. 加上 Tag 之后，整条流程长什么样？

下面用你项目里最常见的几条链路说明。

### 4.1 `json` —— HTTP 进出

```go
type User struct {
    Name string `json:"name"`
    Age  int    `json:"age"`
}
```

**响应（结构体 → JSON）：**

```
业务拿到 User{Name:"张三", Age:18}
  → json.Marshal / c.JSON
  → 反射读 json tag
  → 输出 {"name":"张三","age":18}
```

**请求（JSON → 结构体）：**

```
客户端 POST {"name":"张三","age":18}
  → ShouldBindJSON / json.Unmarshal
  → 反射读 json tag，把 name 填进 Name
  → 得到 User 结构体
```

没有 `json` tag 时，默认用字段名（通常是 `Name`），和前端的 `name` 对不上就绑失败或变成空值。

---

### 4.2 `mapstructure` —— Viper 读配置

```go
type ServerConfig struct {
    Port int    `mapstructure:"port"`
    Mode string `mapstructure:"mode"`
}
```

```
configs/config.yaml
  server:
    port: 8080
    mode: debug
        ↓
viper.ReadInConfig()     // 先读进 Viper 内部（类似 map）
        ↓
viper.Unmarshal(&cfg)    // 底层用 mapstructure
        ↓
反射读 mapstructure tag
        ↓
cfg.Server.Port == 8080
```

和 `json` 很像，只是数据源从「HTTP JSON」换成了「配置文件 / 环境变量」。

---

### 4.3 `gorm` —— 结构体 ↔ 数据库表

```go
type User struct {
    ID   uint   `gorm:"primaryKey"`
    Name string `gorm:"column:name;size:64"`
}
```

```
User 结构体
  → GORM 反射读 gorm tag
  → 知道：主键是 ID，列名是 name，长度 64
  → 生成 SQL：SELECT / INSERT / AutoMigrate 建表
```

GORM 的 tag 不只是改名，还可以声明主键、索引、默认值等**数据库语义**。

---

### 4.4 `bson` —— 结构体 ↔ MongoDB 文档

```go
type User struct {
    ID   string `bson:"_id"`
    Name string `bson:"name"`
}
```

```
结构体 ↔ BSON 文档
  → 驱动反射读 bson tag
  → Go 的 ID 对应 Mongo 的 _id
```

和 `json` / `gorm` 同一套路，只是目标格式换成 BSON。

---

## 5. 初学者心智模型（记住这个就够）

```
你写结构体字段
    +
你贴 tag（给某个库看的说明书）
    +
某个库在运行时用反射读 tag
    =
自动完成「名字映射 / 规则应用」
```

对比：

| 你以为的 | 实际是 |
|----------|--------|
| 写了 tag 就魔法生效 | 必须调用对应库的 API |
| tag 是 Go 关键字 | tag 只是字符串约定 |
| 一个字段只能一个 tag | 可以多个，空格分隔 |

---

## 6. 常见坑

1. **Tag 写错库名**  
   Viper 用 `mapstructure`，只写 `yaml:"port"` 时，`Unmarshal` 不一定按你想的走。

2. **大小写 / 命名风格**  
   JSON 常用 `user_name`，Go 字段是 `UserName`，必须靠 tag 对齐。

3. **`json:"-"`**  
   表示这个字段不参与 JSON，常用于密码等敏感字段。

4. **没有调用就不会发生映射**  
   定义了 `gorm` tag，但你没用 GORM 去查库，什么都不会发生。

5. **多个 tag 互不影响**  
   `json` 错了只影响 HTTP；`gorm` 错了只影响数据库。

---

## 7. 和本项目的对应关系

| 位置 | 常见 Tag | 作用 |
|------|----------|------|
| `internal/config` | `mapstructure` | yaml/环境变量 → Config |
| `internal/model`（后续） | `gorm` / `json` | 表映射 + API 输出 |
| handler 入参结构体 | `json` / `binding` | 请求体绑定与校验 |
| Mongo（若使用） | `bson` | 文档字段映射 |

---

## 8. 一句话总结

> Go 里到处是 tag，是因为：**结构体要对接很多外部格式（JSON、配置、SQL、BSON），Go 用「字段旁标注 + 库反射读取」这套统一扩展方式，避免每个字段手写转换。**

你作为初学者，先会这三步：

1. 看清是哪个库在用（json？gorm？viper？）  
2. 看 tag 里写的外部名字是什么  
3. 找到库的调用点（`Marshal` / `Unmarshal` / `Create` / `Find`）——那才是真正执行映射的地方
