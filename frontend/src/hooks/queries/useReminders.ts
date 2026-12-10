import { useQuery } from '@tanstack/react-query'
import { reminderApi } from '@/api/data'
import { queryKeys } from '@/lib/queryKeys'

export function useTodayReminders() {
  return useQuery({
    queryKey: queryKeys.reminders.today(),
    queryFn: async () => {
      const res = await reminderApi.today()
      return res.list ?? []
    },
  })
}

export function useUpcomingReminders() {
  return useQuery({
    queryKey: queryKeys.reminders.upcoming(),
    queryFn: async () => {
      const res = await reminderApi.upcoming()
      return res.list ?? []
    },
  })
}
