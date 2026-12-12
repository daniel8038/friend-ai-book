# AI 功能学习铺垫（纯 AI 概念）

> 只铺 **AI 本身** 相关知识。后端分层、JWT、GORM 等不在本文。  
> 目标：搞清模型 API、消息、Tool、Agent/ReAct、流式，再去看 Eino / 示例代码。

---

## 0. 学习顺序

```text
第 1 步  大模型 API（Chat Completions / 兼容协议）
第 2 步  消息角色：system / user / assistant / tool
第 3 步  Tool / Function Calling
第 4 步  Agent 与 ReAct
第 5 步  流式输出（Streaming）与 SSE
第 6 步  Eino：组件 vs Agent（够用即可）
第 7 步  （先跳过）RAG / Retriever
```

---

## 1. 大模型 API

云厂商提供 HTTP 接口：你发对话消息，模型返回下一句（或「要调哪个工具」）。

很多服务共用 **OpenAI 兼容协议**：

```text
POST {base_url}/chat/completions
Authorization: Bearer {api_key}
Body: { model, messages, ... }
```

配置通常三件套：`api_key` + `base_url` + `model`。  
换 Gemini / Groq 等，多半只改这三项，不改「对话逻辑」。

「openai」常只表示**协议/客户端形态**，不一定是 OpenAI 公司。

**先不用深挖：** Tokenizer 细节、微调、多模态。

---

## 2. 消息与角色

`messages` 是数组，每条有 role：

| role | 含义 |
|------|------|
| `system` | 人设与规则（Persona / 系统提示词） |
| `user` | 用户输入 |
| `assistant` | 模型回复，或「准备调工具」 |
| `tool` | 工具执行结果，再喂回模型 |

多轮对话 = 带上历史的 user/assistant（有时还有 tool）消息。

---

## 3. Tool / Function Calling

没有 Tool：模型只能根据已有文字聊天。  
有 Tool：

1. 向模型登记工具：名字、说明、参数结构（JSON Schema）  
2. 模型可能返回：调用某工具 + 参数  
3. **运行方**执行工具，得到结果  
4. 结果以 `tool` 消息发回  
5. 模型再生成给用户看的自然语言  

要点：**模型不直接连数据库**；它只发出「调用请求」，真正执行在你的程序里。

---

## 4. Agent 与 ReAct

**单次 Chat：** 一问一答，结束。  

**Agent：** 在「回答」和「调工具」之间自动多轮循环，直到给出最终答案。

**ReAct（常见模式）：**

```text
Reason（推理）→ Act（调工具）→ Observe（看结果）→ 再 Reason …
```

通常有 **最大步数**，防止无限循环。

Agent ≠ 新模型，是套在模型外面的**编排循环**。

---

## 5. 流式输出与 SSE

- **非流式：** 等整段生成完再返回  
- **流式：** 边生成边推，用户陆续看到字  

浏览器/前端常见用 **SSE**（`text/event-stream`）收服务端推送的增量内容。

---

## 6. Eino（框架层，知道分工即可）

| 层 | 干什么 | 入门是否必须手写 |
|----|--------|------------------|
| 组件 | ChatModel、Tool 等积木 | 会用现成实现即可 |
| 编排 Chain/Graph | 自己连节点 | 可先不写 |
| ReAct Agent | 现成「思考–工具」循环 | 示例主路径 |
| Retriever | 文档检索（RAG） | 先跳过 |

依赖习惯：

- `eino`：核心抽象与 Agent  
- `eino-ext/.../openai`：OpenAI 兼容的 ChatModel 实现  

装什么看文档/示例的 **import 完整路径**，Go 用 `go get` / `go mod tidy`。

---

## 7. 先跳过：RAG / Retriever

Retriever = 按问题从知识库**检索文档片段**，再塞进 Prompt 让模型答。  
和「Tool 查业务库」是另一条路；示例好友助手主路径是 **Tool**，不是 RAG。

---

## 8. 概念词典

| 词 | 意思 |
|----|------|
| LLM / ChatModel | 大语言模型 / 封装后的聊天组件 |
| Prompt / Persona | 提示词 / 系统人设 |
| Token | 长度与计费的近似单位 |
| Tool / Function Calling | 模型可请求执行的外部函数 |
| Agent | 带工具循环的自动决策 |
| ReAct | 推理 → 行动 → 观察 的循环 |
| Streaming / SSE | 流式生成 / 服务端推送事件 |
| OpenAI-compatible | 接口形态兼容 OpenAI |
| RAG / Retriever | 检索增强；本阶段可跳过 |

---

## 9. 结束标准

能自己讲清：

1. `api_key` / `base_url` / `model` 各干什么  
2. 四个 role 的分工  
3. Tool 调用时「谁决定调、谁执行」  
4. ReAct 一轮里发生什么  
5. 流式和一次性返回的差别  
6. Eino 核心包和 `eino-ext` 模型包的分工  

达标后再读示例 `internal/ai`，对照写自己的 AI 模块。
