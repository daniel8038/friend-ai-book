import { memo, lazy, Suspense, useEffect, useRef } from 'react'
import type { DisplayMsg } from './chatTypes'

const Markdown = lazy(() => import('@/components/Markdown'))

const MessageBubble = memo(function MessageBubble({ m }: { m: DisplayMsg }) {
  return (
    <div className={`flex gap-3 ${m.role === 'user' ? 'flex-row-reverse' : ''}`}>
      <div
        className={`h-8 w-8 shrink-0 rounded-xl flex items-center justify-center text-sm ${
          m.role === 'user'
            ? 'bg-ink-700 text-fog-700'
            : 'bg-gradient-to-br from-violet-400 to-brand-600'
        }`}
      >
        {m.role === 'user' ? '我' : '✨'}
      </div>

      <div className={`max-w-[78%] flex flex-col gap-1.5 ${m.role === 'user' ? 'items-end' : ''}`}>
        {m.tools.length > 0 && (
          <div className="flex flex-wrap gap-1.5">
            {m.tools.map((t) => (
              <span
                key={t}
                className="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg text-[10px] font-medium bg-sky-500/10 border border-sky-500/30 text-sky-300"
              >
                🔧 {t}
              </span>
            ))}
          </div>
        )}

        <div
          className={`px-4 py-3 rounded-2xl text-sm leading-relaxed break-words ${
            m.role === 'user'
              ? 'bg-gradient-to-r from-brand-500 to-brand-600 text-white rounded-tr-md whitespace-pre-wrap'
              : 'bg-ink-800 border border-ink-700/60 rounded-tl-md'
          } ${m.streaming && !m.content ? 'ai-caret' : ''}`}
        >
          {m.role === 'assistant' ? (
            <>
              {m.content ? (
                m.streaming ? (
                  <span className="whitespace-pre-wrap">{m.content}</span>
                ) : (
                  <Suspense fallback={<span className="whitespace-pre-wrap">{m.content}</span>}>
                    <Markdown content={m.content} />
                  </Suspense>
                )
              ) : m.streaming ? (
                ''
              ) : (
                '…'
              )}
              {m.streaming && m.content && <span className="ai-caret" />}
            </>
          ) : (
            m.content
          )}
        </div>
      </div>
    </div>
  )
})

interface Props {
  messages: DisplayMsg[]
  activeTool?: string
}

export default function ChatMessageList({ messages, activeTool }: Props) {
  const bottomRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth', block: 'end' })
  }, [messages, activeTool])

  return (
    <div className="flex-1 overflow-y-auto py-5 flex flex-col gap-5 pr-1">
      {messages.map((m) => (
        <MessageBubble key={m.id} m={m} />
      ))}

      {activeTool && (
        <div className="flex gap-3">
          <div className="h-8 w-8 shrink-0 rounded-xl bg-gradient-to-br from-violet-400 to-brand-600 flex items-center justify-center text-sm">
            ✨
          </div>
          <div className="px-4 py-2.5 rounded-2xl rounded-tl-md bg-ink-800 border border-sky-500/30 text-xs text-sky-300 flex items-center gap-2">
            <span className="h-1.5 w-1.5 rounded-full bg-sky-400 animate-pulse-soft" />
            正在调用工具 <code className="text-sky-200 bg-sky-500/10 px-1.5 py-0.5 rounded">{activeTool}</code>
          </div>
        </div>
      )}

      <div ref={bottomRef} />
    </div>
  )
}
