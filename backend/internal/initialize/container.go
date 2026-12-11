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
	// Service 层
	UserService        *service.UserService
	FriendService      *service.FriendService
	GroupService       *service.GroupService
	TagService         *service.TagService
	InteractionService *service.InteractionService
	// Repo 层
	UserRepo        *repository.UserRepo
	FriendRepo      *repository.FriendRepo
	GroupRepo       *repository.GroupRepo
	TagRepo         *repository.TagRepo
	InteractionRepo *repository.InteractionRepo
}

func InitContainer(db *gorm.DB, logger *zap.Logger, jwtCfg *config.JWTConfig) *Container {
	// ===== Repository =====
	userRepo := repository.NewUserRepo(db)
	friendRepo := repository.NewFriendRepo(db)
	groupRepo := repository.NewGroupRepo(db)
	tagRepo := repository.NewTagRepo(db)
	interactionRepo := repository.NewInteractionRepo(db)
	// ===== Service =====
	userService := service.NewUserService(userRepo, jwtCfg)
	friendService := service.NewFriendService(friendRepo, logger)
	groupService := service.NewGroupService(groupRepo)
	tagService := service.NewTagService(tagRepo)
	interactionService := service.NewInteractionService(interactionRepo, friendRepo, logger)
	return &Container{
		UserService:        userService,
		FriendService:      friendService,
		GroupService:       groupService,
		TagService:         tagService,
		InteractionService: interactionService,
		UserRepo:           userRepo,
		FriendRepo:         friendRepo,
		GroupRepo:          groupRepo,
		TagRepo:            tagRepo,
		InteractionRepo:    interactionRepo,
	}
}
