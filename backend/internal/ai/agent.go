package ai

import (
	"book/internal/config"
	"context"
	"errors"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"go.uber.org/zap"

	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

type Agent struct {
	reactAgent *react.Agent
	logger     *zap.Logger
}

func CreateAgent(ctx context.Context, cfg *config.OpenAIConfig, tools *Tools, logger *zap.Logger) (*Agent, error) {
	// 先初始化所需的 chatModel
	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey:  cfg.APIKey,
		BaseURL: cfg.BaseURL,
		Model:   cfg.Model,
	})
	if err != nil {
		return nil, errors.New("failed to create chat model")
	}
	// 初始化所需的 tools
	toolsConfig := compose.ToolsNodeConfig{
		Tools: tools.GetTools(),
	}

	// 创建 agent
	reactAgent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: chatModel,
		ToolsConfig:      toolsConfig,
		MessageModifier:  react.NewPersonaModifier("你是一个智能助手，请根据用户的问题给出回答。"),
		MaxStep:          20,
	})
	if err != nil {
		return nil, errors.New("failed to create agent")
	}
	return &Agent{
		reactAgent: reactAgent,
		logger:     logger,
	}, nil
}

// Chat 同步对话（一次性返回完整回复）
func (a *Agent) Chat(ctx context.Context, messages []*schema.Message) (*schema.Message, error) {
	return a.reactAgent.Generate(ctx, messages)
}

// StreamChat 流式对话（SSE 逐 token 返回，用户体验更好）
func (a *Agent) StreamChat(ctx context.Context, messages []*schema.Message) (
	*schema.StreamReader[*schema.Message], error,
) {
	return a.reactAgent.Stream(ctx, messages)
}
