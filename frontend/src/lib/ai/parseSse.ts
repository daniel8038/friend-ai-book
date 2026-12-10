/**
 * FriendBook AI SSE 行解析（与后端 Gin SSEvent 协议对齐）
 * 帧形态：event:message \n data:{"content":"...","tool_call":"...","done":bool} \n\n
 */
import type { AiStreamEvent } from '@/types'

export type SseDispatchResult = 'continue' | 'done' | 'error'

/** 解析单行 data: JSON；返回是否应结束读流 */
export function dispatchSseDataLine(
  line: string,
  onEvent: (ev: AiStreamEvent) => void,
  onError: (msg: string) => void,
): SseDispatchResult {
  if (!line.startsWith('data:')) return 'continue'
  const payload = line.slice(5).trim()
  if (!payload) return 'continue'
  try {
    const ev = JSON.parse(payload) as AiStreamEvent
    if (ev.error) {
      onError(ev.error)
      return 'error'
    }
    onEvent(ev)
    if (ev.done) return 'done'
  } catch {
    /* 忽略无法解析的帧（注释心跳等） */
  }
  return 'continue'
}

/** 从 ReadableStream 逐行派发 SSE data 帧 */
export async function readSseStream(
  body: ReadableStream<Uint8Array>,
  onEvent: (ev: AiStreamEvent) => void,
  onError: (msg: string) => void,
): Promise<void> {
  const reader = body.getReader()
  const decoder = new TextDecoder('utf-8')
  let buffer = ''

  try {
    for (;;) {
      const { done, value } = await reader.read()
      if (done) break
      buffer += decoder.decode(value, { stream: true })

      let newlineIdx: number
      let finished = false
      while ((newlineIdx = buffer.indexOf('\n')) >= 0) {
        const line = buffer.slice(0, newlineIdx).trim()
        buffer = buffer.slice(newlineIdx + 1)
        const result = dispatchSseDataLine(line, onEvent, onError)
        if (result !== 'continue') {
          finished = true
          break
        }
      }
      if (finished) break
    }
  } finally {
    reader.releaseLock()
  }
}
