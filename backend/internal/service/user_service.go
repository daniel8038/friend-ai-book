package service

import (
	"book/internal/config"
	"book/internal/model"
	"book/internal/pkg/utils"
	"book/internal/repository"
	"errors"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// 接受数据库依赖注入
type UserService struct {
	userRepo *repository.UserRepo
	jwtCfg   *config.JWTConfig
}

func NewUserService(userRepo *repository.UserRepo, jwtCfg *config.JWTConfig) *UserService {
	return &UserService{userRepo: userRepo, jwtCfg: jwtCfg}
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

// LoginOutput 登录返回
type LoginOutput struct {
	Token     string `json:"token"`      // JWT
	ExpiresAt int64  `json:"expires_at"` // 过期时间戳（秒）
}

func (us *UserService) Login(c *gin.Context, username string, password string) (*LoginOutput, error) {
	// 判断输入有没有问题
	if len(username) < 3 || len(password) < 6 {
		return nil, errors.New("用户名至少3位，密码至少6位")
	}
	// 判断是不是已经注册的用户Login
	user, err := us.userRepo.GetByUsername(c, username)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, err
	}
	// 如果有用户 要判断密码对不对
	// bcrypt 校验（密码错误统一提示，避免向攻击者泄露"用户存在"）
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 密码正确的话 生成jwt token
	token, expiresAt, err := utils.GenerateToken(
		us.jwtCfg.Secret, us.jwtCfg.Issuer, user.ID, user.Username, us.jwtCfg.ExpireHours)
	if err != nil {
		return nil, err
	}
	return &LoginOutput{Token: token, ExpiresAt: expiresAt}, nil
}

// GetProfile 查询个人信息
func (us *UserService) GetProfile(c *gin.Context, userID uint) (*model.User, error) {
	return us.userRepo.GetByID(c, userID)
}

// UpdateProfile 修改个人信息（昵称/头像/简介）
func (us *UserService) UpdateProfile(c *gin.Context, userID uint, nickname, avatar, bio string) error {
	updates := map[string]interface{}{}
	if nickname != "" {
		updates["nickname"] = nickname
	}
	if avatar != "" {
		updates["avatar"] = avatar
	}
	if bio != "" {
		updates["bio"] = bio
	}
	if len(updates) == 0 {
		return nil // 无可更新字段，直接成功
	}
	return us.userRepo.Update(c, userID, updates)
}

// ChangePassword 修改密码：校验旧密码 → 加密新密码 → 更新
func (us *UserService) ChangePassword(c *gin.Context, userID uint, oldPassword, newPassword string) error {
	if len(newPassword) < 6 {
		return errors.New("新密码至少6位")
	}
	if oldPassword == newPassword {
		return errors.New("新密码不能与旧密码相同")
	}
	user, err := us.userRepo.GetByID(c, userID)
	if err != nil {
		return err
	}
	if !utils.CheckPassword(oldPassword, user.Password) {
		return errors.New("旧密码错误")
	}
	hashed, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}
	return us.userRepo.Update(c, userID, map[string]interface{}{"password": hashed})
}
