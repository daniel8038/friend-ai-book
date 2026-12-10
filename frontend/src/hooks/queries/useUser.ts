import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { authApi } from '@/api/auth'
import { queryKeys } from '@/lib/queryKeys'
import { useAuthStore } from '@/stores/auth'

export function useProfile(enabled = true) {
  const setUser = useAuthStore((s) => s.setUser)
  return useQuery({
    queryKey: queryKeys.user.profile(),
    queryFn: async () => {
      const user = await authApi.profile()
      setUser(user)
      return user
    },
    enabled,
    staleTime: 2 * 60_000,
  })
}

export function useUpdateProfile() {
  const qc = useQueryClient()
  const setUser = useAuthStore((s) => s.setUser)
  return useMutation({
    mutationFn: (payload: { nickname?: string; avatar?: string; bio?: string }) =>
      authApi.updateProfile(payload),
    onSuccess: async () => {
      const fresh = await authApi.profile()
      setUser(fresh)
      qc.setQueryData(queryKeys.user.profile(), fresh)
    },
  })
}

export function useChangePassword() {
  return useMutation({
    mutationFn: (payload: { old_password: string; new_password: string }) =>
      authApi.changePassword(payload),
  })
}
