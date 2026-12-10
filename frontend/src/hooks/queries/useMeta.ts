import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { groupApi, tagApi } from '@/api/meta'
import { queryKeys } from '@/lib/queryKeys'

export function useGroups(enabled = true) {
  return useQuery({
    queryKey: queryKeys.meta.groups(),
    queryFn: async () => {
      const res = await groupApi.list()
      return res.list ?? []
    },
    enabled,
    staleTime: 10 * 60_000,
  })
}

export function useTags(enabled = true) {
  return useQuery({
    queryKey: queryKeys.meta.tags(),
    queryFn: async () => {
      const res = await tagApi.list()
      return res.list ?? []
    },
    enabled,
    staleTime: 10 * 60_000,
  })
}

export function useCreateGroup() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (name: string) => groupApi.create(name),
    onSuccess: () => void qc.invalidateQueries({ queryKey: queryKeys.meta.groups() }),
  })
}

export function useDeleteGroup() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => groupApi.remove(id),
    onSuccess: () => void qc.invalidateQueries({ queryKey: queryKeys.meta.groups() }),
  })
}

export function useCreateTag() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (name: string) => tagApi.create(name),
    onSuccess: () => void qc.invalidateQueries({ queryKey: queryKeys.meta.tags() }),
  })
}

export function useDeleteTag() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => tagApi.remove(id),
    onSuccess: () => void qc.invalidateQueries({ queryKey: queryKeys.meta.tags() }),
  })
}
