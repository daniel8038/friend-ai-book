/**
 * AI 助手对话页（手写 SSE）
 * - fetch + ReadableStream 解析 FriendBook SSE
 * - 历史经 TanStack Query 加载
 */
import { useEffect, useRef, useState } from 'react'
import { generateId } from 'ai'
import ChatShell from '@/components/ai/ChatShell'
import ChatMessageList from '@/components/ai/ChatMessageList'
import ChatComposer from '@/components/ai/ChatComposer'
import { WELCOME_MSG, type DisplayMsg } from '@/components/ai/chatTypes'
import { streamChat } from '@/lib/ai/streamChat'
import { useAiHistory, useClearAiHistory } from '@/hooks/queries/useAiHistory'
import { usePageEnter } from '@/hooks/useGsap'
import { toast } from '@/stores/toast'
import type { ChatMessage } from '@/types'
import { queryClient } from '@/lib/queryClient'
import { queryKeys } from '@/lib/queryKeys'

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
  const assistantIdRef = useRef<string>('')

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
          role: m.role as 'user' | 'assistant',
          content: m.content,
          tools: [],
        })),
      )
    } else {
      setMessages([WELCOME_MSG])
    }
    setHydrated(true)
  }, [history, hydrated, isLoading, isError])

  const send = async (text?: string) => {
    const message = (text ?? input).trim()
    if (!message || sending) return

    setInput('')
    setSending(true)

    const historyPayload: ChatMessage[] = messages
      .filter((m) => m.content && !m.streaming && m.id !== 'welcome')
      .slice(-10)
      .map((m) => ({ role: m.role, content: m.content }))

    const userId = generateId()
    const assistantId = generateId()
    assistantIdRef.current = assistantId

    setMessages((prev) => [
      ...prev.filter((m) => m.id !== 'welcome' || prev.length > 1),
      { id: userId, role: 'user', content: message, tools: [] },
      { id: assistantId, role: 'assistant', content: '', tools: [], streaming: true },
    ])

    const ctrl = new AbortController()
    abortRef.current = ctrl

    await streamChat(
      message,
      historyPayload,
      {
        onEvent: (ev) => {
          if (ev.done) return
          if (ev.tool_call) {
            setActiveTool(ev.tool_call)
            setMessages((prev) =>
              prev.map((m) =>
                m.id === assistantIdRef.current && !m.tools.includes(ev.tool_call!)
                  ? { ...m, tools: [...m.tools, ev.tool_call!] }
                  : m,
              ),
            )
          }
          if (ev.content) {
            setMessages((prev) =>
              prev.map((m) =>
                m.id === assistantIdRef.current ? { ...m, content: m.content + ev.content } : m,
              ),
            )
          }
        },
        onDone: () => {
          setActiveTool('')
          setMessages((prev) => prev.map((m) => (m.streaming ? { ...m, streaming: false } : m)))
          void queryClient.invalidateQueries({ queryKey: queryKeys.ai.history() })
        },
        onError: (msg) => {
          toast.error(msg)
          setMessages((prev) => [
            ...prev.filter((m) => !(m.streaming && !m.content)),
            {
              id: generateId(),
              role: 'assistant',
              content: `抱歉，出错了：${msg}`,
              tools: [],
            },
          ])
        },
      },
      ctrl.signal,
    )

    setSending(false)
    abortRef.current = null
  }

  const stop = () => {
    abortRef.current?.abort()
    setSending(false)
    setActiveTool('')
  }

  const handleClear = () => {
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
      subtitle="手写 SSE · Eino ReAct Agent"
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
        <div className="flex-1 flex items-center justify-center text-xs text-fog-500">加载对话历史…</div>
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
        footerHint="手写流式 · AI 可直接操作好友数据 · 由 Eino ReAct Agent 驱动"
      />
    </ChatShell>
  )
}
