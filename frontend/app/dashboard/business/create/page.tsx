"use client"

import { useState } from "react"
import { useRouter } from "next/navigation"
import Link from "next/link"
import Image from "next/image"
import {
  ChevronRight, ChevronLeft, Check, Building2, MapPin,
  Star, Eye, Loader2, ArrowLeft,
} from "lucide-react"
import { businessService, extractApiError, pointApi } from "@/lib/api"

// ── Types ─────────────────────────────────────────────────────────────────────

interface FormData {
  name: string
  category: string
  description: string
  address: string
  city: string
  phone: string
  email: string
  website: string
  points_per_visit: number
  min_visits: number
}

const INITIAL: FormData = {
  name: "", category: "", description: "",
  address: "", city: "", phone: "", email: "", website: "",
  points_per_visit: 100, min_visits: 5,
}

const CATEGORIES = [
  { value: "spa",        label: "Spa & Wellness" },
  { value: "restaurant", label: "Restoran" },
  { value: "activity",   label: "Aktivitas & Wisata" },
  { value: "souvenir",   label: "Oleh-oleh" },
  { value: "transport",  label: "Transport" },
  { value: "other",      label: "Lainnya" },
]

const STEPS = [
  { id: 1, label: "Info Dasar",        icon: Building2  },
  { id: 2, label: "Kontak & Lokasi",   icon: MapPin     },
  { id: 3, label: "Setting Poin",      icon: Star       },
  { id: 4, label: "Review & Submit",   icon: Eye        },
]

// ── Reusable field components ─────────────────────────────────────────────────

function Label({ children, required }: { children: React.ReactNode; required?: boolean }) {
  return (
    <label className="block text-sm font-semibold text-gray-700 mb-1.5">
      {children}
      {required && <span className="text-red-500 ml-1">*</span>}
    </label>
  )
}

function Input({
  value, onChange, placeholder, type = "text", maxLength, className = "",
}: {
  value: string
  onChange: (v: string) => void
  placeholder?: string
  type?: string
  maxLength?: number
  className?: string
}) {
  return (
    <input
      type={type}
      value={value}
      onChange={(e) => onChange(e.target.value)}
      placeholder={placeholder}
      maxLength={maxLength}
      className={`w-full px-4 py-3 rounded-xl border border-gray-200 text-sm text-gray-800 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-teal/30 focus:border-teal transition-all duration-200 ${className}`}
    />
  )
}

function Textarea({
  value, onChange, placeholder, maxLength, rows = 3,
}: {
  value: string
  onChange: (v: string) => void
  placeholder?: string
  maxLength?: number
  rows?: number
}) {
  return (
    <div>
      <textarea
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        maxLength={maxLength}
        rows={rows}
        className="w-full px-4 py-3 rounded-xl border border-gray-200 text-sm text-gray-800 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-teal/30 focus:border-teal transition-all duration-200 resize-none"
      />
      {maxLength && (
        <p className="text-right text-xs text-gray-400 mt-1">
          {value.length}/{maxLength}
        </p>
      )}
    </div>
  )
}

function FieldError({ msg }: { msg?: string }) {
  if (!msg) return null
  return <p className="text-xs text-red-500 mt-1">{msg}</p>
}

// ── Main page ─────────────────────────────────────────────────────────────────

export default function CreateBusinessPage() {
  const router = useRouter()
  const [step,    setStep]    = useState(1)
  const [form,    setForm]    = useState<FormData>(INITIAL)
  const [errors,  setErrors]  = useState<Partial<Record<keyof FormData, string>>>({})
  const [apiError, setApiError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)

  function set<K extends keyof FormData>(key: K, value: FormData[K]) {
    setForm(prev => ({ ...prev, [key]: value }))
    if (errors[key]) setErrors(prev => ({ ...prev, [key]: undefined }))
  }

  // ── Validation per step ───────────────────────────────────────────────────

  function validateStep1(): boolean {
    const e: Partial<Record<keyof FormData, string>> = {}
    if (!form.name.trim())     e.name     = "Nama usaha wajib diisi"
    if (!form.category)        e.category = "Pilih kategori usaha"
    setErrors(e)
    return Object.keys(e).length === 0
  }

  function validateStep2(): boolean {
    const e: Partial<Record<keyof FormData, string>> = {}
    if (!form.address.trim()) e.address = "Alamat wajib diisi"
    if (!form.city.trim())    e.city    = "Kota wajib diisi"
    if (!form.phone.trim())   e.phone   = "Nomor telepon wajib diisi"
    if (!form.email.trim())   e.email   = "Email wajib diisi"
    else if (!/\S+@\S+\.\S+/.test(form.email)) e.email = "Format email tidak valid"
    setErrors(e)
    return Object.keys(e).length === 0
  }

  function next() {
    if (step === 1 && !validateStep1()) return
    if (step === 2 && !validateStep2()) return
    setStep(s => Math.min(s + 1, 4))
  }

  function back() {
    setErrors({})
    setStep(s => Math.max(s - 1, 1))
  }

  async function submit() {
    setLoading(true)
    setApiError(null)
    try {
      const phone = form.phone.startsWith("+62") ? form.phone : `+62${form.phone.replace(/^0/, "")}`
      const bizRes = await businessService.createBusiness({
        name:        form.name.trim(),
        category:    form.category,
        description: form.description.trim() || undefined,
        address:     form.address.trim(),
        city:        form.city.trim(),
        phone,
        email:       form.email.trim(),
        website:     form.website.trim() || undefined,
      })
      const newBusiness = bizRes.data.data
      // Register point earning rules for the new business
      await pointApi.post("/points/rules", {
        business_id:           newBusiness.id,
        points_per_visit:      form.points_per_visit,
        min_visits_for_redeem: form.min_visits,
      })
      router.push("/dashboard/business?created=1")
    } catch (err) {
      setApiError(extractApiError(err).message)
    } finally {
      setLoading(false)
    }
  }

  const categoryLabel = CATEGORIES.find(c => c.value === form.category)?.label ?? "—"

  return (
    <div className="min-h-screen bg-cream flex">
      {/* ── Sidebar progress ───────────────────────────────────────────── */}
      <aside className="hidden lg:flex w-72 flex-col bg-white border-r border-gray-100 shadow-warm-sm">
        <div className="px-6 py-5 border-b border-gray-100">
          <Link href="/" className="inline-flex items-center gap-2">
            <Image src="/Logo.png" alt="MaiMelali" width={100} height={67} className="h-8 w-auto object-contain" />
            <span className="text-base font-bold text-teal">MaiMelali</span>
          </Link>
        </div>

        <div className="px-6 py-8 flex-1">
          <p className="text-xs font-bold text-gray-400 uppercase tracking-widest mb-6">
            Daftarkan Usaha
          </p>
          <div className="space-y-2">
            {STEPS.map((s) => {
              const done    = step > s.id
              const current = step === s.id
              const Icon    = s.icon
              return (
                <div
                  key={s.id}
                  className={`flex items-center gap-3 px-4 py-3 rounded-xl transition-all duration-200 ${
                    current ? "bg-teal-light" : "hover:bg-gray-50"
                  }`}
                >
                  <div className={`w-8 h-8 rounded-full flex items-center justify-center shrink-0 text-sm font-bold transition-all duration-200 ${
                    done    ? "bg-teal text-white"
                    : current ? "bg-teal text-white"
                    : "bg-gray-100 text-gray-400"
                  }`}>
                    {done ? <Check size={14} /> : <Icon size={15} />}
                  </div>
                  <div>
                    <p className={`text-sm font-semibold ${current ? "text-teal" : done ? "text-gray-600" : "text-gray-400"}`}>
                      {s.label}
                    </p>
                    <p className="text-xs text-gray-400">Langkah {s.id} dari 4</p>
                  </div>
                </div>
              )
            })}
          </div>
        </div>

        <div className="px-6 pb-6">
          <Link
            href="/dashboard/business"
            className="flex items-center gap-2 text-sm font-semibold text-gray-400 hover:text-teal transition-colors"
          >
            <ArrowLeft size={16} /> Kembali ke Dashboard
          </Link>
        </div>
      </aside>

      {/* ── Main form area ─────────────────────────────────────────────── */}
      <div className="flex-1 flex flex-col min-w-0">
        {/* Mobile header */}
        <header className="bg-white border-b border-gray-100 px-6 py-4 flex items-center gap-4 shadow-warm-sm">
          <Link href="/dashboard/business" className="p-2 rounded-xl text-gray-400 hover:text-teal hover:bg-teal-light transition-all duration-200">
            <ArrowLeft size={20} />
          </Link>
          <div>
            <h1 className="text-base font-extrabold text-gray-900">Daftarkan Usaha</h1>
            <p className="text-xs text-gray-400">Langkah {step} dari 4 — {STEPS[step - 1].label}</p>
          </div>
        </header>

        {/* Progress bar (mobile) */}
        <div className="h-1 bg-gray-100">
          <div
            className="h-full bg-teal transition-all duration-500"
            style={{ width: `${(step / 4) * 100}%` }}
          />
        </div>

        <main className="flex-1 flex items-start justify-center p-6 md:p-10">
          <div className="w-full max-w-xl">

            {/* ── Step 1 — Info Dasar ───────────────────────────────────── */}
            {step === 1 && (
              <div className="bg-white rounded-3xl p-8 shadow-warm border border-gray-100 space-y-6">
                <div>
                  <h2 className="text-xl font-extrabold text-gray-900">Informasi Dasar Usaha</h2>
                  <p className="text-sm text-gray-400 mt-1">Ceritakan usaha kamu kepada guide lokal Bali</p>
                </div>

                <div>
                  <Label required>Nama Usaha</Label>
                  <Input
                    value={form.name}
                    onChange={(v) => set("name", v)}
                    placeholder="cth: Spa Bali Indah"
                    maxLength={255}
                  />
                  <FieldError msg={errors.name} />
                </div>

                <div>
                  <Label required>Kategori</Label>
                  <div className="grid grid-cols-2 gap-2">
                    {CATEGORIES.map((cat) => (
                      <button
                        key={cat.value}
                        type="button"
                        onClick={() => set("category", cat.value)}
                        className={`px-4 py-3 rounded-xl text-sm font-semibold border-2 text-left transition-all duration-200 ${
                          form.category === cat.value
                            ? "border-teal bg-teal-light text-teal"
                            : "border-gray-100 text-gray-500 hover:border-teal/30 hover:bg-teal-light/40"
                        }`}
                      >
                        {cat.label}
                      </button>
                    ))}
                  </div>
                  <FieldError msg={errors.category} />
                </div>

                <div>
                  <Label>Deskripsi</Label>
                  <Textarea
                    value={form.description}
                    onChange={(v) => set("description", v)}
                    placeholder="Ceritakan keunikan usaha kamu..."
                    maxLength={500}
                    rows={4}
                  />
                </div>
              </div>
            )}

            {/* ── Step 2 — Kontak & Lokasi ──────────────────────────────── */}
            {step === 2 && (
              <div className="bg-white rounded-3xl p-8 shadow-warm border border-gray-100 space-y-6">
                <div>
                  <h2 className="text-xl font-extrabold text-gray-900">Kontak & Lokasi</h2>
                  <p className="text-sm text-gray-400 mt-1">Bantu guide menemukan usaha kamu dengan mudah</p>
                </div>

                <div>
                  <Label required>Alamat Lengkap</Label>
                  <Textarea
                    value={form.address}
                    onChange={(v) => set("address", v)}
                    placeholder="cth: Jl. Monkey Forest No. 12, Ubud"
                    rows={2}
                  />
                  <FieldError msg={errors.address} />
                </div>

                <div>
                  <Label required>Kota</Label>
                  <Input
                    value={form.city}
                    onChange={(v) => set("city", v)}
                    placeholder="cth: Ubud, Seminyak, Kuta"
                  />
                  <FieldError msg={errors.city} />
                </div>

                <div>
                  <Label required>Nomor Telepon</Label>
                  <div className="flex gap-2">
                    <span className="flex items-center px-4 py-3 bg-gray-50 rounded-xl text-sm font-semibold text-gray-500 border border-gray-200 shrink-0">
                      +62
                    </span>
                    <div className="flex-1">
                      <Input
                        value={form.phone}
                        onChange={(v) => set("phone", v.replace(/[^0-9]/g, ""))}
                        placeholder="81234567890"
                        type="tel"
                      />
                    </div>
                  </div>
                  <FieldError msg={errors.phone} />
                </div>

                <div>
                  <Label required>Email Usaha</Label>
                  <Input
                    value={form.email}
                    onChange={(v) => set("email", v)}
                    placeholder="info@usahakamu.com"
                    type="email"
                  />
                  <FieldError msg={errors.email} />
                </div>

                <div>
                  <Label>Website</Label>
                  <Input
                    value={form.website}
                    onChange={(v) => set("website", v)}
                    placeholder="https://usahakamu.com (opsional)"
                    type="url"
                  />
                </div>
              </div>
            )}

            {/* ── Step 3 — Setting Poin ─────────────────────────────────── */}
            {step === 3 && (
              <div className="bg-white rounded-3xl p-8 shadow-warm border border-gray-100 space-y-6">
                <div>
                  <h2 className="text-xl font-extrabold text-gray-900">Setting Poin</h2>
                  <p className="text-sm text-gray-400 mt-1">Atur berapa poin yang guide dapat setiap kunjungan</p>
                </div>

                <div>
                  <Label required>Poin per Kunjungan</Label>
                  <div className="flex items-center gap-4">
                    <input
                      type="range"
                      min={10}
                      max={1000}
                      step={10}
                      value={form.points_per_visit}
                      onChange={(e) => set("points_per_visit", Number(e.target.value))}
                      className="flex-1 accent-teal"
                    />
                    <div className="w-20">
                      <Input
                        value={String(form.points_per_visit)}
                        onChange={(v) => {
                          const n = Math.min(1000, Math.max(10, Number(v) || 10))
                          set("points_per_visit", n)
                        }}
                        type="number"
                        className="text-center font-bold"
                      />
                    </div>
                  </div>
                  <div className="mt-4 p-4 rounded-2xl bg-teal-light border border-teal/20">
                    <p className="text-sm font-semibold text-teal">
                      ✨ Guide dapat <span className="font-extrabold">{form.points_per_visit} poin</span> setiap membawa tamu ke {form.name || "usaha kamu"}
                    </p>
                  </div>
                </div>

                <div>
                  <Label required>Minimum Kunjungan untuk Reward</Label>
                  <div className="flex items-center gap-4">
                    <input
                      type="range"
                      min={1}
                      max={50}
                      value={form.min_visits}
                      onChange={(e) => set("min_visits", Number(e.target.value))}
                      className="flex-1 accent-amber"
                    />
                    <div className="w-20">
                      <Input
                        value={String(form.min_visits)}
                        onChange={(v) => {
                          const n = Math.min(50, Math.max(1, Number(v) || 1))
                          set("min_visits", n)
                        }}
                        type="number"
                        className="text-center font-bold"
                      />
                    </div>
                  </div>
                  <div className="mt-4 p-4 rounded-2xl bg-amber-light border border-amber/20">
                    <p className="text-sm font-semibold text-amber">
                      🎁 Guide perlu <span className="font-extrabold">{form.min_visits} kunjungan</span> untuk mulai dapat reward dari usaha kamu
                    </p>
                  </div>
                </div>
              </div>
            )}

            {/* ── Step 4 — Review ───────────────────────────────────────── */}
            {step === 4 && (
              <div className="space-y-4">
                <div className="bg-white rounded-3xl p-8 shadow-warm border border-gray-100">
                  <h2 className="text-xl font-extrabold text-gray-900 mb-6">Review Sebelum Daftar</h2>

                  {/* Section: Info Dasar */}
                  <div className="mb-6">
                    <div className="flex items-center justify-between mb-3">
                      <h3 className="text-xs font-bold text-gray-400 uppercase tracking-widest">Info Dasar</h3>
                      <button
                        onClick={() => setStep(1)}
                        className="text-xs font-semibold text-teal hover:underline"
                      >
                        Edit
                      </button>
                    </div>
                    <div className="bg-gray-50 rounded-2xl p-4 space-y-2">
                      <p className="text-sm font-bold text-gray-800">{form.name}</p>
                      <span className="inline-block text-xs font-semibold bg-teal-light text-teal px-2 py-0.5 rounded-full">
                        {categoryLabel}
                      </span>
                      {form.description && (
                        <p className="text-sm text-gray-500 leading-relaxed">{form.description}</p>
                      )}
                    </div>
                  </div>

                  {/* Section: Kontak */}
                  <div className="mb-6">
                    <div className="flex items-center justify-between mb-3">
                      <h3 className="text-xs font-bold text-gray-400 uppercase tracking-widest">Kontak & Lokasi</h3>
                      <button
                        onClick={() => setStep(2)}
                        className="text-xs font-semibold text-teal hover:underline"
                      >
                        Edit
                      </button>
                    </div>
                    <div className="bg-gray-50 rounded-2xl p-4 space-y-1.5">
                      <p className="text-sm text-gray-700">{form.address}, {form.city}</p>
                      <p className="text-sm text-gray-700">+62{form.phone}</p>
                      <p className="text-sm text-gray-700">{form.email}</p>
                      {form.website && <p className="text-sm text-teal">{form.website}</p>}
                    </div>
                  </div>

                  {/* Section: Setting Poin */}
                  <div>
                    <div className="flex items-center justify-between mb-3">
                      <h3 className="text-xs font-bold text-gray-400 uppercase tracking-widest">Setting Poin</h3>
                      <button
                        onClick={() => setStep(3)}
                        className="text-xs font-semibold text-teal hover:underline"
                      >
                        Edit
                      </button>
                    </div>
                    <div className="bg-gray-50 rounded-2xl p-4 flex gap-4">
                      <div className="flex-1 text-center">
                        <p className="text-2xl font-extrabold text-teal">{form.points_per_visit}</p>
                        <p className="text-xs text-gray-400 mt-0.5">poin / kunjungan</p>
                      </div>
                      <div className="w-px bg-gray-200" />
                      <div className="flex-1 text-center">
                        <p className="text-2xl font-extrabold text-amber">{form.min_visits}</p>
                        <p className="text-xs text-gray-400 mt-0.5">min. kunjungan</p>
                      </div>
                    </div>
                  </div>
                </div>

                {apiError && (
                  <div className="bg-red-50 border border-red-100 rounded-2xl px-5 py-4 text-sm text-red-700 font-medium">
                    {apiError}
                  </div>
                )}
              </div>
            )}

            {/* ── Navigation buttons ────────────────────────────────────── */}
            <div className="flex items-center justify-between mt-6">
              <button
                onClick={back}
                disabled={step === 1}
                className="flex items-center gap-2 px-5 py-3 rounded-full text-sm font-semibold text-gray-500 hover:text-teal hover:bg-teal-light disabled:opacity-0 transition-all duration-200"
              >
                <ChevronLeft size={16} /> Sebelumnya
              </button>

              {step < 4 ? (
                <button
                  onClick={next}
                  className="flex items-center gap-2 px-6 py-3 bg-teal text-white text-sm font-bold rounded-full hover:bg-teal-dark active:scale-95 transition-all duration-200 shadow-warm"
                >
                  Selanjutnya <ChevronRight size={16} />
                </button>
              ) : (
                <button
                  onClick={submit}
                  disabled={loading}
                  className="flex items-center gap-2 px-7 py-3 bg-teal text-white text-sm font-bold rounded-full hover:bg-teal-dark active:scale-95 disabled:opacity-70 transition-all duration-200 shadow-warm"
                >
                  {loading ? (
                    <><Loader2 size={16} className="animate-spin" /> Mendaftarkan...</>
                  ) : (
                    <><Check size={16} /> Daftar Usaha</>
                  )}
                </button>
              )}
            </div>
          </div>
        </main>
      </div>
    </div>
  )
}
