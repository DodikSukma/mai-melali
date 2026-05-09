# MaiMelali — Frontend Documentation

> Next.js 14 web application untuk platform loyalty point MaiMelali

---

## Tech Stack

| Technology | Version | Purpose |
|-----------|---------|---------|
| **Next.js** | 14.x | React framework with App Router |
| **TypeScript** | 5.x | Type-safe development |
| **Tailwind CSS** | 3.x | Utility-first styling |
| **Lucide React** | Latest | Icon library |
| **Plus Jakarta Sans** | — | Primary typeface (Google Fonts) |

---

## Folder Structure

```
frontend/
├── app/
│   ├── layout.tsx          ← Root layout: font loading, metadata, HTML shell
│   ├── page.tsx            ← Landing page — composes all section components
│   └── globals.css         ← Global CSS: variables, base styles, scrollbar
├── components/
│   ├── Navbar.tsx          ← Sticky navigation with mobile drawer
│   ├── HeroSection.tsx     ← Hero with headline, CTAs, floating stat badges
│   ├── HowItWorks.tsx      ← 3-step guide with icons and connecting line
│   ├── Features.tsx        ← 6-feature card grid with hover effects
│   ├── ForWho.tsx          ← Side-by-side cards for Guide vs Pemilik Usaha
│   ├── Pricing.tsx         ← Pricing cards with free + paid tiers
│   ├── CTASection.tsx      ← Full-width teal CTA section
│   └── Footer.tsx          ← Logo, links, social, copyright bar
├── public/
│   └── (static assets: favicon, og image, etc.)
├── tailwind.config.ts      ← Custom colors, fonts, and theme extensions
├── next.config.ts          ← Next.js configuration
├── tsconfig.json           ← TypeScript configuration
├── .env.local              ← Local environment variables (not committed)
└── package.json            ← Dependencies and scripts
```

---

## How to Run Locally

### Prerequisites

- Node.js >= 18.x
- npm >= 9.x

### Step-by-step

```bash
# 1. Navigate to frontend directory
cd web/frontend

# 2. Install dependencies
npm install

# 3. Copy environment file
cp .env.example .env.local

# 4. Edit .env.local with your values
# (see Environment Variables section below)

# 5. Start development server
npm run dev

# 6. Open in browser
# http://localhost:3000
```

### Other Scripts

```bash
# Build for production
npm run build

# Start production server
npm run start

# Type checking
npx tsc --noEmit

# Linting
npm run lint
```

---

## Environment Variables

Create a `.env.local` file in the `frontend/` directory:

```bash
# .env.local

# App
NEXT_PUBLIC_APP_URL=http://localhost:3000
NEXT_PUBLIC_APP_NAME=MaiMelali

# API (Phase 2 — backend)
NEXT_PUBLIC_API_URL=http://localhost:8080

# Analytics (optional)
NEXT_PUBLIC_GA_ID=

# Feature flags
NEXT_PUBLIC_FEATURE_AUTH=false
NEXT_PUBLIC_FEATURE_DASHBOARD=false
```

**Note:** Variables prefixed with `NEXT_PUBLIC_` are exposed to the browser. Never put secrets in `NEXT_PUBLIC_` variables.

---

## Pages & Routes

| Route | File | Description |
|-------|------|-------------|
| `/` | `app/page.tsx` | Landing page — all sections |
| `/masuk` | *(Phase 2)* | Login page |
| `/daftar` | *(Phase 2)* | Registration (Guide / Pemilik Usaha) |
| `/dashboard/guide` | *(Phase 2)* | Guide dashboard — saldo poin, riwayat |
| `/dashboard/usaha` | *(Phase 2)* | Business owner dashboard — analytics |
| `/scan` | *(Phase 2)* | QR code scanner page |

---

## Components

| Component | File | Description |
|-----------|------|-------------|
| **Navbar** | `components/Navbar.tsx` | Sticky top nav. Logo, links, CTA button. Mobile hamburger with animated drawer. Backdrop blur on scroll. |
| **HeroSection** | `components/HeroSection.tsx` | Full-screen hero with headline, subheadline, two CTA buttons, 3 floating stat badges. Warm cream gradient background with abstract SVG shapes. |
| **HowItWorks** | `components/HowItWorks.tsx` | 3-step process section. Each step has a number badge, Lucide icon, title, description. Connecting dashed line between steps on desktop. |
| **Features** | `components/Features.tsx` | 3×2 feature card grid. Each card: Lucide icon, title, description. Hover: card lifts + teal border glow. Responsive: 1 col mobile → 2 col tablet → 3 col desktop. |
| **ForWho** | `components/ForWho.tsx` | Two-column cards showing benefits for Guide vs Pemilik Usaha. Teal left border accent, checkmark list items. Stacks on mobile. |
| **Pricing** | `components/Pricing.tsx` | Two pricing cards: Gratis (guides) + Usaha (business owners). Business card has teal highlight + "3 Bulan Gratis" badge. |
| **CTASection** | `components/CTASection.tsx` | Full-width teal (#0F6E56) section with headline, subtext, CTA button. Subtle SVG pattern overlay. |
| **Footer** | `components/Footer.tsx` | Dark background footer. Logo, description, product/company link columns, social links, copyright bar. |

---

## Design System

### Colors

```ts
// tailwind.config.ts custom colors
teal: {
  DEFAULT: '#0F6E56',
  light:   '#E1F5EE',
  dark:    '#085041',
}
amber: {
  DEFAULT: '#BA7517',
  light:   '#FAEEDA',
}
cream: '#FAF8F3'
```

### Typography

| Role | Class | Details |
|------|-------|---------|
| Display / Hero headline | `text-5xl md:text-7xl font-extrabold` | Plus Jakarta Sans, 700–800 weight |
| Section title | `text-3xl md:text-4xl font-bold` | Plus Jakarta Sans |
| Subtitle / lead | `text-lg md:text-xl font-medium` | Plus Jakarta Sans, normal weight |
| Body | `text-base` | Plus Jakarta Sans, 400 |
| Caption / label | `text-sm font-medium` | Plus Jakarta Sans |

### Spacing

- 8px base grid
- Section padding: `py-20 md:py-28`
- Container: `max-w-6xl mx-auto px-4 sm:px-6 lg:px-8`
- Card gap: `gap-6 md:gap-8`

### Border Radius

| Element | Class |
|---------|-------|
| Cards | `rounded-2xl` |
| Buttons / pills | `rounded-full` |
| Input fields | `rounded-xl` |
| Small badges | `rounded-full` |

### Shadows

```css
/* Warm card shadow — no harsh dark drops */
box-shadow: 0 4px 24px rgba(15, 110, 86, 0.08);

/* Hover lift */
box-shadow: 0 8px 40px rgba(15, 110, 86, 0.14);
```

### Transitions

All interactive elements use `transition-all duration-200 ease-in-out` (or 300ms for slower, more fluid effects).

---

## Animations

- **Scroll fade-in:** Custom `useIntersectionObserver` hook — elements start at `opacity-0 translate-y-4` and animate to `opacity-100 translate-y-0` when entering viewport.
- **Hero badge float:** CSS keyframe `@keyframes float` with `translateY(-6px)` and 3–4s infinite ease-in-out, staggered delays per badge.
- **Navbar backdrop:** `bg-white/80 backdrop-blur-md shadow-sm` applied on scroll via scroll event listener.
- **Card hover:** `hover:-translate-y-1 hover:shadow-lg hover:border-teal` with `transition-all duration-200`.

---

## Deployment

### Azure Static Web Apps

```yaml
# .github/workflows/azure-static-web-apps.yml
app_location: "/web/frontend"
output_location: "out"
```

**Build command for static export:**
```bash
npm run build
```

**Next.js config for static export:**
```ts
// next.config.ts
const nextConfig = {
  output: 'export',
  trailingSlash: true,
}
```

**Environment variables** are set via Azure Static Web Apps → Configuration → Application settings.

---

## Browser Support

| Browser | Support |
|---------|---------|
| Chrome / Edge | Latest 2 versions |
| Firefox | Latest 2 versions |
| Safari | Latest 2 versions |
| Mobile Safari (iOS 15+) | Supported |
| Chrome Android | Supported |
