// Book —— FriendBook 学习版后端
//
//	@title						Book API
//	@version					1.0.0
//	@description				FriendBook 学习项目接口文档
//	@BasePath					/
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description				JWT，格式：Bearer {token}
package main

import (
	"book/internal/ai"
	"book/internal/config"
	"book/internal/initialize"
	"book/internal/pkg/logger"
	"book/internal/router"
	"context"
	"log"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	_ "book/docs" // Swagger 文档（make swag 重新生成）
)

func main() {
	// APP_ENV=local|dev|beta|prod；密钥等仍由 .env / 环境变量覆盖 yaml
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Fatalf("加载配置文件失败: %v", err)
	}
	if cfg.Server.Mode != "" {
		gin.SetMode(cfg.Server.Mode)
	}

	// 初始化日志
	applogger := logger.InitLogger(cfg)
	applogger.Info("配置已加载", zap.String("app_env", cfg.AppEnv), zap.String("gin_mode", cfg.Server.Mode))

	// 初始化数据库main
	db, err := initialize.InitDB(&cfg.Mysql)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	// 初始化Redis
	rdb, err := initialize.InitRedis(&cfg.Redis)
	if err != nil {
		log.Fatalf("初始化 Redis 失败: %v", err)
	}
	container := initialize.InitContainer(db, rdb, applogger, &cfg.JWT)
	// 初始化 Agent：Tools 必须注入真实 Service，否则调工具时 friendSvc 为 nil 会 panic
	tools := ai.NewTools(
		container.FriendService,
		container.InteractionService,
		container.StatsService,
		container.ReminderService,
		applogger,
	)
	aiagent, err := ai.CreateAgent(context.Background(), &cfg.OpenAI, tools, applogger)
	if err != nil {
		log.Fatalf("初始化 AI Agent 失败: %v", err)
	}

	// 9. 定时任务（每天凌晨 1 点：刷新关系温度 + 生成生日提醒）
	initialize.StartCronJobs(
		container.UserRepo,
		container.FriendService,
		container.ReminderService,
		applogger,
	)
	// 启动gin 增加中间件 控制错误main
	r := router.Setup(container, rdb, applogger, cfg, aiagent)

	applogger.Info("程序启动 监听端口", zap.Int("port", cfg.Server.Port))

	if err := r.Run(":" + strconv.Itoa(cfg.Server.Port)); err != nil {
		applogger.Error("程序启动失败：", zap.Error(err))
	}
}
