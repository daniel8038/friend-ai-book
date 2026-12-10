package repository

import (
	"book/internal/model"
	"context"

	"gorm.io/gorm"
)

type FriendRepo struct {
	db *gorm.DB
}

func NewFriendRepo(db *gorm.DB) *FriendRepo {
	return &FriendRepo{db: db}
}

// CreateFriend 创建好友及其平台账号。
// 为什么用事务：好友表与账号表是「一主多从」，必须同成同败——
// 若好友插入成功、账号插入失败，会留下没有账号的半成品数据；事务里任一 error 都会整单回滚。
func (r *FriendRepo) Create(ctx context.Context, friend *model.Friend, accounts []model.Account) error {
	// WithContext：把请求的 ctx 传到 DB，便于超时取消与链路追踪
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 先插好友：主键 ID 由数据库生成，Create 成功后会回写到 friend.ID
		if err := tx.Create(friend).Error; err != nil {
			return err
		}
		// 2. 账号表有 FriendID 外键，创建前必须用刚生成的好友 ID 回填
		//    用 index 遍历是为了直接改切片元素；range 出的副本改了无效
		for i := range accounts {
			accounts[i].FriendID = friend.ID
		}
		// 3. 允许「只建好友、暂无账号」；有账号时再批量 Create（一次插入多行）
		if len(accounts) > 0 {
			if err := tx.Create(&accounts).Error; err != nil {
				return err // 返回 error → 事务回滚，上面的好友插入也会撤销
			}
		}
		return nil // 返回 nil → 提交事务
	})
}

// Delete 同样也是事务  要先处理掉相关accounts的关联 最终处理掉Friend
func (r *FriendRepo) Delete(ctx context.Context, userID uint, friendID uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 先检查FriendId 是否存在并且属于当前用户的
		// 根据数量来  是属于这个用户的 肯定是1 大于0 的  如果不是肯定是 0
		var count int64
		if err := tx.Model(&model.Friend{}).Where(
			"id = ? AND user_id = ?", friendID, userID,
		).Count(&count).Error; err != nil {
			return err
		}
		// 如果是0 证明不存在
		if count == 0 {
			return gorm.ErrRecordNotFound
		}
		// 如果有就执行删除罗辑
		if err := tx.Model(&model.Friend{}).Where("id = ? AND user_id = ?", friendID, userID).Delete(&model.Friend{}).Error; err != nil {
			return err
		}
		// Friend删除 同时要删除关联的accounts 避免垃圾数据
		if err := tx.Where("friend_id = ?", friendID).Delete(&model.Account{}).Error; err != nil {
			return err
		}
		// 多对多中间表：好友↔分组、好友↔标签。中间表往往没有独立 Model，
		// 用 Exec 写完整 SQL 删除关联行，避免留下「指向已删好友」的脏关联。
		// 从 friend_groups 表里，删掉所有 friend_id 等于某个值的行。
		if err := tx.Exec("DELETE FROM friend_groups WHERE friend_id = ?", friendID).Error; err != nil {
			return err
		}
		// 从 friend_tags 表里，删掉所有 friend_id 等于某个值的行。
		if err := tx.Exec("DELETE FROM friend_tags WHERE friend_id = ?", friendID).Error; err != nil {
			return err
		}
		return nil
	})
}

// 更新好友信息
// userId friendId 更新内容
func (r *FriendRepo) Update(ctx context.Context, userID uint, friendID uint, updates map[string]interface{}) error {
	result := r.db.WithContext(ctx).Model(&model.Friend{}).Where("id = ? AND user_id = ?", friendID, userID).Updates(updates)
	// 两种情况 1. sql执行失败报错 2. sql执行成功 但是未命中任何行RowsAffected == 0
	// 在 GORM 里，按条件更新但没命中任何行，通常不算 Error，只是 RowsAffected == 0。
	if result.Error != nil {
		return result.Error
	}
	// 如果影响的行数为0 证明没有找到对应的好友
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// 查询
func (r *FriendRepo) GetByID(ctx context.Context, userID uint, friendID uint) (*model.Friend, error) {
	var friend model.Friend
	//Preload 预加载关联的账号/分组/标签，避免 N+1 查询
	if err := r.db.WithContext(ctx).Preload("Accounts").Preload("Groups").Preload("Tags").Where("id = ? AND user_id = ?", friendID, userID).First(&friend).Error; err != nil {
		return nil, err
	}
	return &friend, nil
}

// 列表分页查询
// 分页查询条件
type FriendQuery struct {
	Keyword     string // 关键词（姓名/备注/手机号模糊匹配）
	GroupID     uint   // 分组筛选
	TagID       uint   // 标签筛选
	Temperature int    // 关系温度筛选（1-5，0 表示不筛选）
	MinFavor    int    // 最低好感度（0 表示不筛选）
	MaxFavor    int    // 最高好感度（0 表示不筛选）
	Sort        string // 排序字段：favorability_desc / favorability_asc / last_interact_asc ...
	// 基础分页参数
	Page     int // 页码（从 1 开始）
	PageSize int // 每页条数 limit
}

// 返回 friend切片数据 和  total err
func (r *FriendRepo) List(ctx context.Context, userId uint, q *FriendQuery) ([]model.Friend, int64, error) {
	// 查List
	query := r.db.WithContext(ctx).Model(&model.Friend{}).Where("id = ?", userId)
	// 筛选条件过滤List
	// 关键词模糊搜索：姓名 / 备注 / 手机号
	if q.Keyword != "" {
		kw := "%" + q.Keyword + "%"
		query = query.Where("name LIKE ? OR remark LIKE ? OR phone LIKE ?", kw, kw, kw)
	}
	// 好感度区间
	if q.MinFavor > 0 {
		query = query.Where("favorability >= ?", q.MinFavor)
	}
	if q.MaxFavor > 0 {
		query = query.Where("favorability <= ?", q.MaxFavor)
	}
	// 温度筛选
	if q.Temperature > 0 {
		query = query.Where("temperature = ?", q.Temperature)
	}
	// 分组筛选：通过中间表反查
	// 分组筛选：好友与分组是多对多，关联在中间表 friend_groups。
	// 子查询先找出「属于该分组」的全部 friend_id，再用 id IN (...) 过滤好友主表。
	if q.GroupID > 0 {
		query = query.Where(
			"id IN (SELECT friend_id FROM friend_groups WHERE group_id = ?)", q.GroupID)
	}
	// 标签筛选：同理，经中间表 friend_tags 反查挂了该标签的好友。
	if q.TagID > 0 {
		query = query.Where(
			"id IN (SELECT friend_id FROM friend_tags WHERE tag_id = ?)", q.TagID)
	}
	// total
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	// 排序
	switch q.Sort {
	case "favorability_desc":
		query = query.Order("favorability DESC")
	case "favorability_asc":
		query = query.Order("favorability ASC")
	case "last_interact_asc":
		query = query.Order("last_interact ASC")
	case "last_interact_desc":
		query = query.Order("last_interact DESC")
	default:
		query = query.Order("id DESC")
	}
	// 分页
	var friends []model.Friend
	// .Offset((q.Page - 1) * q.PageSize).Limit(q.PageSize) 拼接查询条件 Find执行查询
	if err := query.Offset((q.Page - 1) * q.PageSize).Limit(q.PageSize).Find(&friends).Error; err != nil {
		return nil, 0, err
	}
	return friends, total, nil
}
