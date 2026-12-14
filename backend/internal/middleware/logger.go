package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// 日志侧 body 硬上限：超过则只记长度，避免拖垮内存 / 日志管道。
// 生产常见几 KB～几十 KB；教学项目取 16KB。
const maxBodyLogBytes = 16 * 1024

// sensitiveFields 请求体日志脱敏字段：值一律替换为 ***
var sensitiveFields = map[string]bool{
	"password":       true,
	"token":          true,
	"access_token":   true,
	"refresh_token":  true,
	"api_key":        true,
	"secret":         true,
	"authorization":  true,
	"phone":          true,
	"mobile":         true,
	"id_card":        true,
	"id_card_number": true,
}

// Logger 请求日志中间件（偏生产约定）：
//
//   - 默认只记录 application/json 的 body；multipart / 二进制一律不读
//   - 有硬上限；超限只记长度，且不破坏原始 Request.Body
//   - JSON 字段级脱敏后再入日志
//   - 响应侧：status / 耗时 / 响应字节数
func Logger(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		bodyStr := captureJSONBody(c)

		c.Next()

		logger.Info("request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("client_ip", c.ClientIP()),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("cost", time.Since(start)),
			zap.Int("size", c.Writer.Size()),
			zap.String("body", bodyStr),
		)
	}
}

// captureJSONBody 按公司常见约定采集请求体摘要。
// 非 JSON / 超大：不读或有限读并完整还原 Body，保证后续 ShouldBindJSON 不受影响。
func captureJSONBody(c *gin.Context) string {
	ct := c.ContentType() // Gin 会去掉 charset，得到 application/json
	if !strings.HasPrefix(ct, "application/json") {
		// 上传、form、空 Content-Type 等：日志不碰 body
		return ""
	}
	if c.Request.Body == nil {
		return ""
	}

	// Content-Length 已知且超限：完全不读，只记元信息
	if c.Request.ContentLength > maxBodyLogBytes {
		return fmt.Sprintf(`{"_truncated":true,"content_length":%d}`, c.Request.ContentLength)
	}

	// LimitReader：防御 chunked / Content-Length 缺失时的超大 body
	limited := io.LimitReader(c.Request.Body, int64(maxBodyLogBytes)+1)
	bodyBytes, err := io.ReadAll(limited)
	if err != nil {
		return ""
	}

	if len(bodyBytes) > maxBodyLogBytes {
		// 已多读 1 字节判定超限：把已读部分 + 剩余流拼回去，业务侧仍能读完整 body
		c.Request.Body = io.NopCloser(io.MultiReader(
			bytes.NewReader(bodyBytes),
			c.Request.Body,
		))
		return fmt.Sprintf(`{"_truncated":true,"size_gt":%d}`, maxBodyLogBytes)
	}

	// 正常大小：脱敏后记日志，并用相同内容还原 Body
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	return sanitizeBody(bodyBytes)
}

// sanitizeBody 请求体脱敏。
// - JSON object / 能解析的结构：字段名打码
// - 否则截断，避免非预期 payload 撑爆单条日志
func sanitizeBody(bodyBytes []byte) string {
	if len(bodyBytes) == 0 {
		return ""
	}

	var v interface{}
	if err := json.Unmarshal(bodyBytes, &v); err == nil {
		sanitizeValue(v)
		if cleaned, err := json.Marshal(v); err == nil {
			s := string(cleaned)
			if len(s) > maxBodyLogBytes {
				return s[:maxBodyLogBytes] + "...(truncated)"
			}
			return s
		}
	}

	s := string(bodyBytes)
	if len(s) > 512 {
		return s[:512] + "...(truncated)"
	}
	return s
}

// sanitizeValue 递归处理 object / array 中的敏感字段
func sanitizeValue(v interface{}) {
	switch node := v.(type) {
	case map[string]interface{}:
		for k, child := range node {
			if sensitiveFields[strings.ToLower(k)] {
				node[k] = "***"
				continue
			}
			sanitizeValue(child)
		}
	case []interface{}:
		for _, child := range node {
			sanitizeValue(child)
		}
	}
}
