"use client"

import { useEffect, useState } from "react"
import { useRouter } from "next/navigation"
import Image from "next/image"
import Link from "next/link"
import {
  Users, MapPin, Clock, LogOut, Bell, ChevronRight,
  LayoutDashboard, UserPlus, BarChart3, Settings, Loader2,
} from "lucide-react"
import api, { extractApiError } from "@/lib/api"
import { clearTokens, getUser, saveUser, UserProfile } from "@/lib/auth"

const stats = [
  { label: "Total Guide",         value: "0", icon: <Users size={20} />,   color: "text-teal",      bg: "bg-teal-light"   },
  { label: "Total Kunjungan",     value: "0", icon: <MapPin size={20} />,  color: "text-amber",     bg: "bg-amber-light"  },
  { label: "Redemption Pending",  value: "0", icon: <Clock size={20} />,   color: "text-purple-600", bg: "bg-purple-50"   },
]

const sidebarLinks = [
  { icon: <LayoutDashboard size={18} />, label: "Beranda",   href: "/dashboard/business", active: true  },
  { icon: <UserPlus size={18} />,        label: "Guide",     href: "/dashboard/business", active: false },
  { icon: <BarChart3 size={18} />,       label: "Laporan",   href: "/dashboard/business", active: false },
  { icon: <Settings size={18} />,        label: "Pengaturan", href: "/dashboard/business", active: false },
]

export default function BusinessDashboard() {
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

  const firstName = user?.full_name?.split(" ")[0] ?? "Pemilik Usaha"

  return (
    <div className="min-h-screen bg-cream flex">
      {/* ── Sidebar ─────────────────────────────────────────────────────── */}
      <aside className="hidden lg:flex w-64 flex-col bg-white border-r border-gray-100 shadow-warm-sm">
        <div className="px-6 py-5 border-b border-gray-100">
          <Link href="/" className="inline-flex items-center gap-2">
            <Image src="/Logo.png" alt="MaiMelali" width={100} height={67} className="h-8 w-auto object-contain" />
            <span className="text-base font-bold text-teal">MaiMelali</span>
          </Link>
        </div>

        <div className="mx-4 mt-5 mb-2 p-3 bg-amber-light rounded-2xl">
          <div className="flex items-center gap-3">
            <div className="w-9 h-9 rounded-full bg-amber flex items-center justify-center text-white font-bold text-sm shrink-0">
              {user?.full_name?.[0]?.toUpperCase() ?? "B"}
            </div>
            <div className="min-w-0">
              <p className="text-sm font-bold text-gray-900 truncate">{user?.full_name ?? "Pemilik Usaha"}</p>
              <p className="text-xs text-amber font-semibold">Pemilik Usaha</p>
            </div>
          </div>
        </div>

        <nav className="flex-1 px-3 py-4 space-y-1">
          {sidebarLinks.map((link) => (
            <Link
              key={link.label}
              href={link.href}
              className={`flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm font-semibold transition-all duration-200 ${
                link.active
                  ? "bg-amber-light text-amber"
                  : "text-gray-500 hover:text-amber hover:bg-amber-light/60"
              }`}
            >
              {link.icon}
              {link.label}
            </Link>
          ))}
        </nav>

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
        <header className="bg-white border-b border-gray-100 px-6 py-4 flex items-center justify-between shadow-warm-sm">
          <div>
            <h1 className="text-lg font-extrabold text-gray-900">Dashboard Usaha</h1>
            <p className="text-xs text-gray-400">Hari ini, {new Date().toLocaleDateString("id-ID", { weekday: "long", day: "numeric", month: "long", year: "numeric" })}</p>
          </div>
          <div className="flex items-center gap-3">
            <button className="p-2 rounded-xl text-gray-400 hover:text-amber hover:bg-amber-light transition-all duration-200">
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
            style={{ background: "#BA7517" }}
          >
            <div className="absolute -top-8 -right-8 w-40 h-40 rounded-full opacity-10 bg-white" />
            <div className="absolute -bottom-10 right-16 w-28 h-28 rounded-full opacity-10 bg-white" />
            <div className="relative z-10">
              <p className="text-white/70 text-sm font-medium mb-1">Selamat datang kembali 👋</p>
              <h2 className="text-2xl md:text-3xl font-extrabold">{firstName}!</h2>
              <p className="mt-2 text-white/80 text-sm max-w-md">
                Kelola reward guide, pantau kunjungan, dan tingkatkan bisnis pariwisata kamu.
              </p>
              <button className="mt-5 inline-flex items-center gap-2 px-5 py-2.5 bg-white text-amber text-sm font-bold rounded-full hover:bg-amber-light active:scale-95 transition-all duration-200 shadow-warm-sm">
                Invite Guide <ChevronRight size={16} />
              </button>
            </div>
          </div>

          {/* Stats */}
          <div>
            <h3 className="text-sm font-bold text-gray-500 uppercase tracking-wider mb-4">Statistik Usaha</h3>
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
            <div className="w-16 h-16 rounded-2xl bg-amber-light flex items-center justify-center mx-auto mb-5">
              <Users size={28} className="text-amber" />
            </div>
            <h3 className="text-lg font-extrabold text-gray-800">Belum Ada Guide Terdaftar</h3>
            <p className="mt-2 text-sm text-gray-400 max-w-sm mx-auto leading-relaxed">
              Belum ada guide terdaftar. Mulai invite guide ke usaha Anda!
            </p>
            <button className="mt-6 inline-flex items-center gap-2 px-6 py-3 bg-amber text-white text-sm font-bold rounded-full hover:bg-amber-700 active:scale-95 transition-all duration-200 shadow-warm">
              Invite Guide Sekarang <ChevronRight size={16} />
            </button>
          </div>
        </main>
      </div>
    </div>
  )
}
