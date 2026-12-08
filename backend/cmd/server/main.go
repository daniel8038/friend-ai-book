package main

import (
	"book/internal/config"
	"book/internal/initialize"
	"book/internal/middleware"
	"book/internal/pkg/logger"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Fatalf("加载配置文件失败: %v", err)
	}
	// 初始化数据库main
	_, err = initialize.InitDB(&cfg.Mysql)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	// 初始化日志
	applogger := logger.InitLogger(cfg)
	// 启动gin 增加中间件 控制错误main
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Logger(applogger))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
		applogger.Info("健康检查成功")
	})

	applogger.Info("程序启动 监听端口", zap.Int("port", cfg.Server.Port))

	if err := r.Run(":" + strconv.Itoa(cfg.Server.Port)); err != nil {
		applogger.Error("程序启动失败：", zap.Error(err))
	}
}
