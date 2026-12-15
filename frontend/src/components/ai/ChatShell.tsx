import type { ReactNode, Ref } from 'react'

interface Props {
  title: string
  subtitle: string
  pageRef?: Ref<HTMLDivElement>
  headerExtra?: ReactNode
  children: ReactNode
}

export default function ChatShell({ title, subtitle, pageRef, headerExtra, children }: Props) {
  return (
    <div ref={pageRef} className="page-enter max-w-3xl mx-auto h-[calc(100vh-8rem)] flex flex-col">
      <div className="flex items-center gap-3.5 pb-4 border-b border-ink-700/50">
        <div className="relative h-11 w-11 rounded-full bg-brand-600 text-white flex items-center justify-center text-sm font-semibold">
          AI
          <span className="absolute -right-0.5 -bottom-0.5 h-3 w-3 rounded-full bg-emerald-500 border-2 border-white" />
        </div>
        <div className="flex-1 min-w-0">
          <h1 className="text-base font-bold">{title}</h1>
          <p className="text-[11px] text-fog-500">{subtitle}</p>
        </div>
        {headerExtra}
      </div>
      {children}
    </div>
  )
}
