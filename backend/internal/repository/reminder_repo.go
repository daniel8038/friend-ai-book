package repository

import (
	"book/internal/model"
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

type ReminderRepo struct {
	db *gorm.DB
}

func NewReminderRepo(db *gorm.DB) *ReminderRepo {
	return &ReminderRepo{db: db}
}

// Upsert  按好友+类型去重的写入：
func (r *ReminderRepo) Upsert(ctx context.Context, reminder *model.Reminder) error {
	// 我要判断这个是不是已经存在了  如果存在的话 就是重新插入进行替换 如果不存在就是新建立
	var existing model.Reminder
	// 这里示例项目没有加userid 而是在service给处理了  但是个人觉得这里repo既然是独立层 那这里就应该在repo层面进行一个userid friend id type一起过滤 而不是依靠上层service
	err := r.db.WithContext(ctx).Where("friend_id = ? AND user_id = ? AND type = ?", reminder.FriendId, reminder.UserId, reminder.Type).First(&existing).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return r.db.WithContext(ctx).Create(reminder).Error
		}
		return err
	}

	return r.db.WithContext(ctx).Model(&existing).Updates(map[string]any{
		"date":            reminder.Date,
		"days_in_advance": reminder.DaysInAdvance,
		"title":           reminder.Title,
		"user_id":         reminder.UserId,
	}).Error
}

// 查询在一定日期范围内的用户的提醒

func (r *ReminderRepo) GetByDateRange(ctx context.Context, userID uint, start, end time.Time) ([]model.Reminder, error) {
	var reminders []model.Reminder

	err := r.db.WithContext(ctx).Where("user_id = ? AND date BETWEEN ? AND ?", userID, start.Format("2006-01-02"), end.Format("2006-01-02")).Order("date ASC").Find(&reminders).Error

	return reminders, err

}
