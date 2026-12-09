package repository

import (
	"book/internal/model"
	"context"

	"gorm.io/gorm"
)

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

// GetByUsername 按用户名查询（注册查重 / 登录使用）
//
// ctx：请求上下文，从 handler/service 一路传下来。
// 作用：取消/超时/链路信息能传到这次 DB 操作——例如客户端断开或超时后，查库也可以停，避免白忙。
// WithContext(ctx)：把 ctx 绑到本次 GORM 查询上；不用全局 r.db 裸查，才能响应取消。
// 出问题就取消相应
func (r *UserRepo) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
func (r *UserRepo) GetByID(ctx context.Context, id uint) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Create 创建用户
func (r *UserRepo) Create(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// 注销用户
func (r *UserRepo) Delete(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Delete(user).Error
}

// 改
// WithContext(ctx) 绑定请求 context（超时/取消）
// Model(&model.User{}) 指定操作 users 表（这里没查出整行，只告诉 GORM 表）
// Where("id = ?", id) 条件：只更新这个 id
// Updates(updates) 按 map 里的字段批量更新

func (r *UserRepo) Update(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Updates(updates).Error
}

// 查所有 Pluck = 只取某一列，结果塞进切片。
func (r *UserRepo) ListAllUserIDs(ctx context.Context) ([]uint, error) {
	var ids []uint
	err := r.db.WithContext(ctx).Model(&model.User{}).Pluck("id", &ids).Error
	return ids, err
}
