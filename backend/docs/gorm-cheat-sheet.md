# GORM 常用速查

> 简洁版。前提：已 `gorm.Open` 得到 `db *gorm.DB`。

---

## 连接

```go
import (
  "gorm.io/driver/mysql"
  "gorm.io/gorm"
)

db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
```

`dsn` 示例：

```text
root:root123@tcp(127.0.0.1:3306)/book?charset=utf8mb4&parseTime=True&loc=Local
```

---

## Model / Tag（常见）

```go
type User struct {
  ID        uint           `gorm:"primaryKey"`
  Username  string         `gorm:"size:64;uniqueIndex;not null"`
  Password  string         `gorm:"size:128;not null"`
  CreatedAt time.Time
  UpdatedAt time.Time
  DeletedAt gorm.DeletedAt `gorm:"index"` // 有则开启软删
}
```

| tag | 意思 |
|-----|------|
| `primaryKey` | 主键 |
| `size:64` | 长度 |
| `not null` | 非空 |
| `uniqueIndex` | 唯一索引 |
| `index` | 普通索引 |
| `column:xxx` | 自定义列名 |
| `default:0` | 默认值 |
| `type:text` | 列类型 |

表名默认是结构体名的蛇形复数：`User` → `users`。

---

## 自动建表

```go
db.AutoMigrate(&User{})           // 按 model 创建/更新表
```

教学够用；生产更推荐版本化 SQL migration。

---

## 增

```go
u := User{Username: "tom", Password: "x"}
db.Create(&u)                     // 插入，成功后 u.ID 有值
```

---

## 查

```go
var u User
db.First(&u, 1)                   // id = 1
db.First(&u, "username = ?", "tom")
db.Where("username = ?", "tom").First(&u)

var list []User
db.Find(&list)                    // 全表（慎用）
db.Where("id > ?", 10).Limit(20).Find(&list)
db.Order("id desc").Limit(10).Find(&list)
```

| 方法 | 意思 |
|------|------|
| `First` | 一条，找不到会报 `ErrRecordNotFound` |
| `Take` | 一条，不排序 |
| `Find` | 多条 |
| `Where` | 条件 |
| `Order` | 排序 |
| `Limit` / `Offset` | 分页 |

---

## 改

```go
db.Model(&u).Update("password", "y")              // 单字段
db.Model(&u).Updates(User{Username: "jerry"})     // 多字段（零值通常忽略）
db.Model(&u).Updates(map[string]any{"password": "y"})
db.Model(&User{}).Where("id = ?", 1).Update("password", "y")
```

---

## 删

```go
db.Delete(&u)                     // 按主键删
db.Where("username = ?", "tom").Delete(&User{})

// 若有 DeletedAt：上面是软删；真删：
db.Unscoped().Delete(&u)
```

---

## 计数 / 是否存在

```go
var n int64
db.Model(&User{}).Where("username = ?", "tom").Count(&n)

err := db.Where("username = ?", "tom").First(&u).Error
errors.Is(err, gorm.ErrRecordNotFound)            // 是否没找到
```

---

## 事务

```go
err := db.Transaction(func(tx *gorm.DB) error {
  if err := tx.Create(&u).Error; err != nil {
    return err
  }
  // 再写别的；return err 会回滚
  return nil
})
```

---

## 和本项目分层对应

```text
handler  → 收参数
service  → 业务（可开事务）
repository → 只跟 db 打交道（Create/Where/Find...）
model → 结构体 + gorm tag
```

初学先在一个文件里 `Create/First` 跑通，再拆到 repository。
