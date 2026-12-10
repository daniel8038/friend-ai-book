import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { interactionApi } from '@/api/data'
import { queryKeys } from '@/lib/queryKeys'
import type { InteractionPayload } from '@/types'

export function useInteractions(friendId?: number, page = 1, pageSize = 15) {
  return useQuery({
    queryKey: queryKeys.interactions.list({ friendId: friendId || undefined, page, pageSize }),
    queryFn: () => interactionApi.list(friendId || undefined, page, pageSize),
    placeholderData: (prev) => prev,
  })
}

function invalidateAfterInteraction(qc: ReturnType<typeof useQueryClient>, friendId?: number) {
  void qc.invalidateQueries({ queryKey: queryKeys.interactions.all })
  void qc.invalidateQueries({ queryKey: queryKeys.friends.all })
  void qc.invalidateQueries({ queryKey: queryKeys.stats.all })
  if (friendId) {
    void qc.invalidateQueries({ queryKey: queryKeys.friends.detail(friendId) })
  }
}

export function useCreateInteraction() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (payload: InteractionPayload) => interactionApi.create(payload),
    onSuccess: (_d, payload) => invalidateAfterInteraction(qc, payload.friend_id),
  })
}

export function useDeleteInteraction() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id }: { id: number; friendId?: number }) => interactionApi.remove(id),
    onSuccess: (_d, { friendId }) => invalidateAfterInteraction(qc, friendId),
  })
}
