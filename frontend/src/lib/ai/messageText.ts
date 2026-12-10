import type { UIMessage } from 'ai'
import type { ChatMessage, ChatRole } from '@/types'

/** 从 UIMessage.parts 提取纯文本 */
export function getUIMessageText(message: UIMessage): string {
  return message.parts
    .filter((p): p is { type: 'text'; text: string } => p.type === 'text')
    .map((p) => p.text)
    .join('')
}

/** 将 UI 消息映射为后端 history（最近 N 条 role/content） */
export function toBackendHistory(messages: UIMessage[], limit = 10): ChatMessage[] {
  return messages
    .filter((m) => m.role === 'user' || m.role === 'assistant')
    .map((m) => ({
      role: m.role as ChatRole,
      content: getUIMessageText(m),
    }))
    .filter((m) => m.content.trim())
    .slice(-limit)
}

/** 从 UI 消息列表取最后一条用户输入 */
export function getLastUserText(messages: UIMessage[]): string {
  for (let i = messages.length - 1; i >= 0; i--) {
    const m = messages[i]
    if (m.role === 'user') return getUIMessageText(m).trim()
  }
  return ''
}
