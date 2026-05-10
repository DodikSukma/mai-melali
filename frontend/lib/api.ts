import axios, { AxiosError, InternalAxiosRequestConfig } from 'axios'
import { getAccessToken, clearTokens } from './auth'

// Shared API response shapes
export interface ApiSuccess<T = unknown> {
  success: true
  message: string
  data: T
  meta: { timestamp: string; version: string }
}

export interface ApiErrorBody {
  success: false
  message: string
  error: {
    code: string
    details?: Array<{ field: string; message: string }>
  }
}

// Parsed error returned by extractApiError
export interface ParsedApiError {
  message: string
  fieldErrors: Record<string, string>
}

const api = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8001/api/v1',
  headers: { 'Content-Type': 'application/json' },
  timeout: 10_000,
})

// Attach JWT to every outgoing request
api.interceptors.request.use((config: InternalAxiosRequestConfig) => {
  const token = getAccessToken()
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// On 401 clear session and bounce to login
api.interceptors.response.use(
  (response) => response,
  (error: AxiosError) => {
    if (error.response?.status === 401) {
      clearTokens()
      if (typeof window !== 'undefined') {
        window.location.href = '/login'
      }
    }
    return Promise.reject(error)
  }
)

// Convert any thrown error into a user-friendly ParsedApiError.
export function extractApiError(error: unknown): ParsedApiError {
  if (error instanceof AxiosError && error.response?.data) {
    const data = error.response.data as ApiErrorBody
    const fieldErrors: Record<string, string> = {}

    if (data.error?.details) {
      for (const fe of data.error.details) {
        fieldErrors[fe.field] = fe.message
      }
    }

    return {
      message: data.message ?? 'Terjadi kesalahan. Coba lagi.',
      fieldErrors,
    }
  }

  if (error instanceof AxiosError && !error.response) {
    return {
      message: 'Tidak dapat terhubung ke server. Periksa koneksi internet kamu.',
      fieldErrors: {},
    }
  }

  return {
    message: 'Terjadi kesalahan tidak terduga. Coba lagi.',
    fieldErrors: {},
  }
}

export default api
