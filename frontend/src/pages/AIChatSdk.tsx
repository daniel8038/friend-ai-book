/**
 * AI 助手对话页（Vercel AI SDK）
 * - useChat + FriendBookChatTransport 适配现有 Go SSE
 * - 与 /ai 同业务，便于对照手写实现
 */
import { useEffect, useMemo, useState } from 'react'
import { useChat } from '@ai-sdk/react'
import type { UIMessage } from 'ai'
import ChatShell from '@/components/ai/ChatShell'
import ChatMessageList from '@/components/ai/ChatMessageList'
import ChatComposer from '@/components/ai/ChatComposer'
import { WELCOME_MSG, type DisplayMsg } from '@/components/ai/chatTypes'
import { FriendBookChatTransport } from '@/lib/ai/FriendBookChatTransport'
import { getUIMessageText } from '@/lib/ai/messageText'
import { useAiHistory, useClearAiHistory } from '@/hooks/queries/useAiHistory'
import { usePageEnter } from '@/hooks/useGsap'
import { toast } from '@/stores/toast'
import { queryClient } from '@/lib/queryClient'
import { queryKeys } from '@/lib/queryKeys'

type FriendBookUIMessage = UIMessage<never, { 'friendbook-tool': { name: string } }>

function toDisplay(messages: UIMessage[], toolsByMsg: Record<string, string[]>): DisplayMsg[] {
  if (messages.length === 0) return [WELCOME_MSG]
  return messages.map((m) => ({
    id: m.id,
    role: m.role === 'user' ? 'user' : 'assistant',
    content: getUIMessageText(m),
    tools: toolsByMsg[m.id] ?? [],
    streaming: false,
  }))
}

export default function AIChatSdk() {
  const pageRef = usePageEnter<HTMLDivElement>()
  const { data: history, isLoading, isError } = useAiHistory()
  const clearHistory = useClearAiHistory()
  const [hydrated, setHydrated] = useState(false)
  const [input, setInput] = useState('')
  const [activeTool, setActiveTool] = useState('')
  const [toolsByMsg, setToolsByMsg] = useState<Record<string, string[]>>({})

  const transport = useMemo(() => new FriendBookChatTransport<FriendBookUIMessage>(), [])

  const { messages, setMessages, sendMessage, status, stop, error } = useChat<FriendBookUIMessage>({
    transport,
    onData: (part) => {
      if (part.type === 'data-friendbook-tool') {
        const name = part.data?.name
        if (!name) return
        setActiveTool(name)
      }
    },
    onFinish: () => {
      setActiveTool('')
      void queryClient.invalidateQueries({ queryKey: queryKeys.ai.history() })
    },
    onError: (err) => toast.error(err.message),
  })

  // 工具名绑定到最新助手消息
  useEffect(() => {
    if (!activeTool) return
    const lastAssistant = [...messages].reverse().find((m) => m.role === 'assistant')
    if (!lastAssistant) return
    setToolsByMsg((prev) => {
      const cur = prev[lastAssistant.id] ?? []
      if (cur.includes(activeTool)) return prev
      return { ...prev, [lastAssistant.id]: [...cur, activeTool] }
    })
  }, [activeTool, messages])

  useEffect(() => {
    if (hydrated || isLoading) return
    if (isError) {
      setHydrated(true)
      return
    }
    if (history && history.length > 0) {
      const initial: FriendBookUIMessage[] = history.map((m) => ({
        id: `hist-${m.id}`,
        role: m.role === 'user' ? 'user' : 'assistant',
        parts: [{ type: 'text', text: m.content }],
      }))
      setMessages(initial)
    }
    setHydrated(true)
  }, [history, hydrated, isLoading, isError, setMessages])

  useEffect(() => {
    if (error) toast.error(error.message)
  }, [error])

  const sending = status === 'submitted' || status === 'streaming'
  const display = useMemo(() => {
    const list = toDisplay(messages, toolsByMsg)
    if (sending) {
      const last = list[list.length - 1]
      if (last?.role === 'assistant') {
        list[list.length - 1] = { ...last, streaming: true }
      } else {
        list.push({
          id: 'streaming-placeholder',
          role: 'assistant',
          content: '',
          tools: [],
          streaming: true,
        })
      }
    }
    return list
  }, [messages, toolsByMsg, sending])

  const send = async (text?: string) => {
    const message = (text ?? input).trim()
    if (!message || sending) return
    setInput('')
    await sendMessage({ text: message })
  }

  const handleClear = () => {
    clearHistory.mutate(undefined, {
      onSuccess: () => {
        setMessages([])
        setToolsByMsg({})
        toast.success('对话已清空')
      },
      onError: (e) => toast.error((e as Error).message),
    })
  }

  return (
    <ChatShell
      title="AI 助手 (SDK)"
      subtitle="Vercel AI SDK · useChat + 自定义 Transport"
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
        <ChatMessageList messages={display} activeTool={activeTool} />
      )}

      <ChatComposer
        input={input}
        onInputChange={setInput}
        sending={sending}
        showSuggestions={hydrated && messages.length === 0 && !sending}
        onSend={send}
        onStop={() => void stop()}
        footerHint="AI SDK 流式 · 同一后端 SSE · 自定义 FriendBookChatTransport"
      />
    </ChatShell>
  )
}
