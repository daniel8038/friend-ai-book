package initialize

import (
	"book/internal/config"
	"book/internal/model"
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// InitDB 初始化 MySQL：配 GORM 日志 → 连接（可重试）→ 连接池 → AutoMigrate 建表。
func InitDB(cfg *config.MysqlConfig) (*gorm.DB, error) {
	// 1. 把配置里的字符串级别，转成 GORM 的 LogLevel
	var logLevel gormlogger.LogLevel
	switch cfg.LogLevel {
	case "silent":
		logLevel = gormlogger.Silent // 不打 SQL
	case "error":
		logLevel = gormlogger.Error
	case "warn":
		logLevel = gormlogger.Warn
	default:
		logLevel = gormlogger.Info // 开发常用：打印每条 SQL
	}

	// 2. GORM 全局配置（这里主要挂日志）
	gormCfg := &gorm.Config{
		// 容器里进程写到 stdout/stderr 的内容，Docker 默认会接到自己的日志里，
		Logger: gormlogger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags), // 日志打到标准输出
			gormlogger.Config{
				SlowThreshold:             200 * time.Millisecond, // 超过此时长算慢查询并提示
				LogLevel:                  logLevel,
				IgnoreRecordNotFoundError: true, // First 找不到时不刷 error 日志（业务里自己判断）
			},
		),
	}

	// 3. 打开连接：mysql.Open(DSN) 是驱动，gorm.Open 包成 *gorm.DB
	// Docker 刚启动时 MySQL 可能还没 ready，所以失败就睡 3 秒，最多重试 5 次
	var db *gorm.DB
	var err error
	for i := 0; i < 5; i++ {
		db, err = gorm.Open(mysql.Open(cfg.DSN()), gormCfg)
		if err == nil {
			break
		}
		log.Printf("[InitDB] 连接 MySQL 失败（第 %d 次）：%v，3 秒后重试", i+1, err)
		time.Sleep(3 * time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("连接 MySQL 失败: %w", err)
	}

	// 4. 连接池：GORM 下面是 database/sql，用 db.DB() 取出底层 *sql.DB 再调池参数
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	// 连接池就是：程序里提前/按需维持一批 MySQL 连接，用完不立刻关掉，而是放回池子复用。

	// 如果不池化：每次查库都「建连 → 用 → 断」，握手很贵，高并发会又慢又容易把数据库打满。
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns) // 空闲连接最多留多少
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns) // 同时最多打开多少连接
	sqlDB.SetConnMaxLifetime(time.Hour)     // 连接最长活多久，避免用到被 MySQL 踢掉的旧连接
	// 个人觉得写在这里不合适 应该单独在migration文件里写 这样方便管理 也不会每次启动进程就触发 避免不必要的bug
	// 这里因为课程这样 暂时不懂 避免后边学习出错
	// 5. AutoMigrate：按 model 的 gorm tag 自动建表/补列（教学简化；生产常用版本化 migration）
	// 顺序：先被引用的表，后依赖表（Account 有 FK 指向 friends，必须先 Friend）
	// 建表 要有顺序
	if err := db.AutoMigrate(
		&model.User{},
		&model.Friend{},
		&model.Account{},
		&model.Group{},
		&model.Tag{},
		&model.Interaction{},
		&model.ChatMessage{},
		&model.Reminder{},
	); err != nil {
		return nil, fmt.Errorf("自动迁移失败: %w", err)
	}

	return db, nil
}
