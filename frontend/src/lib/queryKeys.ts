import type { FriendQuery } from '@/types'

/** 统一 Query Key，便于跨页缓存复用与精确失效 */
export const queryKeys = {
  user: {
    all: ['user'] as const,
    profile: () => ['user', 'profile'] as const,
  },
  friends: {
    all: ['friends'] as const,
    lists: () => ['friends', 'list'] as const,
    list: (q: FriendQuery) => ['friends', 'list', q] as const,
    detail: (id: number) => ['friends', 'detail', id] as const,
    cold: (page = 1, pageSize = 5) => ['friends', 'cold', { page, pageSize }] as const,
    accounts: (id: number) => ['friends', 'accounts', id] as const,
  },
  interactions: {
    all: ['interactions'] as const,
    list: (filters: { friendId?: number; page?: number; pageSize?: number }) =>
      ['interactions', 'list', filters] as const,
  },
  reminders: {
    all: ['reminders'] as const,
    today: () => ['reminders', 'today'] as const,
    upcoming: () => ['reminders', 'upcoming'] as const,
  },
  stats: {
    all: ['stats'] as const,
    overview: () => ['stats', 'overview'] as const,
    temp: () => ['stats', 'temp'] as const,
    platform: () => ['stats', 'platform'] as const,
    trend: () => ['stats', 'trend'] as const,
  },
  meta: {
    all: ['meta'] as const,
    groups: () => ['meta', 'groups'] as const,
    tags: () => ['meta', 'tags'] as const,
  },
  ai: {
    all: ['ai'] as const,
    history: () => ['ai', 'history'] as const,
  },
} as const
