// ── User & Auth ───────────────────────────────────────────────────────────────

export interface User {
  id: string
  username: string
  email: string
  is_verified: boolean
  created_at: string
}

export interface LoginSession {
  id: string
  user_id: string
  token: string
  expires_at: string
}

// ── Admin ─────────────────────────────────────────────────────────────────────

export interface Admin {
  id: string
  username: string
  email: string
  created_at: string
}

export interface AdminSession {
  id: string
  admin_id: string
  token: string
  expires_at: string
}

export interface FandomApproval {
  id: string
  fandom_id: string
  admin_id: string
  approved: boolean
  created_at: string
}

export interface ModerationAction {
  id: string
  admin_id: string
  target_type: string
  target_id: string
  reason: string
  created_at: string
}

// ── Fandom ────────────────────────────────────────────────────────────────────

export interface Fandom {
  id: string
  name: string
  description: string
  image_url: string
  approved: boolean
  owner_id: string
  created_at: string
}

export interface Thread {
  id: string
  fandom_id: string
  title: string
  author_id: string
  pinned: boolean
  created_at: string
}

export interface Message {
  id: string
  thread_id: string
  author_id: string
  content: string
  created_at: string
}

export interface Group {
  id: string
  fandom_id: string
  name: string
  description: string
  owner_id: string
  created_at: string
}

export interface GroupMember {
  group_id: string
  user_id: string
  role: string
  joined_at: string
}

// ── API responses ─────────────────────────────────────────────────────────────

export interface PaginatedFandoms {
  fandoms: Fandom[]
  total: number
}

export interface PaginatedThreads {
  threads: Thread[]
  total: number
}

export interface PaginatedMessages {
  messages: Message[]
  total: number
}

export interface PaginatedGroups {
  groups: Group[]
  total: number
}
