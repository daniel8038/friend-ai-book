package repository

import (
	"book/internal/model"
	"context"

	"gorm.io/gorm"
)

type InteractionRepo struct {
	db *gorm.DB
}

func NewInteractionRepo(db *gorm.DB) *InteractionRepo {
	return &InteractionRepo{db: db}
}
func (r *InteractionRepo) DB() *gorm.DB {
	return r.db
}

// 增加互动记录
func (r *InteractionRepo) Create(ctx context.Context, interaction *model.Interaction) error {
	return r.db.WithContext(ctx).Create(interaction).Error
}

// 更新互动记录
func (r *InteractionRepo) Update(ctx context.Context, userID uint, interactionID uint, updates map[string]interface{}) error {

	result := r.db.WithContext(ctx).Model(&model.Interaction{}).Where("user_id = ? AND id = ?", userID, interactionID).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// 删除互动记录
func (r *InteractionRepo) Delete(ctx context.Context, userID uint, interactionID uint) error {
	result := r.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, interactionID).Delete(&model.Interaction{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// 列表查询 可以按照好友筛选
func (r *InteractionRepo) List(ctx context.Context, userId uint, friendId uint, page int, paseSize int) ([]model.Interaction, int64, error) {
	query := r.db.Model(&model.Interaction{}).Where("user_id = ?", userId)
	if friendId > 0 {
		query = query.Where("friend_id = ?", friendId)
	}
	// total
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	// list
	var list []model.Interaction

	err := query.Order("interact_at DESC").Offset((page - 1) * paseSize).Limit(paseSize).Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// 查找好友的全部互动记录

func (r *InteractionRepo) ListByFriendID(ctx context.Context, userId uint, friendId uint) ([]model.Interaction, error) {
	var list []model.Interaction
	err := r.db.WithContext(ctx).Where("user_id = ? AND friend_id = ?", userId, friendId).Order("interact_at DESC").Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}
