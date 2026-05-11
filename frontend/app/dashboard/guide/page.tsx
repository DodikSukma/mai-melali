"use client"

import { useEffect, useState } from "react"
import { useRouter } from "next/navigation"
import Image from "next/image"
import Link from "next/link"
import {
  Star, MapPin, Gift, LogOut, Bell, ChevronRight, QrCode,
  LayoutDashboard, History, Award, Settings, Loader2, Tag,
  TrendingUp, ArrowUpRight, ArrowDownRight, Clock, CheckCircle, XCircle,
} from "lucide-react"
import {
  extractApiError, pointService, visitService,
  type PointTransaction, type Redemption, type GuideStats,
} from "@/lib/api"
import authApi from "@/lib/api"
import { clearTokens, getUser, saveUser, UserProfile } from "@/lib/auth"

// ── Sidebar links ─────────────────────────────────────────────────────────────

const sidebarLinks = [
  { icon: <LayoutDashboard size={18} />, label: "Beranda",    href: "/dashboard/guide",         active: true  },
  { icon: <QrCode size={18} />,          label: "Scan QR",   href: "/dashboard/guide/scan",    active: false },
  { icon: <Tag size={18} />,             label: "Penawaran", href: "/dashboard/guide/offers",  active: false },
  { icon: <History size={18} />,         label: "Riwayat",   href: "/dashboard/guide/history", active: false },
  { icon: <Award size={18} />,           label: "Reward",    href: "/dashboard/guide/rewards", active: false },
  { icon: <Settings size={18} />,        label: "Pengaturan",href: "/dashboard/guide/settings",active: false },
]

// ── Skeleton components ───────────────────────────────────────────────────────

function StatSkeleton() {
  return (
    <div className="bg-white rounded-2xl p-5 border border-gray-100 shadow-warm-sm animate-pulse">
      <div className="w-10 h-10 rounded-xl bg-gray-100 mb-3" />
      <div className="h-7 w-20 bg-gray-100 rounded-lg mb-1" />
      <div className="h-4 w-28 bg-gray-100 rounded" />
    </div>
  )
}

function TxSkeleton() {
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

function formatPoints(n: number) {
  return (n ?? 0).toLocaleString("id-ID")
}

function timeAgo(dateStr: string) {
  const diff = Date.now() - new Date(dateStr).getTime()
  const m = Math.floor(diff / 60_000)
  if (m < 60) return `${m} menit lalu`
  const h = Math.floor(m / 60)
  if (h < 24) return `${h} jam lalu`
  return `${Math.floor(h / 24)} hari lalu`
}

function redemptionStatusBadge(status: Redemption["status"]) {
  const map = {
    pending:  { label: "Menunggu", cls: "bg-yellow-50 text-yellow-700",  icon: <Clock size={12} /> },
    approved: { label: "Disetujui", cls: "bg-green-50 text-green-700",   icon: <CheckCircle size={12} /> },
    rejected: { label: "Ditolak",   cls: "bg-red-50 text-red-600",       icon: <XCircle size={12} /> },
  }
  const s = map[status]
  return (
    <span className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-semibold ${s.cls}`}>
      {s.icon} {s.label}
    </span>
  )
}

// ── Main page ─────────────────────────────────────────────────────────────────

export default function GuideDashboard() {
  const router = useRouter()

  const [user,         setUser]         = useState<UserProfile | null>(getUser())
  const [userLoading,  setUserLoading]  = useState(!getUser())
  const [stats,        setStats]        = useState<GuideStats | null>(null)
  const [balance,      setBalance]      = useState<number | null>(null)
  const [transactions, setTransactions] = useState<PointTransaction[] | null>(null)
  const [redemptions,  setRedemptions]  = useState<Redemption[] | null>(null)
  const [dataLoading,  setDataLoading]  = useState(true)
  const [dataError,    setDataError]    = useState<string | null>(null)

  // Fetch user profile
  useEffect(() => {
    if (user) { setUserLoading(false); return }
    authApi.get<{ data: UserProfile }>("/auth/me")
      .then(({ data }) => { saveUser(data.data); setUser(data.data) })
      .catch((err) => console.error("profile fetch failed:", extractApiError(err).message))
      .finally(() => setUserLoading(false))
  }, [user])

  // Fetch dashboard data in parallel
  useEffect(() => {
    setDataLoading(true)
    setDataError(null)

    Promise.allSettled([
      pointService.getBalance(),
      visitService.getGuideStats(),
      pointService.getTransactions(5),
      pointService.getRedemptions(3),
    ]).then(([balRes, statsRes, txRes, redemRes]) => {
      if (balRes.status === "fulfilled")   setBalance(balRes.value.data.data.balance)
      if (statsRes.status === "fulfilled") setStats(statsRes.value.data.data)
      if (txRes.status === "fulfilled")    setTransactions(txRes.value.data.data)
      if (redemRes.status === "fulfilled") setRedemptions(redemRes.value.data.data)

      const allFailed = [balRes, statsRes, txRes, redemRes].every(r => r.status === "rejected")
      if (allFailed) setDataError("Gagal memuat data. Pastikan backend berjalan.")
    }).finally(() => setDataLoading(false))
  }, [])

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

  const firstName = user?.full_name?.split(" ")[0] ?? "Guide"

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
            <p className="text-xs text-gray-400">
              Hari ini,{" "}
              {new Date().toLocaleDateString("id-ID", {
                weekday: "long", day: "numeric", month: "long", year: "numeric",
              })}
            </p>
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

        <main className="flex-1 p-6 md:p-8 space-y-8 overflow-y-auto">
          {/* Error banner */}
          {dataError && (
            <div className="bg-red-50 border border-red-100 rounded-2xl px-5 py-4 text-sm text-red-700 font-medium">
              {dataError}
            </div>
          )}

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
              <Link
                href="/dashboard/guide/scan"
                className="mt-5 inline-flex items-center gap-2 px-5 py-2.5 bg-white text-teal text-sm font-bold rounded-full hover:bg-teal-light active:scale-95 transition-all duration-200 shadow-warm-sm"
              >
                <QrCode size={16} /> Scan QR Sekarang
              </Link>
            </div>
          </div>

          {/* Stats */}
          <div>
            <h3 className="text-sm font-bold text-gray-500 uppercase tracking-wider mb-4">Statistik Saya</h3>
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
              {dataLoading ? (
                <><StatSkeleton /><StatSkeleton /><StatSkeleton /></>
              ) : (
                <>
                  <div className="bg-white rounded-2xl p-5 border border-gray-100 shadow-warm-sm hover:shadow-warm transition-all duration-200">
                    <div className="w-10 h-10 rounded-xl bg-amber-light text-amber flex items-center justify-center mb-3">
                      <Star size={20} />
                    </div>
                    <p className="text-2xl font-extrabold text-gray-900">
                      {balance !== null ? formatPoints(balance) : "—"}
                    </p>
                    <p className="text-sm text-gray-400 mt-0.5">Total Poin</p>
                  </div>

                  <div className="bg-white rounded-2xl p-5 border border-gray-100 shadow-warm-sm hover:shadow-warm transition-all duration-200">
                    <div className="w-10 h-10 rounded-xl bg-teal-light text-teal flex items-center justify-center mb-3">
                      <MapPin size={20} />
                    </div>
                    <p className="text-2xl font-extrabold text-gray-900">
                      {stats ? stats.total_visits : "—"}
                    </p>
                    <p className="text-sm text-gray-400 mt-0.5">Total Kunjungan</p>
                  </div>

                  <div className="bg-white rounded-2xl p-5 border border-gray-100 shadow-warm-sm hover:shadow-warm transition-all duration-200">
                    <div className="w-10 h-10 rounded-xl bg-purple-50 text-purple-600 flex items-center justify-center mb-3">
                      <TrendingUp size={20} />
                    </div>
                    <p className="text-2xl font-extrabold text-gray-900">
                      {stats ? stats.visits_this_month : "—"}
                    </p>
                    <p className="text-sm text-gray-400 mt-0.5">Kunjungan Bulan Ini</p>
                  </div>
                </>
              )}
            </div>
          </div>

          {/* Two-column: transactions + redemptions */}
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            {/* Recent transactions */}
            <div className="bg-white rounded-2xl border border-gray-100 shadow-warm-sm">
              <div className="flex items-center justify-between px-5 pt-5 pb-3 border-b border-gray-50">
                <h3 className="text-sm font-extrabold text-gray-800">Transaksi Terbaru</h3>
                <Link
                  href="/dashboard/guide/history"
                  className="text-xs font-semibold text-teal hover:underline"
                >
                  Lihat semua
                </Link>
              </div>
              <div className="px-5 divide-y divide-gray-50">
                {dataLoading ? (
                  <><TxSkeleton /><TxSkeleton /><TxSkeleton /></>
                ) : !transactions || transactions.length === 0 ? (
                  <div className="py-10 text-center">
                    <p className="text-sm text-gray-400">Belum ada transaksi poin</p>
                  </div>
                ) : (
                  transactions.map((tx) => (
                    <div key={tx.id} className="flex items-center gap-3 py-3">
                      <div className={`w-9 h-9 rounded-full flex items-center justify-center shrink-0 ${
                        tx.type === "earn" ? "bg-teal-light text-teal" : "bg-amber-light text-amber"
                      }`}>
                        {tx.type === "earn"
                          ? <ArrowUpRight size={16} />
                          : <ArrowDownRight size={16} />}
                      </div>
                      <div className="flex-1 min-w-0">
                        <p className="text-sm font-semibold text-gray-800 truncate">{tx.description}</p>
                        <p className="text-xs text-gray-400">{timeAgo(tx.created_at)}</p>
                      </div>
                      <span className={`text-sm font-bold shrink-0 ${
                        tx.type === "earn" ? "text-teal" : "text-amber"
                      }`}>
                        {tx.type === "earn" ? "+" : "-"}{formatPoints(tx.amount)}
                      </span>
                    </div>
                  ))
                )}
              </div>
            </div>

            {/* Recent redemptions */}
            <div className="bg-white rounded-2xl border border-gray-100 shadow-warm-sm">
              <div className="flex items-center justify-between px-5 pt-5 pb-3 border-b border-gray-50">
                <h3 className="text-sm font-extrabold text-gray-800">Redemption Terbaru</h3>
                <Link
                  href="/dashboard/guide/rewards"
                  className="text-xs font-semibold text-teal hover:underline"
                >
                  Lihat semua
                </Link>
              </div>
              <div className="px-5 divide-y divide-gray-50">
                {dataLoading ? (
                  <><TxSkeleton /><TxSkeleton /></>
                ) : !redemptions || redemptions.length === 0 ? (
                  <div className="py-10 text-center">
                    <p className="text-sm text-gray-400">Belum ada redemption</p>
                    <Link
                      href="/dashboard/guide/offers"
                      className="mt-3 inline-flex items-center gap-1 text-xs font-semibold text-teal hover:underline"
                    >
                      <Gift size={12} /> Lihat Penawaran
                    </Link>
                  </div>
                ) : (
                  redemptions.map((r) => (
                    <div key={r.id} className="flex items-center gap-3 py-3">
                      <div className="w-9 h-9 rounded-full bg-purple-50 text-purple-600 flex items-center justify-center shrink-0">
                        <Gift size={16} />
                      </div>
                      <div className="flex-1 min-w-0">
                        <p className="text-sm font-semibold text-gray-800">
                          {formatPoints(r.points_requested)} poin
                        </p>
                        <p className="text-xs text-gray-400">{timeAgo(r.created_at)}</p>
                      </div>
                      {redemptionStatusBadge(r.status)}
                    </div>
                  ))
                )}
              </div>
            </div>
          </div>

          {/* Top businesses */}
          {(stats?.top_businesses?.length ?? 0) > 0 && (
            <div className="bg-white rounded-2xl border border-gray-100 shadow-warm-sm">
              <div className="px-5 pt-5 pb-3 border-b border-gray-50">
                <h3 className="text-sm font-extrabold text-gray-800">Usaha Terbanyak Dikunjungi</h3>
              </div>
              <div className="px-5 pb-2 divide-y divide-gray-50">
                {stats!.top_businesses.map((biz, i) => (
                  <div key={biz.business_id} className="flex items-center gap-3 py-3">
                    <span className="w-6 text-xs font-bold text-gray-300 shrink-0">{i + 1}</span>
                    <div className="w-8 h-8 rounded-xl bg-teal-light text-teal flex items-center justify-center text-sm font-bold shrink-0">
                      {biz.business_name[0]}
                    </div>
                    <div className="flex-1 min-w-0">
                      <p className="text-sm font-semibold text-gray-800 truncate">{biz.business_name}</p>
                      <p className="text-xs text-gray-400">{biz.visit_count} kunjungan</p>
                    </div>
                    <span className="text-sm font-bold text-teal shrink-0">
                      {formatPoints(biz.points_earned)} poin
                    </span>
                  </div>
                ))}
              </div>
            </div>
          )}

          {/* Empty state — no visits yet */}
          {!dataLoading && stats?.total_visits === 0 && (
            <div className="bg-white rounded-3xl p-10 border border-gray-100 shadow-warm-sm text-center">
              <div className="w-16 h-16 rounded-2xl bg-teal-light flex items-center justify-center mx-auto mb-5">
                <QrCode size={28} className="text-teal" />
              </div>
              <h3 className="text-lg font-extrabold text-gray-800">Belum Ada Kunjungan</h3>
              <p className="mt-2 text-sm text-gray-400 max-w-sm mx-auto leading-relaxed">
                Scan QR code di usaha mitra untuk mulai kumpulkan poin!
              </p>
              <Link
                href="/dashboard/guide/scan"
                className="mt-6 inline-flex items-center gap-2 px-6 py-3 bg-teal text-white text-sm font-bold rounded-full hover:bg-teal-dark active:scale-95 transition-all duration-200 shadow-warm"
              >
                <QrCode size={16} /> Scan QR Sekarang <ChevronRight size={16} />
              </Link>
            </div>
          )}
        </main>
      </div>
    </div>
  )
}
