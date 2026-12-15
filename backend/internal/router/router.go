package router

import (
	"book/internal/ai"
	"book/internal/config"
	"book/internal/handler"
	"book/internal/initialize"
	"book/internal/middleware"
	"book/internal/pkg/response"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

// 实现路由分组
func Setup(container *initialize.Container, rdb *redis.Client, logger *zap.Logger, cfg *config.Config, agent *ai.Agent) *gin.Engine {
	r := gin.New()

	r.Use(gin.Recovery())
	r.Use(middleware.Logger(logger))
	// r.Use(middleware.Cors()) // 仅当前端直连 8080（非 Vite 代理）时需要

	// ===== 健康检查（Docker / K8s 探活用，不限流）=====
	r.GET("/health", func(c *gin.Context) {
		response.OK(c, gin.H{"status": "ok"})
	})

	// ===== Swagger：非 prod 开放 =====
	if !cfg.IsProd() {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	app := r.Group("/api/v1")
	// 限流：每 IP 每路径每分钟 N 次（可配置开关）
	if cfg.RateLimit.Enabled {
		app.Use(middleware.RateLimit(rdb, cfg.RateLimit.LimitPerMinute, time.Minute))
	}
	//代码块 作用域：块里声明的变量（如 userHandler）出了 } 就不能再用
	{
		// ---- 用户（无需鉴权）----
		userHandler := handler.NewUserHandler(container.UserService)
		app.POST("/users/register", userHandler.Register)
		app.POST("/users/login", userHandler.Login)
		// 需要鉴权的路由 依旧挂在/api/v1 上
		auth := app.Group("")
		auth.Use(middleware.JwtAuth(cfg.JWT.Secret))
		{
			// 用户信息
			auth.GET("/users/profile", userHandler.GetProfile)
			auth.PUT("/users/profile", userHandler.UpdateProfile)
			auth.PUT("/users/password", userHandler.ChangePassword)

			// 好友：具体路径必须写在 /friends/:id 之前，否则 cold/search 会被当成 id
			friendHandler := handler.NewFriendHandler(
				container.FriendService,
			)
			auth.GET("/friends/search", friendHandler.Search)
			auth.GET("/friends/cold", friendHandler.ListCold)
			auth.POST("/friends", friendHandler.Create)
			auth.GET("/friends", friendHandler.List)
			auth.GET("/friends/:id", friendHandler.GetByID)
			auth.PUT("/friends/:id", friendHandler.Update)
			auth.DELETE("/friends/:id", friendHandler.Delete)
			auth.PUT("/friends/:id/favorability", friendHandler.AdjustFavorability)
			auth.GET("/friends/:id/accounts", friendHandler.ListAccounts)
			auth.POST("/friends/:id/accounts", friendHandler.AddAccount)
			auth.DELETE("/friends/:id/accounts/:accountId", friendHandler.DeleteAccount)

			// 分组
			groupHandler := handler.NewGroupHandler(container.GroupService)
			auth.POST("/groups", groupHandler.Create)
			auth.GET("/groups", groupHandler.List)
			auth.PUT("/groups/:id", groupHandler.Update)
			auth.DELETE("/groups/:id", groupHandler.Delete)

			// 标签
			tagHandler := handler.NewTagHandler(container.TagService)
			auth.POST("/tags", tagHandler.Create)
			auth.GET("/tags", tagHandler.List)
			auth.DELETE("/tags/:id", tagHandler.Delete)
			// 互动
			interactionHandler := handler.NewInteractionHandler(container.InteractionService)
			auth.POST("/interactions", interactionHandler.Create)
			auth.PUT("/interactions/:id", interactionHandler.Update)
			auth.DELETE("/interactions/:id", interactionHandler.Delete)
			auth.GET("/interactions", interactionHandler.List)
			// 统计
			statsHandler := handler.NewStatsHandler(container.StatsService)
			auth.GET("/stats/overview", statsHandler.Overview)
			auth.GET("/stats/platform-distribution", statsHandler.PlatformDistribution)
			auth.GET("/stats/temperature-distribution", statsHandler.TemperatureDistribution)
			auth.GET("/stats/interaction-trend", statsHandler.InteractionTrend)
			// 聊天
			aiHandler := handler.NewAIHandler(agent, container.ChatRepo, logger)
			auth.POST("/ai/chat", aiHandler.ChatNoSSE)
			auth.POST("/ai/chat-sse", aiHandler.ChatSSE)
			auth.GET("/ai/history", aiHandler.History)
			auth.DELETE("/ai/history", aiHandler.ClearHistory)
			// 提醒
			reminderHandler := handler.NewReminderHandler(container.ReminderService)
			auth.GET("/reminders/today", reminderHandler.GetToday)
			auth.GET("/reminders/upcoming", reminderHandler.GetUpcoming)
		}
	}
	return r
}
