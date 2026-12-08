package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// PageData 分页响应数据
type PageData struct {
	List     any   `json:"list"`      // 数据列表
	Total    int64 `json:"total"`     // 总条数
	Page     int   `json:"page"`      // 当前页码（从 1 开始）
	PageSize int   `json:"page_size"` // 每页条数
}

// 方法
func Ok(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

func OkWithMsg(c *gin.Context, data any, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: message,
		Data:    data,
	})
}
func Fail(c *gin.Context, code int) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: msgOf(code),
		Data:    nil,
	})
}
func FailWithMsg(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
		Data:    nil,
	})
}

// 错误吗规范  http状态独立  接口逻辑处理错误 使用自定义错误码返回
func msgOf(code int) string {
	switch code {
	case 10001:
		return "参数错误"
	case 10002:
		return "未授权"
	case 10003:
		return "禁止访问"
	case 10004:
		return "资源不存在"
	case 10005:
		return "请求过于频繁"
	case 10006:
		return "服务器内部错误"
	case 20001:
		return "用户已存在"
	case 20002:
		return "用户不存在"
	case 20003:
		return "密码错误"
	case 20004:
		return "Token 已过期"
	case 30001:
		return "好友不存在"
	case 30002:
		return "分组不存在"
	case 40001:
		return "AI 对话失败"
	default:
		return "未知错误"
	}
}
