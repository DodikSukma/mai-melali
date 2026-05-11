import axios, { AxiosError, AxiosInstance, InternalAxiosRequestConfig } from 'axios'
import { getAccessToken, clearTokens } from './auth'

// ── Shared response shapes ─────────────────────────────────────────────────────

export interface ApiSuccess<T = unknown> {
  success: true
  message: string
  data: T
  meta?: { timestamp?: string; version?: string; page?: number; per_page?: number; total?: number }
}

export interface ApiErrorBody {
  success: false
  message: string
  error: {
    code: string
    details?: Array<{ field: string; message: string }>
  }
}

export interface ParsedApiError {
  message: string
  fieldErrors: Record<string, string>
}

// ── Domain types ───────────────────────────────────────────────────────────────

export interface PointBalance {
  guide_id: string
  balance: number
}

export interface PointTransaction {
  id: string
  guide_id: string
  business_id: string
  type: 'earn' | 'redeem'
  amount: number
  description: string
  visit_id: string | null
  created_at: string
}

export interface Redemption {
  id: string
  guide_id: string
  business_id: string
  reward_id: string | null
  points_requested: number
  status: 'pending' | 'approved' | 'rejected'
  notes: string | null
  processed_by: string | null
  processed_at: string | null
  created_at: string
}

export interface Business {
  id: string
  owner_id: string
  name: string
  description: string | null
  category: string
  address: string
  city: string
  phone: string
  email: string
  website: string | null
  logo_url: string | null
  is_active: boolean
  is_verified: boolean
  total_guides: number
  total_visits: number
  created_at: string
  updated_at: string
}

export interface GuideBusiness {
  id: string
  guide_id: string
  business_id: string
  status: 'pending' | 'active' | 'inactive'
  invited_by: string | null
  joined_at: string | null
  total_visits: number
  total_points_earned: number
  created_at: string
}

export interface Offer {
  id: string
  business_id: string
  title: string
  description: string | null
  offer_type: 'visits' | 'points' | 'both'
  target_visits: number | null
  target_points: number | null
  reward_description: string
  points_per_visit: number
  is_active: boolean
  start_date: string
  end_date: string | null
  max_participants: number | null
  current_participants: number
  days_remaining: number | null
  business?: {
    id: string
    name: string
    category: string
    city: string
    logo_url: string | null
  }
}

export interface GuideStats {
  total_visits: number
  total_points_earned: number
  visits_this_month: number
  points_this_month: number
  top_businesses: Array<{
    business_id: string
    business_name: string
    visit_count: number
    points_earned: number
  }>
}

export interface BusinessStats {
  business_id: string
  total_visits: number
  visits_this_month: number
  total_points_given: number
  unique_guides: number
  top_guides: Array<{
    guide_id: string
    visit_count: number
    points_earned: number
  }>
}

export interface CreateBusinessPayload {
  name: string
  category: string
  description?: string
  address: string
  city: string
  phone: string
  email: string
  website?: string
}

// ── Factory: create an axios instance with JWT + 401 interceptors ─────────────

function makeClient(baseURL: string): AxiosInstance {
  const instance = axios.create({
    baseURL,
    headers: { 'Content-Type': 'application/json' },
    timeout: 10_000,
  })

  instance.interceptors.request.use((config: InternalAxiosRequestConfig) => {
    const token = getAccessToken()
    if (token) config.headers.Authorization = `Bearer ${token}`
    return config
  })

  instance.interceptors.response.use(
    (response) => response,
    (error: AxiosError) => {
      if (error.response?.status === 401) {
        clearTokens()
        if (typeof window !== 'undefined') window.location.href = '/login'
      }
      return Promise.reject(error)
    }
  )

  return instance
}

// ── Per-service axios instances ───────────────────────────────────────────────

/** Auth Service — port 8001 */
const authApi = makeClient(
  process.env.NEXT_PUBLIC_AUTH_URL ?? 'http://localhost:8001/api/v1'
)

/** Point Service — port 8002 */
export const pointApi = makeClient(
  process.env.NEXT_PUBLIC_POINT_URL ?? 'http://localhost:8002/api/v1'
)

/** Business Service — port 8003 */
export const businessApi = makeClient(
  process.env.NEXT_PUBLIC_BUSINESS_URL ?? 'http://localhost:8003/api/v1'
)

/** Visit Service — port 8004 */
export const visitApi = makeClient(
  process.env.NEXT_PUBLIC_VISIT_URL ?? 'http://localhost:8004/api/v1'
)

// Default export kept as auth API for backward compatibility with existing pages.
export default authApi

// ── Error extraction ──────────────────────────────────────────────────────────

export function extractApiError(error: unknown): ParsedApiError {
  if (error instanceof AxiosError && error.response?.data) {
    const data = error.response.data as ApiErrorBody
    const fieldErrors: Record<string, string> = {}
    if (data.error?.details) {
      for (const fe of data.error.details) fieldErrors[fe.field] = fe.message
    }
    return { message: data.message ?? 'Terjadi kesalahan. Coba lagi.', fieldErrors }
  }
  if (error instanceof AxiosError && !error.response) {
    return { message: 'Tidak dapat terhubung ke server. Periksa koneksi internet kamu.', fieldErrors: {} }
  }
  return { message: 'Terjadi kesalahan tidak terduga. Coba lagi.', fieldErrors: {} }
}

// ── Typed API helpers ─────────────────────────────────────────────────────────

export const pointService = {
  getBalance: () =>
    pointApi.get<ApiSuccess<PointBalance>>('/points/balance'),
  getTransactions: (limit = 5) =>
    pointApi.get<ApiSuccess<PointTransaction[]>>(`/points/transactions?limit=${limit}`),
  getRedemptions: (limit = 3) =>
    pointApi.get<ApiSuccess<Redemption[]>>(`/points/redemptions?limit=${limit}`),
  getIncomingRedemptions: () =>
    pointApi.get<ApiSuccess<Redemption[]>>('/points/redemptions/incoming'),
}

export const businessService = {
  getMyBusinesses: () =>
    businessApi.get<ApiSuccess<Business[]>>('/businesses/my'),
  getGuides: (businessId: string, page = 1, perPage = 20) =>
    businessApi.get<ApiSuccess<GuideBusiness[]>>(
      `/businesses/${businessId}/guides?page=${page}&per_page=${perPage}`
    ),
  createBusiness: (payload: CreateBusinessPayload) =>
    businessApi.post<ApiSuccess<Business>>('/businesses', payload),
  getOffers: (category = '', page = 1, perPage = 12) =>
    businessApi.get<ApiSuccess<Offer[]>>(
      `/offers?category=${category}&page=${page}&per_page=${perPage}`
    ),
  joinBusiness: (businessId: string) =>
    businessApi.post<ApiSuccess<GuideBusiness>>(`/guides/join/${businessId}`, {}),
  getMyBusinessesGuide: () =>
    businessApi.get<ApiSuccess<GuideBusiness[]>>('/guides/my-businesses'),
}

export const visitService = {
  getGuideStats: () =>
    visitApi.get<ApiSuccess<GuideStats>>('/visits/stats'),
  getBusinessStats: (businessId: string) =>
    visitApi.get<ApiSuccess<BusinessStats>>(`/visits/stats/${businessId}`),
  validateQR: (code: string) =>
    visitApi.get<ApiSuccess<{ valid: boolean; code: string; business: { id: string; name: string; category: string; city: string }; scan_count: number }>>(`/qr/scan/${code}`),
  scanQR: (qrCode: string, offerID?: string, notes?: string) =>
    visitApi.post<ApiSuccess<{
      visit_id: string
      business: { id: string; name: string; category: string; city: string }
      points_earned: number
      total_points: number
      visit_date: string
      status: string
      message: string
    }>>('/visits/scan', { qr_code: qrCode, offer_id: offerID ?? null, notes: notes ?? null }),
}
