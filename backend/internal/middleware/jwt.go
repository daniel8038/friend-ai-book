package middleware

import (
	"book/internal/pkg/errcode"
	"book/internal/pkg/response"
	"book/internal/pkg/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

// 要做什么？ 鉴权保护

func JwtAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 尝试从请求头中取出token
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			response.Fail(c, errcode.Unauthorized)
			// 终止请求
			c.Abort()
			return
		}
		// 解析token Bearer <token>
		parts := strings.SplitN(authHeader, " ", 2)
		// 如果token格式不正确，则返回错误
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.FailWithMsg(c, errcode.Unauthorized, "Token 格式错误，应为 Bearer <token>")
			c.Abort()
			return
		}
		// 进行token验证
		claims, err := utils.ParseToken(secret, parts[1])
		if err != nil {
			response.Fail(c, errcode.Unauthorized)
			c.Abort()
			return
		}
		// 将用户信息注入到上下文
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Next()
	}
}
