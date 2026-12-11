package handler

import (
	"errors"

	"book/internal/pkg/errcode"
	"book/internal/pkg/response"
	"book/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 处理User相关的接口来的数据 然后调用service层 让service层去处理业务逻辑 然后返回结果给handler层 然后handler层再返回给前端
// 使用工厂函数 构造模式 实现洋葱式架构 依赖注入 解耦合 这样外层和里层都可以独立开发 互不干扰 也可随意切换 比如换数据库
type UserHandler struct {
	userSvc *service.UserService
}

func NewUserHandler(userSvc *service.UserService) *UserHandler {
	return &UserHandler{userSvc: userSvc}
}

type RegisterReq struct {
	Username string `json:"username" binding:"required,min=3,max=64"`  // 用户名
	Password string `json:"password" binding:"required,min=6,max=128"` // 密码
	Nickname string `json:"nickname" binding:"max=64"`                 // 昵称（可选）
}

// Register 用户注册
// @Summary 用户注册
// @Tags 用户
// @Accept json
// @Produce json
// @Param body body RegisterReq true "注册信息"
// @Success 200 {object} response.Response
// @Router /api/v1/users/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	//处理req 如果解析不出来 直接返回错误请求参数错误
	var req RegisterReq

	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, errcode.InvalidParams, err.Error())
		return
	}
	// 如果正确 应该走到业务层进入service层去处理业务逻辑 然后返回结果给handler层 然后handler层再返回给前端
	// 这里需要给用户返回什么  service层就要返回什么 注册一般返回user信息 和 Jwt
	user, err := h.userSvc.Register(c, &service.RegisterInput{
		Username: req.Username,
		Password: req.Password,
		Nickname: req.Nickname,
	})
	// 如果有错误 要分析错误信息 返回相应的res
	if err != nil {
		response.FailWithMsg(c, errcode.InternalError, err.Error())
		return
	}
	response.OKWithMsg(c, user, "注册成功")
}

type LoginReq struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Password string `json:"password" binding:"required,min=6,max=128"`
}

// Login 用户登录
// @Summary 用户登录
// @Tags 用户
// @Accept json
// @Produce json
// @Param body body LoginReq true "登录信息"
// @Success 200 {object} response.Response
// @Router /api/v1/users/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	// 取出req
	var req LoginReq
	// 序列化req
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, errcode.InvalidParams, err.Error())
		return
	}
	// service
	out, err := h.userSvc.Login(c, req.Username, req.Password)
	if err != nil {

		if err.Error() == "用户不存在" {
			response.FailWithMsg(c, errcode.UserNotFound, err.Error())
			return
		}
		if err.Error() == "用户名或密码错误" {
			response.FailWithMsg(c, errcode.PasswordIncorrect, err.Error())
			return
		}
		response.FailWithMsg(c, errcode.InternalError, err.Error())
		return
	}
	// 返回res jwt auth数据
	response.OKWithMsg(c, out, "登录成功")
}

// GetProfile 获取个人信息
// @Summary 获取个人信息
// @Tags 用户
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Success 200 {object} response.Response
// @Router /api/v1/users/profile [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := c.GetUint("user_id")
	user, err := h.userSvc.GetProfile(c, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Fail(c, errcode.UserNotFound)
			return
		}
		response.FailWithMsg(c, errcode.InternalError, err.Error())
		return
	}
	response.OK(c, user)
}

// UpdateProfileReq 修改个人信息请求
type UpdateProfileReq struct {
	Nickname string `json:"nickname" binding:"max=64"`
	Avatar   string `json:"avatar" binding:"max=255"`
	Bio      string `json:"bio" binding:"max=255"`
}

// UpdateProfile 修改个人信息
// @Summary 修改个人信息
// @Tags 用户
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param body body UpdateProfileReq true "个人信息"
// @Success 200 {object} response.Response
// @Router /api/v1/users/profile [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	var req UpdateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, errcode.InvalidParams, err.Error())
		return
	}
	userID := c.GetUint("user_id")
	if err := h.userSvc.UpdateProfile(c, userID, req.Nickname, req.Avatar, req.Bio); err != nil {
		response.FailWithMsg(c, errcode.InternalError, err.Error())
		return
	}
	response.OKWithMsg(c, nil, "更新成功")
}

// ChangePasswordReq 修改密码请求
type ChangePasswordReq struct {
	OldPassword string `json:"old_password" binding:"required"`                 // 旧密码
	NewPassword string `json:"new_password" binding:"required,min=6,max=128"` // 新密码
}

// ChangePassword 修改密码
// @Summary 修改密码
// @Tags 用户
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param body body ChangePasswordReq true "密码信息"
// @Success 200 {object} response.Response
// @Router /api/v1/users/password [put]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	var req ChangePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, errcode.InvalidParams, err.Error())
		return
	}
	userID := c.GetUint("user_id")
	if err := h.userSvc.ChangePassword(c, userID, req.OldPassword, req.NewPassword); err != nil {
		response.FailWithMsg(c, errcode.InternalError, err.Error())
		return
	}
	response.OKWithMsg(c, nil, "密码修改成功")
}
