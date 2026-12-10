/**
 * 自定义 ChatTransport：把 FriendBook Go SSE 映射为 AI SDK UIMessageChunk。
 * 不改后端；DefaultChatTransport 无法直连本协议。
 */
import { generateId, type ChatTransport, type UIMessage, type UIMessageChunk } from 'ai'
import { API_BASE } from '@/api/client'
import { readSseStream } from './parseSse'
import { getLastUserText, toBackendHistory } from './messageText'

export class FriendBookChatTransport<UI_MESSAGE extends UIMessage = UIMessage>
  implements ChatTransport<UI_MESSAGE>
{
  async sendMessages(options: {
    trigger: 'submit-message' | 'regenerate-message'
    chatId: string
    messageId: string | undefined
    messages: UI_MESSAGE[]
    abortSignal: AbortSignal | undefined
  }): Promise<ReadableStream<UIMessageChunk>> {
    const { messages, abortSignal } = options
    const message = getLastUserText(messages)
    if (!message) throw new Error('消息不能为空')

    // 最后一条是当前 user；history 取此前的上下文
    const prior = messages.slice(0, -1)
    const history = toBackendHistory(prior, 10)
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
        signal: abortSignal,
      })
    } catch (e) {
      if ((e as Error).name === 'AbortError') throw e
      throw new Error('网络异常，无法连接 AI 助手')
    }

    const ctype = res.headers.get('content-type') ?? ''
    if (!ctype.includes('text/event-stream')) {
      try {
        const body = (await res.json()) as { message?: string }
        throw new Error(body.message || 'AI 对话失败')
      } catch (e) {
        if (e instanceof Error && e.message !== 'AI 对话失败') throw e
        throw new Error('AI 对话失败')
      }
    }

    if (!res.body) throw new Error('AI 对话失败：空响应流')

    const textId = generateId()
    let started = false
    let textOpened = false
    let closed = false

    return new ReadableStream<UIMessageChunk>({
      async start(controller) {
        const enqueue = (chunk: UIMessageChunk) => {
          if (closed) return
          controller.enqueue(chunk)
        }

        const ensureTextOpen = () => {
          if (!started) {
            enqueue({ type: 'start' })
            started = true
          }
          if (!textOpened) {
            enqueue({ type: 'text-start', id: textId })
            textOpened = true
          }
        }

        const finishOk = () => {
          if (closed) return
          if (!started) enqueue({ type: 'start' })
          if (textOpened) enqueue({ type: 'text-end', id: textId })
          enqueue({ type: 'finish', finishReason: 'stop' })
          closed = true
          controller.close()
        }

        const finishErr = (msg: string) => {
          if (closed) return
          if (!started) enqueue({ type: 'start' })
          enqueue({ type: 'error', errorText: msg })
          enqueue({ type: 'finish', finishReason: 'error' })
          closed = true
          controller.close()
        }

        try {
          await readSseStream(
            res.body!,
            (ev) => {
              if (ev.done) return
              if (ev.tool_call) {
                if (!started) {
                  enqueue({ type: 'start' })
                  started = true
                }
                enqueue({
                  type: 'data-friendbook-tool',
                  id: generateId(),
                  data: { name: ev.tool_call },
                  transient: true,
                } as UIMessageChunk)
              }
              if (ev.content) {
                ensureTextOpen()
                enqueue({ type: 'text-delta', id: textId, delta: ev.content })
              }
            },
            (msg) => finishErr(msg),
          )
          if (!closed) finishOk()
        } catch (e) {
          if ((e as Error).name === 'AbortError') {
            if (!closed) {
              if (textOpened) enqueue({ type: 'text-end', id: textId })
              enqueue({ type: 'finish', finishReason: 'stop' })
              closed = true
              controller.close()
            }
            return
          }
          finishErr((e as Error).message || 'AI 流中断')
        }
      },
      cancel() {
        closed = true
      },
    })
  }

  async reconnectToStream(): Promise<ReadableStream<UIMessageChunk> | null> {
    // 后端无断线续传
    return null
  }
}
