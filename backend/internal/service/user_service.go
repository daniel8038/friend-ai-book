package service

import (
	"book/internal/model"
	"book/internal/pkg/utils"
	"book/internal/repository"
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 接受数据库依赖注入
type UserService struct {
	userRepo *repository.UserRepo
}

func NewUserService(userRepo *repository.UserRepo) *UserService {
	return &UserService{userRepo: userRepo}
}

// 注册入参
type RegisterInput struct {
	Username string `json:"username" binding:"required,min=3,max=64"`  // 用户名
	Password string `json:"password" binding:"required,min=6,max=128"` // 密码
	Nickname string `json:"nickname" binding:"max=64"`                 // 昵称（可选）
}

func (us *UserService) Register(c *gin.Context, in *RegisterInput) (any, error) {
	// 判断输入有没有问题
	if len(in.Username) < 3 || len(in.Password) < 6 {
		return nil, errors.New("用户名至少3位，密码至少6位")
	}
	// 判断用户名是不是已经存在 也就是用户名是不是已经注册过了 被占用了
	// 1. 用户名查重
	if _, err := us.userRepo.GetByUsername(c, in.Username); err == nil {
		return nil, errors.New("用户名已存在")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// 2. 密码加密（绝不存明文）
	hashed, err := utils.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	// 3. 落库
	user := &model.User{
		Username: in.Username,
		Password: hashed,
		Nickname: in.Nickname,
	}
	if user.Nickname == "" {
		user.Nickname = in.Username
	}
	if err := us.userRepo.Create(c, user); err != nil {
		return nil, err
	}
	return user, nil
}
