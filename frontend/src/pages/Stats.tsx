/**
 * 数据统计页：与 Dashboard 共享 TanStack Query 缓存
 */
import { lazy, Suspense } from 'react'
import { usePageEnter } from '@/hooks/useGsap'
import { PageLoading } from '@/components/ui/Basics'
import { useTempDist, usePlatformDist, useInteractionTrend } from '@/hooks/queries/useStats'

const TempBars = lazy(() => import('@/components/charts/TempBars'))
const TrendChart = lazy(() => import('@/components/charts/TrendChart'))
const PlatformDonut = lazy(() => import('@/components/charts/PlatformDonut'))

export default function Stats() {
  const pageRef = usePageEnter<HTMLDivElement>()
  const tempQ = useTempDist()
  const trendQ = useInteractionTrend()
  const platformQ = usePlatformDist()

  const tempDist = tempQ.data ?? null
  const trend = trendQ.data ?? null
  const platforms = platformQ.data ?? null

  const tempTotal = tempDist
    ? tempDist.hot + tempDist.warm + tempDist.mild + tempDist.cool + tempDist.cold
    : 0
  const healthyPct =
    tempTotal > 0 ? Math.round((((tempDist!.hot + tempDist!.warm) / tempTotal) * 100)) : 0
  const trendTotal = trend?.reduce((s, d) => s + d.count, 0) ?? 0

  return (
    <div ref={pageRef} className="page-enter max-w-6xl mx-auto">
      <h1 className="text-xl font-bold mb-1">数据统计</h1>
      <p className="text-xs text-fog-500 mb-7">
        用数据读懂你的社交圈（后端 Redis 缓存 5 分钟，前端 Query staleTime 对齐）
      </p>

      <div className="grid grid-cols-3 gap-4 mb-5">
        <div data-stagger className="fb-card p-5">
          <p className="text-xs text-fog-500">关系健康度</p>
          <p className="mt-1.5 text-3xl font-bold text-brand-400 tabular-nums">
            {tempDist ? `${healthyPct}%` : '—'}
          </p>
          <p className="mt-1 text-[11px] text-fog-500">「夯 + 热」档好友占比</p>
        </div>
        <div data-stagger className="fb-card p-5">
          <p className="text-xs text-fog-500">30 天互动总量</p>
          <p className="mt-1.5 text-3xl font-bold text-sky-400 tabular-nums">{trend ? trendTotal : '—'}</p>
          <p className="mt-1 text-[11px] text-fog-500">平均 {(trend ? (trendTotal / 30).toFixed(1) : '—')} 次/天</p>
        </div>
        <div data-stagger className="fb-card p-5">
          <p className="text-xs text-fog-500">在册平台账号</p>
          <p className="mt-1.5 text-3xl font-bold text-violet-400 tabular-nums">
            {platforms ? platforms.reduce((s, p) => s + p.count, 0) : '—'}
          </p>
          <p className="mt-1 text-[11px] text-fog-500">{platforms ? `${platforms.length} 个平台` : ''}</p>
        </div>
      </div>

      <div className="grid lg:grid-cols-5 gap-4 mb-4">
        <div data-stagger className="fb-card p-5 lg:col-span-3">
          <h2 className="text-sm font-semibold mb-4">近 30 天互动趋势</h2>
          {trend ? (
            <Suspense fallback={<PageLoading />}>
              <TrendChart data={trend} />
            </Suspense>
          ) : (
            <PageLoading />
          )}
        </div>
        <div data-stagger className="fb-card p-5 lg:col-span-2">
          <h2 className="text-sm font-semibold mb-4">关系温度分布</h2>
          {tempDist ? (
            <Suspense fallback={<PageLoading />}>
              <TempBars data={tempDist} />
            </Suspense>
          ) : (
            <PageLoading />
          )}
        </div>
      </div>

      <div data-stagger className="fb-card p-5">
        <h2 className="text-sm font-semibold mb-4">好友平台分布</h2>
        {platforms ? (
          <Suspense fallback={<PageLoading />}>
            <PlatformDonut data={platforms} />
          </Suspense>
        ) : (
          <PageLoading />
        )}
      </div>
    </div>
  )
}
