"use client";

import { useEffect, useRef } from "react";
import { Check, Zap } from "lucide-react";

const freePlan = {
  name: "Gratis",
  badge: "Untuk Guide",
  price: "Rp 0",
  period: "selamanya",
  description: "Semua fitur yang guide butuhkan, gratis tanpa batasan waktu.",
  cta: "Daftar Gratis",
  ctaVariant: "outline" as const,
  features: [
    "Dashboard poin real-time",
    "Riwayat kunjungan lengkap",
    "Notifikasi real-time",
    "Multi-business support",
    "Reward redemption",
    "Akses mobile app (coming soon)",
  ],
};

const businessPlan = {
  name: "Usaha",
  badge: "Untuk Pemilik Usaha",
  promoBadge: "🎉 3 Bulan Gratis",
  price: "Rp 200.000",
  period: "per bulan",
  description:
    "Semua yang Anda butuhkan untuk kelola guide dan reward usaha pariwisata.",
  cta: "Coba 3 Bulan Gratis",
  ctaVariant: "filled" as const,
  features: [
    "Semua fitur plan Gratis",
    "QR code generator",
    "Analytics dashboard",
    "Kelola guide & reward",
    "Notifikasi kunjungan real-time",
    "Support prioritas",
  ],
};

function PlanCard({
  plan,
  highlighted,
}: {
  plan: typeof freePlan | typeof businessPlan;
  highlighted: boolean;
}) {
  const promoBadge = "promoBadge" in plan ? plan.promoBadge : undefined;

  return (
    <div
      className={`relative flex flex-col rounded-3xl p-8 transition-all duration-300 hover:-translate-y-1 ${
        highlighted
          ? "bg-white border-2 border-teal shadow-warm-md"
          : "bg-white border-2 border-gray-100 shadow-warm-sm hover:shadow-warm"
      }`}
    >
      {/* Highlight glow background */}
      {highlighted && (
        <div
          className="absolute inset-0 rounded-3xl opacity-[0.03] pointer-events-none"
          style={{ background: "#0F6E56" }}
          aria-hidden="true"
        />
      )}

      {/* Promo badge */}
      {promoBadge && (
        <div className="absolute -top-4 left-1/2 -translate-x-1/2">
          <div className="inline-flex items-center gap-1.5 px-4 py-1.5 bg-amber text-white text-xs font-bold rounded-full shadow-amber-sm whitespace-nowrap">
            <Zap size={11} fill="white" />
            {promoBadge}
          </div>
        </div>
      )}

      {/* Plan badge */}
      <div className="mb-6">
        <span
          className={`inline-flex items-center px-3 py-1 rounded-full text-xs font-semibold ${
            highlighted
              ? "bg-teal-light text-teal"
              : "bg-gray-100 text-gray-500"
          }`}
        >
          {plan.badge}
        </span>
      </div>

      {/* Plan name & price */}
      <div className="mb-3">
        <h3 className="text-xl font-extrabold text-gray-900 mb-4">{plan.name}</h3>
        <div className="flex items-end gap-1.5">
          <span
            className={`text-4xl font-extrabold ${
              highlighted ? "text-teal" : "text-gray-900"
            }`}
          >
            {plan.price}
          </span>
          <span className="text-sm text-gray-400 mb-1.5">/ {plan.period}</span>
        </div>
      </div>

      <p className="text-sm text-gray-500 mb-6 leading-relaxed">{plan.description}</p>

      {/* Feature list */}
      <ul className="space-y-3 mb-8 flex-1">
        {plan.features.map((feature, i) => (
          <li key={i} className="flex items-start gap-3">
            <div
              className={`w-5 h-5 rounded-full flex items-center justify-center flex-shrink-0 mt-0.5 ${
                highlighted ? "bg-teal-light" : "bg-gray-100"
              }`}
            >
              <Check
                size={11}
                strokeWidth={3}
                className={highlighted ? "text-teal" : "text-gray-500"}
              />
            </div>
            <span className="text-sm text-gray-700 font-medium">{feature}</span>
          </li>
        ))}
      </ul>

      {/* CTA */}
      <button
        className={`w-full py-3.5 rounded-full font-bold text-sm transition-all duration-200 active:scale-95 ${
          highlighted
            ? "bg-teal text-white hover:bg-teal-dark shadow-warm hover:shadow-warm-md"
            : "bg-white text-teal border-2 border-teal hover:bg-teal-light"
        }`}
      >
        {plan.cta}
      </button>
    </div>
  );
}

export default function Pricing() {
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
      id="harga"
      ref={sectionRef}
      className="py-20 md:py-28 bg-cream"
    >
      <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Header */}
        <div className="text-center max-w-2xl mx-auto mb-16">
          <div className="reveal inline-flex items-center gap-2 px-4 py-1.5 rounded-full bg-white border border-teal/20 shadow-warm-sm mb-5">
            <span className="text-sm font-semibold text-teal">Harga</span>
          </div>
          <h2 className="reveal reveal-delay-1 text-3xl md:text-4xl lg:text-5xl font-extrabold text-gray-900 mb-4 leading-tight">
            Harga Transparan, Tanpa Kejutan
          </h2>
          <p className="reveal reveal-delay-2 text-lg text-gray-500">
            Mulai gratis, upgrade kalau sudah siap.
          </p>
        </div>

        {/* Pricing cards */}
        <div className="grid md:grid-cols-2 gap-8 max-w-3xl mx-auto">
          <div className="reveal reveal-delay-2">
            <PlanCard plan={freePlan} highlighted={false} />
          </div>
          <div className="reveal reveal-delay-3 mt-8 md:mt-0">
            <PlanCard plan={businessPlan} highlighted />
          </div>
        </div>

        {/* Trust note */}
        <div className="reveal reveal-delay-5 text-center mt-10">
          <p className="text-sm text-gray-400">
            Tidak perlu kartu kredit · Bisa cancel kapan saja · Data aman tersimpan
          </p>
        </div>
      </div>
    </section>
  );
}
