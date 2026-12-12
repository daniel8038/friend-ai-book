package initialize

import (
	"book/internal/config"
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// InitRedis 创建 Redis 客户端并确认连通。
// 为何启动时就 Ping：把「连不上」暴露在启动阶段，避免请求打进来才发现缓存不可用。
// 为何重试：Docker Compose 下 Redis 容器常比应用晚就绪，立刻 Ping 一次容易误杀进程。
func InitRedis(cfg *config.RedisConfig) (*redis.Client, error) {
	// NewClient 只是组装客户端与连接池参数，此时尚未保证 TCP 已连通。
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr(), // host:port
		Password: cfg.Password,
		DB:       cfg.DB,       // Redis 逻辑库编号，默认 0
		PoolSize: cfg.PoolSize, // 连接池大小，并发 Get/Set 时复用连接
	})

	// 探活：最多 5 次，每次 Ping 限时 3s，失败则等待 2s 再试。
	var err error
	for i := 0; i < 5; i++ {
		// 带超时的 ctx：避免一次 Ping 无限卡住启动流程。
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		err = rdb.Ping(ctx).Err()
		cancel() // 立刻释放超时定时器；不要等 defer 拖到函数结束
		if err == nil {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		// 5 次仍失败：返回错误让 main Fatal，与 MySQL 初始化失败同等处理。
		return nil, fmt.Errorf("连接 Redis 失败: %w", err)
	}
	return rdb, nil
}
