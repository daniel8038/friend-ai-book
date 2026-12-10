package initialize

import (
	"book/internal/config"
	"book/internal/repository"
	"book/internal/service"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// 创建初始化容器 用于依赖注入 减少链条调用 一个容器直接包含service层 和 repo层给handler使用

type Container struct {
	// Repository 层
	UserService   *service.UserService
	FriendService *service.FriendService

	// repo 层
	UserRepo   *repository.UserRepo
	FriendRepo *repository.FriendRepo
}

func InitContainer(db *gorm.DB, logger *zap.Logger, jwtCfg *config.JWTConfig) *Container {
	// ===== Repository =====
	userRepo := repository.NewUserRepo(db)
	friendRepo := repository.NewFriendRepo(db)

	// ===== Service =====
	userService := service.NewUserService(userRepo, jwtCfg)
	friendService := service.NewFriendService(friendRepo, logger)

	return &Container{
		// service层
		UserService:   userService,
		FriendService: friendService,
		// repo层
		UserRepo:   userRepo,
		FriendRepo: friendRepo,
	}

}
