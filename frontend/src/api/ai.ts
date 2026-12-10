/** AI 对话历史 API（流式对话见 @/lib/ai/streamChat） */
import { del, get } from './client'
import type { ChatHistoryItem, ListWrap } from '@/types'

export const aiHistoryApi = {
  list: () => get<ListWrap<ChatHistoryItem>>('/api/v1/ai/history'),
  clear: () => del<null>('/api/v1/ai/history'),
}
