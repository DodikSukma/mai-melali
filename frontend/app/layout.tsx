import type { Metadata } from "next";
import { Plus_Jakarta_Sans } from "next/font/google";
import "./globals.css";

const plusJakartaSans = Plus_Jakarta_Sans({
  subsets: ["latin"],
  weight: ["300", "400", "500", "600", "700", "800"],
  variable: "--font-plus-jakarta",
  display: "swap",
});

export const metadata: Metadata = {
  title: "MaiMelali — Loyalty Point untuk Guide Pariwisata Bali",
  description:
    "Platform loyalty point yang menghubungkan guide lokal dengan usaha pariwisata Bali. Transparan, mudah, dan menguntungkan semua pihak.",
  keywords: [
    "loyalty point bali",
    "guide pariwisata",
    "reward guide bali",
    "maimelali",
    "platform pariwisata bali",
  ],
  authors: [{ name: "MaiMelali" }],
  openGraph: {
    title: "MaiMelali — Loyalty Point untuk Guide Pariwisata Bali",
    description:
      "Platform loyalty point yang menghubungkan guide lokal dengan usaha pariwisata Bali. Transparan, mudah, dan menguntungkan semua pihak.",
    url: "https://maimelali.com",
    siteName: "MaiMelali",
    locale: "id_ID",
    type: "website",
    images: [
      {
        url: "/og-image.png",
        width: 1200,
        height: 630,
        alt: "MaiMelali — Ayo Jalan-Jalan, Dapat Reward",
      },
    ],
  },
  twitter: {
    card: "summary_large_image",
    title: "MaiMelali — Loyalty Point untuk Guide Pariwisata Bali",
    description:
      "Platform loyalty point yang menghubungkan guide lokal dengan usaha pariwisata Bali.",
    images: ["/og-image.png"],
  },
  metadataBase: new URL("https://maimelali.com"),
  icons: {
    icon: "/Logo.png",
    apple: "/Logo.png",
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="id" className={plusJakartaSans.variable}>
      <body className="font-sans antialiased">{children}</body>
    </html>
  );
}
