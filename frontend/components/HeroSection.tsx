"use client";

import { useEffect, useRef } from "react";
import { ArrowRight, Play, Users, Building2, MapPin } from "lucide-react";

const stats = [
  { icon: Users, label: "500+ Guide Aktif", animation: "animate-float" },
  { icon: Building2, label: "200+ Usaha Terdaftar", animation: "animate-float-delayed" },
  { icon: MapPin, label: "10.000+ Kunjungan Tercatat", animation: "animate-float-delayed-2" },
];

export default function HeroSection() {
  const sectionRef = useRef<HTMLElement>(null);

  useEffect(() => {
    const el = sectionRef.current;
    if (!el) return;
    // Small delay so animations feel intentional after page load
    setTimeout(() => el.classList.add("visible"), 50);
  }, []);

  const scrollToSection = (id: string) => {
    document.querySelector(id)?.scrollIntoView({ behavior: "smooth" });
  };

  return (
    <section
      ref={sectionRef}
      className="relative min-h-screen flex items-center overflow-hidden bg-cream pt-16 md:pt-20"
      aria-label="Hero"
    >
      {/* ── Background decorations ── */}
      <div className="absolute inset-0 pointer-events-none overflow-hidden" aria-hidden="true">
        {/* Teal blob top-right */}
        <svg className="absolute -top-40 -right-40 w-[640px] h-[640px] opacity-[0.06]" viewBox="0 0 600 600" fill="none">
          <path d="M300 50C430 50 550 150 550 300C550 450 430 550 300 550C170 550 50 430 50 300C50 150 170 50 300 50Z" fill="#0F6E56" />
        </svg>
        {/* Amber blob bottom-left */}
        <svg className="absolute -bottom-28 -left-28 w-[440px] h-[440px] opacity-[0.07]" viewBox="0 0 400 400">
          <circle cx="200" cy="200" r="180" fill="#BA7517" />
        </svg>
        {/* Small leaf top-left area */}
        <svg className="absolute top-1/3 left-6 w-28 h-28 opacity-[0.05]" viewBox="0 0 128 128">
          <path d="M64 10 C64 10, 110 40, 110 80 C110 110, 80 120, 64 118 C48 120, 18 110, 18 80 C18 40, 64 10, 64 10Z" fill="#0F6E56" />
        </svg>
        {/* Dot grid bottom-right */}
        <svg className="absolute bottom-16 right-12 w-40 h-40 opacity-[0.05]" viewBox="0 0 200 200">
          {[0, 1, 2, 3, 4].map((row) =>
            [0, 1, 2, 3, 4].map((col) => (
              <circle key={`${row}-${col}`} cx={20 + col * 40} cy={20 + row * 40} r={4} fill="#0F6E56" />
            ))
          )}
        </svg>
      </div>

      {/* ── Main grid ── */}
      <div className="relative w-full max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16 md:py-20 lg:py-0 lg:min-h-screen lg:flex lg:items-center">
        <div className="w-full grid grid-cols-1 lg:grid-cols-2 gap-12 lg:gap-16 items-center">

          {/* ── LEFT: Text content ── */}
          <div className="flex flex-col">
            {/* Tag badge */}
            <div className="inline-flex items-center gap-2 px-4 py-2 rounded-full bg-teal-light border border-teal/20 mb-7 self-start animate-fade-in">
              <span className="w-2 h-2 rounded-full bg-teal animate-pulse flex-shrink-0" />
              <span className="text-sm font-semibold text-teal">
                Platform Loyalty Point #1 untuk Pariwisata Bali
              </span>
            </div>

            {/* Headline */}
            <h1 className="text-4xl sm:text-5xl xl:text-6xl font-extrabold text-gray-900 leading-[1.1] tracking-tight mb-5 animate-fade-in-up">
              Hubungkan{" "}
              <span className="text-teal relative inline-block">
                Guide
                <svg
                  className="absolute -bottom-1 left-0 w-full"
                  viewBox="0 0 120 8"
                  fill="none"
                  aria-hidden="true"
                >
                  <path d="M2 6C30 2 60 1 118 5" stroke="#BA7517" strokeWidth="3" strokeLinecap="round" />
                </svg>
              </span>{" "}
              dengan{" "}
              <span className="text-amber">Usaha Pariwisata</span>{" "}
              Bali
            </h1>

            {/* Subheadline */}
            <p
              className="text-base md:text-lg text-gray-500 leading-relaxed mb-8 max-w-lg animate-fade-in-up"
              style={{ animationDelay: "0.1s" }}
            >
              Platform loyalty point yang memudahkan guide mendapat reward setiap
              kali membawa tamu. Transparan, mudah, dan menguntungkan semua pihak.
            </p>

            {/* CTAs */}
            <div
              className="flex flex-col sm:flex-row gap-3 mb-10 animate-fade-in-up"
              style={{ animationDelay: "0.2s" }}
            >
              <button className="group inline-flex items-center justify-center gap-2 px-7 py-3.5 bg-teal text-white font-bold rounded-full text-base hover:bg-teal-dark active:scale-95 transition-all duration-200 shadow-warm hover:shadow-warm-md">
                Mulai Gratis
                <ArrowRight size={17} className="group-hover:translate-x-1 transition-transform duration-200" />
              </button>
              <button
                onClick={() => scrollToSection("#cara-kerja")}
                className="group inline-flex items-center justify-center gap-2.5 px-7 py-3.5 border-2 border-teal text-teal font-bold rounded-full text-base hover:bg-teal-light active:scale-95 transition-all duration-200"
              >
                <div className="w-6 h-6 rounded-full bg-teal flex items-center justify-center group-hover:scale-110 transition-transform duration-200 flex-shrink-0">
                  <Play size={9} fill="white" className="text-white ml-0.5" />
                </div>
                Lihat Cara Kerja
              </button>
            </div>

            {/* Stat badges */}
            <div
              className="flex flex-wrap gap-2.5 animate-fade-in-up"
              style={{ animationDelay: "0.32s" }}
            >
              {stats.map((stat, i) => (
                <div
                  key={i}
                  className={`inline-flex items-center gap-2 px-3.5 py-2 bg-white rounded-2xl shadow-warm border border-gray-100 ${stat.animation}`}
                  style={{ animationDelay: `${i * 0.9}s` }}
                >
                  <div className="w-6 h-6 rounded-lg bg-teal-light flex items-center justify-center flex-shrink-0">
                    <stat.icon size={13} className="text-teal" />
                  </div>
                  <span className="text-xs font-bold text-gray-800 whitespace-nowrap">{stat.label}</span>
                </div>
              ))}
            </div>
          </div>

          {/* ── RIGHT: Dashboard card mockup ── */}
          <div
            className="hidden lg:flex justify-center items-center animate-fade-in"
            style={{ animationDelay: "0.4s" }}
            aria-hidden="true"
          >
            <div className="relative w-full max-w-[400px]">
              {/* Main card */}
              <div className="bg-white rounded-3xl shadow-warm-lg p-6 border border-gray-100 relative z-10">
                {/* Card header */}
                <div className="flex items-center gap-3 mb-5">
                  <div className="w-10 h-10 rounded-2xl bg-teal flex items-center justify-center flex-shrink-0">
                    <span className="text-white font-extrabold text-lg leading-none">M</span>
                  </div>
                  <div className="min-w-0">
                    <p className="text-xs text-gray-400 font-medium">Dashboard Guide</p>
                    <p className="text-sm font-bold text-gray-800">Wayan Surya</p>
                  </div>
                  <div className="ml-auto">
                    <span className="text-xs font-semibold text-green-600 bg-green-50 px-2.5 py-1 rounded-full whitespace-nowrap">
                      Aktif
                    </span>
                  </div>
                </div>

                {/* Points balance */}
                <div className="bg-gradient-to-br from-teal to-teal-dark rounded-2xl p-5 mb-4 text-white">
                  <p className="text-xs font-medium opacity-70 mb-1">Total Poin Kamu</p>
                  <p className="text-3xl font-extrabold mb-0.5">2.450 pts</p>
                  <p className="text-xs opacity-60">+120 pts hari ini</p>
                </div>

                {/* Visit history */}
                <div className="space-y-2">
                  {[
                    { place: "Krisna Oleh-oleh", pts: "+80 pts", time: "2j lalu", color: "bg-amber-light" },
                    { place: "Spa Seminyak", pts: "+60 pts", time: "1h lalu", color: "bg-teal-light" },
                    { place: "Warung Jimbaran", pts: "+45 pts", time: "Kemarin", color: "bg-amber-light" },
                  ].map((item, i) => (
                    <div key={i} className="flex items-center gap-3 p-2.5 rounded-xl bg-gray-50">
                      <div className={`w-8 h-8 rounded-xl ${item.color} flex items-center justify-center flex-shrink-0`}>
                        <MapPin size={12} className="text-teal" />
                      </div>
                      <div className="flex-1 min-w-0">
                        <p className="text-xs font-semibold text-gray-800 truncate">{item.place}</p>
                        <p className="text-xs text-gray-400">{item.time}</p>
                      </div>
                      <span className="text-xs font-bold text-teal whitespace-nowrap">{item.pts}</span>
                    </div>
                  ))}
                </div>
              </div>

              {/* Floating: Poin Masuk notification */}
              <div className="absolute -top-5 -right-5 bg-white rounded-2xl shadow-warm-md px-4 py-3 border border-gray-100 animate-float-delayed z-20">
                <div className="flex items-center gap-2.5">
                  <div className="w-8 h-8 rounded-xl bg-green-50 flex items-center justify-center flex-shrink-0">
                    <span className="text-base">🎉</span>
                  </div>
                  <div>
                    <p className="text-xs font-bold text-gray-800">Poin Masuk!</p>
                    <p className="text-xs text-gray-400">+120 pts dari Spa Ubud</p>
                  </div>
                </div>
              </div>

              {/* Floating: Reward badge */}
              <div className="absolute -bottom-5 -left-5 bg-amber rounded-2xl shadow-amber px-4 py-3 animate-float-delayed-2 z-20">
                <p className="text-xs font-bold text-white">Reward tersedia 🎁</p>
                <p className="text-xs text-white/80">Tukar 500 pts sekarang</p>
              </div>

              {/* Subtle background glow behind card */}
              <div
                className="absolute inset-4 -z-10 rounded-3xl blur-2xl opacity-20"
                style={{ background: "radial-gradient(ellipse at center, #0F6E56 0%, transparent 70%)" }}
              />
            </div>
          </div>

        </div>
      </div>
    </section>
  );
}
