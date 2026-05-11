"use client"

import { useEffect, useState, useCallback } from "react"
import { useRouter } from "next/navigation"
import Image from "next/image"
import Link from "next/link"
import {
  Users, MapPin, Clock, LogOut, Bell, ChevronRight, Plus,
  LayoutDashboard, UserPlus, BarChart3, Settings, Loader2,
  Tag, Building2, CheckCircle, Gift, Store,
} from "lucide-react"
import {
  extractApiError, businessService, visitService, pointService,
  type Business, type GuideBusiness, type Redemption, type BusinessStats,
} from "@/lib/api"
import authApi from "@/lib/api"
import { clearTokens, getUser, saveUser, UserProfile } from "@/lib/auth"

// ── Sidebar links ─────────────────────────────────────────────────────────────

const sidebarLinks = [
  { icon: <LayoutDashboard size={18} />, label: "Beranda",       href: "/dashboard/business",         active: true  },
  { icon: <UserPlus size={18} />,        label: "Kelola Guide",  href: "/dashboard/business/guides",  active: false },
  { icon: <Tag size={18} />,             label: "Penawaran",     href: "/dashboard/business/offers",  active: false },
  { icon: <BarChart3 size={18} />,       label: "Laporan",       href: "/dashboard/business/reports", active: false },
  { icon: <Settings size={18} />,        label: "Pengaturan",    href: "/dashboard/business/settings",active: false },
]

// ── Skeleton ──────────────────────────────────────────────────────────────────

function StatSkeleton() {
  return (
    <div className="bg-white rounded-2xl p-5 border border-gray-100 shadow-warm-sm animate-pulse">
      <div className="w-10 h-10 rounded-xl bg-gray-100 mb-3" />
      <div className="h-7 w-20 bg-gray-100 rounded-lg mb-1" />
      <div className="h-4 w-28 bg-gray-100 rounded" />
    </div>
  )
}

function RowSkeleton() {
  return (
    <div className="flex items-center gap-3 py-3 animate-pulse">
      <div className="w-9 h-9 rounded-full bg-gray-100 shrink-0" />
      <div className="flex-1 space-y-1.5">
        <div className="h-4 w-40 bg-gray-100 rounded" />
        <div className="h-3 w-24 bg-gray-100 rounded" />
      </div>
      <div className="h-5 w-16 bg-gray-100 rounded" />
    </div>
  )
}

// ── Helpers ───────────────────────────────────────────────────────────────────

const categoryLabel: Record<string, string> = {
  spa: "Spa", restaurant: "Restoran", activity: "Aktivitas",
  souvenir: "Oleh-oleh", transport: "Transport", other: "Lainnya",
}

function categoryBadge(cat: string) {
  const colorMap: Record<string, string> = {
    spa: "bg-teal-light text-teal", restaurant: "bg-orange-50 text-orange-600",
    activity: "bg-blue-50 text-blue-600", souvenir: "bg-purple-50 text-purple-600",
    transport: "bg-amber-light text-amber", other: "bg-gray-100 text-gray-500",
  }
  return (
    <span className={`text-xs font-semibold px-2 py-0.5 rounded-full ${colorMap[cat] ?? "bg-gray-100 text-gray-500"}`}>
      {categoryLabel[cat] ?? cat}
    </span>
  )
}

// ── Main page ─────────────────────────────────────────────────────────────────

export default function BusinessDashboard() {
  const router = useRouter()

  const [user,          setUser]          = useState<UserProfile | null>(getUser())
  const [userLoading,   setUserLoading]   = useState(!getUser())
  const [businesses,    setBusinesses]    = useState<Business[] | null>(null)
  const [guides,        setGuides]        = useState<GuideBusiness[] | null>(null)
  const [stats,         setStats]         = useState<BusinessStats | null>(null)
  const [redemptions,   setRedemptions]   = useState<Redemption[] | null>(null)
  const [dataLoading,   setDataLoading]   = useState(true)
  const [dataError,     setDataError]     = useState<string | null>(null)
  // eslint-disable-next-line @typescript-eslint/no-unused-vars
  const [redeemLoading, setRedeemLoading] = useState<string | null>(null)

  // Fetch user profile
  useEffect(() => {
    if (user) { setUserLoading(false); return }
    authApi.get<{ data: UserProfile }>("/auth/me")
      .then(({ data }) => { saveUser(data.data); setUser(data.data) })
      .catch((err) => console.error("profile fetch failed:", extractApiError(err).message))
      .finally(() => setUserLoading(false))
  }, [user])

  // Fetch dashboard data
  const loadData = useCallback(async () => {
    setDataLoading(true)
    setDataError(null)
    try {
      const bizRes = await businessService.getMyBusinesses()
      const bizList = bizRes.data.data ?? []
      setBusinesses(bizList)

      if (bizList.length > 0) {
        const biz = bizList[0]
        const [guidesRes, statsRes, redemRes] = await Promise.allSettled([
          businessService.getGuides(biz.id),
          visitService.getBusinessStats(biz.id),
          pointService.getIncomingRedemptions(),
        ])
        if (guidesRes.status === "fulfilled") setGuides(guidesRes.value.data.data ?? [])
        if (statsRes.status === "fulfilled")  setStats(statsRes.value.data.data)
        if (redemRes.status === "fulfilled")  setRedemptions(redemRes.value.data.data ?? [])
      }
    } catch (err) {
      setDataError(extractApiError(err).message)
    } finally {
      setDataLoading(false)
    }
  }, [])

  useEffect(() => { loadData() }, [loadData])

  function handleLogout() {
    const refreshToken = document.cookie.match(/mai_refresh=([^;]*)/)?.[1]
    if (refreshToken) {
      authApi.post("/auth/logout", { refresh_token: decodeURIComponent(refreshToken) }).catch(() => {})
    }
    clearTokens()
    router.push("/")
  }

  if (userLoading) {
    return (
      <div className="min-h-screen bg-cream flex items-center justify-center">
        <Loader2 className="animate-spin text-teal" size={36} />
      </div>
    )
  }

  const firstName = user?.full_name?.split(" ")[0] ?? "Pemilik Usaha"
  const hasBusiness = businesses && businesses.length > 0
  const activeBiz = hasBusiness ? businesses[0] : null
  const pendingCount = redemptions?.filter(r => r.status === "pending").length ?? 0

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
          {!hasBusiness && (
            <Link
              href="/dashboard/business/create"
              className="flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm font-semibold text-amber bg-amber-light hover:bg-amber/10 transition-all duration-200 mb-2"
            >
              <Plus size={18} /> Daftar Usaha
            </Link>
          )}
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
              {link.label === "Penawaran" && pendingCount > 0 && (
                <span className="ml-auto bg-amber text-white text-xs font-bold px-1.5 py-0.5 rounded-full">
                  {pendingCount}
                </span>
              )}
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

      {/* ── Main ──────────────────────────────────────────────────────────── */}
      <div className="flex-1 flex flex-col min-w-0">
        <header className="bg-white border-b border-gray-100 px-6 py-4 flex items-center justify-between shadow-warm-sm">
          <div>
            <h1 className="text-lg font-extrabold text-gray-900">Dashboard Usaha</h1>
            <p className="text-xs text-gray-400">
              Hari ini,{" "}
              {new Date().toLocaleDateString("id-ID", {
                weekday: "long", day: "numeric", month: "long", year: "numeric",
              })}
            </p>
          </div>
          <div className="flex items-center gap-3">
            <button className="p-2 rounded-xl text-gray-400 hover:text-amber hover:bg-amber-light transition-all duration-200 relative">
              <Bell size={20} />
              {pendingCount > 0 && (
                <span className="absolute top-1 right-1 w-2 h-2 bg-amber rounded-full" />
              )}
            </button>
            <button
              onClick={handleLogout}
              className="lg:hidden flex items-center gap-2 px-4 py-2 rounded-full text-sm font-semibold text-red-500 hover:bg-red-50 transition-all duration-200"
            >
              <LogOut size={16} /> Keluar
            </button>
          </div>
        </header>

        <main className="flex-1 p-6 md:p-8 space-y-8 overflow-y-auto">
          {/* Error */}
          {dataError && (
            <div className="bg-red-50 border border-red-100 rounded-2xl px-5 py-4 text-sm text-red-700 font-medium">
              {dataError}
            </div>
          )}

          {/* Welcome */}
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
                {hasBusiness
                  ? "Kelola reward guide, pantau kunjungan, dan tingkatkan bisnis pariwisata kamu."
                  : "Daftarkan usaha kamu sekarang dan mulai bekerja sama dengan guide lokal Bali!"}
              </p>
              {hasBusiness ? (
                <Link
                  href="/dashboard/business/guides"
                  className="mt-5 inline-flex items-center gap-2 px-5 py-2.5 bg-white text-amber text-sm font-bold rounded-full hover:bg-amber-light active:scale-95 transition-all duration-200 shadow-warm-sm"
                >
                  <Users size={16} /> Kelola Guide <ChevronRight size={16} />
                </Link>
              ) : (
                <Link
                  href="/dashboard/business/create"
                  className="mt-5 inline-flex items-center gap-2 px-5 py-2.5 bg-white text-amber text-sm font-bold rounded-full hover:bg-amber-light active:scale-95 transition-all duration-200 shadow-warm-sm"
                >
                  <Plus size={16} /> Daftar Usaha Sekarang <ChevronRight size={16} />
                </Link>
              )}
            </div>
          </div>

          {/* No business CTA */}
          {!dataLoading && !hasBusiness && (
            <div className="bg-white rounded-3xl p-10 border-2 border-dashed border-amber/30 shadow-warm-sm text-center">
              <div className="w-16 h-16 rounded-2xl bg-amber-light flex items-center justify-center mx-auto mb-5">
                <Store size={28} className="text-amber" />
              </div>
              <h3 className="text-lg font-extrabold text-gray-800">Belum Ada Usaha Terdaftar</h3>
              <p className="mt-2 text-sm text-gray-400 max-w-sm mx-auto leading-relaxed">
                Daftarkan usaha kamu untuk mulai bekerja sama dengan guide lokal dan dapatkan lebih banyak tamu.
              </p>
              <Link
                href="/dashboard/business/create"
                className="mt-6 inline-flex items-center gap-2 px-6 py-3 bg-amber text-white text-sm font-bold rounded-full hover:bg-amber-700 active:scale-95 transition-all duration-200 shadow-warm"
              >
                <Plus size={16} /> Daftar Usaha Sekarang <ChevronRight size={16} />
              </Link>
            </div>
          )}

          {/* Stats — only when has business */}
          {(dataLoading || hasBusiness) && (
            <div>
              <div className="flex items-center justify-between mb-4">
                <h3 className="text-sm font-bold text-gray-500 uppercase tracking-wider">Statistik Usaha</h3>
                {activeBiz && (
                  <span className="text-xs text-gray-400 font-medium">{activeBiz.name}</span>
                )}
              </div>
              <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
                {dataLoading ? (
                  <><StatSkeleton /><StatSkeleton /><StatSkeleton /></>
                ) : (
                  <>
                    <div className="bg-white rounded-2xl p-5 border border-gray-100 shadow-warm-sm hover:shadow-warm transition-all duration-200">
                      <div className="w-10 h-10 rounded-xl bg-teal-light text-teal flex items-center justify-center mb-3">
                        <Users size={20} />
                      </div>
                      <p className="text-2xl font-extrabold text-gray-900">
                        {activeBiz?.total_guides ?? 0}
                      </p>
                      <p className="text-sm text-gray-400 mt-0.5">Total Guide</p>
                    </div>

                    <div className="bg-white rounded-2xl p-5 border border-gray-100 shadow-warm-sm hover:shadow-warm transition-all duration-200">
                      <div className="w-10 h-10 rounded-xl bg-amber-light text-amber flex items-center justify-center mb-3">
                        <MapPin size={20} />
                      </div>
                      <p className="text-2xl font-extrabold text-gray-900">
                        {stats?.total_visits ?? activeBiz?.total_visits ?? 0}
                      </p>
                      <p className="text-sm text-gray-400 mt-0.5">Total Kunjungan</p>
                    </div>

                    <div className="bg-white rounded-2xl p-5 border border-gray-100 shadow-warm-sm hover:shadow-warm transition-all duration-200">
                      <div className="w-10 h-10 rounded-xl bg-purple-50 text-purple-600 flex items-center justify-center mb-3">
                        <Clock size={20} />
                      </div>
                      <p className="text-2xl font-extrabold text-gray-900">{pendingCount}</p>
                      <p className="text-sm text-gray-400 mt-0.5">Redemption Pending</p>
                    </div>
                  </>
                )}
              </div>
            </div>
          )}

          {/* Two-column: guides + business info */}
          {(dataLoading || hasBusiness) && (
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
              {/* Guide list */}
              <div className="bg-white rounded-2xl border border-gray-100 shadow-warm-sm">
                <div className="flex items-center justify-between px-5 pt-5 pb-3 border-b border-gray-50">
                  <h3 className="text-sm font-extrabold text-gray-800">Guide Aktif</h3>
                  <Link href="/dashboard/business/guides" className="text-xs font-semibold text-amber hover:underline">
                    Kelola
                  </Link>
                </div>
                <div className="px-5 divide-y divide-gray-50">
                  {dataLoading ? (
                    <><RowSkeleton /><RowSkeleton /><RowSkeleton /></>
                  ) : !guides || guides.filter(g => g.status === "active").length === 0 ? (
                    <div className="py-10 text-center">
                      <p className="text-sm text-gray-400 mb-3">Belum ada guide aktif</p>
                      <Link
                        href="/dashboard/business/guides"
                        className="inline-flex items-center gap-1 text-xs font-semibold text-amber hover:underline"
                      >
                        <UserPlus size={12} /> Invite Guide
                      </Link>
                    </div>
                  ) : (
                    guides
                      .filter(g => g.status === "active")
                      .slice(0, 5)
                      .map((g) => (
                        <div key={g.id} className="flex items-center gap-3 py-3">
                          <div className="w-9 h-9 rounded-full bg-teal-light text-teal flex items-center justify-center text-sm font-bold shrink-0">
                            G
                          </div>
                          <div className="flex-1 min-w-0">
                            <p className="text-sm font-semibold text-gray-800 truncate">
                              Guide #{g.guide_id.slice(0, 8)}
                            </p>
                            <p className="text-xs text-gray-400">{g.total_visits} kunjungan</p>
                          </div>
                          <span className="text-sm font-bold text-teal shrink-0">
                            {(g.total_points_earned ?? 0).toLocaleString("id-ID")} poin
                          </span>
                        </div>
                      ))
                  )}
                </div>
              </div>

              {/* Business info */}
              <div className="bg-white rounded-2xl border border-gray-100 shadow-warm-sm">
                <div className="px-5 pt-5 pb-3 border-b border-gray-50">
                  <h3 className="text-sm font-extrabold text-gray-800">Info Usaha</h3>
                </div>
                {dataLoading ? (
                  <div className="px-5 py-4 space-y-3 animate-pulse">
                    <div className="h-5 w-40 bg-gray-100 rounded" />
                    <div className="h-4 w-32 bg-gray-100 rounded" />
                    <div className="h-4 w-48 bg-gray-100 rounded" />
                  </div>
                ) : activeBiz ? (
                  <div className="px-5 py-4 space-y-3">
                    <div className="flex items-center gap-2">
                      <Building2 size={16} className="text-gray-400 shrink-0" />
                      <span className="text-sm font-semibold text-gray-800">{activeBiz.name}</span>
                      {activeBiz.is_verified && (
                        <CheckCircle size={14} className="text-teal shrink-0" />
                      )}
                    </div>
                    <div className="flex items-center gap-2">
                      {categoryBadge(activeBiz.category)}
                      <span className={`text-xs font-semibold px-2 py-0.5 rounded-full ${
                        activeBiz.is_active ? "bg-green-50 text-green-700" : "bg-red-50 text-red-600"
                      }`}>
                        {activeBiz.is_active ? "Aktif" : "Nonaktif"}
                      </span>
                    </div>
                    <div className="flex items-center gap-2 text-xs text-gray-400">
                      <MapPin size={12} />
                      <span>{activeBiz.address}, {activeBiz.city}</span>
                    </div>
                    <div className="pt-2 border-t border-gray-50">
                      <p className="text-xs text-gray-400">
                        {activeBiz.total_guides} guide · {activeBiz.total_visits} kunjungan total
                      </p>
                    </div>
                  </div>
                ) : null}
              </div>
            </div>
          )}

          {/* Pending redemptions */}
          {(dataLoading || (hasBusiness && (redemptions?.length ?? 0) > 0)) && (
            <div className="bg-white rounded-2xl border border-gray-100 shadow-warm-sm">
              <div className="flex items-center justify-between px-5 pt-5 pb-3 border-b border-gray-50">
                <h3 className="text-sm font-extrabold text-gray-800">Redemption Menunggu Persetujuan</h3>
                {pendingCount > 0 && (
                  <span className="bg-amber text-white text-xs font-bold px-2 py-0.5 rounded-full">
                    {pendingCount}
                  </span>
                )}
              </div>
              <div className="px-5 divide-y divide-gray-50">
                {dataLoading ? (
                  <><RowSkeleton /><RowSkeleton /></>
                ) : redemptions?.filter(r => r.status === "pending").length === 0 ? (
                  <div className="py-8 text-center">
                    <CheckCircle size={24} className="text-teal mx-auto mb-2" />
                    <p className="text-sm text-gray-400">Tidak ada redemption pending</p>
                  </div>
                ) : (
                  redemptions
                    ?.filter(r => r.status === "pending")
                    .map((r) => (
                      <div key={r.id} className="flex items-center gap-3 py-3">
                        <div className="w-9 h-9 rounded-full bg-amber-light text-amber flex items-center justify-center shrink-0">
                          <Gift size={16} />
                        </div>
                        <div className="flex-1 min-w-0">
                          <p className="text-sm font-semibold text-gray-800">
                            {(r.points_requested ?? 0).toLocaleString("id-ID")} poin
                          </p>
                          <p className="text-xs text-gray-400">
                            Guide #{r.guide_id.slice(0, 8)}
                          </p>
                        </div>
                        <div className="flex gap-2">
                          <button
                            disabled={redeemLoading === r.id}
                            className="px-3 py-1.5 bg-teal text-white text-xs font-bold rounded-full hover:bg-teal-dark disabled:opacity-50 transition-all duration-200"
                          >
                            {redeemLoading === r.id ? <Loader2 size={12} className="animate-spin" /> : "Setujui"}
                          </button>
                          <button
                            disabled={redeemLoading === r.id}
                            className="px-3 py-1.5 bg-red-50 text-red-600 text-xs font-bold rounded-full hover:bg-red-100 disabled:opacity-50 transition-all duration-200"
                          >
                            Tolak
                          </button>
                        </div>
                      </div>
                    ))
                )}
              </div>
            </div>
          )}
        </main>
      </div>
    </div>
  )
}
