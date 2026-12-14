package service

import (
	"book/internal/model"
	"book/internal/repository"
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type FriendService struct {
	friendRepo *repository.FriendRepo
	logger     *zap.Logger
}

// NewFriendService 创建好友 Service（注入 repo + logger）
func NewFriendService(friendRepo *repository.FriendRepo, logger *zap.Logger) *FriendService {
	return &FriendService{friendRepo: friendRepo, logger: logger}
}

// 创建好友 入参结构体

// AccountParam 平台账号入参
type AccountParam struct {
	Platform string `json:"platform"` // wechat/qq/douyin/xhs/bilibili/phone/email/custom
	Account  string `json:"account"`  // 账号
	Remark   string `json:"remark"`   // 备注
}

type CreateFriendParams struct {
	Name         string
	Remark       string
	Gender       int8
	Birthday     *time.Time
	Phone        string
	Email        string
	Location     string
	Occupation   string
	Bio          string
	MeetScene    string
	Favorability int // 0-100，默认 50
	MBTI         string
	Accounts     []AccountParam // 多平台账号
	GroupIDs     []uint         // 分组 ID 列表
	TagIDs       []uint         // 标签 ID 列表
	UserID       uint           // 归属用户（数据隔离）
}

// 结构方法
func (s *FriendService) Create(ctx context.Context, p *CreateFriendParams) (*model.Friend, error) {
	// 先检查参数 安全边界
	if p.Name == "" {
		return nil, errors.New("好友姓名不能为空")
	}
	// 好感度默认值与越界处理
	if p.Favorability == 0 {
		p.Favorability = 50
	}
	if p.Favorability < 0 || p.Favorability > 100 {
		return nil, errors.New("好感度必须在 0-100 之间")
	}
	// 数据组装
	friend := &model.Friend{
		UserID:       p.UserID,
		Name:         p.Name,
		Remark:       p.Remark,
		Gender:       model.Gender(p.Gender),
		Birthday:     p.Birthday,
		Phone:        p.Phone,
		Email:        p.Email,
		Location:     p.Location,
		Occupation:   p.Occupation,
		Bio:          p.Bio,
		MeetScene:    p.MeetScene,
		Favorability: p.Favorability,
		Temperature:  FavorToTemperature(p.Favorability), // 联动计算温度
		MBTI:         p.MBTI,
	}
	// 组装平台账号
	//  创建切片
	accounts := make([]model.Account, 0, len(p.Accounts))
	for _, v := range p.Accounts {
		// 如果数据为空字符串 就下一条
		if v.Platform == "" || v.Account == "" {
			continue
		}
		accounts = append(accounts, model.Account{
			Platform: v.Platform,
			Account:  v.Account,
			Remark:   v.Remark,
		})
	}
	if err := s.friendRepo.Create(ctx, friend, accounts); err != nil {
		return nil, err
	}

	// 写入分组/标签关联
	if len(p.GroupIDs) > 0 {
		if err := s.friendRepo.UpdateGroups(ctx, p.UserID, friend.ID, p.GroupIDs); err != nil {
			s.logger.Warn("写入分组关联失败", zap.Uint("friend_id", friend.ID), zap.Error(err))
		}
	}
	if len(p.TagIDs) > 0 {
		if err := s.friendRepo.UpdateTags(ctx, p.UserID, friend.ID, p.TagIDs); err != nil {
			s.logger.Warn("写入标签关联失败", zap.Uint("friend_id", friend.ID), zap.Error(err))
		}
	}
	return friend, nil
}

// GetByID 查询好友详情（含账号/分组/标签）
// GetByID 查单个好友详情；交给 Repo（含 user_id 归属条件 + Preload 关联）
func (s *FriendService) GetByID(ctx context.Context, userID, friendID uint) (*model.Friend, error) {
	return s.friendRepo.GetByID(ctx, userID, friendID)
}

// FriendListResult 好友列表结果（含分页信息，供 Handler / AI 工具复用）
type FriendListResult struct {
	List     []model.Friend `json:"list"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

// ToSummary 生成列表摘要（供 AI 工具返回，控制 token 量）
func (r *FriendListResult) ToSummary() string {
	s := fmt.Sprintf("共 %d 位好友（第 %d/%d 页）：\n", r.Total, r.Page, (r.Total+int64(r.PageSize)-1)/int64(r.PageSize))
	for i := range r.List {
		s += strconv.Itoa(i+1) + ". " + r.List[i].ToSummary() + "\n"
	}
	return s
}

// List 分页查询好友列表
func (s *FriendService) List(ctx context.Context, userID uint, q *repository.FriendQuery) (*FriendListResult, error) {
	// 分页参数兜底
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 10
	}
	if q.PageSize > 100 {
		q.PageSize = 100 // 防止一次拉全表
	}

	list, total, err := s.friendRepo.List(ctx, userID, q)
	if err != nil {
		return nil, err
	}
	return &FriendListResult{List: list, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

// Search 按关键词搜索好友（关键词必填）
func (s *FriendService) Search(ctx context.Context, userID uint, keyword string, page, pageSize int) (*FriendListResult, error) {
	if keyword == "" {
		return nil, errors.New("搜索关键词不能为空")
	}
	return s.List(ctx, userID, &repository.FriendQuery{Keyword: keyword, Page: page, PageSize: pageSize})
}

// UpdateFriendParams 更新好友入参（部分更新：只改传了的字段）
//
// 本质还是空指针的值是nil 而 基本类型的值是默认值
// 为啥字段用 *string，不用普通 string？
// Go 没有 JS 的 undefined。JSON 反序列化时：
//   - 用户没传某个字段（JSON 里根本没有这个键）→ 指针是 nil → 表示「别更新」
//   - 用户传了 a: ""                     → 指针非 nil，值是 "" → 表示「传了，改成空」
//   - 用户传了 a: "张三"                  → 指针非 nil，值是 "张三" → 表示「传了，改成这个」
//
// 如果不用指针、用普通 string：没传和传 "" 都会变成 ""，分不清，容易把没改的字段误更新成空。
// 所以用指针模拟「没传 / 传了空 / 传了有内容」这三种情况；下面 Update 里 if xxx != nil 才写入 updates。
type UpdateFriendParams struct {
	Name       *string
	Remark     *string
	Phone      *string
	Email      *string
	Location   *string
	Occupation *string
	Bio        *string
	MBTI       *string
	GroupIDs   []uint
	TagIDs     []uint
}

// Update 更新好友基础信息（零值不更新）Update
func (s *FriendService) Update(ctx context.Context, userID, friendID uint, p *UpdateFriendParams) error {
	updates := map[string]interface{}{}
	if p.Name != nil && *p.Name != "" {
		updates["name"] = *p.Name
	}
	if p.Remark != nil {
		updates["remark"] = *p.Remark
	}
	if p.Phone != nil {
		updates["phone"] = *p.Phone
	}
	if p.Email != nil {
		updates["email"] = *p.Email
	}
	if p.Location != nil {
		updates["location"] = *p.Location
	}
	if p.Occupation != nil {
		updates["occupation"] = *p.Occupation
	}
	if p.Bio != nil {
		updates["bio"] = *p.Bio
	}
	if p.MBTI != nil {
		updates["mbti"] = *p.MBTI
	}

	if len(updates) > 0 {
		if err := s.friendRepo.Update(ctx, userID, friendID, updates); err != nil {
			return err
		}
	}
	if p.GroupIDs != nil {
		if err := s.friendRepo.UpdateGroups(ctx, userID, friendID, p.GroupIDs); err != nil {
			return err
		}
	}
	if p.TagIDs != nil {
		if err := s.friendRepo.UpdateTags(ctx, userID, friendID, p.TagIDs); err != nil {
			return err
		}
	}
	return nil
}

// FavorToTemperature 好感度 → 关系温度映射（导出供测试与 AI 模块复用）
//
//	>=90 夯 | 75-89 热 | 60-74 温 | 40-59 凉 | <40 拉
func FavorToTemperature(favor int) model.Temperature {
	switch {
	case favor >= 90:
		return model.TempHot
	case favor >= 75:
		return model.TempWarm
	case favor >= 60:
		return model.TempMild
	case favor >= 40:
		return model.TempCool
	default:
		return model.TempCold
	}
}

// Delete 删除好友（级联清理关联数据）
func (s *FriendService) Delete(ctx context.Context, userID, friendID uint) error {
	err := s.friendRepo.Delete(ctx, userID, friendID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("好友不存在")
	}
	return err
}

// AdjustFavorability 调整好感度，并联动更新关系温度（绝对值 0-100）
func (s *FriendService) AdjustFavorability(ctx context.Context, userID, friendID uint, favorability int) error {
	if favorability < 0 || favorability > 100 {
		return errors.New("好感度必须在 0-100 之间")
	}
	err := s.friendRepo.Update(ctx, userID, friendID, map[string]interface{}{
		"favorability": favorability,
		"temperature":  FavorToTemperature(favorability),
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("好友不存在")
	}
	return err
}

// RefreshTemperature 按最近互动时间刷新某用户全部好友的关系温度。
// 规则（与好感度映射相互独立，纯按互动间隔）：
//
//	<=7天 夯 | <=30天 热 | <=90天 温 | <=180天 凉 | >180天 拉
//
// 从未互动的好友跳过不处理。
func (s *FriendService) RefreshTemperature(ctx context.Context, userID uint) error {
	friends, err := s.friendRepo.ListAll(ctx, userID)
	if err != nil {
		return err
	}

	now := time.Now()
	for i := range friends {
		f := &friends[i]
		if f.LastInteract == nil {
			continue // 从未互动，跳过
		}
		days := int(now.Sub(*f.LastInteract).Hours() / 24)

		var temp model.Temperature
		switch {
		case days <= 7:
			temp = model.TempHot
		case days <= 30:
			temp = model.TempWarm
		case days <= 90:
			temp = model.TempMild
		case days <= 180:
			temp = model.TempCool
		default:
			temp = model.TempCold
		}

		// 温度没变化就不写库，减少无效 UPDATE
		if temp == f.Temperature {
			continue
		}
		if err := s.friendRepo.Update(ctx, userID, f.ID, map[string]interface{}{
			"temperature": temp,
		}); err != nil {
			s.logger.Error("刷新温度失败", zap.Uint("friend_id", f.ID), zap.Error(err))
		}
	}
	return nil
}

// RefreshAllUsersTemperature 刷新所有用户的关系温度（定时任务调用）
func (s *FriendService) RefreshAllUsersTemperature(ctx context.Context) error {
	userIDs, err := s.friendRepo.ListAllUserIDs(ctx)
	if err != nil {
		return err
	}
	for _, uid := range userIDs {
		if err := s.RefreshTemperature(ctx, uid); err != nil {
			s.logger.Error("刷新用户温度失败", zap.Uint("user_id", uid), zap.Error(err))
			continue
		}
	}
	s.logger.Info("全量温度刷新完成", zap.Int("users", len(userIDs)))
	return nil
}

// ListColdFriends 查询「关系变凉」好友（凉/拉），分页
func (s *FriendService) ListColdFriends(ctx context.Context, userID uint, page, pageSize int) (*FriendListResult, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	list, total, err := s.friendRepo.ListColdFriends(ctx, userID, page, pageSize)
	if err != nil {
		return nil, err
	}
	return &FriendListResult{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// ListAccounts 查询某好友的平台账号列表
func (s *FriendService) ListAccounts(ctx context.Context, userID, friendID uint) ([]model.Account, error) {
	accounts, err := s.friendRepo.ListAccounts(ctx, userID, friendID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("好友不存在")
	}
	return accounts, err
}

// AddAccount 给好友添加一个平台账号
func (s *FriendService) AddAccount(ctx context.Context, userID, friendID uint, platform, account, remark string) error {
	if platform == "" || account == "" {
		return errors.New("平台和账号不能为空")
	}
	err := s.friendRepo.AddAccount(ctx, userID, &model.Account{
		FriendID: friendID,
		Platform: platform,
		Account:  account,
		Remark:   remark,
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("好友不存在")
	}
	return err
}

// DeleteAccount 删除好友的一个平台账号（按账号 id，内部校验归属）
func (s *FriendService) DeleteAccount(ctx context.Context, userID, accountID uint) error {
	err := s.friendRepo.DeleteAccount(ctx, userID, accountID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("账号不存在")
	}
	return err
}
