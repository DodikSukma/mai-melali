"use client"

import { useEffect, useState, useCallback } from "react"
import Image from "next/image"
import Link from "next/link"
import {
  Tag, MapPin, Star, Clock, Users, ChevronRight, X,
  LayoutDashboard, QrCode, History, Award, Settings, LogOut,
  Loader2, ArrowLeft, CheckCircle,
} from "lucide-react"
import { businessService, extractApiError, type Offer } from "@/lib/api"
import authApi from "@/lib/api"
import { clearTokens, getUser, UserProfile } from "@/lib/auth"
import { useRouter } from "next/navigation"

// ── Constants ─────────────────────────────────────────────────────────────────

const CATEGORY_FILTERS = [
  { value: "",            label: "Semua"       },
  { value: "spa",         label: "Spa"         },
  { value: "restaurant",  label: "Restoran"    },
  { value: "activity",    label: "Aktivitas"   },
  { value: "souvenir",    label: "Oleh-oleh"   },
  { value: "transport",   label: "Transport"   },
]

const CATEGORY_COLOR: Record<string, string> = {
  spa:        "bg-teal-light text-teal",
  restaurant: "bg-orange-50 text-orange-600",
  activity:   "bg-blue-50 text-blue-600",
  souvenir:   "bg-purple-50 text-purple-600",
  transport:  "bg-amber-light text-amber",
  other:      "bg-gray-100 text-gray-500",
}

const CATEGORY_LABEL: Record<string, string> = {
  spa: "Spa", restaurant: "Restoran", activity: "Aktivitas",
  souvenir: "Oleh-oleh", transport: "Transport", other: "Lainnya",
}

const sidebarLinks = [
  { icon: <LayoutDashboard size={18} />, label: "Beranda",    href: "/dashboard/guide",         active: false },
  { icon: <QrCode size={18} />,          label: "Scan QR",   href: "/dashboard/guide/scan",    active: false },
  { icon: <Tag size={18} />,             label: "Penawaran", href: "/dashboard/guide/offers",  active: true  },
  { icon: <History size={18} />,         label: "Riwayat",   href: "/dashboard/guide/history", active: false },
  { icon: <Award size={18} />,           label: "Reward",    href: "/dashboard/guide/rewards", active: false },
  { icon: <Settings size={18} />,        label: "Pengaturan",href: "/dashboard/guide/settings",active: false },
]

// ── Skeleton ──────────────────────────────────────────────────────────────────

function CardSkeleton() {
  return (
    <div className="bg-white rounded-2xl border border-gray-100 shadow-warm-sm p-5 animate-pulse space-y-3">
      <div className="h-4 w-16 bg-gray-100 rounded-full" />
      <div className="h-5 w-3/4 bg-gray-100 rounded" />
      <div className="h-4 w-full bg-gray-100 rounded" />
      <div className="h-4 w-2/3 bg-gray-100 rounded" />
      <div className="flex justify-between pt-2">
        <div className="h-7 w-20 bg-gray-100 rounded-full" />
        <div className="h-7 w-24 bg-gray-100 rounded-full" />
      </div>
    </div>
  )
}

// ── Offer card ────────────────────────────────────────────────────────────────

function OfferCard({ offer, onSelect }: { offer: Offer; onSelect: (o: Offer) => void }) {
  const cat = offer.business?.category ?? "other"
  return (
    <div className="bg-white rounded-2xl border border-gray-100 shadow-warm-sm hover:shadow-warm hover:-translate-y-1 transition-all duration-300 flex flex-col">
      <div className="p-5 flex-1 space-y-3">
        {/* Category badge */}
        <div className="flex items-center justify-between">
          <span className={`text-xs font-semibold px-2.5 py-1 rounded-full ${CATEGORY_COLOR[cat]}`}>
            {CATEGORY_LABEL[cat]}
          </span>
          {offer.days_remaining !== null && offer.days_remaining <= 7 && (
            <span className="flex items-center gap-1 text-xs font-semibold text-orange-500">
              <Clock size={11} /> {offer.days_remaining}h lagi
            </span>
          )}
        </div>

        {/* Business name */}
        <div>
          <p className="text-xs text-gray-400 font-medium">{offer.business?.name}</p>
          <h3 className="text-sm font-extrabold text-gray-900 mt-0.5 line-clamp-2 leading-snug">
            {offer.title}
          </h3>
        </div>

        {/* Description */}
        {offer.reward_description && (
          <p className="text-xs text-gray-500 leading-relaxed line-clamp-2">
            {offer.reward_description}
          </p>
        )}

        {/* Meta */}
        <div className="flex flex-wrap gap-x-3 gap-y-1 pt-1">
          <span className="flex items-center gap-1 text-xs font-bold text-teal">
            <Star size={11} /> {offer.points_per_visit} poin/kunjungan
          </span>
          {offer.target_visits && (
            <span className="flex items-center gap-1 text-xs text-gray-400">
              <Users size={11} /> Target {offer.target_visits}x
            </span>
          )}
          {offer.business?.city && (
            <span className="flex items-center gap-1 text-xs text-gray-400">
              <MapPin size={11} /> {offer.business.city}
            </span>
          )}
        </div>
      </div>

      {/* CTA */}
      <div className="px-5 pb-5">
        <button
          onClick={() => onSelect(offer)}
          className="w-full py-2.5 bg-teal text-white text-sm font-bold rounded-full hover:bg-teal-dark active:scale-95 transition-all duration-200"
        >
          Lihat Detail <ChevronRight size={14} className="inline" />
        </button>
      </div>
    </div>
  )
}

// ── Detail Modal ──────────────────────────────────────────────────────────────

function OfferModal({
  offer, onClose, joinedIds,
}: {
  offer: Offer
  onClose: () => void
  joinedIds: Set<string>
}) {
  const [joining,   setJoining]   = useState(false)
  const [joined,    setJoined]    = useState(joinedIds.has(offer.business_id))
  const [joinError, setJoinError] = useState<string | null>(null)

  async function handleJoin() {
    if (!offer.business_id) return
    setJoining(true)
    setJoinError(null)
    try {
      await businessService.joinBusiness(offer.business_id)
      setJoined(true)
    } catch (err) {
      const { message } = extractApiError(err)
      if (message.toLowerCase().includes("already") || message.toLowerCase().includes("sudah")) {
        setJoined(true)
      } else {
        setJoinError(message)
      }
    } finally {
      setJoining(false)
    }
  }

  const cat = offer.business?.category ?? "other"

  return (
    <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-4">
      {/* Backdrop */}
      <div
        className="absolute inset-0 bg-black/40 backdrop-blur-sm"
        onClick={onClose}
      />

      {/* Modal */}
      <div className="relative w-full max-w-md bg-white rounded-3xl shadow-warm-lg overflow-hidden animate-fade-in-up">
        {/* Header */}
        <div className="flex items-center justify-between px-6 py-5 border-b border-gray-100">
          <span className={`text-xs font-semibold px-2.5 py-1 rounded-full ${CATEGORY_COLOR[cat]}`}>
            {CATEGORY_LABEL[cat]}
          </span>
          <button
            onClick={onClose}
            className="p-2 rounded-xl text-gray-400 hover:text-gray-600 hover:bg-gray-100 transition-all"
          >
            <X size={18} />
          </button>
        </div>

        <div className="px-6 py-5 space-y-4 max-h-[70vh] overflow-y-auto">
          {/* Offer title */}
          <div>
            <p className="text-xs text-gray-400 font-medium">{offer.business?.name}</p>
            <h2 className="text-lg font-extrabold text-gray-900 mt-0.5 leading-snug">{offer.title}</h2>
            {offer.description && (
              <p className="text-sm text-gray-500 mt-2 leading-relaxed">{offer.description}</p>
            )}
          </div>

          {/* Reward */}
          <div className="bg-teal-light rounded-2xl p-4">
            <p className="text-xs font-bold text-teal uppercase tracking-wider mb-1">Reward</p>
            <p className="text-sm font-semibold text-teal">{offer.reward_description}</p>
          </div>

          {/* Stats grid */}
          <div className="grid grid-cols-2 gap-3">
            <div className="bg-gray-50 rounded-2xl p-3 text-center">
              <p className="text-xl font-extrabold text-teal">{offer.points_per_visit}</p>
              <p className="text-xs text-gray-400 mt-0.5">poin / kunjungan</p>
            </div>
            {offer.target_visits && (
              <div className="bg-gray-50 rounded-2xl p-3 text-center">
                <p className="text-xl font-extrabold text-amber">{offer.target_visits}x</p>
                <p className="text-xs text-gray-400 mt-0.5">target kunjungan</p>
              </div>
            )}
            {offer.days_remaining !== null && (
              <div className="bg-gray-50 rounded-2xl p-3 text-center">
                <p className="text-xl font-extrabold text-orange-500">{offer.days_remaining}</p>
                <p className="text-xs text-gray-400 mt-0.5">hari tersisa</p>
              </div>
            )}
            <div className="bg-gray-50 rounded-2xl p-3 text-center">
              <p className="text-xl font-extrabold text-gray-700">{offer.current_participants}</p>
              <p className="text-xs text-gray-400 mt-0.5">peserta</p>
            </div>
          </div>

          {/* Business location */}
          {offer.business?.city && (
            <div className="flex items-center gap-2 text-sm text-gray-500">
              <MapPin size={14} className="text-gray-400 shrink-0" />
              <span>{offer.business.city}</span>
            </div>
          )}

          {/* Join error */}
          {joinError && (
            <p className="text-xs text-red-500 font-medium">{joinError}</p>
          )}
        </div>

        {/* Footer CTA */}
        <div className="px-6 pb-6 pt-4 border-t border-gray-50">
          {joined ? (
            <div className="flex items-center justify-center gap-2 py-3 bg-teal-light rounded-full text-sm font-bold text-teal">
              <CheckCircle size={16} /> Sudah terdaftar ✓
            </div>
          ) : (
            <button
              onClick={handleJoin}
              disabled={joining}
              className="w-full flex items-center justify-center gap-2 py-3 bg-teal text-white text-sm font-bold rounded-full hover:bg-teal-dark active:scale-95 disabled:opacity-70 transition-all duration-200 shadow-warm"
            >
              {joining ? (
                <><Loader2 size={16} className="animate-spin" /> Bergabung...</>
              ) : (
                <>Gabung Usaha Ini <ChevronRight size={16} /></>
              )}
            </button>
          )}
        </div>
      </div>
    </div>
  )
}

// ── Main page ─────────────────────────────────────────────────────────────────

export default function OffersPage() {
  const router = useRouter()
  const [user,       setUser]       = useState<UserProfile | null>(getUser())
  const [category,   setCategory]   = useState("")
  const [offers,     setOffers]     = useState<Offer[]>([])
  const [loading,    setLoading]    = useState(true)
  const [error,      setError]      = useState<string | null>(null)
  const [selected,   setSelected]   = useState<Offer | null>(null)
  const [joinedIds,  setJoinedIds]  = useState<Set<string>>(new Set())
  const [page,       setPage]       = useState(1)
  const [total,      setTotal]      = useState(0)
  const PER_PAGE = 12

  // Fetch user
  useEffect(() => {
    if (user) return
    authApi.get<{ data: UserProfile }>("/auth/me")
      .then(({ data }) => setUser(data.data))
      .catch(() => {})
  }, [user])

  // Fetch joined businesses
  useEffect(() => {
    businessService.getMyBusinessesGuide()
      .then(({ data }) => {
        const ids = new Set<string>((data.data ?? []).map((g) => g.business_id))
        setJoinedIds(ids)
      })
      .catch(() => {})
  }, [])

  const fetchOffers = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const res = await businessService.getOffers(category, page, PER_PAGE)
      setOffers(res.data.data ?? [])
      setTotal(res.data.meta?.total ?? 0)
    } catch (err) {
      setError(extractApiError(err).message)
    } finally {
      setLoading(false)
    }
  }, [category, page])

  useEffect(() => { fetchOffers() }, [fetchOffers])

  function handleLogout() {
    clearTokens()
    router.push("/")
  }

  const totalPages = Math.ceil(total / PER_PAGE)

  return (
    <div className="min-h-screen bg-cream flex">
      {/* Sidebar */}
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
            <LogOut size={18} /> Keluar
          </button>
        </div>
      </aside>

      {/* Main */}
      <div className="flex-1 flex flex-col min-w-0">
        <header className="bg-white border-b border-gray-100 px-6 py-4 flex items-center justify-between shadow-warm-sm">
          <div className="flex items-center gap-3">
            <Link href="/dashboard/guide" className="lg:hidden p-2 rounded-xl text-gray-400 hover:text-teal hover:bg-teal-light transition-all">
              <ArrowLeft size={20} />
            </Link>
            <div>
              <h1 className="text-lg font-extrabold text-gray-900">Penawaran Tersedia</h1>
              <p className="text-xs text-gray-400">Pilih usaha, kumpulkan poin, tukar reward</p>
            </div>
          </div>
        </header>

        <main className="flex-1 p-6 md:p-8 space-y-6 overflow-y-auto">
          {/* Filter pills */}
          <div className="flex flex-wrap gap-2">
            {CATEGORY_FILTERS.map((f) => (
              <button
                key={f.value}
                onClick={() => { setCategory(f.value); setPage(1) }}
                className={`px-4 py-2 rounded-full text-sm font-semibold transition-all duration-200 ${
                  category === f.value
                    ? "bg-teal text-white shadow-warm"
                    : "bg-white text-gray-500 border border-gray-200 hover:border-teal/30 hover:text-teal"
                }`}
              >
                {f.label}
              </button>
            ))}
          </div>

          {/* Error */}
          {error && (
            <div className="bg-red-50 border border-red-100 rounded-2xl px-5 py-4 text-sm text-red-700 font-medium">
              {error}
            </div>
          )}

          {/* Grid */}
          {loading ? (
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
              {Array.from({ length: 6 }).map((_, i) => <CardSkeleton key={i} />)}
            </div>
          ) : offers.length === 0 ? (
            <div className="bg-white rounded-3xl p-16 border border-gray-100 shadow-warm-sm text-center">
              <div className="w-16 h-16 rounded-2xl bg-teal-light flex items-center justify-center mx-auto mb-5">
                <Tag size={28} className="text-teal" />
              </div>
              <h3 className="text-lg font-extrabold text-gray-800">Belum Ada Penawaran</h3>
              <p className="mt-2 text-sm text-gray-400 max-w-xs mx-auto leading-relaxed">
                Belum ada penawaran tersedia saat ini. Coba pilih kategori lain.
              </p>
            </div>
          ) : (
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
              {offers.map((offer) => (
                <OfferCard key={offer.id} offer={offer} onSelect={setSelected} />
              ))}
            </div>
          )}

          {/* Pagination */}
          {totalPages > 1 && (
            <div className="flex items-center justify-center gap-2 pt-4">
              <button
                onClick={() => setPage(p => Math.max(p - 1, 1))}
                disabled={page === 1}
                className="px-4 py-2 rounded-full text-sm font-semibold border border-gray-200 disabled:opacity-40 hover:border-teal hover:text-teal transition-all"
              >
                ← Sebelumnya
              </button>
              <span className="text-sm text-gray-500">
                {page} / {totalPages}
              </span>
              <button
                onClick={() => setPage(p => Math.min(p + 1, totalPages))}
                disabled={page === totalPages}
                className="px-4 py-2 rounded-full text-sm font-semibold border border-gray-200 disabled:opacity-40 hover:border-teal hover:text-teal transition-all"
              >
                Selanjutnya →
              </button>
            </div>
          )}
        </main>
      </div>

      {/* Detail modal */}
      {selected && (
        <OfferModal
          offer={selected}
          onClose={() => setSelected(null)}
          joinedIds={joinedIds}
        />
      )}
    </div>
  )
}
