import { QueryClient } from '@tanstack/react-query'

/** 全局 QueryClient：统计类接口对齐后端约 5 分钟缓存体感 */
export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 5 * 60_000,
      gcTime: 30 * 60_000,
      retry: 1,
      refetchOnWindowFocus: false,
    },
    mutations: {
      retry: 0,
    },
  },
})
