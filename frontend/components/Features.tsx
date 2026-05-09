"use client";

import { useEffect, useRef } from "react";
import { QrCode, Wallet, Settings, Users, Bell, BarChart3 } from "lucide-react";

const features = [
  {
    icon: QrCode,
    title: "QR Code Visit Tracking",
    description:
      "Catat kunjungan dengan scan QR, cepat dan akurat tanpa input manual.",
    color: "bg-teal-light",
    iconColor: "text-teal",
  },
  {
    icon: Wallet,
    title: "Real-time Point Balance",
    description:
      "Guide pantau saldo poin kapan saja dan di mana saja lewat dashboard.",
    color: "bg-amber-light",
    iconColor: "text-amber",
  },
  {
    icon: Settings,
    title: "Flexible Reward Rules",
    description:
      "Pemilik usaha bebas set aturan poin sesuai strategi bisnis mereka.",
    color: "bg-teal-light",
    iconColor: "text-teal",
  },
  {
    icon: Users,
    title: "Multi-Business Support",
    description:
      "Satu akun guide bisa terhubung dan kumpulkan poin dari banyak usaha sekaligus.",
    color: "bg-amber-light",
    iconColor: "text-amber",
  },
  {
    icon: Bell,
    title: "Instant Notifications",
    description:
      "Notifikasi real-time setiap ada poin masuk, reward tersedia, atau redemption disetujui.",
    color: "bg-teal-light",
    iconColor: "text-teal",
  },
  {
    icon: BarChart3,
    title: "Analytics Dashboard",
    description:
      "Pemilik usaha lihat performa guide, tren kunjungan, dan data redemption lengkap.",
    color: "bg-amber-light",
    iconColor: "text-amber",
  },
];

export default function Features() {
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
      { threshold: 0.1 }
    );
    if (sectionRef.current) observer.observe(sectionRef.current);
    return () => observer.disconnect();
  }, []);

  return (
    <section
      id="fitur"
      ref={sectionRef}
      className="py-20 md:py-28 bg-cream"
    >
      <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Header */}
        <div className="text-center max-w-2xl mx-auto mb-14 md:mb-16">
          <div className="reveal inline-flex items-center gap-2 px-4 py-1.5 rounded-full bg-white border border-teal/20 shadow-warm-sm mb-5">
            <span className="text-sm font-semibold text-teal">Fitur Platform</span>
          </div>
          <h2 className="reveal reveal-delay-1 text-3xl md:text-4xl lg:text-5xl font-extrabold text-gray-900 mb-4 leading-tight">
            Semua yang Bli dan Mbok Butuhkan ada disini
          </h2>
          <p className="reveal reveal-delay-2 text-lg text-gray-500 leading-relaxed">
            Fitur lengkap untuk guide dan pemilik usaha pariwisata.
          </p>
        </div>

        {/* Feature cards grid */}
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5 md:gap-6">
          {features.map((feature, i) => (
            <div
              key={i}
              className={`reveal reveal-delay-${(i % 3) + 2} group bg-white rounded-2xl p-6 border-2 border-transparent hover:border-teal/20 shadow-warm-sm hover:shadow-warm-md hover:-translate-y-1.5 transition-all duration-300 cursor-default`}
            >
              {/* Icon */}
              <div
                className={`w-12 h-12 rounded-2xl ${feature.color} flex items-center justify-center mb-5 group-hover:scale-110 transition-transform duration-300`}
              >
                <feature.icon
                  size={22}
                  className={feature.iconColor}
                  strokeWidth={1.75}
                />
              </div>

              {/* Content */}
              <h3 className="text-base font-bold text-gray-900 mb-2">
                {feature.title}
              </h3>
              <p className="text-sm text-gray-500 leading-relaxed">
                {feature.description}
              </p>

              {/* Bottom accent line on hover */}
              <div className="mt-5 h-0.5 w-0 bg-gradient-to-r from-teal to-teal/30 rounded-full group-hover:w-12 transition-all duration-300" />
            </div>
          ))}
        </div>

        {/* Trust signal */}
        <div className="reveal reveal-delay-5 mt-14 text-center">
          <div className="inline-flex items-center gap-3 px-6 py-4 bg-white rounded-2xl shadow-warm-sm border border-gray-100">
            <div className="w-2 h-2 rounded-full bg-teal animate-pulse" />
            <p className="text-sm font-semibold text-gray-600">
              Semua fitur tersedia sekarang · Tidak perlu menunggu
            </p>
          </div>
        </div>
      </div>
    </section>
  );
}
