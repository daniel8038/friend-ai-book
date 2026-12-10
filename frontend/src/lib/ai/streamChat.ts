/**
 * 手写 SSE 流式对话（fetch + ReadableStream）
 * 后端为 POST + text/event-stream，EventSource 不支持自定义头，故手动解析。
 */
import { API_BASE } from '@/api/client'
import { readSseStream } from './parseSse'
import type { AiStreamEvent, ChatMessage } from '@/types'

export interface StreamHandlers {
  onEvent: (ev: AiStreamEvent) => void
  onDone: () => void
  onError: (msg: string) => void
}

export async function streamChat(
  message: string,
  history: ChatMessage[],
  handlers: StreamHandlers,
  signal?: AbortSignal,
): Promise<void> {
  const token = localStorage.getItem('fb_token')

  let res: Response
  try {
    res = await fetch(`${API_BASE}/api/v1/ai/chat`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: JSON.stringify({ message, history }),
      signal,
    })
  } catch (e) {
    if ((e as Error).name === 'AbortError') return handlers.onDone()
    return handlers.onError('网络异常，无法连接 AI 助手')
  }

  const ctype = res.headers.get('content-type') ?? ''
  if (!ctype.includes('text/event-stream')) {
    try {
      const body = (await res.json()) as { message?: string }
      return handlers.onError(body.message || 'AI 对话失败')
    } catch {
      return handlers.onError('AI 对话失败')
    }
  }

  if (!res.body) return handlers.onError('AI 对话失败：空响应流')

  try {
    await readSseStream(res.body, handlers.onEvent, handlers.onError)
  } catch {
    /* 流中断：按结束处理 */
  } finally {
    handlers.onDone()
  }
}
