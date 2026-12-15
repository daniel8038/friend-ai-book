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

function Lazy({ children }: { children: ReactNode }) {
  return <Suspense fallback={<PageFallback />}>{children}</Suspense>
}

export default function App() {
  return (
    <>
      <Routes>
        {/* 登录单独 Suspense，避免整页只剩背景 */}
        <Route
          path="/login"
          element={
            <Lazy>
              <Login />
            </Lazy>
          }
        />

        {/* 布局常驻；懒加载只发生在 Outlet 内，侧边栏不会被 loading 盖住 */}
        <Route
          element={
            <RequireAuth>
              <AppLayout />
            </RequireAuth>
          }
        >
          <Route path="/dashboard" element={<Lazy><Dashboard /></Lazy>} />
          <Route path="/friends" element={<Lazy><Friends /></Lazy>} />
          <Route path="/friends/:id" element={<Lazy><FriendDetail /></Lazy>} />
          <Route path="/interactions" element={<Lazy><Interactions /></Lazy>} />
          <Route path="/reminders" element={<Lazy><Reminders /></Lazy>} />
          <Route path="/stats" element={<Lazy><Stats /></Lazy>} />
          <Route path="/ai" element={<Lazy><AIChat /></Lazy>} />
          <Route path="/profile" element={<Lazy><Profile /></Lazy>} />
        </Route>

        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Routes>

      <ToastHost />
    </>
  )
}
