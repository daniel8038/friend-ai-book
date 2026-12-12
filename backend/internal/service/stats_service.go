package service

import (
	"book/internal/model"
	"book/internal/repository"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type StatsService struct {
	friendRepo      *repository.FriendRepo
	interactionRepo *repository.InteractionRepo
	rdb             *redis.Client
}

func NewStatsService(friendRepo *repository.FriendRepo, interactionRepo *repository.InteractionRepo, rdb *redis.Client) *StatsService {
	return &StatsService{friendRepo: friendRepo, interactionRepo: interactionRepo, rdb: rdb}
}

// StatsOverview 统计概览（数据看板 + AI 社交分析共用）
type StatsOverview struct {
	// 好友总数
	Total int64 `json:"total"`
	// 本月新增
	NewThisMonth int64 `json:"new_this_month"`
	// 今日提醒数（本月过生日好友数）
	TodayReminders int64 `json:"today_reminders"` // 今日提醒数（本月过生日好友数）
	// 关系变凉数（凉+拉）
	ColdCount int64 `json:"cold_count"` // 关系变凉数（凉+拉）
	// 平均好感度
	AvgFavor float64 `json:"avg_favor"` // 平均好感度
	// 温度分布
	TempDist map[model.Temperature]int64 `json:"temp_dist"` // 温度分布
	// 平台分布
	PlatformDist map[string]int64 `json:"platform_dist"` // 平台分布
	// 近 30 天互动趋势
	InteractTrend []DailyCount `json:"interact_trend"` // 近 30 天互动趋势
}

// DailyCount 单日互动量
type DailyCount struct {
	Date  string `json:"date"` // yyyy-mm-dd
	Count int64  `json:"count"`
}

// PlatformDistItem 平台分布项（HTTP 接口返回用）
type PlatformDistItem struct {
	Platform string `json:"platform"`
	Count    int64  `json:"count"`
}

// TemperatureDist 温度分布（HTTP 接口返回用，字段展开便于前端画图）
type TemperatureDist struct {
	Hot  int64 `json:"hot"`  // 夯
	Warm int64 `json:"warm"` // 热
	Mild int64 `json:"mild"` // 温
	Cool int64 `json:"cool"` // 凉
	Cold int64 `json:"cold"` // 拉
}

// TrendPoint 互动趋势点（HTTP 接口返回用）
type TrendPoint struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// statsCacheTTL 统计缓存有效期
const statsCacheTTL = 5 * time.Minute

// 整函数只做一件事：给当前 userID 凑齐一份 StatsOverview。
// 执行顺序固定为三阶段，每阶段给下一阶段铺底：
//
//	阶段1 读缓存 ──命中──► 直接返回（后面 SQL / 写缓存全部跳过）
//	         └──未命中──► 进入阶段2
//	阶段2 查 MySQL ──把各个字段填进同一个 data ──► 进入阶段3
//	阶段3 写缓存 ──让「下一次」同一用户请求能走阶段1 ──► 返回 data
func (s *StatsService) GetOverview(ctx context.Context, userID uint) (*StatsOverview, error) {
	cacheKey := fmt.Sprintf("stats:overview:%d", userID)
	//  先查redis是不是有缓存 如果有直接返回相应的数据  如果没有走sql聚合数据 然后缓存下来
	if cached, err := s.rdb.Get(ctx, cacheKey).Result(); err == nil {
		var data StatsOverview
		// json.Unmarshal 失败时返回 error，不会把程序打崩
		if json.Unmarshal([]byte(cached), &data) == nil {
			return &data, nil
		}
		// Unmarshal 失败就不管 就是不return 继续让函数向下走
	}
	// 进入sql聚合阶段  挨个取相应的数据
	//初始化db
	// 统计要做聚合，复用不了普通 CRUD 方法，所以把底层 *gorm.DB 暴露给 Service 写
	// 但是这里那  作为新手我也不确定为什么不是单独一个stats_repo去做？如果统计面板的东西较多的话
	db := s.friendRepo.DB().WithContext(ctx)
	// 创建空壳结构体 初始化成非 nil 后边才可以append追加数据
	data := &StatsOverview{
		TempDist:      map[model.Temperature]int64{},
		PlatformDist:  map[string]int64{},
		InteractTrend: []DailyCount{},
	}
	// 获取初始是时间
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	// 查询sql
	// 数据1 好友总数 total
	if err := db.Model(&model.Friend{}).Where("user_id = ?", userID).Count(&data.Total).Error; err != nil {
		return nil, err
	}
	// 数据2 本月新增
	if err := db.Model(&model.Friend{}).Where("user_id = ? AND created_at >= ?", userID, monthStart).Count(&data.NewThisMonth).Error; err != nil {
		return nil, err
	}
	// 数据3 今日提醒
	if err := db.Model(&model.Friend{}).Where("user_id = ? AND MONTH(birthday) = ?", userID, int(now.Month())).Count(&data.TodayReminders).Error; err != nil {
		return nil, err
	}
	// 数据4 关系变凉数（凉+拉）
	if err := db.Model(&model.Friend{}).Where("user_id = ? AND temperature IN (?)", userID, []model.Temperature{model.TempCool, model.TempCold}).Count(&data.ColdCount).Error; err != nil {
		return nil, err
	}
	// 数据5 平均好感度
	// 链式含义（约等于 SQL）：
	// SELECT COALESCE(AVG(favorability), 0) FROM friends WHERE user_id = ?
	// COALESCE 合并
	if err := db.Model(&model.Friend{}).
		Where("user_id = ?", userID).
		Select("COALESCE(AVG(favorability), 0)").
		Scan(&data.AvgFavor).Error; err != nil {
		return nil, err
	}
	// 数据6 温度分布
	var tempRows []struct {
		Temperature model.Temperature
		Count       int64
	}
	// 只要指定的列或表达式时，用 Select
	// 先找表 → 再过滤 → 再分组 → 最后选要展示的列

	//SELECT temperature, COUNT(*) as count FROM friends WHERE user_id = ? GROUP BY temperature
	// select就是提取  参数就是要怎么提取 提取什么
	if err := db.Model(&model.Friend{}).
		Select("temperature, COUNT(*) as count").
		Where("user_id = ?", userID).
		// 把 temperature 值相同的行归成一组
		Group("temperature").
		Scan(&tempRows).Error; err != nil {
		return nil, err
	}
	// 写进data
	for _, row := range tempRows {
		data.TempDist[row.Temperature] = row.Count
	}
	// 数据7 平台分布（accounts 无 user_id，需 JOIN friends 按归属过滤）
	// 先找表 → JOIN 关联 → 再过滤 → 再分组 → 最后提取列
	// SELECT accounts.platform AS platform, COUNT(*) AS count
	// FROM accounts
	// JOIN friends ON accounts.friend_id = friends.id
	// WHERE friends.user_id = ?
	// GROUP BY accounts.platform
	// 统计当前用户的好友账号里，各社交平台各有多少个
	var platformRows []PlatformDistItem
	if err := s.friendRepo.DB().WithContext(ctx).
		Table("accounts"). //  用model也是一样
		// 把两张表按条件横着拼在一起：
		//  FROM A
		// JOIN B ON A.某列 = B.某列    ON后是条件
		// 这里就是把accounts表和friends表按accounts.friend_id = friends.id合并起来
		Joins("JOIN friends ON accounts.friend_id = friends.id").   // 关联好友，才能按 user_id 过滤
		Where("friends.user_id = ?", userID).                       // 只留当前用户的好友账号
		Group("accounts.platform").                                 // 按平台分堆
		Select("accounts.platform as platform, COUNT(*) as count"). // 提取：平台 + 该平台账号数
		Scan(&platformRows).Error; err != nil {
		return nil, err
	}
	for _, row := range platformRows {
		data.PlatformDist[row.Platform] = row.Count
	}

	// 数据8 近 30 天互动趋势（按天 GROUP，供折线图）
	// 先找表 → 再过滤 → 按天分堆 → 提取每日数量 → 按日期升序
	// SELECT DATE_FORMAT(interact_at, '%Y-%m-%d') AS date, COUNT(*) AS count
	// FROM interactions
	// WHERE user_id = ? AND interact_at >= ?
	// GROUP BY date
	// ORDER BY date ASC
	// 按年 / 月 / 日加减日期
	since := now.AddDate(0, 0, -30) // 30 天前的起点
	var trendRows []TrendPoint
	if err := s.interactionRepo.DB().WithContext(ctx).
		Model(&model.Interaction{}).                                               // 主表：互动记录
		Select("DATE_FORMAT(interact_at, '%Y-%m-%d') as date, COUNT(*) as count"). // 提取：日期 + 当日互动数
		Where("user_id = ? AND interact_at >= ?", userID, since).                  // 当前用户 + 近 30 天
		Group("date").                                                             // 同一天归一组
		Order("date ASC").                                                         // 时间从早到晚，方便画趋势
		Scan(&trendRows).Error; err != nil {
		return nil, err
	}
	for _, row := range trendRows {
		data.InteractTrend = append(data.InteractTrend, DailyCount{Date: row.Date, Count: row.Count})
	}

	// 序列化数据 写进redis
	if encoded, err := json.Marshal(data); err == nil {
		_ = s.rdb.Set(ctx, cacheKey, encoded, statsCacheTTL).Err()
	}
	// 无论缓存是否写成功，都返回刚算好的 data（本次请求的正确答案）。
	return data, nil
}

// PlatformDistribution 平台分布（HTTP 专用，返回数组便于前端渲染）
func (s *StatsService) PlatformDistribution(ctx context.Context, userID uint) ([]PlatformDistItem, error) {
	cacheKey := fmt.Sprintf("stats:platform:%d", userID)
	if cached, err := s.rdb.Get(ctx, cacheKey).Result(); err == nil {
		var result []PlatformDistItem
		if json.Unmarshal([]byte(cached), &result) == nil {
			return result, nil
		}
	}

	// SELECT accounts.platform AS platform, COUNT(*) AS count
	// FROM accounts
	// JOIN friends ON friends.id = accounts.friend_id
	// WHERE friends.user_id = ?
	// GROUP BY accounts.platform
	// ORDER BY count DESC
	var result []PlatformDistItem
	err := s.friendRepo.DB().WithContext(ctx).
		Table("accounts").
		Select("accounts.platform as platform, COUNT(*) as count").
		Joins("JOIN friends ON friends.id = accounts.friend_id").
		Where("friends.user_id = ?", userID).
		Group("accounts.platform").
		Order("count DESC").
		Scan(&result).Error
	if err != nil {
		return nil, err
	}

	if encoded, err := json.Marshal(result); err == nil {
		_ = s.rdb.Set(ctx, cacheKey, encoded, statsCacheTTL).Err()
	}
	return result, nil
}

// TemperatureDistribution 温度分布（HTTP 专用）
func (s *StatsService) TemperatureDistribution(ctx context.Context, userID uint) (*TemperatureDist, error) {
	cacheKey := fmt.Sprintf("stats:temp:%d", userID)
	if cached, err := s.rdb.Get(ctx, cacheKey).Result(); err == nil {
		var result TemperatureDist
		if json.Unmarshal([]byte(cached), &result) == nil {
			return &result, nil
		}
	}

	// SELECT temperature, COUNT(*) AS count FROM friends WHERE user_id = ? GROUP BY temperature
	var rows []struct {
		Temperature model.Temperature
		Count       int64
	}
	err := s.friendRepo.DB().WithContext(ctx).
		Model(&model.Friend{}).
		Select("temperature, COUNT(*) as count").
		Where("user_id = ?", userID).
		Group("temperature").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	// 按温度档位映射到具名字段（前端好画图）
	result := &TemperatureDist{}
	for _, row := range rows {
		switch row.Temperature {
		case model.TempHot:
			result.Hot = row.Count
		case model.TempWarm:
			result.Warm = row.Count
		case model.TempMild:
			result.Mild = row.Count
		case model.TempCool:
			result.Cool = row.Count
		case model.TempCold:
			result.Cold = row.Count
		}
	}

	if encoded, err := json.Marshal(result); err == nil {
		_ = s.rdb.Set(ctx, cacheKey, encoded, statsCacheTTL).Err()
	}
	return result, nil
}

// InteractionTrend 近 30 天互动趋势（HTTP 专用）
func (s *StatsService) InteractionTrend(ctx context.Context, userID uint) ([]TrendPoint, error) {
	cacheKey := fmt.Sprintf("stats:trend:%d", userID)
	if cached, err := s.rdb.Get(ctx, cacheKey).Result(); err == nil {
		var result []TrendPoint
		if json.Unmarshal([]byte(cached), &result) == nil {
			return result, nil
		}
	}

	since := time.Now().AddDate(0, 0, -30)
	var result []TrendPoint
	err := s.interactionRepo.DB().WithContext(ctx).
		Model(&model.Interaction{}).
		Select("DATE_FORMAT(interact_at, '%Y-%m-%d') as date, COUNT(*) as count").
		Where("user_id = ? AND interact_at >= ?", userID, since).
		Group("date").
		Order("date ASC").
		Scan(&result).Error
	if err != nil {
		return nil, err
	}

	if encoded, err := json.Marshal(result); err == nil {
		_ = s.rdb.Set(ctx, cacheKey, encoded, statsCacheTTL).Err()
	}
	return result, nil
}

// ToSummary 统计概览转自然语言摘要（AI 工具 get_friend_stats 返回用）
func (o *StatsOverview) ToSummary() string {
	return fmt.Sprintf(
		"社交圈统计快照：\n- 好友总数：%d\n- 本月新增：%d\n- 关系变凉（凉+拉档位）：%d\n- 平均好感度：%.1f\n- 温度分布：夯%d 热%d 温%d 凉%d 拉%d",
		o.Total, o.NewThisMonth, o.ColdCount, o.AvgFavor,
		o.TempDist[model.TempHot], o.TempDist[model.TempWarm],
		o.TempDist[model.TempMild], o.TempDist[model.TempCool],
		o.TempDist[model.TempCold],
	)
}
