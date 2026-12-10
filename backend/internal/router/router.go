package router

import (
	"book/internal/config"
	"book/internal/handler"
	"book/internal/middleware"
	"book/internal/pkg/response"
	"book/internal/repository"
	"book/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// 实现路由分组
func Setup(logger *zap.Logger, db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.New()

	r.Use(gin.Recovery())
	r.Use(middleware.Logger(logger))
	// r.Use(middleware.Cors())

	// ===== 健康检查（Docker / K8s 探活用，不限流）=====
	r.GET("/health", func(c *gin.Context) {
		response.OK(c, gin.H{"status": "ok"})
	})

	app := r.Group("/api/v1")
	//代码块 作用域：块里声明的变量（如 userHandler）出了 } 就不能再用
	{
		// ---- 用户（无需鉴权）----
		userHandler := handler.NewUserHandler(service.NewUserService(repository.NewUserRepo(db)))
		app.POST("/users/register", userHandler.Register)
		app.POST("/users/login", userHandler.Login)
		// 需要鉴权的路由 依旧挂在/api/v1 上
		auth := app.Group("")
		auth.Use(middleware.JwtAuth(cfg.JWT.Secret))
		{
			// 用户信息（占位，下一节再接真实 profile）
			auth.GET("/users/profile", userHandler.Login)

			// 好友：具体路径必须写在 /friends/:id 之前，否则 cold/search 会被当成 id
			friendHandler := handler.NewFriendHandler(
				service.NewFriendService(repository.NewFriendRepo(db), logger),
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
		}
	}
	return r
}
