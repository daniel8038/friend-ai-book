/**
 * AI 相关 API
 *
 * 【封装想法 — 两层】
 * 1) 下层 readSseWithParser：只懂「字节流 → SSE 帧的 data 字符串」
 *    - 不管业务字段，不管 url / token
 *    - 用 eventsource-parser 按规范分帧（换行、半包、注释等）
 *    - 以后别的 SSE 接口也能复用这一层
 * 2) 上层 streamChat：只懂「我们的 chat-sse」
 *    - 负责 fetch、鉴权、校验 content-type
 *    - 把 data 字符串解析成 AiStreamEvent，再回调给 UI
 *
 * 【为什么不用 axios / TanStack Query】
 * - SSE 是长连接多事件，不是「一次请求一份缓存数据」
 * - axios 对流式 body 不友好；用原生 fetch + ReadableStream
 */

import { del, get, API_BASE } from './client'
import type { ChatHistoryItem, ListWrap } from '@/types'
import { createParser, type EventSourceMessage } from 'eventsource-parser'

// ---------------------------------------------------------------------------
// 普通 REST：对话历史（可交给 TanStack Query）
// ---------------------------------------------------------------------------

export const aiHistoryApi = {
  list: () => get<ListWrap<ChatHistoryItem>>('/api/v1/ai/history'),
  clear: () => del<null>('/api/v1/ai/history'),
}

// ---------------------------------------------------------------------------
// SSE 业务帧：与后端 ChatSSE 推送的 JSON 对齐
// 字段都可选 —— 工具帧可能只有 tool_call，结束帧可能只有 done
// ---------------------------------------------------------------------------

export type AiStreamEvent = {
  content?: string // 增量文本（可能为空字符串）
  tool_call?: string // 正在调用的工具名
  tool_args?: string // 工具参数（JSON 字符串）
  error?: string // 流内错误信息
  done?: boolean // true 表示本轮流结束
}

/** 是否为「普通对象」（排除 null / 数组以外我们这里只要求 object） */
function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

/**
 * 运行时校验：避免 JSON.parse 出来随便 as 一下就当业务事件用
 * - 已知字段类型要对
 * - 至少要带上 content / tool_call / tool_args / error / done 之一，避免空对象蒙混过关
 */
function isAiStreamEvent(value: unknown): value is AiStreamEvent {
  if (!isRecord(value)) return false

  return (
    (value.content === undefined || typeof value.content === 'string') &&
    (value.tool_call === undefined || typeof value.tool_call === 'string') &&
    (value.tool_args === undefined || typeof value.tool_args === 'string') &&
    (value.error === undefined || typeof value.error === 'string') &&
    (value.done === undefined || typeof value.done === 'boolean') &&
    ['content', 'tool_call', 'tool_args', 'error', 'done'].some((key) => key in value)
  )
}

// ---------------------------------------------------------------------------
// 下层：SSE 协议解析（与业务无关）
// ---------------------------------------------------------------------------

/**
 * 从 Response.body 读字节，交给 eventsource-parser 拼完整事件，
 * 每得到一帧就通过 onData 把 event.data 字符串交出去。
 *
 * @param body   fetch 返回的 ReadableStream
 * @param onData 每一帧 data 字段的回调（还是原始字符串，未 JSON.parse）
 * @param signal 用于「停止生成」：外部 AbortController.abort() 后循环退出
 */
async function readSseWithParser(
  body: ReadableStream<Uint8Array>,
  onData: (data: string) => void,
  signal?: AbortSignal,
) {
  // 浏览器读到的是 Uint8Array，parser.feed 要的是 string
  const decoder = new TextDecoder()

  // 创建分帧器：半包会内部缓冲，凑齐一个完整 SSE 事件才触发 onEvent
  const parser = createParser({
    onEvent(event: EventSourceMessage) {
      // event 还可能有 event/id 字段；我们业务只关心 data 载荷
      if (event.data) onData(event.data)
    },
  })

  // 锁定流的读取权（同时只能有一个 reader）
  const reader = body.getReader()

  try {
    // 循环拉取 chunk，直到后端关流或本地取消
    while (true) {
      // 用户点了停止：不再继续 read / feed
      if (signal?.aborted) break

      // done=true 表示流正常结束；value 是本片二进制
      const { done, value } = await reader.read()
      if (done) break

      // stream: true —— 多字节字符可能被拆在两个 chunk，decoder 会自己拼
      parser.feed(decoder.decode(value, { stream: true }))
    }

    // 冲掉 decoder 里可能残留的尾字节，再喂给 parser
    parser.feed(decoder.decode())

    // consume: true —— 流已 EOF，强制处理 parser 里还没凑完的残留，并重置状态
    parser.reset({ consume: true })
  } finally {
    // 无论成功/抛错/abort，都要释放 reader，避免锁住 stream
    reader.releaseLock()
  }
}

// ---------------------------------------------------------------------------
// 上层：chat-sse 业务（url / 鉴权 / 领域事件）
// ---------------------------------------------------------------------------

/**
 * 发起一次流式对话。
 *
 * 调用方（页面）通过 handlers 收增量，不需要自己碰 getReader。
 * signal 传入同一轮的 AbortController.signal，用于停止。
 *
 * 错误约定：尽量走 handlers.onError，而不是让 Promise 裸 reject（abort 除外：静默返回）。
 */
export async function streamChat(
  message: string, // 本轮用户输入
  history: { role: string; content: string }[], // 前端带上的近期上下文（可先传 []）
  handlers: {
    onEvent: (ev: AiStreamEvent) => void // 增量 / 工具等正常帧
    onDone?: () => void // 正常结束（可能被调用多次，下面做了防抖）
    onError: (msg: string) => void // 握手失败、解析失败、流内 error、网络异常
  },
  signal?: AbortSignal,
) {
  // 后端可能既推 done:true 又在 EOF；或重复结束帧 —— 只通知 UI 一次
  let finished = false
  const onDone = () => {
    if (finished) return
    finished = true
    handlers.onDone?.()
  }

  try {
    // 与 axios 拦截器一致：从 localStorage 取 token（SSE 不走 axios）
    const token = localStorage.getItem('fb_token')

    // 注意：必须用 fetch，不能用封装好的 post()——那会等整包 JSON，吃不到流
    const res = await fetch(`${API_BASE}/api/v1/ai/chat-sse`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json', // 请求体是 JSON
        Accept: 'text/event-stream', // 告诉服务端我们期望 SSE
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: JSON.stringify({ message, history }), // 与后端 ChatRequest 对齐
      signal, // 绑定 AbortSignal：abort 时 fetch/read 会中断
    })

    // 鉴权失败等场景后端常返回普通 JSON，content-type 不是 event-stream
    const ct = res.headers.get('content-type')?.toLowerCase() ?? ''
    if (!res.ok || !ct.includes('text/event-stream') || !res.body) {
      handlers.onError(`请求失败 (${res.status})`)
      return
    }

    // 进入下层：把每一帧 data 字符串拿回来做业务解析
    await readSseWithParser(
      res.body,
      (data) => {
        // OpenAI 风格结束标记（我们 Go 后端目前用 done:true，这里兼容一下）
        if (data === '[DONE]') {
          onDone()
          return
        }

        // —— 只把「字符串 → 对象」放进 try，避免 onEvent 抛错被误报成 JSON 失败 ——
        let parsed: unknown
        try {
          parsed = JSON.parse(data)
          // Gin c.SSEvent(..., string(json)) 时，data 可能被再包成 JSON 字符串
          if (typeof parsed === 'string') parsed = JSON.parse(parsed)
        } catch {
          handlers.onError('SSE JSON 解析失败')
          return
        }

        // 形状不对就别往 UI 传，避免 undefined 到处炸
        if (!isAiStreamEvent(parsed)) {
          handlers.onError('SSE 事件格式错误')
          return
        }

        // 业务优先级：错误 > 结束 > 普通增量/工具
        if (parsed.error) {
          handlers.onError(parsed.error)
        } else if (parsed.done) {
          onDone()
        } else {
          handlers.onEvent(parsed)
        }
      },
      signal,
    )
  } catch (error) {
    // 用户主动取消：不算失败，不要 toast
    if (signal?.aborted || (error instanceof Error && error.name === 'AbortError')) return

    // 断网、DNS、读流中途挂掉等 → 统一交给 onError
    handlers.onError(error instanceof Error ? error.message : 'SSE 请求失败')
  }
}
