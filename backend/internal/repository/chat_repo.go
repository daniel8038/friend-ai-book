package repository

import (
	"book/internal/model"
	"context"
	"slices"

	"gorm.io/gorm"
)

type ChatRepo struct {
	db *gorm.DB
}

func NewChatRepo(db *gorm.DB) *ChatRepo {
	return &ChatRepo{db: db}
}

// 记录对话历史
func (r *ChatRepo) CreateBatch(ctx context.Context, msg []*model.ChatMessage) error {
	if len(msg) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(msg).Error
}

// 查询最近 limit 条对话（按时间正序返回，便于前端直接渲染）
func (r *ChatRepo) LIstRecent(ctx context.Context, userId uint, limit int) ([]model.ChatMessage, error) {

	var msgs []model.ChatMessage

	err := r.db.WithContext(ctx).Where("user_id = ?", userId).Order("id DESC").Limit(limit).Find(&msgs).Error
	if err != nil {
		return nil, err
	}

	// 反转为时间正序（Reverse 原地修改，无返回值）
	slices.Reverse(msgs)
	return msgs, nil
}

func (r *ChatRepo) Clear(ctx context.Context, userId uint) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userId).Delete(&model.ChatMessage{}).Error
}
