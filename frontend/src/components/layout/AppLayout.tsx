/**
 * 应用主布局：左侧导航 + 顶栏 + 内容区
 * - 侧边栏当前项高亮（渐变指示条）
 * - 顶栏展示当前用户，支持快捷退出
 * - Outlet 渲染子路由页面
 */
import { NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useAuthStore } from '@/stores/auth'
import { useProfile } from '@/hooks/queries/useUser'
import { Avatar } from '@/components/ui/Basics'

function NavIcon({ name }: { name: string }) {
  const common = {
    width: 18,
    height: 18,
    viewBox: '0 0 24 24',
    fill: 'none',
    stroke: 'currentColor',
    strokeWidth: 1.7,
    strokeLinecap: 'round' as const,
    strokeLinejoin: 'round' as const,
  }
  if (name === 'dashboard') {
    return (
      <svg {...common}>
        <rect x="3" y="3" width="7" height="9" rx="1.5" />
        <rect x="14" y="3" width="7" height="5" rx="1.5" />
        <rect x="14" y="12" width="7" height="9" rx="1.5" />
        <rect x="3" y="16" width="7" height="5" rx="1.5" />
      </svg>
    )
  }
  if (name === 'friends') {
    return (
      <svg {...common}>
        <path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2" />
        <circle cx="9" cy="7" r="3" />
        <path d="M22 21v-2a4 4 0 0 0-3-3.87" />
        <path d="M16 3.13a4 4 0 0 1 0 7.75" />
      </svg>
    )
  }
  if (name === 'interactions') {
    return (
      <svg {...common}>
        <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" />
      </svg>
    )
  }
  if (name === 'reminders') {
    return (
      <svg {...common}>
        <path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9" />
        <path d="M10.3 21a1.94 1.94 0 0 0 3.4 0" />
      </svg>
    )
  }
  if (name === 'stats') {
    return (
      <svg {...common}>
        <path d="M4 19V5" />
        <path d="M4 19h16" />
        <path d="M8 16v-5" />
        <path d="M12 16V8" />
        <path d="M16 16v-3" />
      </svg>
    )
  }
  return (
    <svg {...common}>
      <path d="M12 3l1.6 4.8L18.5 9.4l-4.9 1.6L12 16l-1.6-5L5.5 9.4l4.9-1.6z" />
    </svg>
  )
}

/** 导航配置（集中管理，便于扩展） */
const NAV_ITEMS = [
  { to: '/dashboard', icon: 'dashboard', label: '仪表盘', hint: '社交圈总览' },
  { to: '/friends', icon: 'friends', label: '好友', hint: '关系管理' },
  { to: '/interactions', icon: 'interactions', label: '互动', hint: '点滴记录' },
  { to: '/reminders', icon: 'reminders', label: '提醒', hint: '生日纪念日' },
  { to: '/stats', icon: 'stats', label: '统计', hint: '数据分析' },
  { to: '/ai', icon: 'ai', label: 'AI 助手', hint: '对话' },
]

export default function AppLayout() {
  const navigate = useNavigate()
  const location = useLocation()
  const user = useAuthStore((s) => s.user)
  const logout = useAuthStore((s) => s.logout)

  // 共享 profile query（与 Profile 页缓存复用）
  useProfile()

  // 退出登录
  const handleLogout = () => {
    logout()
    navigate('/login', { replace: true })
  }

  return (
    <div className="min-h-screen flex bg-ink-950">
      {/* ===== 侧边栏 ===== */}
      <aside className="w-[220px] shrink-0 flex flex-col border-r border-ink-700 bg-white sticky top-0 h-screen">
        {/* Logo */}
        <div className="flex items-center gap-2.5 px-5 h-16">
          <div className="h-8 w-8 rounded-full bg-brand-600 flex items-center justify-center text-white text-xs font-semibold">
            FB
          </div>
          <div className="leading-tight">
            <div className="text-sm font-semibold tracking-wide">FriendBook</div>
            <div className="text-[11px] text-fog-500">关系，慢慢记得住</div>
          </div>
        </div>

        {/* 导航 */}
        <nav className="flex-1 px-3 py-2 flex flex-col gap-0.5 overflow-y-auto">
          {NAV_ITEMS.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              className={({ isActive }) =>
                `flex items-center gap-2.5 px-3 py-2 rounded-lg text-sm transition-colors duration-150 ${
                  isActive
                    ? 'bg-ink-950 text-fog-900 font-medium'
                    : 'text-fog-500 hover:text-fog-900 hover:bg-ink-950/70'
                }`
              }
            >
              <NavIcon name={item.icon} />
              <span>{item.label}</span>
            </NavLink>
          ))}
        </nav>

        {/* 底部用户卡片 */}
        <div className="p-3 border-t border-ink-700">
          <NavLink
            to="/profile"
            className={`flex items-center gap-3 p-2.5 rounded-xl transition-colors ${
              location.pathname === '/profile' ? 'bg-ink-950' : 'hover:bg-ink-950'
            }`}
          >
            <Avatar id={user?.id ?? 0} name={user?.nickname || user?.username || '友'} size={34} />
            <div className="flex-1 min-w-0">
              <div className="text-xs font-medium truncate">{user?.nickname || user?.username}</div>
              <div className="text-[10px] text-fog-500 truncate">@{user?.username}</div>
            </div>
          </NavLink>
          <button
            onClick={handleLogout}
            className="mt-1 w-full h-8 rounded-lg text-xs text-fog-500 hover:text-rose-400 hover:bg-rose-500/10 transition-colors"
          >
            退出登录
          </button>
        </div>
      </aside>

      {/* ===== 内容区 ===== */}
      <main className="flex-1 min-w-0 flex flex-col">
        {/* 顶栏：当前页面标识（依据路由自动推导） */}
        <header className="h-16 shrink-0 flex items-center px-8 border-b border-ink-700 bg-ink-950/90 backdrop-blur-sm sticky top-0 z-10">
          <div>
            <div className="text-sm font-medium text-fog-900">
              {NAV_ITEMS.find((n) => location.pathname.startsWith(n.to))?.label ?? '个人中心'}
            </div>
            <div className="text-[11px] text-fog-500">
              {NAV_ITEMS.find((n) => location.pathname.startsWith(n.to))?.hint ?? '账号与偏好'}
            </div>
          </div>
        </header>

        {/* 页面容器：loading 只占内容区，不动侧栏 */}
        <div className="flex-1 px-8 py-7 overflow-x-hidden relative">
          <Outlet />
        </div>
      </main>
    </div>
  )
}
