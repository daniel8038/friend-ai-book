package handler

import (
	"book/internal/pkg/errcode"
	"book/internal/pkg/response"
	"book/internal/repository"
	"book/internal/service"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// FriendHandler 好友相关接口
type FriendHandler struct {
	friendSvc *service.FriendService
}

// NewFriendHandler 创建好友 Handler
func NewFriendHandler(friendSvc *service.FriendService) *FriendHandler {
	return &FriendHandler{friendSvc: friendSvc}
}

// CreateFriendReq 创建好友请求
type CreateFriendReq struct {
	Name         string                 `json:"name" binding:"required,min=1,max=64"`             // 姓名
	Remark       string                 `json:"remark" binding:"max=64"`                          // 备注
	Gender       int8                   `json:"gender" binding:"oneof=0 1 2"`                     // 性别
	Birthday     string                 `json:"birthday" binding:"omitempty,datetime=2006-01-02"` // 生日
	Phone        string                 `json:"phone" binding:"omitempty,max=20"`                 // 手机号（宽松校验：兼容 138xxx / +86138xxx 两种写法）
	Email        string                 `json:"email" binding:"omitempty,email"`                  // 邮箱
	Location     string                 `json:"location" binding:"max=64"`                        // 城市
	Occupation   string                 `json:"occupation" binding:"max=64"`                      // 职业
	Bio          string                 `json:"bio" binding:"max=255"`                            // 简介
	MeetScene    string                 `json:"meet_scene" binding:"max=128"`                     // 认识场景
	Favorability int                    `json:"favorability" binding:"gte=0,lte=100"`             // 好感度
	MBTI         string                 `json:"mbti" binding:"omitempty,len=4"`                   // MBTI
	Accounts     []service.AccountParam `json:"accounts"`                                         // 平台账号
	GroupIDs     []uint                 `json:"group_ids" binding:"omitempty,dive,required"`      // 分组
	TagIDs       []uint                 `json:"tag_ids" binding:"omitempty,dive,required"`        // 标签
}

// Create 创建好友
// @Summary 创建好友
// @Tags 好友管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param body body CreateFriendReq true "好友信息"
// @Success 200 {object} response.Response
// @Router /api/v1/friends [post]
func (h *FriendHandler) Create(c *gin.Context) {
	// 取出req
	var req CreateFriendReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, errcode.InvalidParams, err.Error())
		return
	}
	userID := c.GetUint("user_id")

	// DTO → Service 参数
	p := &service.CreateFriendParams{
		Name:         req.Name,
		Remark:       req.Remark,
		Gender:       req.Gender,
		Phone:        req.Phone,
		Email:        req.Email,
		Location:     req.Location,
		Occupation:   req.Occupation,
		Bio:          req.Bio,
		MeetScene:    req.MeetScene,
		Favorability: req.Favorability,
		MBTI:         req.MBTI,
		Accounts:     req.Accounts,
		GroupIDs:     req.GroupIDs,
		TagIDs:       req.TagIDs,
		UserID:       userID,
	}
	// 生日字符串转 *time.Time
	if req.Birthday != "" {
		if t, err := time.Parse("2006-01-02", req.Birthday); err == nil {
			p.Birthday = &t
		}
	}

	friend, err := h.friendSvc.Create(c, p)
	if err != nil {
		response.FailWithMsg(c, errcode.InternalError, err.Error())
		return
	}
	response.OKWithMsg(c, friend, "创建成功")
}

// GetByID 按路径里的好友 id 查详情（必须是当前登录用户自己的好友）
// @Summary 查询好友详情
// @Tags 好友管理
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param id path int true "好友ID"
// @Success 200 {object} response.Response
// @Router /api/v1/friends/{id} [get]
func (h *FriendHandler) GetByID(c *gin.Context) {
	// c.Param("id")：从路由 /friends/:id 取出路径参数，得到字符串
	// strconv.ParseUint(s, 10, 64)：把字符串按 10 进制解析成无符号整数；解析失败说明 id 不合法
	friendID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		// response.Fail：按错误码返回失败 JSON（这里用参数错误）
		response.Fail(c, errcode.InvalidParams)
		return
	}
	// c.GetUint("user_id")：从 Gin 上下文取值（JWT 中间件验过 token 后 c.Set 进去的）
	// 不是前端传的，是后端鉴权后注入的当前用户 id 按 uint 类型取出来
	userID := c.GetUint("user_id")

	// friendSvc.GetByID：进 Service → Repo，按 userID + friendID 查库（带归属校验）
	// 第二个参数传 c：当作 context，方便超时取消往下传
	friend, err := h.friendSvc.GetByID(c, userID, uint(friendID))
	if err != nil {
		// 查不到或不属于当前用户 → 业务上当好友不存在
		response.Fail(c, errcode.FriendNotFound)
		return
	}
	// response.OK：成功，把 friend 放进统一响应的 data 里返回
	response.OK(c, friend)
}
// List 好友列表（分页 + 多条件筛选）
// @Summary 好友列表
// @Tags 好友管理
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页条数" default(10)
// @Param keyword query string false "关键词（姓名/备注/手机号）"
// @Param group_id query int false "分组ID"
// @Param tag_id query int false "标签ID"
// @Param temperature query int false "关系温度 1夯 2热 3温 4凉 5拉"
// @Param min_favor query int false "最低好感度"
// @Param max_favor query int false "最高好感度"
// @Param sort query string false "排序"
// @Success 200 {object} response.Response
// @Router /api/v1/friends [get]
func (h *FriendHandler) List(c *gin.Context) {
	userID := c.GetUint("user_id")

	// 分页参数（默认 1 / 10）
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	q := &repository.FriendQuery{
		Keyword:     c.Query("keyword"),
		Page:        page,
		PageSize:    pageSize,
		Sort:        c.Query("sort"),
		Temperature: queryInt(c, "temperature"),
		MinFavor:    queryInt(c, "min_favor"),
		MaxFavor:    queryInt(c, "max_favor"),
	}
	if v := queryInt(c, "group_id"); v > 0 {
		q.GroupID = uint(v)
	}
	if v := queryInt(c, "tag_id"); v > 0 {
		q.TagID = uint(v)
	}

	result, err := h.friendSvc.List(c, userID, q)
	if err != nil {
		response.FailWithMsg(c, errcode.InternalError, err.Error())
		return
	}
	response.OK(c, result)
}

// queryInt 从 query 中读取 int 参数（非法值返回 0）
func queryInt(c *gin.Context, key string) int {
	v, err := strconv.Atoi(c.Query(key))
	if err != nil {
		return 0
	}
	return v
}
// Search 搜索好友
// @Summary 搜索好友
// @Tags 好友管理
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param keyword query string true "关键词"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页条数" default(10)
// @Success 200 {object} response.Response
// @Router /api/v1/friends/search [get]
func (h *FriendHandler) Search(c *gin.Context) {
	userID := c.GetUint("user_id")
	keyword := c.Query("keyword")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	result, err := h.friendSvc.Search(c, userID, keyword, page, pageSize)
	if err != nil {
		response.FailWithMsg(c, errcode.InvalidParams, err.Error())
		return
	}
	response.OK(c, result)
}

type UpdateFriendReq struct {
	Name       *string `json:"name" binding:"omitempty,min=1,max=64"`
	Remark     *string `json:"remark" binding:"omitempty,max=64"`
	Phone      *string `json:"phone"`
	Email      *string `json:"email"`
	Location   *string `json:"location"`
	Occupation *string `json:"occupation"`
	Bio        *string `json:"bio"`
	MBTI       *string `json:"mbti" binding:"omitempty,len=4"`
	GroupIDs   []uint  `json:"group_ids"`
	TagIDs     []uint  `json:"tag_ids"`
}

// Update 更新好友
// @Summary 更新好友
// @Tags 好友管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param id path int true "好友ID"
// @Param body body UpdateFriendReq true "更新内容"
// @Success 200 {object} response.Response
// @Router /api/v1/friends/{id} [put]
func (h *FriendHandler) Update(c *gin.Context) {
	friendID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, errcode.InvalidParams)
		return
	}
	var req UpdateFriendReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, errcode.InvalidParams, err.Error())
		return
	}
	userID := c.GetUint("user_id")

	p := &service.UpdateFriendParams{
		Name:       req.Name,
		Remark:     req.Remark,
		Phone:      req.Phone,
		Email:      req.Email,
		Location:   req.Location,
		Occupation: req.Occupation,
		Bio:        req.Bio,
		MBTI:       req.MBTI,
		GroupIDs:   req.GroupIDs,
		TagIDs:     req.TagIDs,
	}
	if err := h.friendSvc.Update(c, userID, uint(friendID), p); err != nil {
		response.FailWithMsg(c, errcode.InternalError, err.Error())
		return
	}
	response.OKWithMsg(c, nil, "更新成功")
}
// Delete 删除好友
// @Summary 删除好友
// @Tags 好友管理
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param id path int true "好友ID"
// @Success 200 {object} response.Response
// @Router /api/v1/friends/{id} [delete]
func (h *FriendHandler) Delete(c *gin.Context) {
	friendID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, errcode.InvalidParams)
		return
	}
	userID := c.GetUint("user_id")

	if err := h.friendSvc.Delete(c, userID, uint(friendID)); err != nil {
		response.Fail(c, errcode.FriendNotFound)
		return
	}
	response.OKWithMsg(c, nil, "删除成功")
}

// AdjustFavorReq 调整好感度
type AdjustFavorReq struct {
	Favorability int `json:"favorability" binding:"required,gte=0,lte=100"`
}

// AdjustFavorability 调整好感度（联动温度）
// @Summary 调整好感度
// @Tags 好友管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param id path int true "好友ID"
// @Param body body AdjustFavorReq true "好感度"
// @Success 200 {object} response.Response
// @Router /api/v1/friends/{id}/favorability [put]
func (h *FriendHandler) AdjustFavorability(c *gin.Context) {
	friendID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, errcode.InvalidParams)
		return
	}
	var req AdjustFavorReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, errcode.InvalidParams, err.Error())
		return
	}
	userID := c.GetUint("user_id")
	if err := h.friendSvc.AdjustFavorability(c, userID, uint(friendID), req.Favorability); err != nil {
		response.FailWithMsg(c, errcode.InternalError, err.Error())
		return
	}
	// 前端 useAdjustFavor 会读 data.favorability / temperature，不能返回 null
	friend, err := h.friendSvc.GetByID(c, userID, uint(friendID))
	if err != nil {
		response.OKWithMsg(c, gin.H{
			"favorability": req.Favorability,
			"temperature":  service.FavorToTemperature(req.Favorability),
			"temp_label":   service.FavorToTemperature(req.Favorability).Label(),
		}, "好感度已调整")
		return
	}
	response.OK(c, gin.H{
		"favorability": friend.Favorability,
		"temperature":  friend.Temperature,
		"temp_label":   friend.Temperature.Label(),
	})
}

// ListCold 关系变凉的好友列表
// @Summary 关系变凉好友列表
// @Tags 好友管理
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页条数" default(10)
// @Success 200 {object} response.Response
// @Router /api/v1/friends/cold [get]
func (h *FriendHandler) ListCold(c *gin.Context) {
	userID := c.GetUint("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	result, err := h.friendSvc.ListColdFriends(c, userID, page, pageSize)
	if err != nil {
		response.FailWithMsg(c, errcode.InternalError, err.Error())
		return
	}
	response.OK(c, result)
}

// AddAccountReq 添加平台账号
type AddAccountReq struct {
	Platform string `json:"platform" binding:"required"`
	Account  string `json:"account" binding:"required"`
	Remark   string `json:"remark"`
}

// AddAccount 给好友加平台账号
// @Summary 添加平台账号
// @Tags 好友管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param id path int true "好友ID"
// @Param body body AddAccountReq true "账号信息"
// @Success 200 {object} response.Response
// @Router /api/v1/friends/{id}/accounts [post]
func (h *FriendHandler) AddAccount(c *gin.Context) {
	friendID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, errcode.InvalidParams)
		return
	}
	var req AddAccountReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, errcode.InvalidParams, err.Error())
		return
	}
	userID := c.GetUint("user_id")
	if err := h.friendSvc.AddAccount(c, userID, uint(friendID), req.Platform, req.Account, req.Remark); err != nil {
		response.FailWithMsg(c, errcode.InternalError, err.Error())
		return
	}
	response.OKWithMsg(c, nil, "添加成功")
}

// ListAccounts 查好友平台账号列表
// @Summary 获取好友平台账号
// @Tags 好友管理
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param id path int true "好友ID"
// @Success 200 {object} response.Response
// @Router /api/v1/friends/{id}/accounts [get]
func (h *FriendHandler) ListAccounts(c *gin.Context) {
	friendID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, errcode.InvalidParams)
		return
	}
	userID := c.GetUint("user_id")
	accounts, err := h.friendSvc.ListAccounts(c, userID, uint(friendID))
	if err != nil {
		response.Fail(c, errcode.FriendNotFound)
		return
	}
	response.OK(c, gin.H{"list": accounts, "count": len(accounts)})
}

// DeleteAccount 删除某个平台账号
// @Summary 删除平台账号
// @Tags 好友管理
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param id path int true "好友ID"
// @Param accountId path int true "账号ID"
// @Success 200 {object} response.Response
// @Router /api/v1/friends/{id}/accounts/{accountId} [delete]
func (h *FriendHandler) DeleteAccount(c *gin.Context) {
	accountID, err := strconv.ParseUint(c.Param("accountId"), 10, 64)
	if err != nil {
		response.Fail(c, errcode.InvalidParams)
		return
	}
	userID := c.GetUint("user_id")
	if err := h.friendSvc.DeleteAccount(c, userID, uint(accountID)); err != nil {
		response.FailWithMsg(c, errcode.InternalError, err.Error())
		return
	}
	response.OKWithMsg(c, nil, "删除成功")
}
