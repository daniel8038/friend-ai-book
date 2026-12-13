/**
 * AI 助手对话页
 * - UI 乐观展示用户消息 + 空助手气泡
 * - 流式增量由 streamChat（fetch + SSE）回调拼进 messages
 * - 历史 REST 暂关，上下文用当前页 messages 最近若干条
 */
import { useEffect, useRef, useState } from 'react'
import ChatShell from '@/components/ai/ChatShell'
import ChatMessageList from '@/components/ai/ChatMessageList'
import ChatComposer from '@/components/ai/ChatComposer'
import { WELCOME_MSG, type DisplayMsg } from '@/components/ai/chatTypes'
import { streamChat } from '@/api/ai'
// import { useAiHistory, useClearAiHistory } from '@/hooks/queries/useAiHistory'
import { usePageEnter } from '@/hooks/useGsap'
import { toast } from '@/stores/toast'

const HISTORY_LIMIT = 10

function newId() {
  return crypto.randomUUID()
}

/** 从当前气泡列表抽出可发给后端的 history（不含欢迎语、不含未完成流） */
function toHistoryPayload(messages: DisplayMsg[]) {
  return messages
    .filter((m) => m.id !== 'welcome' && !!m.content && !m.streaming)
    .slice(-HISTORY_LIMIT)
    .map((m) => ({ role: m.role, content: m.content }))
}

export default function AIChat() {
  const pageRef = usePageEnter<HTMLDivElement>()
  // const { data: history, isLoading, isError } = useAiHistory()
  // const clearHistory = useClearAiHistory()

  const [messages, setMessages] = useState<DisplayMsg[]>([WELCOME_MSG])
  const [input, setInput] = useState('')
  const [sending, setSending] = useState(false)
  const [activeTool, setActiveTool] = useState('')

  const abortRef = useRef<AbortController | null>(null)
  const assistantIdRef = useRef('')

  // 离开页面时打断未完成的流，避免 setState on unmounted
  useEffect(() => {
    return () => {
      abortRef.current?.abort()
    }
  }, [])

  const finishAssistant = (assistantId: string) => {
    setActiveTool('')
    setMessages((prev) =>
      prev.map((m) => (m.id === assistantId ? { ...m, streaming: false } : m)),
    )
  }

  const send = async (text?: string) => {
    const message = (text ?? input).trim()
    if (!message || sending) return

    // 先用发送前的列表拼 history，再乐观追加本轮气泡
    const historyPayload = toHistoryPayload(messages)

    const userId = newId()
    const assistantId = newId()
    assistantIdRef.current = assistantId

    setInput('')
    setSending(true)
    setActiveTool('')
    setMessages((prev) => [
      ...prev.filter((m) => m.id !== 'welcome'),
      { id: userId, role: 'user', content: message, tools: [] },
      {
        id: assistantId,
        role: 'assistant',
        content: '',
        tools: [],
        streaming: true,
      },
    ])

    const ctrl = new AbortController()
    abortRef.current = ctrl

    await streamChat(
      message,
      historyPayload,
      {
        onEvent: (ev) => {
          if (ev.tool_call) {
            setActiveTool(ev.tool_call)
            setMessages((prev) =>
              prev.map((m) => {
                if (m.id !== assistantIdRef.current) return m
                if (m.tools.includes(ev.tool_call!)) return m
                return { ...m, tools: [...m.tools, ev.tool_call!] }
              }),
            )
          }
          if (ev.content) {
            setMessages((prev) =>
              prev.map((m) =>
                m.id === assistantIdRef.current
                  ? { ...m, content: m.content + ev.content }
                  : m,
              ),
            )
          }
        },
        onDone: () => {
          finishAssistant(assistantId)
        },
        onError: (msg) => {
          toast.error(msg)
          setActiveTool('')
          setMessages((prev) =>
            prev.map((m) => {
              if (m.id !== assistantId) return m
              return {
                ...m,
                streaming: false,
                // 已有增量则保留；空气泡则写入错误说明
                content: m.content || `抱歉，出错了：${msg}`,
              }
            }),
          )
        },
      },
      ctrl.signal,
    )

    setSending(false)
    abortRef.current = null
    // abort 时 streamChat 不调 onDone：这里兜底关掉 streaming
    setMessages((prev) =>
      prev.map((m) => (m.streaming ? { ...m, streaming: false } : m)),
    )
    setActiveTool('')
  }

  const stop = () => {
    abortRef.current?.abort()
  }

  const handleClear = () => {
    abortRef.current?.abort()
    setSending(false)
    setActiveTool('')
    setMessages([WELCOME_MSG])
  }

  return (
    <ChatShell
      title="AI 助手"
      subtitle="手写 SSE · Eino ReAct"
      pageRef={pageRef}
      headerExtra={
        <button
          type="button"
          className="fb-btn-ghost !h-8 !px-3 text-xs"
          onClick={handleClear}
        >
          清空
        </button>
      }
    >
      <ChatMessageList messages={messages} activeTool={activeTool} />

      <ChatComposer
        input={input}
        onInputChange={setInput}
        sending={sending}
        showSuggestions={messages.length <= 1 && !sending}
        onSend={send}
        onStop={stop}
        footerHint="流式对话 · AI 可直接操作好友数据 · Eino ReAct Agent"
      />
    </ChatShell>
  )
}
