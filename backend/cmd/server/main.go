package main

import (
	"book/internal/config"
	"book/internal/initialize"
	"book/internal/pkg/logger"
	"book/internal/router"
	"log"
	"strconv"

	"go.uber.org/zap"
)

func main() {
	// 初始化Config
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Fatalf("加载配置文件失败: %v", err)
	}

	// 初始化日志
	applogger := logger.InitLogger(cfg)

	// 初始化数据库main
	db, err := initialize.InitDB(&cfg.Mysql)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	container := initialize.InitContainer(db, applogger, &cfg.JWT)
	// 启动gin 增加中间件 控制错误main
	r := router.Setup(container, applogger, cfg)

	applogger.Info("程序启动 监听端口", zap.Int("port", cfg.Server.Port))

	if err := r.Run(":" + strconv.Itoa(cfg.Server.Port)); err != nil {
		applogger.Error("程序启动失败：", zap.Error(err))
	}
}
