import { useQuery } from '@tanstack/react-query'
import { statsApi } from '@/api/data'
import { queryKeys } from '@/lib/queryKeys'

export function useStatsOverview() {
  return useQuery({
    queryKey: queryKeys.stats.overview(),
    queryFn: () => statsApi.overview(),
  })
}

export function useTempDist() {
  return useQuery({
    queryKey: queryKeys.stats.temp(),
    queryFn: () => statsApi.tempDist(),
  })
}

export function usePlatformDist() {
  return useQuery({
    queryKey: queryKeys.stats.platform(),
    queryFn: async () => {
      const res = await statsApi.platformDist()
      return res.list ?? []
    },
  })
}

export function useInteractionTrend() {
  return useQuery({
    queryKey: queryKeys.stats.trend(),
    queryFn: async () => {
      const res = await statsApi.trend()
      return res.list ?? []
    },
  })
}
