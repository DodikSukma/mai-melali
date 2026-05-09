"use client";

import { useEffect, useRef } from "react";
import { Check } from "lucide-react";

const guideItems = [
  "Dapat reward nyata dari setiap kunjungan",
  "Pantau poin real-time dari HP",
  "Terhubung ke banyak usaha sekaligus",
  "Gratis selamanya, tanpa biaya tersembunyi",
  "Riwayat kunjungan tercatat rapi",
];

const businessItems = [
  "Tingkatkan repeat customer dari guide",
  "Set reward sesuai budget usaha",
  "Pantau guide paling produktif",
  "Notifikasi setiap ada kunjungan baru",
  "Analitik lengkap untuk keputusan bisnis",
];

export default function ForWho() {
  const sectionRef = useRef<HTMLElement>(null);

  useEffect(() => {
    const observer = new IntersectionObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting) {
            entry.target.querySelectorAll(".reveal").forEach((el) => {
              el.classList.add("visible");
            });
          }
        });
      },
      { threshold: 0.15 }
    );
    if (sectionRef.current) observer.observe(sectionRef.current);
    return () => observer.disconnect();
  }, []);

  return (
    <section
      ref={sectionRef}
      className="py-20 md:py-28 bg-white"
    >
      <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Header */}
        <div className="text-center max-w-2xl mx-auto mb-14">
          <div className="reveal inline-flex items-center gap-2 px-4 py-1.5 rounded-full bg-teal-light border border-teal/20 mb-5">
            <span className="text-sm font-semibold text-teal">Untuk Siapa</span>
          </div>
          <h2 className="reveal reveal-delay-1 text-3xl md:text-4xl lg:text-5xl font-extrabold text-gray-900 mb-4 leading-tight">
            Untuk Siapa MaiMelali?
          </h2>
          <p className="reveal reveal-delay-2 text-lg text-gray-500">
            Dirancang untuk dua peran utama dalam ekosistem pariwisata Bali.
          </p>
        </div>

        {/* Two cards */}
        <div className="grid md:grid-cols-2 gap-6 md:gap-8">
          {/* Guide card */}
          <div className="reveal reveal-delay-2 group relative bg-white rounded-3xl p-8 shadow-warm border border-gray-100 overflow-hidden hover:shadow-warm-md hover:-translate-y-1 transition-all duration-300">
            {/* Left accent bar */}
            <div className="absolute left-0 top-6 bottom-6 w-1 bg-teal rounded-r-full" />

            <div className="pl-4">
              <div className="flex items-center gap-3 mb-6">
                <div className="w-12 h-12 rounded-2xl bg-teal-light flex items-center justify-center text-2xl">
                  🧭
                </div>
                <div>
                  <p className="text-xs font-semibold text-teal uppercase tracking-wider">Guide Pariwisata</p>
                  <h3 className="text-xl font-extrabold text-gray-900">Untuk Guide</h3>
                </div>
              </div>

              <ul className="space-y-3.5">
                {guideItems.map((item, i) => (
                  <li key={i} className="flex items-start gap-3">
                    <div className="w-5 h-5 rounded-full bg-teal-light flex items-center justify-center flex-shrink-0 mt-0.5">
                      <Check size={11} className="text-teal" strokeWidth={3} />
                    </div>
                    <span className="text-sm font-medium text-gray-700">{item}</span>
                  </li>
                ))}
              </ul>

              <div className="mt-8 pt-6 border-t border-gray-100 flex items-center justify-between">
                <div>
                  <p className="text-2xl font-extrabold text-teal">Rp 0</p>
                  <p className="text-xs text-gray-400 font-medium">Gratis selamanya</p>
                </div>
                <button className="px-5 py-2.5 bg-teal text-white text-sm font-bold rounded-full hover:bg-teal-dark active:scale-95 transition-all duration-200 shadow-warm-sm">
                  Daftar Gratis
                </button>
              </div>
            </div>

            {/* Background decoration */}
            <div
              className="absolute -bottom-8 -right-8 w-32 h-32 rounded-full opacity-[0.04]"
              style={{ background: "#0F6E56" }}
              aria-hidden="true"
            />
          </div>

          {/* Business owner card */}
          <div className="reveal reveal-delay-3 group relative bg-white rounded-3xl p-8 shadow-warm border border-gray-100 overflow-hidden hover:shadow-warm-md hover:-translate-y-1 transition-all duration-300">
            {/* Left accent bar */}
            <div className="absolute left-0 top-6 bottom-6 w-1 bg-amber rounded-r-full" />

            <div className="pl-4">
              <div className="flex items-center gap-3 mb-6">
                <div className="w-12 h-12 rounded-2xl bg-amber-light flex items-center justify-center text-2xl">
                  🏪
                </div>
                <div>
                  <p className="text-xs font-semibold text-amber uppercase tracking-wider">Pemilik Usaha</p>
                  <h3 className="text-xl font-extrabold text-gray-900">Untuk Pemilik Usaha</h3>
                </div>
              </div>

              <ul className="space-y-3.5">
                {businessItems.map((item, i) => (
                  <li key={i} className="flex items-start gap-3">
                    <div className="w-5 h-5 rounded-full bg-amber-light flex items-center justify-center flex-shrink-0 mt-0.5">
                      <Check size={11} className="text-amber" strokeWidth={3} />
                    </div>
                    <span className="text-sm font-medium text-gray-700">{item}</span>
                  </li>
                ))}
              </ul>

              <div className="mt-8 pt-6 border-t border-gray-100 flex items-center justify-between">
                <div>
                  <p className="text-2xl font-extrabold text-amber">Rp 200k</p>
                  <p className="text-xs text-gray-400 font-medium">per bulan</p>
                </div>
                <button className="px-5 py-2.5 bg-amber text-white text-sm font-bold rounded-full hover:bg-amber-700 active:scale-95 transition-all duration-200 shadow-amber-sm">
                  Coba 3 Bulan Gratis
                </button>
              </div>
            </div>

            {/* Background decoration */}
            <div
              className="absolute -bottom-8 -right-8 w-32 h-32 rounded-full opacity-[0.04]"
              style={{ background: "#BA7517" }}
              aria-hidden="true"
            />
          </div>
        </div>
      </div>
    </section>
  );
}
