package initialize

import (
	"book/internal/config"
	"book/internal/repository"
	"book/internal/service"

	"github.com/redis/go-redis/v9"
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
	StatsService       *service.StatsService
	ReminderService    *service.ReminderService
	// Repo 层
	UserRepo        *repository.UserRepo
	FriendRepo      *repository.FriendRepo
	GroupRepo       *repository.GroupRepo
	TagRepo         *repository.TagRepo
	InteractionRepo *repository.InteractionRepo
	ChatRepo        *repository.ChatRepo
}

func InitContainer(db *gorm.DB, rdb *redis.Client, logger *zap.Logger, jwtCfg *config.JWTConfig) *Container {
	// ===== Repository =====
	userRepo := repository.NewUserRepo(db)
	friendRepo := repository.NewFriendRepo(db)
	groupRepo := repository.NewGroupRepo(db)
	tagRepo := repository.NewTagRepo(db)
	interactionRepo := repository.NewInteractionRepo(db)
	chatRepo := repository.NewChatRepo(db)
	reminderRepo := repository.NewReminderRepo(db)
	// ===== Service =====
	userService := service.NewUserService(userRepo, jwtCfg)
	friendService := service.NewFriendService(friendRepo, logger)
	groupService := service.NewGroupService(groupRepo)
	tagService := service.NewTagService(tagRepo)
	interactionService := service.NewInteractionService(interactionRepo, friendRepo, logger)
	statsService := service.NewStatsService(friendRepo, interactionRepo, rdb)
	reminderService := service.NewReminderService(reminderRepo, friendRepo, rdb, logger)
	//

	return &Container{
		UserService:        userService,
		FriendService:      friendService,
		GroupService:       groupService,
		TagService:         tagService,
		InteractionService: interactionService,
		ReminderService:    reminderService,
		StatsService:       statsService,
		UserRepo:           userRepo,
		FriendRepo:         friendRepo,
		GroupRepo:          groupRepo,
		TagRepo:            tagRepo,
		InteractionRepo:    interactionRepo,
		ChatRepo:           chatRepo,
	}
}
