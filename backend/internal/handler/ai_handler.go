package handler

import (
	"book/internal/ai"
	"book/internal/model"
	"book/internal/pkg/errcode"
	"book/internal/pkg/response"
	"book/internal/repository"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AIHandler struct {
	agent    *ai.Agent
	chatRepo *repository.ChatRepo
	logger   *zap.Logger
}

func NewAIHandler(agent *ai.Agent, chatRepo *repository.ChatRepo, logger *zap.Logger) *AIHandler {
	return &AIHandler{agent: agent, chatRepo: chatRepo, logger: logger}
}

// ChatRequest AI 对话请求
type ChatRequest struct {
	Message string            `json:"message" binding:"required"` // 本次用户输入
	History []*schema.Message `json:"history"`                    // 多轮上下文（可选）
}

// ChatNoSSE 非流式对话（整段返回）
// 这里从前端参数里接受历史数据个人觉得有问题 觉得应该是后端自己从会话历史中自己处理 后端自己内部维护 不过不清楚 暂时先这样吧
// 这里要注意 中国会被Gemini给拦截，需要自己处理换其他的VPN
// @Summary AI 对话（非流式）
// @Description 发送消息给 AI，等待完整回复后一次性返回
// @Tags AI助手
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param body body ChatRequest true "对话请求"
// @Success 200 {object} response.Response
// @Router /api/v1/ai/chat [post]
func (h *AIHandler) ChatNoSSE(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, errcode.InvalidParams, err.Error())
		return
	}
	// 对话agent
	// 组装agent message
	messages := append(req.History, schema.UserMessage(req.Message))

	reply, err := h.agent.Chat(c.Request.Context(), messages)
	if err != nil {
		// 失败既要回前端，也要打日志，否则终端里看不到原因
		h.logger.Error("AI 聊天失败",
			zap.Error(err),
			zap.String("message", req.Message),
		)
		response.FailWithMsg(c, errcode.AIChatError, "AI聊天失败:"+err.Error())
		return
	}
	response.OK(c, reply)
}

// ChatSSE 流式对话（SSE）
// @Summary AI 对话（SSE 流式）
// @Description 发送消息给 AI，返回 SSE 流。事件 data 为 JSON：{"content":"文本","tool_call":"工具名","error":"错误","done":bool}
// @Tags AI助手
// @Accept json
// @Produce text/event-stream
// @Param Authorization header string true "Bearer <token>"
// @Param body body ChatRequest true "对话请求"
// @Success 200 {string} string "SSE 事件流"
// @Router /api/v1/ai/chat-sse [post]
func (h *AIHandler) ChatSSE(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMsg(c, errcode.InvalidParams, err.Error())
		return
	}

	userID := c.GetUint("user_id")

	// 组装消息：历史 + 当前输入（系统提示词由 Agent 的 Persona 注入，这里不用加）
	messages := append(req.History, schema.UserMessage(req.Message))
	// 透传userID 进入  ai.ToolCtxKey{} 作为key 避免冲突
	ctx := context.WithValue(c.Request.Context(), ai.ToolCtxKey{}, userID)

	// stream
	streamReader, err := h.agent.StreamChat(ctx, messages)
	if err != nil {
		response.FailWithMsg(c, errcode.AIChatError, err.Error())
		return
	}
	// 兜底 如果启动流式失败 退出的时候要关闭下stream
	defer streamReader.Close()
	// SSE 响应头 保持keep-live
	c.Header("Content-Type", "text/event-stream")
	// 流式内容一边生成一边变，若被缓存，可能拿到旧数据或表现怪异。所以禁止缓存。
	c.Header("Cache-Control", "no-cache")
	// SSE 要在同一条连接上陆续推很多段 data:，连接断了流就停了。keep-alive 提醒保持长连接
	c.Header("Connection", "keep-alive")

	// 流式输出
	// 将大模型的回复处理进入replyBuf
	var replyBuf []byte
	// c.Stream 其实就是一个for循环 循环体就是step函数 循环体执行一次 就返回一次 返回true 就继续循环 返回false 就退出循环
	c.Stream(func(_ io.Writer) bool {
		msg, err := streamReader.Recv()
		if err != nil {
			// io.EOF = 模型流正常读完，不是故障；退出循环后由下方推 done:true
			if errors.Is(err, io.EOF) {
				return false
			}
			// 真中断（网络/上游异常）：带 error 通知前端，并结束本轮 Stream
			h.logger.Error("AI 流式输出中断", zap.Uint("user_id", userID), zap.Error(err))
			frame, _ := json.Marshal(map[string]any{
				"error": "AI 服务暂时不可用，请稍后重试",
				"done":  true,
			})
			c.SSEvent("message", string(frame))
			return false
		}
		var validToolCalls []schema.ToolCall
		// 因为大模型会出现 tool调用方法 为 "" 的调用 需要过滤掉
		for _, tc := range msg.ToolCalls {
			if tc.Function.Name != "" {
				validToolCalls = append(validToolCalls, tc)
			}
		}
		// 过滤空帧：content 为空且无有效工具调用的思考帧，不推送（减少无效流量）

		if msg.Content == "" && len(validToolCalls) == 0 {
			return true
		}
		replyBuf = append(replyBuf, msg.Content...)
		// 处理事件data
		event := map[string]any{
			"content": msg.Content,
			"done":    false,
		}
		// 工具调用帧：前端可展示"正在调用 xxx 工具"的提示
		for _, tc := range validToolCalls {
			event["tool_call"] = tc.Function.Name
			event["tool_args"] = tc.Function.Arguments
		}
		data, _ := json.Marshal(event)
		c.SSEvent("message", string(data))
		return true
	})
	// 在上边所有消息完毕之后 对消息进行检查  对空回复进行兜底
	reply := strings.TrimSpace(string(replyBuf))
	if reply == "" {
		h.logger.Warn("AI 返回空回复", zap.Uint("user_id", userID), zap.Int("raw_len", len(replyBuf)))
		c.SSEvent("message", `{"content":"（AI 本次没有生成有效回复，可能是模型服务波动，请重试一次）","done":false}`)
		c.SSEvent("message", `{"content":"","done":true}`)
		return
	}
	// 结束对话
	c.SSEvent("message", `{"content":"","done":true}`)
	// ======== 聊天记录持久化（失败不影响对话主流程） ========
	msgs := []*model.ChatMessage{
		{UserID: userID, Role: "user", Content: req.Message},
		{UserID: userID, Role: "assistant", Content: reply},
	}
	if err := h.chatRepo.CreateBatch(context.Background(), msgs); err != nil {
		h.logger.Warn("保存聊天记录失败", zap.Uint("user_id", userID), zap.Error(err))
	}
}

// History 查询 AI 对话历史
// @Summary AI 对话历史
// @Description 返回当前用户最近的历史对话（时间正序），默认 50 条
// @Tags AI助手
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Success 200 {object} response.Response
// @Router /api/v1/ai/history [get]
func (h *AIHandler) History(c *gin.Context) {
	userId := c.GetUint("user_id")

	msgs, err := h.chatRepo.LIstRecent(c, userId, 50)
	if err != nil {
		response.FailWithMsg(c, errcode.InternalError, err.Error())
		return
	}
	response.OK(c, gin.H{"list": msgs})
}

// ClearHistory 清空 AI 对话历史
// @Summary 清空 AI 对话历史
// @Tags AI助手
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Success 200 {object} response.Response
// @Router /api/v1/ai/history [delete]
func (h *AIHandler) ClearHistory(c *gin.Context) {
	userId := c.GetUint("user_id")
	if err := h.chatRepo.Clear(c, userId); err != nil {
		response.FailWithMsg(c, errcode.InternalError, err.Error())
		return
	}
	response.OKWithMsg(c, nil, "已清空对话记录")
}
