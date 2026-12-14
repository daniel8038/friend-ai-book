package middleware

import (
	"book/internal/pkg/errcode"
	"book/internal/pkg/response"
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// 挂在api group 上
func RateLimit(rdb *redis.Client, limit int, window time.Duration) gin.HandlerFunc {

	return func(c *gin.Context) {
		key := fmt.Sprintf("ratelimit:%s:%s", c.ClientIP(), c.Request.URL.Path)
		// 原子自增
		count, err := rdb.Incr(c, key).Result()
		if err != nil {
			// Redis 故障时降级放行：限流是保护措施，不能反过来弄挂业务
			c.Next()
			return
		}
		// 窗口内首次访问，设置过期时间
		if count == 1 {
			rdb.Expire(c, key, window)
		}
		// 响应头携带配额信息（对排查限流问题很有用）
		c.Header("X-RateLimit-Limit", strconv.Itoa(limit))
		c.Header("X-RateLimit-Remaining", strconv.FormatInt(int64(limit)-count, 10))
		// 超限拒绝
		if count > int64(limit) {
			response.Fail(c, errcode.RateLimited)
			c.Abort()
			return
		}
		c.Next()
	}

}
