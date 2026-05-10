"use client"

import { useEffect, useState } from "react"
import { useRouter } from "next/navigation"
import Image from "next/image"
import Link from "next/link"
import {
  Star, MapPin, Gift, LogOut, Bell, ChevronRight,
  LayoutDashboard, History, Award, Settings, Loader2,
} from "lucide-react"
import api, { extractApiError } from "@/lib/api"
import { clearTokens, getUser, saveUser, UserProfile } from "@/lib/auth"

const stats = [
  { label: "Total Poin",     value: "0",  icon: <Star size={20} />,    color: "text-amber",    bg: "bg-amber-light"  },
  { label: "Total Kunjungan", value: "0", icon: <MapPin size={20} />,  color: "text-teal",     bg: "bg-teal-light"   },
  { label: "Reward Tersedia", value: "0", icon: <Gift size={20} />,    color: "text-purple-600", bg: "bg-purple-50"  },
]

const sidebarLinks = [
  { icon: <LayoutDashboard size={18} />, label: "Beranda",   href: "/dashboard/guide",    active: true  },
  { icon: <History size={18} />,         label: "Riwayat",   href: "/dashboard/guide",    active: false },
  { icon: <Award size={18} />,           label: "Reward",    href: "/dashboard/guide",    active: false },
  { icon: <Settings size={18} />,        label: "Pengaturan", href: "/dashboard/guide",   active: false },
]

export default function GuideDashboard() {
  const router = useRouter()
  const [user,    setUser]    = useState<UserProfile | null>(getUser())
  const [loading, setLoading] = useState(!user)

  useEffect(() => {
    if (user) return
    api.get<{ data: UserProfile }>("/auth/me")
      .then(({ data }) => { saveUser(data.data); setUser(data.data) })
      .catch((err) => {
        const { message } = extractApiError(err)
        console.error("profile fetch failed:", message)
      })
      .finally(() => setLoading(false))
  }, [user])

  function handleLogout() {
    const refreshToken = document.cookie.match(/mai_refresh=([^;]*)/)?.[1]
    if (refreshToken) {
      api.post("/auth/logout", { refresh_token: decodeURIComponent(refreshToken) }).catch(() => {})
    }
    clearTokens()
    router.push("/")
  }

  if (loading) {
    return (
      <div className="min-h-screen bg-cream flex items-center justify-center">
        <Loader2 className="animate-spin text-teal" size={36} />
      </div>
    )
  }

  const firstName = user?.full_name?.split(" ")[0] ?? "Guide"

  return (
    <div className="min-h-screen bg-cream flex">
      {/* ── Sidebar ─────────────────────────────────────────────────────── */}
      <aside className="hidden lg:flex w-64 flex-col bg-white border-r border-gray-100 shadow-warm-sm">
        {/* Logo */}
        <div className="px-6 py-5 border-b border-gray-100">
          <Link href="/" className="inline-flex items-center gap-2">
            <Image src="/Logo.png" alt="MaiMelali" width={100} height={67} className="h-8 w-auto object-contain" />
            <span className="text-base font-bold text-teal">MaiMelali</span>
          </Link>
        </div>

        {/* User chip */}
        <div className="mx-4 mt-5 mb-2 p-3 bg-teal-light rounded-2xl">
          <div className="flex items-center gap-3">
            <div className="w-9 h-9 rounded-full bg-teal flex items-center justify-center text-white font-bold text-sm shrink-0">
              {user?.full_name?.[0]?.toUpperCase() ?? "G"}
            </div>
            <div className="min-w-0">
              <p className="text-sm font-bold text-gray-900 truncate">{user?.full_name ?? "Guide"}</p>
              <p className="text-xs text-teal font-semibold">Guide</p>
            </div>
          </div>
        </div>

        {/* Nav links */}
        <nav className="flex-1 px-3 py-4 space-y-1">
          {sidebarLinks.map((link) => (
            <Link
              key={link.label}
              href={link.href}
              className={`flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm font-semibold transition-all duration-200 ${
                link.active
                  ? "bg-teal-light text-teal"
                  : "text-gray-500 hover:text-teal hover:bg-teal-light/60"
              }`}
            >
              {link.icon}
              {link.label}
            </Link>
          ))}
        </nav>

        {/* Logout */}
        <div className="px-3 pb-6">
          <button
            onClick={handleLogout}
            className="w-full flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm font-semibold text-gray-400 hover:text-red-500 hover:bg-red-50 transition-all duration-200"
          >
            <LogOut size={18} />
            Keluar
          </button>
        </div>
      </aside>

      {/* ── Main content ─────────────────────────────────────────────────── */}
      <div className="flex-1 flex flex-col min-w-0">
        {/* Topbar */}
        <header className="bg-white border-b border-gray-100 px-6 py-4 flex items-center justify-between shadow-warm-sm">
          <div>
            <h1 className="text-lg font-extrabold text-gray-900">Dashboard Guide</h1>
            <p className="text-xs text-gray-400">Hari ini, {new Date().toLocaleDateString("id-ID", { weekday: "long", day: "numeric", month: "long", year: "numeric" })}</p>
          </div>
          <div className="flex items-center gap-3">
            <button className="p-2 rounded-xl text-gray-400 hover:text-teal hover:bg-teal-light transition-all duration-200">
              <Bell size={20} />
            </button>
            <button
              onClick={handleLogout}
              className="lg:hidden flex items-center gap-2 px-4 py-2 rounded-full text-sm font-semibold text-red-500 hover:bg-red-50 transition-all duration-200"
            >
              <LogOut size={16} /> Keluar
            </button>
          </div>
        </header>

        <main className="flex-1 p-6 md:p-8 space-y-8">
          {/* Welcome card */}
          <div
            className="rounded-3xl p-6 md:p-8 text-white relative overflow-hidden"
            style={{ background: "#0F6E56" }}
          >
            <div className="absolute -top-8 -right-8 w-40 h-40 rounded-full opacity-10 bg-white" />
            <div className="absolute -bottom-10 right-16 w-28 h-28 rounded-full opacity-10 bg-white" />
            <div className="relative z-10">
              <p className="text-white/70 text-sm font-medium mb-1">Selamat datang kembali 👋</p>
              <h2 className="text-2xl md:text-3xl font-extrabold">{firstName}!</h2>
              <p className="mt-2 text-white/80 text-sm max-w-md">
                Kumpulkan poin dari setiap kunjungan dan tukarkan dengan reward menarik.
              </p>
              <button className="mt-5 inline-flex items-center gap-2 px-5 py-2.5 bg-white text-teal text-sm font-bold rounded-full hover:bg-teal-light active:scale-95 transition-all duration-200 shadow-warm-sm">
                Lihat Reward <ChevronRight size={16} />
              </button>
            </div>
          </div>

          {/* Stats */}
          <div>
            <h3 className="text-sm font-bold text-gray-500 uppercase tracking-wider mb-4">Statistik Saya</h3>
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
              {stats.map((s) => (
                <div key={s.label} className="bg-white rounded-2xl p-5 border border-gray-100 shadow-warm-sm hover:shadow-warm transition-all duration-200">
                  <div className={`w-10 h-10 rounded-xl flex items-center justify-center mb-3 ${s.bg} ${s.color}`}>
                    {s.icon}
                  </div>
                  <p className="text-2xl font-extrabold text-gray-900">{s.value}</p>
                  <p className="text-sm text-gray-400 mt-0.5">{s.label}</p>
                </div>
              ))}
            </div>
          </div>

          {/* Empty state */}
          <div className="bg-white rounded-3xl p-10 border border-gray-100 shadow-warm-sm text-center">
            <div className="w-16 h-16 rounded-2xl bg-teal-light flex items-center justify-center mx-auto mb-5">
              <MapPin size={28} className="text-teal" />
            </div>
            <h3 className="text-lg font-extrabold text-gray-800">Belum Ada Kunjungan</h3>
            <p className="mt-2 text-sm text-gray-400 max-w-sm mx-auto leading-relaxed">
              Belum ada kunjungan. Mulai bawa tamu dan kumpulkan poin!
            </p>
            <button className="mt-6 inline-flex items-center gap-2 px-6 py-3 bg-teal text-white text-sm font-bold rounded-full hover:bg-teal-dark active:scale-95 transition-all duration-200 shadow-warm">
              Cara Mendapatkan Poin <ChevronRight size={16} />
            </button>
          </div>
        </main>
      </div>
    </div>
  )
}
