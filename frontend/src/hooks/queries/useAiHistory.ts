import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { aiHistoryApi } from '@/api/ai'
import { queryKeys } from '@/lib/queryKeys'

export function useAiHistory() {
  return useQuery({
    queryKey: queryKeys.ai.history(),
    queryFn: async () => {
      const res = await aiHistoryApi.list()
      return res.list ?? []
    },
    staleTime: 30_000,
  })
}

export function useClearAiHistory() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => aiHistoryApi.clear(),
    onSuccess: () => void qc.invalidateQueries({ queryKey: queryKeys.ai.history() }),
  })
}
