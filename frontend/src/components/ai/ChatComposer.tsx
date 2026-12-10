import type { FormEvent } from 'react'
import { SUGGESTIONS } from './chatTypes'

interface Props {
  input: string
  onInputChange: (v: string) => void
  sending: boolean
  showSuggestions: boolean
  onSend: (text?: string) => void
  onStop: () => void
  footerHint?: string
}

export default function ChatComposer({
  input,
  onInputChange,
  sending,
  showSuggestions,
  onSend,
  onStop,
  footerHint = 'AI 可直接操作你的好友数据 · 请勿输入敏感信息',
}: Props) {
  const onSubmit = (e: FormEvent) => {
    e.preventDefault()
    onSend()
  }

  return (
    <>
      {showSuggestions && (
        <div className="flex flex-wrap gap-2 pb-3">
          {SUGGESTIONS.map((s) => (
            <button
              key={s.text}
              type="button"
              className="px-3 py-1.5 rounded-xl text-xs bg-ink-800/80 border border-ink-700/60 text-fog-700 hover:border-brand-500/40 hover:text-brand-400 transition-all"
              onClick={() => onSend(s.text)}
            >
              {s.icon} {s.text}
            </button>
          ))}
        </div>
      )}

      <form onSubmit={onSubmit} className="flex gap-2.5 pt-3 border-t border-ink-700/50">
        <input
          className="fb-input flex-1 !h-12"
          placeholder={sending ? 'AI 正在回复…' : '对我说：帮我加个好友 / 谁快过生日了 / 分析我的社交圈…'}
          value={input}
          onChange={(e) => onInputChange(e.target.value)}
          disabled={sending}
        />
        {sending ? (
          <button type="button" className="fb-btn-ghost !h-12 w-24" onClick={onStop}>
            ■ 停止
          </button>
        ) : (
          <button type="submit" className="fb-btn-primary !h-12 w-24" disabled={!input.trim()}>
            发送
          </button>
        )}
      </form>
      <p className="pt-2 text-center text-[10px] text-fog-300">{footerHint}</p>
    </>
  )
}
