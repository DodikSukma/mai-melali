"use client"

import { useState } from "react"
import { useRouter } from "next/navigation"
import Image from "next/image"
import Link from "next/link"
import { Eye, EyeOff, CheckCircle2, ArrowRight, Loader2 } from "lucide-react"
import api, { extractApiError } from "@/lib/api"
import { saveTokens, saveRole, saveUser, getDashboardPath, UserProfile } from "@/lib/auth"

interface LoginResponse {
  access_token: string
  refresh_token: string
  user: UserProfile
}

const benefits = [
  "Poin real-time — update setiap kunjungan selesai",
  "Aman & transparan — semua transaksi tercatat",
  "Reward langsung cair — tanpa antri, tanpa repot",
]

export default function LoginPage() {
  const router = useRouter()
  const [email,    setEmail]    = useState("")
  const [password, setPassword] = useState("")
  const [remember, setRemember] = useState(false)
  const [showPw,   setShowPw]   = useState(false)
  const [loading,  setLoading]  = useState(false)
  const [error,    setError]    = useState("")

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setError("")

    if (!email.trim() || !password) {
      setError("Email dan password wajib diisi.")
      return
    }

    setLoading(true)
    try {
      const { data } = await api.post<{ data: LoginResponse }>("/auth/login", {
        email:    email.trim().toLowerCase(),
        password,
      })
      const { access_token, refresh_token, user } = data.data

      saveTokens(access_token, refresh_token)
      saveRole(user.roles[0] ?? "guide")
      saveUser(user)

      router.push(getDashboardPath(user.roles))
    } catch (err) {
      const { message } = extractApiError(err)
      setError(message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen flex">
      {/* ── Left brand panel ─────────────────────────────────────────────── */}
      <div
        className="hidden lg:flex lg:w-5/12 xl:w-2/5 flex-col justify-between p-10 xl:p-14 relative overflow-hidden"
        style={{ background: "#0F6E56" }}
      >
        <div className="absolute -top-24 -left-24 w-72 h-72 rounded-full opacity-10" style={{ background: "#fff" }} />
        <div className="absolute -bottom-32 -right-20 w-96 h-96 rounded-full opacity-10" style={{ background: "#fff" }} />
        <div className="absolute top-1/2 -right-16 w-48 h-48 rounded-full opacity-5"  style={{ background: "#fff" }} />

        {/* Logo */}
        <div className="relative z-10">
          <Link href="/" className="inline-flex items-center gap-3">
            <Image
              src="/Logo.png"
              alt="MaiMelali"
              width={120}
              height={80}
              className="h-10 w-auto object-contain brightness-0 invert"
              priority
            />
            <span className="text-xl font-bold text-white">MaiMelali</span>
          </Link>
        </div>

        {/* Tagline + benefits */}
        <div className="relative z-10 space-y-8">
          <div>
            <p className="text-xs font-semibold uppercase tracking-widest text-white/60 mb-3">
              Selamat Datang Kembali
            </p>
            <h1 className="text-3xl xl:text-4xl font-extrabold text-white leading-tight">
              Lanjutkan
              <br />
              <span style={{ color: "#FAEEDA" }}>Perjalananmu</span>
            </h1>
            <p className="mt-4 text-white/75 text-base leading-relaxed">
              Masuk dan lihat poin, reward, dan aktivitas terbaru kamu hari ini.
            </p>
          </div>

          <ul className="space-y-4">
            {benefits.map((b) => (
              <li key={b} className="flex items-start gap-3">
                <CheckCircle2 className="mt-0.5 shrink-0 text-white/80" size={18} />
                <span className="text-white/80 text-sm leading-relaxed">{b}</span>
              </li>
            ))}
          </ul>
        </div>

        <p className="relative z-10 text-white/40 text-xs">
          © 2026 MaiMelali. Semua hak dilindungi.
        </p>
      </div>

      {/* ── Right form panel ─────────────────────────────────────────────── */}
      <div className="flex-1 flex flex-col justify-center px-6 py-10 sm:px-10 lg:px-14 xl:px-20 bg-cream">
        {/* Mobile logo */}
        <div className="lg:hidden mb-8 flex justify-center">
          <Link href="/" className="inline-flex items-center gap-2">
            <Image src="/Logo.png" alt="MaiMelali" width={100} height={67} className="h-8 w-auto object-contain" />
            <span className="text-lg font-bold text-teal">MaiMelali</span>
          </Link>
        </div>

        <div className="w-full max-w-md mx-auto">
          <div className="mb-8">
            <h2 className="text-2xl sm:text-3xl font-extrabold text-gray-900">Masuk ke Akun</h2>
            <p className="mt-2 text-gray-500 text-sm">
              Belum punya akun?{" "}
              <Link href="/register" className="font-semibold text-teal hover:text-teal-dark transition-colors">
                Daftar gratis
              </Link>
            </p>
          </div>

          {/* Error alert */}
          {error && (
            <div className="mb-6 flex items-start gap-3 px-4 py-3.5 bg-red-50 border border-red-200 rounded-2xl">
              <span className="text-red-500 mt-0.5 text-lg leading-none">✕</span>
              <p className="text-sm text-red-700 font-medium">{error}</p>
            </div>
          )}

          <form onSubmit={handleSubmit} noValidate className="space-y-5">
            {/* Email */}
            <div>
              <label className="block text-sm font-semibold text-gray-700 mb-1.5">Email</label>
              <input
                type="email"
                placeholder="email@contoh.com"
                value={email}
                onChange={(e) => { setEmail(e.target.value); setError("") }}
                className="w-full px-4 py-3.5 text-sm rounded-xl border-2 border-gray-200 bg-white outline-none transition-colors duration-200 placeholder-gray-400 text-gray-900 focus:border-teal"
              />
            </div>

            {/* Password */}
            <div>
              <div className="flex items-center justify-between mb-1.5">
                <label className="text-sm font-semibold text-gray-700">Password</label>
                <button
                  type="button"
                  className="text-xs font-semibold text-teal hover:text-teal-dark transition-colors"
                >
                  Lupa password?
                </button>
              </div>
              <div className="flex items-center rounded-xl border-2 border-gray-200 bg-white focus-within:border-teal transition-colors duration-200">
                <input
                  type={showPw ? "text" : "password"}
                  placeholder="Masukkan password"
                  value={password}
                  onChange={(e) => { setPassword(e.target.value); setError("") }}
                  className="flex-1 px-4 py-3.5 text-sm bg-transparent outline-none text-gray-900 placeholder-gray-400"
                />
                <button
                  type="button"
                  onClick={() => setShowPw(!showPw)}
                  className="pr-4 text-gray-400 hover:text-teal transition-colors"
                  aria-label={showPw ? "Sembunyikan password" : "Tampilkan password"}
                >
                  {showPw ? <EyeOff size={18} /> : <Eye size={18} />}
                </button>
              </div>
            </div>

            {/* Remember me */}
            <label className="flex items-center gap-3 cursor-pointer group">
              <div
                onClick={() => setRemember(!remember)}
                className={`w-5 h-5 rounded-md border-2 flex items-center justify-center transition-all duration-200 shrink-0 ${
                  remember ? "bg-teal border-teal" : "border-gray-300 bg-white group-hover:border-teal/50"
                }`}
              >
                {remember && (
                  <svg width="11" height="9" viewBox="0 0 11 9" fill="none">
                    <path d="M1 4L4 7L10 1" stroke="white" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
                  </svg>
                )}
              </div>
              <span className="text-sm text-gray-600 select-none">Ingat saya selama 7 hari</span>
            </label>

            {/* Submit */}
            <button
              type="submit"
              disabled={loading}
              className="w-full flex items-center justify-center gap-2 py-4 bg-teal text-white font-bold rounded-full hover:bg-teal-dark active:scale-95 transition-all duration-200 shadow-warm hover:shadow-warm-md disabled:opacity-60 disabled:cursor-not-allowed disabled:active:scale-100 mt-1"
            >
              {loading ? (
                <><Loader2 size={18} className="animate-spin" /> Masuk...</>
              ) : (
                <>Masuk Sekarang <ArrowRight size={18} /></>
              )}
            </button>
          </form>

          {/* Divider + register CTA */}
          <div className="mt-8 pt-6 border-t border-gray-200 text-center">
            <p className="text-sm text-gray-500">
              Belum bergabung dengan MaiMelali?
            </p>
            <Link
              href="/register"
              className="mt-3 inline-flex w-full items-center justify-center gap-2 py-3.5 border-2 border-teal text-teal font-bold rounded-full hover:bg-teal-light active:scale-95 transition-all duration-200"
            >
              Daftar Sekarang — Gratis!
            </Link>
          </div>
        </div>
      </div>
    </div>
  )
}
