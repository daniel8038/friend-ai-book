/**
 * 应用根组件：路由表 + 鉴权守卫 + 懒加载分页
 */
import { lazy, Suspense, type ReactNode } from 'react'
import { Navigate, Route, Routes, useLocation } from 'react-router-dom'
import { authSnapshot } from '@/stores/auth'
import AppLayout from '@/components/layout/AppLayout'
import ToastHost from '@/components/ToastHost'
import { PageLoading } from '@/components/ui/Basics'

const Login = lazy(() => import('@/pages/Login'))
const Dashboard = lazy(() => import('@/pages/Dashboard'))
const Friends = lazy(() => import('@/pages/Friends'))
const FriendDetail = lazy(() => import('@/pages/FriendDetail'))
const Interactions = lazy(() => import('@/pages/Interactions'))
const Reminders = lazy(() => import('@/pages/Reminders'))
const Stats = lazy(() => import('@/pages/Stats'))
const AIChat = lazy(() => import('@/pages/AIChat'))
const AIChatSdk = lazy(() => import('@/pages/AIChatSdk'))
const Profile = lazy(() => import('@/pages/Profile'))

function RequireAuth({ children }: { children: ReactNode }) {
  const location = useLocation()
  if (!authSnapshot().isAuthenticated()) {
    return <Navigate to="/login" state={{ from: location.pathname }} replace />
  }
  return <>{children}</>
}

function PageFallback() {
  return (
    <div className="py-20">
      <PageLoading text="加载页面…" />
    </div>
  )
}

export default function App() {
  return (
    <>
      <Suspense fallback={<PageFallback />}>
        <Routes>
          <Route path="/login" element={<Login />} />

          <Route
            element={
              <RequireAuth>
                <AppLayout />
              </RequireAuth>
            }
          >
            <Route path="/dashboard" element={<Dashboard />} />
            <Route path="/friends" element={<Friends />} />
            <Route path="/friends/:id" element={<FriendDetail />} />
            <Route path="/interactions" element={<Interactions />} />
            <Route path="/reminders" element={<Reminders />} />
            <Route path="/stats" element={<Stats />} />
            <Route path="/ai" element={<AIChat />} />
            <Route path="/ai-sdk" element={<AIChatSdk />} />
            <Route path="/profile" element={<Profile />} />
          </Route>

          <Route path="*" element={<Navigate to="/dashboard" replace />} />
        </Routes>
      </Suspense>

      <ToastHost />
    </>
  )
}
