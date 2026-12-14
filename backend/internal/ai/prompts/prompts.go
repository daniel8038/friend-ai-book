// Package prompts 集中存放 Agent 系统提示词。
//
// 实际工作中常按场景拆多份（聊天人设 / 分析专用 / 破冰专用），
// 这里用 embed 把 .md 打进二进制，改文案不必改 Go 逻辑；
// 以后新增场景：加 xxx.md + 导出对应变量即可。
package prompts

import _ "embed"

// PersonaChat 对话页 / SSE 使用的主 Persona（FriendBook 助手）
//
//go:embed persona.md
var PersonaChat string

// 预留：多场景时可继续 embed，例如：
//
//	//go:embed persona_analysis.md
//	var PersonaAnalysis string
