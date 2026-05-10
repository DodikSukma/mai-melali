// Token & session helpers for MaiMelali client-side auth.
// Tokens are stored as cookies so Next.js middleware can read them server-side.
// User profile is stored in localStorage for quick client-side access.

export interface UserProfile {
  id: string
  email: string
  full_name: string
  phone: string
  avatar_url?: string
  bio?: string
  is_verified: boolean
  is_active: boolean
  roles: string[]
  created_at: string
  updated_at?: string
}

const ACCESS_KEY  = 'mai_access'
const REFRESH_KEY = 'mai_refresh'
const ROLE_KEY    = 'mai_role'
const USER_KEY    = 'mai_user'

// ── Token management ──────────────────────────────────────────────────────────

export function saveTokens(accessToken: string, refreshToken: string): void {
  setCookie(ACCESS_KEY,  accessToken,  1) // 1 day
  setCookie(REFRESH_KEY, refreshToken, 7) // 7 days
}

export function getAccessToken(): string | null {
  return getCookie(ACCESS_KEY)
}

export function getRefreshToken(): string | null {
  return getCookie(REFRESH_KEY)
}

export function clearTokens(): void {
  deleteCookie(ACCESS_KEY)
  deleteCookie(REFRESH_KEY)
  deleteCookie(ROLE_KEY)
  if (typeof window !== 'undefined') {
    localStorage.removeItem(USER_KEY)
  }
}

export function isAuthenticated(): boolean {
  return Boolean(getAccessToken())
}

// ── Role management ───────────────────────────────────────────────────────────

export function saveRole(role: string): void {
  setCookie(ROLE_KEY, role, 7)
}

export function getRole(): string | null {
  return getCookie(ROLE_KEY)
}

export function getDashboardPath(roles: string[]): string {
  if (roles.includes('business_owner')) return '/dashboard/business'
  return '/dashboard/guide'
}

// ── User profile ──────────────────────────────────────────────────────────────

export function saveUser(user: UserProfile): void {
  if (typeof window === 'undefined') return
  localStorage.setItem(USER_KEY, JSON.stringify(user))
}

export function getUser(): UserProfile | null {
  if (typeof window === 'undefined') return null
  try {
    const raw = localStorage.getItem(USER_KEY)
    return raw ? (JSON.parse(raw) as UserProfile) : null
  } catch {
    return null
  }
}

// ── Cookie primitives ─────────────────────────────────────────────────────────

function setCookie(name: string, value: string, days: number): void {
  if (typeof document === 'undefined') return
  const expires = new Date(Date.now() + days * 86_400_000).toUTCString()
  document.cookie = `${name}=${encodeURIComponent(value)}; expires=${expires}; path=/; SameSite=Lax`
}

function getCookie(name: string): string | null {
  if (typeof document === 'undefined') return null
  const match = document.cookie.match(new RegExp(`(?:^|; )${name}=([^;]*)`))
  return match ? decodeURIComponent(match[1]) : null
}

function deleteCookie(name: string): void {
  if (typeof document === 'undefined') return
  document.cookie = `${name}=; expires=Thu, 01 Jan 1970 00:00:00 GMT; path=/`
}
