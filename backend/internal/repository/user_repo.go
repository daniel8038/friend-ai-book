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
func (r *UserRepo) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Create 创建用户
func (r *UserRepo) Create(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}