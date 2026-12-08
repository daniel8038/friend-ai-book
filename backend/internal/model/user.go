package model

import "time"

// User 用户表模型。
// AutoMigrate(&User{}) 时 GORM 会按下面 tag 建/改表（默认表名 users）。
//
// gorm tag 常用片段：
//
//	primaryKey     → 主键
//	size:N         → VARCHAR(N)
//	not null       → 非空
//	uniqueIndex:名 → 唯一索引（防重复用户名）
//	default:''     → 列默认值
//
// json tag：
//
//	json:"x" → API 输出字段名；json:"-" → 不序列化（密码绝不回传前端）
type User struct {
	// ID：主键。用 uint 自增，简单稳定；GORM 对名为 ID + primaryKey 会当自增主键。
	// 字段名叫 ID（或带 primaryKey）
	// 类型是整型（uint / int / int64…）
	// GORM AutoMigrate / 建表时，默认给这个主键加上 MySQL 的 AUTO_INCREMENT
	ID uint `gorm:"primaryKey" json:"id"`

	// Username：登录账号。
	// size:64 → varchar(64)；not null → 必填；
	// uniqueIndex:uk_username → 建唯一索引，库层保证不重复（比只在代码里判断更稳）。
	Username string `gorm:"size:64;uniqueIndex:uk_username;not null" json:"username"`

	// Password：存 bcrypt 哈希，不是明文。
	// size:128 够放哈希串；not null 必填；
	// json:"-" 返回 JSON 时隐藏，避免接口把密码泄露出去。
	Password string `gorm:"size:128;not null" json:"-"`

	// Nickname：展示名，可空概念上用默认空串，避免 null 麻烦。
	Nickname string `gorm:"size:64;default:''" json:"nickname"`

	// Avatar：头像 URL，255 够常见链接；默认空串表示未设置。
	Avatar string `gorm:"size:255;default:''" json:"avatar"`

	// Bio：个人简介，短文本用 varchar(255) 即可，默认空串。
	Bio string `gorm:"size:255;default:''" json:"bio"`

	// CreatedAt / UpdatedAt：GORM 约定字段名。
	// Create 时自动填 CreatedAt；Save/Updates 时自动维护 UpdatedAt。
	// 这里没写 gorm tag 也行，靠字段名约定生效。
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// GORM 在 Create / Find / AutoMigrate 等操作时，如果发现模型实现了 TableName()，就会用返回值当表名。
// 接收者写成 (User) 而不是指针，是 GORM 文档里的常见写法，不依赖具体实例。
// TableName 显式指定表名
func (User) TableName() string { return "users" }
