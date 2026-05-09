"use client";

import { useEffect, useRef } from "react";
import { Building2, QrCode, Gift } from "lucide-react";

const steps = [
  {
    number: "01",
    icon: Building2,
    title: "Daftar & Setting Reward",
    description:
      "Pemilik usaha daftar, setup profil usaha, dan tentukan aturan poin untuk setiap kunjungan.",
    color: "bg-teal-light",
    iconColor: "text-teal",
    numberColor: "text-teal",
    borderColor: "border-teal-light",
  },
  {
    number: "02",
    icon: QrCode,
    title: "Bawa Tamu, Scan QR",
    description:
      "Guide bawa tamu ke usaha, scan QR code untuk mencatat kunjungan secara real-time.",
    color: "bg-amber-light",
    iconColor: "text-amber",
    numberColor: "text-amber",
    borderColor: "border-amber-light",
  },
  {
    number: "03",
    icon: Gift,
    title: "Tukar Poin dengan Reward",
    description:
      "Poin terkumpul otomatis. Guide pilih reward yang tersedia dan langsung bisa ditukar.",
    color: "bg-teal-light",
    iconColor: "text-teal",
    numberColor: "text-teal",
    borderColor: "border-teal-light",
  },
];

export default function HowItWorks() {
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
      id="cara-kerja"
      ref={sectionRef}
      className="py-20 md:py-28 bg-white"
    >
      <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Header */}
        <div className="text-center max-w-2xl mx-auto mb-16 md:mb-20">
          <div className="reveal inline-flex items-center gap-2 px-4 py-1.5 rounded-full bg-teal-light border border-teal/20 mb-5">
            <span className="text-sm font-semibold text-teal">Cara Kerja</span>
          </div>
          <h2 className="reveal reveal-delay-1 text-3xl md:text-4xl lg:text-5xl font-extrabold text-gray-900 mb-4 leading-tight">
            Semudah Tiga Langkah
          </h2>
          <p className="reveal reveal-delay-2 text-lg text-gray-500 leading-relaxed">
            Dari daftar sampai reward, semua bisa dilakukan dalam hitungan menit.
          </p>
        </div>

        {/* Steps */}
        <div className="relative">
          {/* Connecting dashed line — desktop only */}
          <div
            className="hidden md:block absolute top-16 left-[calc(16.67%-8px)] right-[calc(16.67%-8px)] h-0.5"
            style={{
              backgroundImage:
                "repeating-linear-gradient(90deg, #0F6E56 0px, #0F6E56 8px, transparent 8px, transparent 20px)",
              opacity: 0.25,
            }}
            aria-hidden="true"
          />

          <div className="grid md:grid-cols-3 gap-8 md:gap-6">
            {steps.map((step, i) => (
              <div
                key={i}
                className={`reveal reveal-delay-${i + 2} group relative flex flex-col items-center text-center`}
              >
                {/* Number + Icon combo */}
                <div className="relative mb-6">
                  {/* Step number badge */}
                  <div className="absolute -top-3 -right-3 w-7 h-7 rounded-full bg-white border-2 border-teal flex items-center justify-center z-10 shadow-warm-sm">
                    <span className="text-xs font-extrabold text-teal leading-none">{i + 1}</span>
                  </div>
                  {/* Icon circle */}
                  <div
                    className={`w-20 h-20 rounded-3xl ${step.color} flex items-center justify-center group-hover:scale-105 transition-transform duration-300 shadow-warm-sm`}
                  >
                    <step.icon size={32} className={step.iconColor} strokeWidth={1.5} />
                  </div>
                </div>

                {/* Content */}
                <div className={`bg-white rounded-2xl p-6 border-2 ${step.borderColor} w-full shadow-warm-sm group-hover:shadow-warm transition-all duration-300 group-hover:-translate-y-1`}>
                  <div className={`text-4xl font-extrabold ${step.numberColor} opacity-15 mb-2 leading-none`}>
                    {step.number}
                  </div>
                  <h3 className="text-lg font-bold text-gray-900 mb-3">
                    {step.title}
                  </h3>
                  <p className="text-sm text-gray-500 leading-relaxed">
                    {step.description}
                  </p>
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Bottom CTA nudge */}
        <div className="reveal reveal-delay-5 text-center mt-14">
          <p className="text-gray-500 text-sm mb-4">
            Sudah digunakan oleh ratusan guide dan pemilik usaha di Bali
          </p>
          <div className="flex items-center justify-center gap-3">
            <div className="flex -space-x-2">
              {["W", "K", "M", "N", "P"].map((initial, i) => (
                <div
                  key={i}
                  className="w-8 h-8 rounded-full border-2 border-white flex items-center justify-center text-xs font-bold text-white"
                  style={{
                    background: i % 2 === 0 ? "#0F6E56" : "#BA7517",
                    zIndex: 5 - i,
                  }}
                >
                  {initial}
                </div>
              ))}
            </div>
            <p className="text-sm font-semibold text-gray-700">
              +495 guide bergabung bulan ini
            </p>
          </div>
        </div>
      </div>
    </section>
  );
}
