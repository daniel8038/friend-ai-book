/**
 * AI 助手对话页
 * - 进入时用 TanStack Query 拉历史
 * - 发送走 SSE 流式；结束后失效 history 缓存
 */
import { useEffect, useRef, useState } from 'react'
import ChatShell from '@/components/ai/ChatShell'
import ChatMessageList from '@/components/ai/ChatMessageList'
import ChatComposer from '@/components/ai/ChatComposer'
import { WELCOME_MSG, type DisplayMsg } from '@/components/ai/chatTypes'
import { streamChat } from '@/api/ai'
import { useAiHistory, useClearAiHistory } from '@/hooks/queries/useAiHistory'
import { usePageEnter } from '@/hooks/useGsap'
import { toast } from '@/stores/toast'
import { queryClient } from '@/lib/queryClient'
import { queryKeys } from '@/lib/queryKeys'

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
  const { data: history, isLoading, isError } = useAiHistory()
  const clearHistory = useClearAiHistory()

  const [messages, setMessages] = useState<DisplayMsg[]>([])
  const [hydrated, setHydrated] = useState(false)
  const [input, setInput] = useState('')
  const [sending, setSending] = useState(false)
  const [activeTool, setActiveTool] = useState('')

  const abortRef = useRef<AbortController | null>(null)
  const assistantIdRef = useRef('')

  // 历史只灌一次，避免发送后 invalidate 把本地正在聊的气泡冲掉
  useEffect(() => {
    if (hydrated || isLoading) return
    if (isError) {
      setMessages([WELCOME_MSG])
      setHydrated(true)
      return
    }
    if (history && history.length > 0) {
      setMessages(
        history.map((m) => ({
          id: `hist-${m.id}`,
          role: (m.role === 'user' ? 'user' : 'assistant') as DisplayMsg['role'],
          content: m.content,
          tools: [],
        })),
      )
    } else {
      setMessages([WELCOME_MSG])
    }
    setHydrated(true)
  }, [history, hydrated, isLoading, isError])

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
          // 只刷新缓存，不重新 hydrate 本地列表
          void queryClient.invalidateQueries({ queryKey: queryKeys.ai.history() })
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
    clearHistory.mutate(undefined, {
      onSuccess: () => {
        setMessages([WELCOME_MSG])
        toast.success('对话已清空')
      },
      onError: (e) => toast.error((e as Error).message),
    })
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
          disabled={clearHistory.isPending || sending}
          onClick={handleClear}
        >
          清空
        </button>
      }
    >
      {!hydrated ? (
        <div className="flex-1 flex items-center justify-center text-xs text-fog-500">
          加载对话历史…
        </div>
      ) : (
        <ChatMessageList messages={messages} activeTool={activeTool} />
      )}

      <ChatComposer
        input={input}
        onInputChange={setInput}
        sending={sending}
        showSuggestions={hydrated && messages.length <= 1 && !sending}
        onSend={send}
        onStop={stop}
        footerHint="流式对话 · 历史已持久化 · Eino ReAct Agent"
      />
    </ChatShell>
  )
}
