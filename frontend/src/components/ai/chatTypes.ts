/** 共享聊天气泡展示模型（手写页 / SDK 页统一） */
export interface DisplayMsg {
  id: string
  role: 'user' | 'assistant'
  content: string
  tools: string[]
  streaming?: boolean
}

export const SUGGESTIONS = [
  { icon: '🔍', text: '帮我看看哪些好友关系变凉了' },
  { icon: '➕', text: '帮我加一个好友：张三，微信号 zhangsan_wx，好感度 80' },
  { icon: '📊', text: '分析一下我的社交圈健康状况' },
  { icon: '🎂', text: '最近有谁要过生日吗' },
  { icon: '🌡', text: '列出好感度最高的 5 位好友' },
] as const

export const WELCOME_MSG: DisplayMsg = {
  id: 'welcome',
  role: 'assistant',
  content:
    '你好呀，我是 FriendBook AI 助手 👋\n\n我可以直接帮你管理好友：增删改查、调好感度、记录互动、分析社交圈……\n试试对我说「加一个好友张三」或点击下方建议指令。',
  tools: [],
}
