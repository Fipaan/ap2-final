import Cookies from 'js-cookie'

const BASE = ''

async function req<T>(path: string, init?: RequestInit): Promise<T> {
  const token = Cookies.get('token')
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(init?.headers as Record<string, string>),
  }
  if (token) headers['Authorization'] = `Bearer ${token}`

  const res = await fetch(BASE + path, { ...init, headers })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(err.error || res.statusText)
  }
  return res.json()
}

// ── Auth ──────────────────────────────────────────────────────────────────────

export const authApi = {
  register: (email: string, username: string, password: string) =>
    req('/api/auth/register', { method: 'POST', body: JSON.stringify({ email, username, password }) }),

  login: (email: string, password: string) =>
    req<{ session: { token: string; expires_at: string; user_id: string } }>(
      '/api/auth/login', { method: 'POST', body: JSON.stringify({ email, password }) }
    ),

  logout: (token: string) =>
    req('/api/auth/logout', { method: 'POST', body: JSON.stringify({ token }) }),

  me: () => req<{ user: import('@/types').User }>('/api/auth/me'),
}

// ── Fandoms ───────────────────────────────────────────────────────────────────

export const fandomApi = {
  list: (page = 1, limit = 20) =>
    req<import('@/types').PaginatedFandoms>(`/api/fandoms?page=${page}&limit=${limit}`),

  get: (id: string) =>
    req<{ fandom: import('@/types').Fandom }>(`/api/fandoms/${id}`),

  create: (name: string, description: string, imageUrl: string) =>
    req<{ fandom: import('@/types').Fandom }>('/api/fandoms', {
      method: 'POST',
      body: JSON.stringify({ name, description, image_url: imageUrl }),
    }),

  update: (id: string, data: Partial<{ name: string; description: string; image_url: string }>) =>
    req<{ fandom: import('@/types').Fandom }>(`/api/fandoms/${id}`, {
      method: 'PATCH',
      body: JSON.stringify({ id, ...data }),
    }),

  delete: (id: string) =>
    req(`/api/fandoms/${id}`, { method: 'DELETE' }),
}

// ── Threads ───────────────────────────────────────────────────────────────────

export const threadApi = {
  list: (fandomId: string, page = 1, limit = 20) =>
    req<import('@/types').PaginatedThreads>(`/api/threads?fandom_id=${fandomId}&page=${page}&limit=${limit}`),

  get: (id: string) =>
    req<{ thread: import('@/types').Thread }>(`/api/threads/${id}`),

  create: (fandomId: string, title: string) =>
    req<{ thread: import('@/types').Thread }>('/api/threads', {
      method: 'POST',
      body: JSON.stringify({ fandom_id: fandomId, title }),
    }),

  pin: (id: string, pinned: boolean) =>
    req<{ thread: import('@/types').Thread }>(`/api/threads/${id}/pin`, {
      method: 'PATCH',
      body: JSON.stringify({ pinned }),
    }),

  delete: (id: string) =>
    req(`/api/threads/${id}`, { method: 'DELETE' }),
}

// ── Messages ──────────────────────────────────────────────────────────────────

export const messageApi = {
  list: (threadId: string, page = 1, limit = 50) =>
    req<import('@/types').PaginatedMessages>(`/api/messages?thread_id=${threadId}&page=${page}&limit=${limit}`),

  create: (threadId: string, content: string) =>
    req<{ message: import('@/types').Message }>('/api/messages', {
      method: 'POST',
      body: JSON.stringify({ thread_id: threadId, content }),
    }),

  delete: (id: string) =>
    req(`/api/messages/${id}`, { method: 'DELETE' }),
}

// ── Groups ────────────────────────────────────────────────────────────────────

export const groupApi = {
  list: (fandomId: string, page = 1, limit = 20) =>
    req<import('@/types').PaginatedGroups>(`/api/groups?fandom_id=${fandomId}&page=${page}&limit=${limit}`),

  get: (id: string) =>
    req<{ group: import('@/types').Group }>(`/api/groups/${id}`),

  create: (fandomId: string, name: string, description: string) =>
    req<{ group: import('@/types').Group }>('/api/groups', {
      method: 'POST',
      body: JSON.stringify({ fandom_id: fandomId, name, description }),
    }),

  members: (groupId: string) =>
    req<{ members: import('@/types').GroupMember[] }>(`/api/groups/${groupId}/members`),

  invite: (groupId: string, userId: string) =>
    req(`/api/groups/${groupId}/invite`, {
      method: 'POST',
      body: JSON.stringify({ user_id: userId }),
    }),

  join: (groupId: string, token: string) =>
    req(`/api/groups/${groupId}/join`, {
      method: 'POST',
      body: JSON.stringify({ invite_token: token }),
    }),

  removeMember: (groupId: string, userId: string) =>
    req(`/api/groups/${groupId}/members/${userId}`, { method: 'DELETE' }),
}

// ── Admin ─────────────────────────────────────────────────────────────────────

export const adminApi = {
  login: (email: string, password: string) =>
    req<{ session: { token: string } }>('/api/admin/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    }),

  listApprovals: (limit = 20, offset = 0) =>
    req<{ approvals: import('@/types').FandomApproval[] }>(`/api/admin/approvals?limit=${limit}&offset=${offset}`),

  approveFandom: (fandomId: string) =>
    req('/api/admin/approvals/approve', { method: 'POST', body: JSON.stringify({ fandom_id: fandomId }) }),

  rejectFandom: (fandomId: string) =>
    req('/api/admin/approvals/reject', { method: 'POST', body: JSON.stringify({ fandom_id: fandomId }) }),

  deleteUser: (userId: string, reason: string) =>
    req('/api/admin/moderation/user', { method: 'DELETE', body: JSON.stringify({ user_id: userId, reason }) }),

  deleteMessage: (messageId: string, reason: string) =>
    req('/api/admin/moderation/message', { method: 'DELETE', body: JSON.stringify({ message_id: messageId, reason }) }),

  listActions: (limit = 20, offset = 0) =>
    req<{ actions: import('@/types').ModerationAction[] }>(`/api/admin/moderation/actions?limit=${limit}&offset=${offset}`),
}
