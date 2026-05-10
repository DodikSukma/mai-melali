"use client";

import { useState, useEffect } from "react";
import { Menu, X } from "lucide-react";
import Image from "next/image";
import Link from "next/link";

const navLinks = [
  { label: "Cara Kerja", href: "#cara-kerja" },
  { label: "Fitur", href: "#fitur" },
  { label: "Harga", href: "#harga" },
];

export default function Navbar() {
  const [isScrolled, setIsScrolled] = useState(false);
  const [isOpen, setIsOpen] = useState(false);

  useEffect(() => {
    const onScroll = () => setIsScrolled(window.scrollY > 16);
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => window.removeEventListener("scroll", onScroll);
  }, []);

  const handleNavClick = (href: string) => {
    setIsOpen(false);
    const el = document.querySelector(href);
    if (el) el.scrollIntoView({ behavior: "smooth" });
  };

  return (
    <>
      <header
        className={`fixed top-0 left-0 right-0 z-50 transition-all duration-300 ${isScrolled
          ? "bg-white/90 backdrop-blur-md shadow-warm-sm border-b border-teal-light/60"
          : "bg-transparent"
          }`}
      >
        <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-center justify-between h-16 md:h-20">
            {/* Logo */}
            <a
              href="/"
              className="flex items-center group"
              aria-label="MaiMelali home"
            >
              <Image
                src="/Logo.png"
                alt="MaiMelali"
                width={140}
                height={93}
                className="h-10 w-auto object-contain group-hover:opacity-90 transition-opacity duration-200"
                priority
              />
              <span className="ml-2 text-xl font-bold text-teal group-hover:opacity-90 transition-opacity duration-200">
                MaiMelali
              </span>
            </a>

            {/* Desktop nav */}
            <nav className="hidden md:flex items-center gap-8">
              {navLinks.map((link) => (
                <button
                  key={link.href}
                  onClick={() => handleNavClick(link.href)}
                  className="text-sm font-semibold text-gray-600 hover:text-teal transition-colors duration-200 relative group"
                >
                  {link.label}
                  <span className="absolute -bottom-0.5 left-0 w-0 h-0.5 bg-teal rounded-full group-hover:w-full transition-all duration-200" />
                </button>
              ))}
            </nav>

            {/* Desktop CTAs */}
            <div className="hidden md:flex items-center gap-3">
              <Link
                href="/login"
                className="text-sm font-semibold text-teal hover:text-teal-dark transition-colors duration-200"
              >
                Masuk
              </Link>
              <Link
                href="/register"
                className="px-5 py-2.5 bg-teal text-white text-sm font-semibold rounded-full hover:bg-teal-dark active:scale-95 transition-all duration-200 shadow-warm-sm hover:shadow-warm"
              >
                Daftar Sekarang
              </Link>
            </div>

            {/* Mobile hamburger */}
            <button
              className="md:hidden p-2 rounded-xl text-gray-600 hover:text-teal hover:bg-teal-light transition-all duration-200"
              onClick={() => setIsOpen(!isOpen)}
              aria-label="Toggle menu"
              aria-expanded={isOpen}
            >
              {isOpen ? <X size={22} /> : <Menu size={22} />}
            </button>
          </div>
        </div>
      </header>

      {/* Mobile drawer overlay */}
      <div
        className={`fixed inset-0 z-40 md:hidden transition-all duration-300 ${isOpen ? "opacity-100 pointer-events-auto" : "opacity-0 pointer-events-none"
          }`}
        onClick={() => setIsOpen(false)}
        style={{ background: "rgba(0,0,0,0.2)", backdropFilter: "blur(2px)" }}
      />

      {/* Mobile drawer */}
      <div
        className={`fixed top-0 right-0 bottom-0 z-50 w-72 bg-white shadow-warm-lg md:hidden transition-transform duration-300 ease-in-out flex flex-col ${isOpen ? "translate-x-0" : "translate-x-full"
          }`}
      >
        <div className="flex items-center justify-between px-6 py-5 border-b border-gray-100">
          <Image src="/Logo.png" alt="MaiMelali" width={120} height={80} className="h-9 w-auto object-contain" />
          <button
            onClick={() => setIsOpen(false)}
            className="p-2 rounded-xl text-gray-500 hover:text-teal hover:bg-teal-light transition-all duration-200"
          >
            <X size={20} />
          </button>
        </div>

        <nav className="flex flex-col px-4 pt-6 gap-1 flex-1">
          {navLinks.map((link) => (
            <button
              key={link.href}
              onClick={() => handleNavClick(link.href)}
              className="w-full text-left px-4 py-3 text-base font-semibold text-gray-700 hover:text-teal hover:bg-teal-light rounded-xl transition-all duration-200"
            >
              {link.label}
            </button>
          ))}
          <hr className="my-4 border-gray-100" />
          <Link
            href="/login"
            onClick={() => setIsOpen(false)}
            className="w-full text-left px-4 py-3 text-base font-semibold text-teal hover:bg-teal-light rounded-xl transition-all duration-200 block"
          >
            Masuk
          </Link>
        </nav>

        <div className="px-4 pb-8">
          <Link
            href="/register"
            onClick={() => setIsOpen(false)}
            className="block w-full py-3.5 bg-teal text-white font-bold rounded-full hover:bg-teal-dark active:scale-95 transition-all duration-200 shadow-warm text-center"
          >
            Daftar Sekarang
          </Link>
        </div>
      </div>
    </>
  );
}
