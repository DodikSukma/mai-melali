"use client"

import { useEffect, useRef, useState, useCallback } from "react"
import Link from "next/link"
import Image from "next/image"
import {
  QrCode, Camera, X, CheckCircle, ChevronRight, ArrowLeft,
  LayoutDashboard, Tag, History, Award, Settings, LogOut,
  Loader2, Star, MapPin, AlertCircle, RefreshCw,
} from "lucide-react"
import { visitService } from "@/lib/api"
import authApi from "@/lib/api"
import { clearTokens, getUser, UserProfile } from "@/lib/auth"
import { useRouter } from "next/navigation"

// ── Types ─────────────────────────────────────────────────────────────────────

type ScanPhase =
  | "scanning"
  | "validating"
  | "confirming"
  | "submitting"
  | "success"
  | "error"

interface QRPreview {
  valid: boolean
  code: string
  business: { id: string; name: string; category: string; city: string }
}

interface ScanResult {
  visit_id: string
  business: { id: string; name: string; category: string; city: string }
  points_earned: number
  total_points: number
  status: string
  message: string
}

// ── Sidebar links ─────────────────────────────────────────────────────────────

const sidebarLinks = [
  { icon: <LayoutDashboard size={18} />, label: "Beranda",    href: "/dashboard/guide",         active: false },
  { icon: <QrCode size={18} />,          label: "Scan QR",   href: "/dashboard/guide/scan",    active: true  },
  { icon: <Tag size={18} />,             label: "Penawaran", href: "/dashboard/guide/offers",  active: false },
  { icon: <History size={18} />,         label: "Riwayat",   href: "/dashboard/guide/history", active: false },
  { icon: <Award size={18} />,           label: "Reward",    href: "/dashboard/guide/rewards", active: false },
  { icon: <Settings size={18} />,        label: "Pengaturan",href: "/dashboard/guide/settings",active: false },
]

// ── Helpers ───────────────────────────────────────────────────────────────────

function extractCodeFromURL(raw: string): string {
  try {
    const url = new URL(raw)
    const segments = url.pathname.split("/")
    return segments[segments.length - 1] ?? raw
  } catch {
    return raw.trim()
  }
}

function errorMessage(code: string): string {
  const map: Record<string, string> = {
    QR_NOT_FOUND:         "QR code tidak dikenali",
    QR_INACTIVE:          "QR code sudah tidak aktif",
    QR_EXPIRED:           "QR code sudah kadaluarsa",
    DUPLICATE_SCAN:       "Kamu sudah scan QR ini dalam 1 jam terakhir",
    GUIDE_NOT_REGISTERED: "Kamu belum terdaftar di usaha ini. Gabung dulu lewat Penawaran.",
  }
  return map[code] ?? "Gagal mencatat kunjungan. Coba lagi."
}

// ── Main page ─────────────────────────────────────────────────────────────────

export default function ScanPage() {
  const router = useRouter()
  const videoRef    = useRef<HTMLVideoElement>(null)
  const canvasRef   = useRef<HTMLCanvasElement>(null)
  const streamRef   = useRef<MediaStream | null>(null)
  const scannerRef  = useRef<ReturnType<typeof setInterval> | null>(null)

  const [user,             setUser]             = useState<UserProfile | null>(getUser())
  const [phase,            setPhase]            = useState<ScanPhase>("scanning")
  const [preview,          setPreview]          = useState<QRPreview | null>(null)
  const [result,           setResult]           = useState<ScanResult | null>(null)
  const [errMsg,           setErrMsg]           = useState<string | null>(null)
  const [manualCode,       setManualCode]       = useState("")
  const [cameraErr,        setCameraErr]        = useState(false)
  const [cameras,          setCameras]          = useState<MediaDeviceInfo[]>([])
  const [camIdx,           setCamIdx]           = useState(0)
  const [processing,       setProcessing]       = useState(false)
  const [barcodeSupported, setBarcodeSupported] = useState(true)

  // Detect BarcodeDetector support once on mount
  useEffect(() => {
    setBarcodeSupported("BarcodeDetector" in window)
  }, [])

  // Fetch user
  useEffect(() => {
    if (user) return
    authApi.get<{ data: UserProfile }>("/auth/me")
      .then(({ data }) => setUser(data.data))
      .catch(() => {})
  }, [user])

  // ── Camera initialisation ─────────────────────────────────────────────────

  const stopCamera = useCallback(() => {
    if (scannerRef.current) clearInterval(scannerRef.current)
    if (streamRef.current) {
      streamRef.current.getTracks().forEach(t => t.stop())
      streamRef.current = null
    }
  }, [])

  const startCamera = useCallback(async (deviceId?: string) => {
    stopCamera()
    setCameraErr(false)
    try {
      const constraints: MediaStreamConstraints = {
        video: deviceId
          ? { deviceId: { exact: deviceId } }
          : { facingMode: { ideal: "environment" } },
      }
      const stream = await navigator.mediaDevices.getUserMedia(constraints)
      streamRef.current = stream
      if (videoRef.current) {
        videoRef.current.srcObject = stream
        await videoRef.current.play()
      }

      // Enumerate cameras after permission granted
      const devices = await navigator.mediaDevices.enumerateDevices()
      setCameras(devices.filter(d => d.kind === "videoinput"))
    } catch {
      setCameraErr(true)
    }
  }, [stopCamera])

  useEffect(() => {
    if (phase !== "scanning") return
    startCamera()
    return () => stopCamera()
  }, [phase, startCamera, stopCamera])

  // ── QR scanning loop (canvas-based) ──────────────────────────────────────

  useEffect(() => {
    if (phase !== "scanning" || cameraErr) return

    async function tryDecode() {
      if (!videoRef.current || !canvasRef.current) return
      const video = videoRef.current
      if (video.readyState !== video.HAVE_ENOUGH_DATA) return

      const canvas = canvasRef.current
      canvas.width  = video.videoWidth
      canvas.height = video.videoHeight
      const ctx = canvas.getContext("2d")
      if (!ctx) return
      ctx.drawImage(video, 0, 0, canvas.width, canvas.height)

      const imageData = ctx.getImageData(0, 0, canvas.width, canvas.height)

      // Use BarcodeDetector if available (Chrome/Android/Safari 17+)
      if ("BarcodeDetector" in window) {
        try {
          // @ts-expect-error — BarcodeDetector is not yet in TS lib
          const detector = new window.BarcodeDetector({ formats: ["qr_code"] })
          const barcodes = await detector.detect(imageData)
          if (barcodes.length > 0 && barcodes[0].rawValue) {
            handleDetected(barcodes[0].rawValue as string)
          }
        } catch {
          // BarcodeDetector failed silently
        }
      }
    }

    scannerRef.current = setInterval(tryDecode, 300)
    return () => { if (scannerRef.current) clearInterval(scannerRef.current) }
  }, [phase, cameraErr]) // eslint-disable-line react-hooks/exhaustive-deps

  // ── Flow handlers ─────────────────────────────────────────────────────────

  const handleDetected = useCallback(async (raw: string) => {
    if (processing || phase !== "scanning") return
    setProcessing(true)
    stopCamera()
    setPhase("validating")

    const code = extractCodeFromURL(raw)
    try {
      const res = await visitService.validateQR(code)
      setPreview({ valid: true, code, business: res.data.data.business })
      setPhase("confirming")
    } catch (err) {
      const axErr = err as { response?: { data?: { error?: { code?: string } } } }
      const errCode = axErr.response?.data?.error?.code ?? ""
      setErrMsg(errorMessage(errCode))
      setPhase("error")
    } finally {
      setProcessing(false)
    }
  }, [processing, phase, stopCamera])

  async function handleManualSubmit() {
    if (!manualCode.trim()) return
    await handleDetected(manualCode.trim())
  }

  async function confirmScan() {
    if (!preview) return
    setPhase("submitting")
    try {
      const res = await visitService.scanQR(preview.code)
      setResult(res.data.data)
      setPhase("success")
    } catch (err) {
      const axErr = err as { response?: { data?: { error?: { code?: string } } } }
      const errCode = axErr.response?.data?.error?.code ?? ""
      setErrMsg(errorMessage(errCode))
      setPhase("error")
    }
  }

  function resetScan() {
    setPhase("scanning")
    setPreview(null)
    setResult(null)
    setErrMsg(null)
    setManualCode("")
    setProcessing(false)
  }

  function handleLogout() {
    clearTokens()
    router.push("/")
  }

  // ── Render ────────────────────────────────────────────────────────────────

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
        <header className="bg-white border-b border-gray-100 px-6 py-4 flex items-center gap-4 shadow-warm-sm">
          <Link href="/dashboard/guide" className="p-2 rounded-xl text-gray-400 hover:text-teal hover:bg-teal-light transition-all lg:hidden">
            <ArrowLeft size={20} />
          </Link>
          <div>
            <h1 className="text-lg font-extrabold text-gray-900">Scan QR Kunjungan</h1>
            <p className="text-xs text-gray-400">Arahkan kamera ke QR code usaha</p>
          </div>
        </header>

        <main className="flex-1 flex items-center justify-center p-6">
          <div className="w-full max-w-sm">

            {/* ── Phase: scanning ─────────────────────────────────────── */}
            {phase === "scanning" && (
              <div className="space-y-5">
                {!cameraErr ? (
                  <div className="relative bg-black rounded-3xl overflow-hidden aspect-square shadow-warm-lg">
                    <video
                      ref={videoRef}
                      autoPlay
                      playsInline
                      muted
                      className="absolute inset-0 w-full h-full object-cover"
                    />
                    <canvas ref={canvasRef} className="hidden" />

                    {/* Overlay frame */}
                    <div className="absolute inset-0 flex items-center justify-center">
                      <div className="w-52 h-52 relative">
                        <div className="absolute top-0 left-0 w-8 h-8 border-t-4 border-l-4 border-white rounded-tl-xl" />
                        <div className="absolute top-0 right-0 w-8 h-8 border-t-4 border-r-4 border-white rounded-tr-xl" />
                        <div className="absolute bottom-0 left-0 w-8 h-8 border-b-4 border-l-4 border-white rounded-bl-xl" />
                        <div className="absolute bottom-0 right-0 w-8 h-8 border-b-4 border-r-4 border-white rounded-br-xl" />
                        <div
                          className="absolute left-4 right-4 h-0.5 bg-teal/80 shadow-lg animate-[scanline_2s_ease-in-out_infinite]"
                          style={{ top: "50%", boxShadow: "0 0 8px 2px #0F6E56" }}
                        />
                      </div>
                    </div>

                    {/* Camera switch */}
                    {cameras.length > 1 && (
                      <button
                        onClick={() => {
                          const next = (camIdx + 1) % cameras.length
                          setCamIdx(next)
                          startCamera(cameras[next].deviceId)
                        }}
                        className="absolute bottom-4 right-4 p-3 bg-white/20 rounded-full text-white backdrop-blur-sm hover:bg-white/30 transition"
                      >
                        <Camera size={18} />
                      </button>
                    )}
                  </div>
                ) : (
                  <div className="bg-white rounded-3xl border-2 border-dashed border-gray-200 p-10 text-center space-y-4">
                    <Camera size={40} className="text-gray-300 mx-auto" />
                    <p className="text-sm font-semibold text-gray-500">Kamera tidak tersedia</p>
                    <p className="text-xs text-gray-400">Izinkan akses kamera atau gunakan kode manual di bawah</p>
                  </div>
                )}

                {/* Browser unsupported warning */}
                {!barcodeSupported && !cameraErr && (
                  <div className="bg-amber-light border border-amber/20 rounded-2xl px-4 py-3 text-sm text-amber font-medium text-center">
                    Scanner QR otomatis tidak didukung browser ini — gunakan input manual di bawah.
                  </div>
                )}

                {/* Manual input */}
                <div className="bg-white rounded-2xl border border-gray-100 shadow-warm-sm p-5 space-y-3">
                  <p className="text-sm font-bold text-gray-700">Atau masukkan kode manual</p>
                  <div className="flex gap-2">
                    <input
                      value={manualCode}
                      onChange={(e) => setManualCode(e.target.value)}
                      onKeyDown={(e) => e.key === "Enter" && handleManualSubmit()}
                      placeholder="mai-abc123def456"
                      className="flex-1 px-4 py-3 rounded-xl border border-gray-200 text-sm focus:outline-none focus:ring-2 focus:ring-teal/30 focus:border-teal transition-all"
                    />
                    <button
                      onClick={handleManualSubmit}
                      disabled={!manualCode.trim()}
                      className="px-4 py-3 bg-teal text-white rounded-xl text-sm font-bold hover:bg-teal-dark active:scale-95 disabled:opacity-40 transition-all"
                    >
                      Cek
                    </button>
                  </div>
                </div>
              </div>
            )}

            {/* ── Phase: validating ────────────────────────────────────── */}
            {(phase === "validating" || phase === "submitting") && (
              <div className="bg-white rounded-3xl border border-gray-100 shadow-warm p-10 text-center space-y-4">
                <Loader2 size={40} className="text-teal animate-spin mx-auto" />
                <p className="text-sm font-semibold text-gray-600">
                  {phase === "validating" ? "Memeriksa QR code..." : "Mencatat kunjungan..."}
                </p>
              </div>
            )}

            {/* ── Phase: confirming ────────────────────────────────────── */}
            {phase === "confirming" && preview && (
              <div className="bg-white rounded-3xl border border-gray-100 shadow-warm overflow-hidden">
                <div className="p-6 space-y-4">
                  <div className="flex items-center gap-3 p-4 bg-teal-light rounded-2xl">
                    <div className="w-10 h-10 rounded-xl bg-teal flex items-center justify-center text-white font-bold shrink-0">
                      {preview.business.name[0]}
                    </div>
                    <div>
                      <p className="text-sm font-extrabold text-teal">{preview.business.name}</p>
                      <p className="text-xs text-teal/70 flex items-center gap-1">
                        <MapPin size={10} /> {preview.business.city}
                      </p>
                    </div>
                  </div>

                  <div className="text-center py-2">
                    <p className="text-xs text-gray-400 uppercase tracking-widest font-bold">Poin yang akan didapat</p>
                    <p className="text-4xl font-extrabold text-teal mt-1">+100</p>
                    <p className="text-xs text-gray-400 mt-0.5">poin</p>
                  </div>

                  <div className="bg-gray-50 rounded-xl px-4 py-2.5 text-xs text-gray-500 font-mono text-center truncate">
                    {preview.code}
                  </div>
                </div>

                <div className="flex gap-3 px-6 pb-6">
                  <button
                    onClick={resetScan}
                    className="flex-1 flex items-center justify-center gap-2 py-3 border-2 border-gray-200 text-gray-500 text-sm font-bold rounded-full hover:border-red-200 hover:text-red-500 transition-all"
                  >
                    <X size={16} /> Batal
                  </button>
                  <button
                    onClick={confirmScan}
                    className="flex-1 flex items-center justify-center gap-2 py-3 bg-teal text-white text-sm font-bold rounded-full hover:bg-teal-dark active:scale-95 transition-all shadow-warm"
                  >
                    Konfirmasi <ChevronRight size={16} />
                  </button>
                </div>
              </div>
            )}

            {/* ── Phase: success ───────────────────────────────────────── */}
            {phase === "success" && result && (
              <div className="bg-white rounded-3xl border border-gray-100 shadow-warm-lg p-8 text-center space-y-5 animate-fade-in-up">
                <div className="w-20 h-20 rounded-full bg-teal-light flex items-center justify-center mx-auto">
                  <CheckCircle size={40} className="text-teal" />
                </div>
                <div>
                  <h2 className="text-lg font-extrabold text-gray-900">Kunjungan Tercatat!</h2>
                  <p className="text-sm text-gray-400 mt-1">{result.business.name}</p>
                </div>
                <div className="bg-teal-light rounded-2xl py-5 px-6">
                  <p className="text-xs font-bold text-teal uppercase tracking-widest">Poin Didapat</p>
                  <p className="text-5xl font-extrabold text-teal mt-1">+{result.points_earned}</p>
                  <p className="text-sm text-teal/70 mt-2 flex items-center justify-center gap-1">
                    <Star size={13} /> Total: {(result.total_points ?? 0).toLocaleString("id-ID")} poin
                  </p>
                </div>
                <div className="flex flex-col gap-3">
                  <button
                    onClick={resetScan}
                    className="flex items-center justify-center gap-2 py-3 border-2 border-teal text-teal text-sm font-bold rounded-full hover:bg-teal-light active:scale-95 transition-all"
                  >
                    <RefreshCw size={16} /> Scan Lagi
                  </button>
                  <Link
                    href="/dashboard/guide"
                    className="flex items-center justify-center gap-2 py-3 bg-teal text-white text-sm font-bold rounded-full hover:bg-teal-dark active:scale-95 transition-all shadow-warm"
                  >
                    Lihat Dashboard <ChevronRight size={16} />
                  </Link>
                </div>
              </div>
            )}

            {/* ── Phase: error ─────────────────────────────────────────── */}
            {phase === "error" && (
              <div className="bg-white rounded-3xl border border-gray-100 shadow-warm p-8 text-center space-y-5 animate-fade-in-up">
                <div className="w-20 h-20 rounded-full bg-red-50 flex items-center justify-center mx-auto">
                  <AlertCircle size={40} className="text-red-500" />
                </div>
                <div>
                  <h2 className="text-lg font-extrabold text-gray-900">Gagal</h2>
                  <p className="text-sm text-gray-500 mt-2 leading-relaxed max-w-xs mx-auto">
                    {errMsg}
                  </p>
                </div>
                <div className="flex flex-col gap-3">
                  <button
                    onClick={resetScan}
                    className="flex items-center justify-center gap-2 py-3 bg-teal text-white text-sm font-bold rounded-full hover:bg-teal-dark active:scale-95 transition-all shadow-warm"
                  >
                    <RefreshCw size={16} /> Coba Lagi
                  </button>
                  {errMsg?.includes("Gabung") && (
                    <Link
                      href="/dashboard/guide/offers"
                      className="flex items-center justify-center gap-2 py-3 border-2 border-teal text-teal text-sm font-bold rounded-full hover:bg-teal-light transition-all"
                    >
                      <Tag size={16} /> Lihat Penawaran
                    </Link>
                  )}
                </div>
              </div>
            )}

          </div>
        </main>
      </div>

      {/* Scanline keyframe */}
      <style jsx global>{`
        @keyframes scanline {
          0%   { transform: translateY(-96px); opacity: 0.8; }
          50%  { transform: translateY(0px);   opacity: 1;   }
          100% { transform: translateY(96px);  opacity: 0.8; }
        }
      `}</style>
    </div>
  )
}
