import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { friendApi } from '@/api/friends'
import { queryKeys } from '@/lib/queryKeys'
import type {
  AccountParam,
  CreateFriendPayload,
  FriendQuery,
  UpdateFriendPayload,
} from '@/types'

export function useFriendsList(query: FriendQuery) {
  return useQuery({
    queryKey: queryKeys.friends.list(query),
    queryFn: () => friendApi.list(query),
    placeholderData: (prev) => prev,
  })
}

export function useFriendDetail(id: number, enabled = true) {
  return useQuery({
    queryKey: queryKeys.friends.detail(id),
    queryFn: () => friendApi.detail(id),
    enabled: enabled && id > 0,
  })
}

export function useColdFriends(page = 1, pageSize = 5) {
  return useQuery({
    queryKey: queryKeys.friends.cold(page, pageSize),
    queryFn: async () => {
      const res = await friendApi.cold(page, pageSize)
      return { ...res, list: res.list ?? [] }
    },
  })
}

export function useFriendAccounts(id: number, enabled = true) {
  return useQuery({
    queryKey: queryKeys.friends.accounts(id),
    queryFn: async () => {
      const res = await friendApi.accounts(id)
      return res.list ?? []
    },
    enabled: enabled && id > 0,
  })
}

function invalidateFriendGraphs(qc: ReturnType<typeof useQueryClient>) {
  void qc.invalidateQueries({ queryKey: queryKeys.friends.all })
  void qc.invalidateQueries({ queryKey: queryKeys.stats.all })
  void qc.invalidateQueries({ queryKey: queryKeys.reminders.all })
}

export function useCreateFriend() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (payload: CreateFriendPayload) => friendApi.create(payload),
    onSuccess: () => invalidateFriendGraphs(qc),
  })
}

export function useUpdateFriend() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }: { id: number; payload: UpdateFriendPayload }) =>
      friendApi.update(id, payload),
    onSuccess: (_d, { id }) => {
      void qc.invalidateQueries({ queryKey: queryKeys.friends.detail(id) })
      void qc.invalidateQueries({ queryKey: queryKeys.friends.lists() })
    },
  })
}

export function useDeleteFriend() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => friendApi.remove(id),
    onSuccess: () => invalidateFriendGraphs(qc),
  })
}

export function useAdjustFavor() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, favorability }: { id: number; favorability: number }) =>
      friendApi.adjustFavor(id, favorability),
    onSuccess: (res, { id }) => {
      if (res) {
        qc.setQueriesData({ queryKey: queryKeys.friends.lists() }, (old: unknown) => {
          if (!old || typeof old !== 'object' || !('list' in old)) return old
          const data = old as { list: Array<{ id: number; favorability: number; temperature: number }> }
          return {
            ...data,
            list: data.list.map((f) =>
              f.id === id ? { ...f, favorability: res.favorability, temperature: res.temperature } : f,
            ),
          }
        })
      }
      void qc.invalidateQueries({ queryKey: queryKeys.friends.detail(id) })
      void qc.invalidateQueries({ queryKey: queryKeys.stats.all })
      void qc.invalidateQueries({ queryKey: queryKeys.friends.cold() })
    },
  })
}

export function useAddAccount() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }: { id: number; payload: AccountParam }) =>
      friendApi.addAccount(id, payload),
    onSuccess: (_d, { id }) => {
      void qc.invalidateQueries({ queryKey: queryKeys.friends.accounts(id) })
      void qc.invalidateQueries({ queryKey: queryKeys.friends.detail(id) })
      void qc.invalidateQueries({ queryKey: queryKeys.stats.platform() })
    },
  })
}

export function useImportFriends() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (file: File) => friendApi.importCsv(file),
    onSuccess: () => invalidateFriendGraphs(qc),
  })
}
