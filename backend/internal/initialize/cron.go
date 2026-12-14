package initialize

import (
	"book/internal/repository"
	"book/internal/service"
	"context"
	"time"

	"go.uber.org/zap"
)

func StartCronJobs(userRepo *repository.UserRepo,
	friendSvc *service.FriendService,
	reminderSvc *service.ReminderService,
	logger *zap.Logger) {
	go runCronJobs(userRepo, friendSvc, reminderSvc, logger)
	logger.Info("定时任务已启动：每天凌晨 1 点刷新关系温度 + 生成生日提醒")
}
func runCronJobs(userRepo *repository.UserRepo,
	friendSvc *service.FriendService,
	reminderSvc *service.ReminderService,
	logger *zap.Logger) {
	// 创建timer 等待到下次凌晨1点 之后没24h执行一次
	timer := time.NewTimer(nextOneAM())
	defer timer.Stop()
	// timer.C 是 *time.Timer 上的一个 channel：到点了就会往里面塞一个时间值
	for range timer.C {
		timer.Reset(24 * time.Hour)
		func() {
			defer func() {
				if r := recover(); r != nil {
					logger.Error("定时任务 panic", zap.Any("error", r))
				}
			}()

			ctx := context.Background()

			// 任务 1：刷新全体用户好友的关系温度
			if err := friendSvc.RefreshAllUsersTemperature(ctx); err != nil {
				logger.Error("定时任务：刷新关系温度失败", zap.Error(err))
			} else {
				logger.Info("定时任务：关系温度刷新完成")
			}

			// 任务 2：为全体用户生成生日提醒
			if err := reminderSvc.GenerateAllReminders(ctx); err != nil {
				logger.Error("定时任务：生成提醒失败", zap.Error(err))
			} else {
				logger.Info("定时任务：提醒生成完成")
			}
		}()
	}
}

// nextOneAM 计算距离下一个凌晨 1 点的时长
func nextOneAM() time.Duration {
	now := time.Now()
	// time.Date 按年月日时分秒拼出一个时间点
	next := time.Date(now.Year(), now.Month(), now.Day(), 1, 0, 0, 0, now.Location())
	// 今天 1 点已过，则定到明天
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next.Sub(now)
}
