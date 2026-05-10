"use client"

import { useState } from "react"
import { useRouter } from "next/navigation"
import Image from "next/image"
import Link from "next/link"
import { Eye, EyeOff, CheckCircle2, MapPin, Store, ArrowRight, Loader2 } from "lucide-react"
import api, { extractApiError } from "@/lib/api"
import { saveTokens, saveRole, saveUser, getDashboardPath, UserProfile } from "@/lib/auth"

interface RegisterResponse {
  access_token: string
  refresh_token: string
  user: UserProfile
}

interface FormState {
  full_name: string
  email: string
  phone: string
  password: string
  confirm_password: string
  role: "guide" | "business_owner" | ""
}

const INITIAL: FormState = {
  full_name: "",
  email: "",
  phone: "",
  password: "",
  confirm_password: "",
  role: "",
}

const benefits = [
  "Transparan — setiap poin tercatat & bisa diverifikasi",
  "Mudah — cukup scan QR, poin masuk otomatis",
  "Menguntungkan — reward nyata untuk kerja keras kamu",
]

export default function RegisterPage() {
  const router = useRouter()
  const [form, setForm]           = useState<FormState>(INITIAL)
  const [showPw, setShowPw]       = useState(false)
  const [showCpw, setShowCpw]     = useState(false)
  const [loading, setLoading]     = useState(false)
  const [globalError, setGlobalError]   = useState("")
  const [fieldErrors, setFieldErrors]   = useState<Record<string, string>>({})

  function set(key: keyof FormState, value: string) {
    setForm((prev) => ({ ...prev, [key]: value }))
    // Clear field error on change
    if (fieldErrors[key]) {
      setFieldErrors((prev) => { const n = { ...prev }; delete n[key]; return n })
    }
  }

  function validate(): boolean {
    const errs: Record<string, string> = {}

    if (!form.full_name.trim())        errs.full_name = "Nama lengkap wajib diisi"
    if (!form.email.trim())            errs.email     = "Email wajib diisi"
    else if (!/\S+@\S+\.\S+/.test(form.email)) errs.email = "Format email tidak valid"
    if (!form.phone.trim())            errs.phone     = "Nomor HP wajib diisi"
    if (!form.password)                errs.password  = "Password wajib diisi"
    else if (form.password.length < 8) errs.password  = "Password minimal 8 karakter"
    if (form.password !== form.confirm_password) errs.confirm_password = "Password tidak cocok"
    if (!form.role)                    errs.role      = "Pilih peran kamu"

    setFieldErrors(errs)
    return Object.keys(errs).length === 0
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setGlobalError("")
    if (!validate()) return

    setLoading(true)
    try {
      const payload = {
        full_name: form.full_name.trim(),
        email:     form.email.trim().toLowerCase(),
        phone:     `+62${form.phone.replace(/^0/, "").replace(/\D/g, "")}`,
        password:  form.password,
        role:      form.role,
      }

      const { data } = await api.post<{ data: RegisterResponse }>("/auth/register", payload)
      const { access_token, refresh_token, user } = data.data

      saveTokens(access_token, refresh_token)
      saveRole(user.roles[0] ?? form.role)
      saveUser(user)

      router.push(getDashboardPath(user.roles))
    } catch (err) {
      const { message, fieldErrors: fe } = extractApiError(err)
      if (Object.keys(fe).length > 0) {
        setFieldErrors(fe)
      } else {
        setGlobalError(message)
      }
    } finally {
      setLoading(false)
    }
  }

  const phoneDisplay = form.phone.replace(/^0/, "")

  return (
    <div className="min-h-screen flex">
      {/* ── Left brand panel ─────────────────────────────────────────────── */}
      <div
        className="hidden lg:flex lg:w-5/12 xl:w-2/5 flex-col justify-between p-10 xl:p-14 relative overflow-hidden"
        style={{ background: "#0F6E56" }}
      >
        {/* Decorative circles */}
        <div className="absolute -top-24 -left-24 w-72 h-72 rounded-full opacity-10" style={{ background: "#fff" }} />
        <div className="absolute -bottom-32 -right-20 w-96 h-96 rounded-full opacity-10" style={{ background: "#fff" }} />
        <div className="absolute top-1/2 -right-16 w-48 h-48 rounded-full opacity-5" style={{ background: "#fff" }} />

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
              Platform Loyalitas Pariwisata Bali
            </p>
            <h1 className="text-3xl xl:text-4xl font-extrabold text-white leading-tight">
              Ayo Jalan-Jalan,
              <br />
              <span style={{ color: "#FAEEDA" }}>Dapat Reward</span>
            </h1>
            <p className="mt-4 text-white/75 text-base leading-relaxed">
              Bergabung bersama ribuan guide dan pemilik usaha di Bali yang sudah menikmati manfaatnya.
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

        {/* Footer note */}
        <p className="relative z-10 text-white/40 text-xs">
          © 2026 MaiMelali. Semua hak dilindungi.
        </p>
      </div>

      {/* ── Right form panel ─────────────────────────────────────────────── */}
      <div className="flex-1 flex flex-col justify-center px-6 py-10 sm:px-10 lg:px-14 xl:px-20 bg-cream overflow-y-auto">
        {/* Mobile logo */}
        <div className="lg:hidden mb-8 flex justify-center">
          <Link href="/" className="inline-flex items-center gap-2">
            <Image src="/Logo.png" alt="MaiMelali" width={100} height={67} className="h-8 w-auto object-contain" />
            <span className="text-lg font-bold text-teal">MaiMelali</span>
          </Link>
        </div>

        <div className="w-full max-w-md mx-auto">
          <div className="mb-8">
            <h2 className="text-2xl sm:text-3xl font-extrabold text-gray-900">Buat Akun Baru</h2>
            <p className="mt-2 text-gray-500 text-sm">Sudah punya akun?{" "}
              <Link href="/login" className="font-semibold text-teal hover:text-teal-dark transition-colors">Masuk di sini</Link>
            </p>
          </div>

          {/* Global error */}
          {globalError && (
            <div className="mb-6 flex items-start gap-3 px-4 py-3.5 bg-red-50 border border-red-200 rounded-2xl">
              <span className="text-red-500 mt-0.5 text-lg leading-none">✕</span>
              <p className="text-sm text-red-700 font-medium">{globalError}</p>
            </div>
          )}

          <form onSubmit={handleSubmit} noValidate className="space-y-5">
            {/* Full name */}
            <Field label="Nama Lengkap" error={fieldErrors.full_name}>
              <input
                type="text"
                placeholder="Contoh: Wayan Sudiarsa"
                value={form.full_name}
                onChange={(e) => set("full_name", e.target.value)}
                className={inputClass(fieldErrors.full_name)}
              />
            </Field>

            {/* Email */}
            <Field label="Email" error={fieldErrors.email}>
              <input
                type="email"
                placeholder="email@contoh.com"
                value={form.email}
                onChange={(e) => set("email", e.target.value)}
                className={inputClass(fieldErrors.email)}
              />
            </Field>

            {/* Phone */}
            <Field label="Nomor HP" error={fieldErrors.phone}>
              <div className={`flex items-center rounded-xl border-2 transition-colors duration-200 ${fieldErrors.phone ? "border-red-400 bg-red-50" : "border-gray-200 bg-white focus-within:border-teal"}`}>
                <span className="pl-4 pr-2 text-sm font-semibold text-gray-500 select-none border-r border-gray-200 py-3.5">
                  +62
                </span>
                <input
                  type="tel"
                  placeholder="81234567890"
                  value={phoneDisplay}
                  onChange={(e) => set("phone", e.target.value.replace(/\D/g, ""))}
                  className="flex-1 px-3 py-3.5 text-sm bg-transparent outline-none text-gray-900 placeholder-gray-400"
                />
              </div>
            </Field>

            {/* Password */}
            <Field label="Password" error={fieldErrors.password}>
              <div className={`flex items-center rounded-xl border-2 transition-colors duration-200 ${fieldErrors.password ? "border-red-400 bg-red-50" : "border-gray-200 bg-white focus-within:border-teal"}`}>
                <input
                  type={showPw ? "text" : "password"}
                  placeholder="Minimal 8 karakter"
                  value={form.password}
                  onChange={(e) => set("password", e.target.value)}
                  className="flex-1 px-4 py-3.5 text-sm bg-transparent outline-none text-gray-900 placeholder-gray-400"
                />
                <button type="button" onClick={() => setShowPw(!showPw)}
                  className="pr-4 text-gray-400 hover:text-teal transition-colors"
                  aria-label={showPw ? "Sembunyikan password" : "Tampilkan password"}
                >
                  {showPw ? <EyeOff size={18} /> : <Eye size={18} />}
                </button>
              </div>
            </Field>

            {/* Confirm password */}
            <Field label="Konfirmasi Password" error={fieldErrors.confirm_password}>
              <div className={`flex items-center rounded-xl border-2 transition-colors duration-200 ${fieldErrors.confirm_password ? "border-red-400 bg-red-50" : "border-gray-200 bg-white focus-within:border-teal"}`}>
                <input
                  type={showCpw ? "text" : "password"}
                  placeholder="Ulangi password"
                  value={form.confirm_password}
                  onChange={(e) => set("confirm_password", e.target.value)}
                  className="flex-1 px-4 py-3.5 text-sm bg-transparent outline-none text-gray-900 placeholder-gray-400"
                />
                <button type="button" onClick={() => setShowCpw(!showCpw)}
                  className="pr-4 text-gray-400 hover:text-teal transition-colors"
                  aria-label={showCpw ? "Sembunyikan password" : "Tampilkan password"}
                >
                  {showCpw ? <EyeOff size={18} /> : <Eye size={18} />}
                </button>
              </div>
            </Field>

            {/* Role selection */}
            <Field label="Saya adalah..." error={fieldErrors.role}>
              <div className="grid grid-cols-2 gap-3">
                <RoleCard
                  selected={form.role === "guide"}
                  onClick={() => set("role", "guide")}
                  icon={<MapPin size={22} />}
                  title="Saya Guide"
                  desc="Kumpulkan poin dari setiap kunjungan"
                />
                <RoleCard
                  selected={form.role === "business_owner"}
                  onClick={() => set("role", "business_owner")}
                  icon={<Store size={22} />}
                  title="Pemilik Usaha"
                  desc="Kelola reward untuk guide"
                />
              </div>
            </Field>

            {/* Submit */}
            <button
              type="submit"
              disabled={loading}
              className="w-full flex items-center justify-center gap-2 py-4 bg-teal text-white font-bold rounded-full hover:bg-teal-dark active:scale-95 transition-all duration-200 shadow-warm hover:shadow-warm-md disabled:opacity-60 disabled:cursor-not-allowed disabled:active:scale-100 mt-2"
            >
              {loading ? (
                <><Loader2 size={18} className="animate-spin" /> Mendaftar...</>
              ) : (
                <>Daftar Sekarang <ArrowRight size={18} /></>
              )}
            </button>
          </form>

          <p className="mt-6 text-center text-xs text-gray-400">
            Dengan mendaftar, kamu menyetujui{" "}
            <span className="text-teal cursor-pointer hover:underline">Syarat & Ketentuan</span>{" "}
            dan{" "}
            <span className="text-teal cursor-pointer hover:underline">Kebijakan Privasi</span>{" "}
            MaiMelali.
          </p>
        </div>
      </div>
    </div>
  )
}

// ── Sub-components ────────────────────────────────────────────────────────────

function Field({ label, error, children }: { label: string; error?: string; children: React.ReactNode }) {
  return (
    <div>
      <label className="block text-sm font-semibold text-gray-700 mb-1.5">{label}</label>
      {children}
      {error && <p className="mt-1.5 text-xs text-red-600 font-medium">{error}</p>}
    </div>
  )
}

function RoleCard({
  selected, onClick, icon, title, desc,
}: {
  selected: boolean
  onClick: () => void
  icon: React.ReactNode
  title: string
  desc: string
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={`w-full text-left p-4 rounded-2xl border-2 transition-all duration-200 ${
        selected
          ? "border-teal bg-teal-light shadow-warm-sm"
          : "border-gray-200 bg-white hover:border-teal/40 hover:bg-teal-light/40"
      }`}
    >
      <div className={`mb-2 ${selected ? "text-teal" : "text-gray-400"}`}>{icon}</div>
      <p className={`text-sm font-bold leading-snug ${selected ? "text-teal" : "text-gray-700"}`}>{title}</p>
      <p className="text-xs text-gray-400 mt-0.5 leading-snug">{desc}</p>
    </button>
  )
}

function inputClass(error?: string) {
  return `w-full px-4 py-3.5 text-sm rounded-xl border-2 outline-none transition-colors duration-200 placeholder-gray-400 ${
    error
      ? "border-red-400 bg-red-50 text-gray-900 focus:border-red-500"
      : "border-gray-200 bg-white text-gray-900 focus:border-teal"
  }`
}
