# Eino 基础知识（是什么 / 干什么 / 怎么用）

> 面向 FriendBook 式用法：ChatModel + Tool + ReAct Agent。  
> 每节固定三问：**是什么 → 干什么 → 怎么用**。  
> 官方总览：https://www.cloudwego.io/docs/eino/overview/

依赖（示例）：

```bash
go get github.com/cloudwego/eino
go get github.com/cloudwego/eino-ext/components/model/openai
```

---

## 1. ChatModel

**是什么**  
大模型聊天组件的抽象；`eino-ext/.../openai` 是兼容 OpenAI 协议的一种实现。

**干什么**  
把「消息列表」发给模型，拿回回复（或工具调用意图）。

**怎么用**

```go
import "github.com/cloudwego/eino-ext/components/model/openai"

chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
    BaseURL: "https://...", // 兼容地址
    APIKey:  "xxx",
    Model:   "模型名",
})
// 可单独 Generate；接 Agent 时交给 react.NewAgent
```

---

## 2. Message（`schema.Message`）

**是什么**  
一条对话消息：角色 + 内容等。

**干什么**  
组成发给模型 / Agent 的上下文（历史 + 本轮用户话）。

**怎么用**

```go
import "github.com/cloudwego/eino/schema"

msgs := []*schema.Message{
    schema.UserMessage("帮我看看社交圈"),
    // 多轮：前面再 append 历史 message
}
```

常用角色：`system` / `user` / `assistant` / `tool`（Agent 内部也会自动拼 tool 相关消息）。

---

## 3. Tool

**是什么**  
给模型用的「可调用函数」：有名字、描述、参数结构，背后是你的 Go 函数。

**干什么**  
让模型在需要时请求执行业务（查好友、写互动等）；**真正跑逻辑的是你的代码**。

**怎么用（示例常用 `InferTool`）**

```go
import (
    "github.com/cloudwego/eino/components/tool/utils"
)

type getStatsArgs struct {
    // 字段 tag 会生成参数说明给模型
}

toolStats, err := utils.InferTool(
    "get_friend_stats",           // 工具名（模型点这个名）
    "获取当前用户的社交圈统计概览", // 描述（模型靠这个决定要不要调）
    func(ctx context.Context, args *getStatsArgs) (string, error) {
        // 调你的业务，返回给模型看的字符串
        return "好友总数 10，变凉 2", nil
    },
)
```

要点：返回值尽量是**模型能读懂的文本**；业务错误也可以变成字符串返回，让模型向用户解释。

---

## 4. ReAct Agent

**是什么**  
一种现成 Agent：带着 ChatModel + Tools，自动做「推理 → 调工具 → 看结果 → 再推理」。

**干什么**  
你不用手写工具循环；用户一句话进来，Agent 自己决定调哪些工具、何时结束回答。

**怎么用**

```go
import (
    "github.com/cloudwego/eino/compose"
    "github.com/cloudwego/eino/flow/agent/react"
)

agent, err := react.NewAgent(ctx, &react.AgentConfig{
    ToolCallingModel: chatModel,
    ToolsConfig: compose.ToolsNodeConfig{
        Tools: []tool.BaseTool{toolStats, /* 更多工具 */},
    },
    MessageModifier: react.NewPersonaModifier("你是某某助手..."), // 人设
    MaxStep:         20, // 最多转几圈，防死循环
})

// 一次性完整回复
out, err := agent.Generate(ctx, msgs)

// 流式
stream, err := agent.Stream(ctx, msgs)
```

FriendBook 封装在 `internal/ai/agent.go`：`NewAgent` / `Chat` / `StreamChat`。

---

## 5. Persona（人设 / MessageModifier）

**是什么**  
系统级提示，约束身份、流程、回答风格。示例用 `react.NewPersonaModifier(systemPrompt)`。

**干什么**  
稳定行为（如：先调统计再给建议；中文、要具体）。

**怎么用**  
写一段长字符串当 `systemPrompt`，创建 Agent 时放进 `MessageModifier`。  
用户消息里一般**不用再重复**整段人设。

---

## 6. Generate vs Stream

| | Generate | Stream |
|--|----------|--------|
| **是什么** | 等全部生成完 | 边生成边读 |
| **干什么** | 简单接口、测试 | 聊天 UI 逐字显示 |
| **怎么用** | `agent.Generate` → 一条 Message | `agent.Stream` → `StreamReader`，循环 Recv |

HTTP 层常把 Stream 转成 **SSE** 推给前端（那是 Gin 的事，不是 Eino 专有概念）。

---

## 7. compose（编排，知道即可）

**是什么**  
把组件连成 Chain / Graph / Workflow 的包。

**干什么**  
复杂自定义流程；ReAct Agent 内部也会用到（如 `ToolsNodeConfig`）。

**怎么用（入门）**  
先会写：

```go
ToolsConfig: compose.ToolsNodeConfig{ Tools: yourTools }
```

自己 `NewChain` / `NewGraph` 可等主路径跑通后再学。

---

## 8. 其它名词（先认脸）

| 名词 | 是什么 | 干什么 | 入门怎么用 |
|------|--------|--------|------------|
| **Callback** | 运行钩子 | 打日志、追踪 | 可选，先不配 |
| **Retriever** | 检索器 | RAG 找文档 | FriendBook 主路径不用 |
| **ADK** | 更高层 Agent 套件 | 多 Agent 等 | 可后看；示例用的是 `react.Agent` |

---

## 9. 最小拼装顺序（照着做）

```text
1. NewChatModel（key / base_url / model）
2. InferTool 注册若干工具
3. react.NewAgent（模型 + 工具 + 人设 + MaxStep）
4. Generate 或 Stream 传入 []*schema.Message
```

对应示例文件：

- `agent.go` → 1、3、4  
- `tools.go` → 2  

---

## 10. 和「纯 AI 概念」文档的分工

| 文档 | 内容 |
|------|------|
| `AI功能学习铺垫.md` | 模型 / 消息 / Tool / Agent / 流式（不绑框架） |
| **本文** | 这些概念在 **Eino 里叫什么、怎么写** |

先有概念，再对照本文认 API。
