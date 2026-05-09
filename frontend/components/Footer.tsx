import { MessageCircle, ExternalLink } from "lucide-react";

const productLinks = [
  { label: "Fitur", href: "#fitur" },
  { label: "Harga", href: "#harga" },
  { label: "Cara Kerja", href: "#cara-kerja" },
];

const companyLinks = [
  { label: "Tentang Kami", href: "#" },
  { label: "Kontak", href: "#" },
  { label: "Blog", href: "#" },
];

export default function Footer() {
  return (
    <footer
      className="relative overflow-hidden"
      style={{ background: "#0A1628" }}
    >
      {/* Background decoration */}
      <div className="absolute inset-0 pointer-events-none" aria-hidden="true">
        <svg
          className="absolute top-0 right-0 w-80 h-80 opacity-[0.03]"
          viewBox="0 0 320 320"
        >
          <circle cx="160" cy="0" r="200" fill="#0F6E56" />
        </svg>
        <svg
          className="absolute bottom-0 left-0 w-64 h-64 opacity-[0.03]"
          viewBox="0 0 256 256"
        >
          <circle cx="0" cy="256" r="180" fill="#BA7517" />
        </svg>
      </div>

      <div className="relative max-w-6xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Main footer content */}
        <div className="grid grid-cols-1 md:grid-cols-12 gap-10 py-16 border-b border-white/10">
          {/* Brand column */}
          <div className="md:col-span-5">
            <div className="flex items-center gap-2.5 mb-4">
              <div className="w-9 h-9 rounded-xl bg-teal flex items-center justify-center shadow-warm-sm">
                <span className="text-white font-extrabold text-base leading-none">M</span>
              </div>
              <span className="text-xl font-extrabold text-white tracking-tight">
                MaiMelali
              </span>
            </div>
            <p className="text-white/50 text-sm font-medium mb-2">
              Ayo Jalan-Jalan, Dapat Reward
            </p>
            <p className="text-white/40 text-sm leading-relaxed max-w-xs">
              Platform loyalty point untuk ekosistem pariwisata Bali. Menghubungkan guide lokal dengan pemilik usaha pariwisata.
            </p>

            {/* Social links */}
            <div className="flex items-center gap-3 mt-6">
              <a
                href="https://instagram.com/maimelali"
                target="_blank"
                rel="noopener noreferrer"
                className="group w-10 h-10 rounded-xl bg-white/5 border border-white/10 flex items-center justify-center hover:bg-teal hover:border-teal transition-all duration-200"
                aria-label="Instagram MaiMelali"
              >
                {/* Instagram icon */}
                <svg
                  width="16"
                  height="16"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="2"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  className="text-white/60 group-hover:text-white transition-colors duration-200"
                >
                  <rect x="2" y="2" width="20" height="20" rx="5" ry="5" />
                  <circle cx="12" cy="12" r="4" />
                  <circle cx="17.5" cy="6.5" r="1" fill="currentColor" stroke="none" />
                </svg>
              </a>
              <a
                href="https://wa.me/6281234567890"
                target="_blank"
                rel="noopener noreferrer"
                className="group w-10 h-10 rounded-xl bg-white/5 border border-white/10 flex items-center justify-center hover:bg-teal hover:border-teal transition-all duration-200"
                aria-label="WhatsApp MaiMelali"
              >
                <MessageCircle size={16} className="text-white/60 group-hover:text-white transition-colors duration-200" />
              </a>
              <a
                href="https://maimelali.com"
                target="_blank"
                rel="noopener noreferrer"
                className="group w-10 h-10 rounded-xl bg-white/5 border border-white/10 flex items-center justify-center hover:bg-teal hover:border-teal transition-all duration-200"
                aria-label="Website MaiMelali"
              >
                <ExternalLink size={16} className="text-white/60 group-hover:text-white transition-colors duration-200" />
              </a>
            </div>
          </div>

          {/* Links columns */}
          <div className="md:col-span-3 md:col-start-7">
            <h4 className="text-sm font-bold text-white/80 uppercase tracking-wider mb-5">
              Produk
            </h4>
            <ul className="space-y-3">
              {productLinks.map((link) => (
                <li key={link.label}>
                  <a
                    href={link.href}
                    className="text-sm text-white/50 hover:text-white font-medium transition-colors duration-200"
                  >
                    {link.label}
                  </a>
                </li>
              ))}
            </ul>
          </div>

          <div className="md:col-span-3">
            <h4 className="text-sm font-bold text-white/80 uppercase tracking-wider mb-5">
              Perusahaan
            </h4>
            <ul className="space-y-3">
              {companyLinks.map((link) => (
                <li key={link.label}>
                  <a
                    href={link.href}
                    className="text-sm text-white/50 hover:text-white font-medium transition-colors duration-200"
                  >
                    {link.label}
                  </a>
                </li>
              ))}
            </ul>
          </div>
        </div>

        {/* Bottom bar */}
        <div className="flex flex-col sm:flex-row items-center justify-between gap-4 py-7">
          <p className="text-white/35 text-sm text-center sm:text-left">
            © 2026 MaiMelali. Dibuat dengan ❤️ di Bali.
          </p>
          <div className="flex items-center gap-4">
            <a href="#" className="text-xs text-white/30 hover:text-white/60 transition-colors duration-200">
              Kebijakan Privasi
            </a>
            <span className="text-white/20">·</span>
            <a href="#" className="text-xs text-white/30 hover:text-white/60 transition-colors duration-200">
              Syarat & Ketentuan
            </a>
          </div>
        </div>
      </div>
    </footer>
  );
}
