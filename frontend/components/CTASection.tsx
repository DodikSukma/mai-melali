"use client";

import { useEffect, useRef } from "react";
import { ArrowRight } from "lucide-react";

export default function CTASection() {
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
      { threshold: 0.2 }
    );
    if (sectionRef.current) observer.observe(sectionRef.current);
    return () => observer.disconnect();
  }, []);

  return (
    <section
      ref={sectionRef}
      className="relative py-24 md:py-32 overflow-hidden"
      style={{ background: "#0F6E56" }}
    >
      {/* Tropical SVG pattern overlay */}
      <div className="absolute inset-0 pointer-events-none" aria-hidden="true">
        {/* Large circle top-left */}
        <svg
          className="absolute -top-20 -left-20 w-80 h-80 opacity-[0.07]"
          viewBox="0 0 320 320"
        >
          <circle cx="160" cy="160" r="150" fill="white" />
        </svg>
        {/* Medium circle bottom-right */}
        <svg
          className="absolute -bottom-16 -right-16 w-64 h-64 opacity-[0.07]"
          viewBox="0 0 256 256"
        >
          <circle cx="128" cy="128" r="120" fill="white" />
        </svg>
        {/* Abstract leaf shapes */}
        <svg
          className="absolute top-1/4 right-1/4 w-40 h-40 opacity-[0.05]"
          viewBox="0 0 160 160"
        >
          <path
            d="M80 10 C80 10, 145 50, 145 100 C145 140, 110 152, 80 150 C50 152, 15 140, 15 100 C15 50, 80 10, 80 10Z"
            fill="white"
          />
        </svg>
        <svg
          className="absolute bottom-1/4 left-1/3 w-24 h-24 opacity-[0.05]"
          viewBox="0 0 100 100"
        >
          <ellipse cx="50" cy="50" rx="40" ry="22" fill="white" transform="rotate(-45 50 50)" />
        </svg>
        {/* Dot pattern top-right */}
        <svg
          className="absolute top-8 right-8 w-36 h-36 opacity-[0.08]"
          viewBox="0 0 150 150"
        >
          {[0, 1, 2, 3].map((row) =>
            [0, 1, 2, 3].map((col) => (
              <circle
                key={`${row}-${col}`}
                cx={18 + col * 38}
                cy={18 + row * 38}
                r={4}
                fill="white"
              />
            ))
          )}
        </svg>
      </div>

      <div className="relative max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 text-center">
        {/* Badge */}
        <div className="reveal inline-flex items-center gap-2 px-4 py-1.5 rounded-full bg-white/10 border border-white/20 mb-8">
          <span className="text-sm font-semibold text-white/90">
            Bergabung sekarang, gratis
          </span>
        </div>

        {/* Headline */}
        <h2 className="reveal reveal-delay-1 text-3xl sm:text-4xl md:text-5xl lg:text-6xl font-extrabold text-white leading-tight mb-6">
          Siap Bergabung dengan{" "}
          <span className="relative">
            Ekosistem
            <svg
              className="absolute -bottom-1 left-0 w-full"
              viewBox="0 0 300 10"
              fill="none"
              aria-hidden="true"
            >
              <path
                d="M2 7C70 2 160 1 298 7"
                stroke="#BA7517"
                strokeWidth="3.5"
                strokeLinecap="round"
              />
            </svg>
          </span>{" "}
          Pariwisata Bali?
        </h2>

        {/* Subtext */}
        <p className="reveal reveal-delay-2 text-lg md:text-xl text-white/75 mb-10 leading-relaxed max-w-2xl mx-auto">
          Gratis untuk guide. Coba gratis 3 bulan untuk pemilik usaha. Tidak
          perlu kartu kredit.
        </p>

        {/* CTA Button */}
        <div className="reveal reveal-delay-3 flex flex-col sm:flex-row items-center justify-center gap-4">
          <button className="group inline-flex items-center gap-2 px-8 py-4 bg-white text-teal font-extrabold rounded-full text-base hover:bg-cream active:scale-95 transition-all duration-200 shadow-warm-md hover:shadow-warm-lg">
            Mulai Sekarang — Gratis
            <ArrowRight
              size={18}
              className="group-hover:translate-x-1 transition-transform duration-200"
            />
          </button>
          <p className="text-white/60 text-sm font-medium">
            Sudah 500+ guide terdaftar ✓
          </p>
        </div>

        {/* Social proof logos / text */}
        <div className="reveal reveal-delay-4 mt-14 pt-10 border-t border-white/10">
          <p className="text-white/50 text-sm mb-6 font-medium">
            Dipercaya oleh usaha pariwisata di seluruh Bali
          </p>
          <div className="flex flex-wrap items-center justify-center gap-4">
            {[
              "Krisna Oleh-oleh",
              "Spa Seminyak",
              "Warung Jimbaran",
              "Bali Activities Co.",
              "Gallery Ubud",
            ].map((name) => (
              <span
                key={name}
                className="px-4 py-2 rounded-full bg-white/10 text-white/70 text-sm font-medium border border-white/10"
              >
                {name}
              </span>
            ))}
          </div>
        </div>
      </div>
    </section>
  );
}
