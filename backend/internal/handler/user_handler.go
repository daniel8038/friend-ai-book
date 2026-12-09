package handler

import (
	"book/internal/pkg/errcode"
	"book/internal/pkg/response"
	"book/internal/service"

	"github.com/gin-gonic/gin"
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
	response.OkWithMsg(c, user, "注册成功")
}

type LoginReq struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Password string `json:"password" binding:"required,min=6,max=128"`
}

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
	response.OkWithMsg(c, out, "登录成功")
}
