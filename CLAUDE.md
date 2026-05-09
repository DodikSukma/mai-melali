# CLAUDE.md — MaiMelali Project Guide for AI Agents

This file is the authoritative style and architecture guide for any AI agent working on this codebase. Read this **before** touching any file. Following it prevents hallucinations, style drift, and broken consistency.

---

## 1. Project Identity

| Field | Value |
|-------|-------|
| **App name** | MaiMelali |
| **Tagline** | "Ayo Jalan-Jalan, Dapat Reward" |
| **Domain** | maimelali.com |
| **Language** | All UI copy is in **Bahasa Indonesia**. Never use English placeholder text or lorem ipsum. |
| **Vibe** | Warm, tropical, modern, trustworthy. Think Airbnb meets Bali aesthetic. NOT corporate SaaS blue. NOT cold or generic. |

---

## 2. Repository Layout

```
web/
├── frontend/          ← Next.js 14 app (TypeScript + Tailwind CSS)
│   ├── app/
│   │   ├── layout.tsx
│   │   ├── page.tsx
│   │   └── globals.css
│   ├── components/    ← All UI components live here, flat (no subdirs yet)
│   ├── public/        ← Static assets (Logo.png, favicon, og-image)
│   ├── tailwind.config.ts
│   └── next.config.mjs
├── backend/           ← Go microservices (Phase 2 — DO NOT create files here yet)
├── CLAUDE.md          ← You are here
├── README.md
├── maimelali.md       ← Product documentation
├── frontend.md        ← Frontend architecture documentation
└── backend.md         ← Backend architecture documentation
```

**Working directory for all frontend work:** `web/frontend/`

---

## 3. Tech Stack — NEVER deviate from these

| Layer | Technology | Notes |
|-------|-----------|-------|
| Framework | **Next.js 14** App Router | `app/` directory, NOT `pages/` |
| Language | **TypeScript** `.tsx` | All components must be typed. No `any`. |
| Styling | **Tailwind CSS only** | No inline styles except for dynamic values (e.g. `style={{ animationDelay }}`) or SVG fills. No CSS modules. No styled-components. |
| Icons | **Lucide React** | Always check icon exists before using. Some icons (e.g. `Instagram`) do NOT exist in this version. Use `node -e "require('lucide-react')"` to verify. |
| Font | **Plus Jakarta Sans** | Loaded via `next/font/google` in `layout.tsx`. Applied via `font-sans` class. Never use any other font. |
| Images | **next/image** (`Image` from `next/image`) | Always use for `.png`/`.jpg` assets. Never use `<img>`. |
| Animations | Tailwind custom keyframes + CSS class `.reveal` | See Section 7. |

---

## 4. Brand Colors — EXACT values, no approximations

These are defined in `tailwind.config.ts` and **must not be hardcoded** as hex strings in component className strings. Always use the Tailwind token.

```
teal           → #0F6E56   → bg-teal, text-teal, border-teal
teal-light     → #E1F5EE   → bg-teal-light (backgrounds, icon backdrops)
teal-dark      → #085041   → hover states, darker accents
amber          → #BA7517   → bg-amber, text-amber (secondary accent)
amber-light    → #FAEEDA   → bg-amber-light (soft amber backgrounds)
cream          → #FAF8F3   → bg-cream (page background, section fills)
```

**Exceptions — inline style is acceptable for:**
- SVG `fill` or `stroke` attributes: `fill="#0F6E56"`
- Dark footer background: `style={{ background: "#0A1628" }}`
- CTA section background: `style={{ background: "#0F6E56" }}`
- Radial gradients that can't be expressed in Tailwind

---

## 5. Logo

- **File:** `public/Logo.png` (1536×1024 px, RGBA PNG)
- **Usage in Navbar:** `<Image src="/Logo.png" alt="MaiMelali" width={140} height={93} className="h-10 w-auto object-contain" priority />`
- The logo already contains the full wordmark. Do NOT add separate "MaiMelali" text next to it unless the user explicitly asks.
- In mobile drawer header, use: `width={120} height={80} className="h-9 w-auto object-contain"`

---

## 6. Typography Rules

| Use case | Tailwind classes |
|----------|-----------------|
| Hero / display headline | `text-4xl sm:text-5xl xl:text-6xl font-extrabold leading-[1.1] tracking-tight` |
| Section title (h2) | `text-3xl md:text-4xl lg:text-5xl font-extrabold leading-tight` |
| Card title (h3) | `text-lg font-bold` or `text-base font-bold` |
| Body / description | `text-sm text-gray-500 leading-relaxed` |
| Subtitle / lead | `text-lg text-gray-500` or `text-base md:text-lg text-gray-500` |
| Label / badge | `text-sm font-semibold text-teal` or `text-xs font-semibold uppercase tracking-wider` |
| Button text | `text-sm font-semibold` (nav) / `text-base font-bold` (CTA) |

**Never use font weights below 400 or above 800.** The font supports 300–800.

---

## 7. Spacing & Layout System

- **Base grid:** 8px (Tailwind's default 4 = 16px, so use multiples of 2 units)
- **Section padding:** `py-20 md:py-28`
- **Container:** `max-w-6xl mx-auto px-4 sm:px-6 lg:px-8` (hero uses `max-w-7xl`)
- **Card gap:** `gap-5 md:gap-6` or `gap-6 md:gap-8`
- **Card padding:** `p-6` or `p-8`

---

## 8. Component Patterns

### Border radius
| Element | Class |
|---------|-------|
| Cards | `rounded-2xl` or `rounded-3xl` (larger feature cards) |
| Buttons / pills | `rounded-full` |
| Icon containers | `rounded-xl` or `rounded-2xl` |
| Input fields | `rounded-xl` |
| Small badges/tags | `rounded-full` |

### Shadows — always use warm shadows, never generic `shadow-md`
```
shadow-warm-sm  →  0 2px 12px rgba(15, 110, 86, 0.06)
shadow-warm     →  0 4px 24px rgba(15, 110, 86, 0.08)
shadow-warm-md  →  0 8px 40px rgba(15, 110, 86, 0.12)
shadow-warm-lg  →  0 16px 60px rgba(15, 110, 86, 0.16)
```

### Buttons
```tsx
// Primary (teal filled)
className="px-7 py-3.5 bg-teal text-white font-bold rounded-full hover:bg-teal-dark active:scale-95 transition-all duration-200 shadow-warm hover:shadow-warm-md"

// Secondary (teal outlined)
className="px-7 py-3.5 border-2 border-teal text-teal font-bold rounded-full hover:bg-teal-light active:scale-95 transition-all duration-200"

// Amber filled (used on ForWho business card)
className="px-5 py-2.5 bg-amber text-white font-bold rounded-full hover:bg-amber-700 active:scale-95 transition-all duration-200"
```

### Cards
All cards follow this pattern:
```tsx
// Feature card
className="group bg-white rounded-2xl p-6 border-2 border-transparent hover:border-teal/20 shadow-warm-sm hover:shadow-warm-md hover:-translate-y-1.5 transition-all duration-300"

// Pricing / ForWho card
className="relative bg-white rounded-3xl p-8 shadow-warm border border-gray-100 hover:shadow-warm-md hover:-translate-y-1 transition-all duration-300"
```

### Section tags / badges (the small pill above section titles)
```tsx
<div className="inline-flex items-center gap-2 px-4 py-1.5 rounded-full bg-teal-light border border-teal/20 mb-5">
  <span className="text-sm font-semibold text-teal">Label Text</span>
</div>
```

---

## 9. Scroll Reveal Animations

All sections (except Hero) use IntersectionObserver to trigger `.reveal` elements.

### Standard pattern for every new section:
```tsx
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
```

### CSS classes (defined in `globals.css`):
```
.reveal               → starts hidden (opacity-0, translateY 24px)
.reveal.visible       → animates in (opacity-1, translateY 0, 0.6s ease-out)
.reveal-delay-1       → 0.1s delay
.reveal-delay-2       → 0.2s delay
.reveal-delay-3       → 0.3s delay
.reveal-delay-4       → 0.4s delay
.reveal-delay-5       → 0.5s delay
.reveal-delay-6       → 0.6s delay
```

### Hero section uses Tailwind animation classes instead:
```
animate-fade-in       → opacity 0→1, 0.5s
animate-fade-in-up    → opacity 0→1 + translateY 20px→0, 0.6s
animate-float         → float up/down, 3.5s infinite
animate-float-delayed → same, 1s delay
animate-float-delayed-2 → same, 2s delay
```

---

## 10. Section Structure — Existing Components

Every section follows this exact JSX skeleton:

```tsx
<section id="section-id" ref={sectionRef} className="py-20 md:py-28 bg-[color]">
  <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8">

    {/* Header block */}
    <div className="text-center max-w-2xl mx-auto mb-14 md:mb-16">
      <div className="reveal inline-flex ...">section tag</div>
      <h2 className="reveal reveal-delay-1 ...">Title</h2>
      <p className="reveal reveal-delay-2 ...">Subtitle</p>
    </div>

    {/* Content */}
    ...

  </div>
</section>
```

### Section backgrounds alternate:
```
HeroSection   → bg-cream     (#FAF8F3)
HowItWorks    → bg-white
Features      → bg-cream
ForWho        → bg-white
Pricing       → bg-cream
CTASection    → #0F6E56 (full teal, inline style)
Footer        → #0A1628 (deep navy, inline style)
```

### Section IDs (for anchor links):
```
#cara-kerja   → HowItWorks
#fitur        → Features
#harga        → Pricing
```

---

## 11. Existing Components Reference

| File | Section | Background |
|------|---------|------------|
| `Navbar.tsx` | Sticky nav, blur on scroll, mobile drawer | transparent → white/90 |
| `HeroSection.tsx` | Two-column grid: text left, dashboard card right | cream |
| `HowItWorks.tsx` | 3-step cards with connecting dashed line | white |
| `Features.tsx` | 6-card 3×2 grid | cream |
| `ForWho.tsx` | Guide vs Pemilik Usaha side-by-side cards | white |
| `Pricing.tsx` | Free + Usaha pricing cards | cream |
| `CTASection.tsx` | Full-width teal CTA | teal (#0F6E56) |
| `Footer.tsx` | Dark footer with links + social | navy (#0A1628) |

`app/page.tsx` composes them in this exact order:
```
Navbar → HeroSection → HowItWorks → Features → ForWho → Pricing → CTASection → Footer
```

---

## 12. Responsiveness Rules

- **Mobile-first.** Every component must work on 375px width.
- The hero card mockup is `hidden lg:flex` — it only shows on large screens.
- Grid breakpoints: `grid-cols-1` → `sm:grid-cols-2` → `lg:grid-cols-3`
- Two-column layouts: `grid-cols-1 md:grid-cols-2`
- Hero uses `grid-cols-1 lg:grid-cols-2`
- Stack buttons vertically on mobile: `flex-col sm:flex-row`

---

## 13. What NOT To Do

- **Never use hardcoded hex colors** in Tailwind className strings (e.g. `text-[#0F6E56]`). Use the token (`text-teal`).
- **Never add lorem ipsum** or placeholder English copy. All text must be real Bahasa Indonesia.
- **Never use `<img>`** — always `next/image`.
- **Never use generic gray shadows** (`shadow-md`, `shadow-lg`) — always use `shadow-warm-*`.
- **Never create new font imports** — Plus Jakarta Sans is already loaded globally.
- **Never add a new CSS file** — use Tailwind utilities or add to `globals.css` if truly necessary.
- **Never use CSS modules** (`.module.css`).
- **Never create backend files** during Phase 1. Only `backend/.gitkeep` exists.
- **Never remove the `"use client"` directive** from components that use hooks or event handlers.
- **Never add comments** explaining what code does — only add a comment when the WHY is non-obvious.
- **Never introduce `any` type** in TypeScript.
- **Never use Tailwind `dark:` variants** — this project has no dark mode.

---

## 14. Adding a New Section

When the user asks for a new landing page section, follow this checklist:

1. Create `components/NewSection.tsx` with `"use client"` if it needs hooks
2. Use the section skeleton from Section 10 above
3. Match the background alternation pattern (cream/white/cream...)
4. Add `id="new-section-id"` if it needs a nav anchor
5. Add it to `Navbar.tsx` navLinks array if it needs a nav item
6. Import and add it to `app/page.tsx` in the correct position
7. Run `npx tsc --noEmit` to verify zero TypeScript errors

---

## 15. Running the Project

```bash
cd web/frontend
npm run dev          # http://localhost:3000
npm run build        # production build
npx tsc --noEmit     # type check only
npm run lint         # ESLint
```

The dev server may auto-pick port 3001 if 3000 is busy — check terminal output.

---

## 16. Phase 2 Reminder

The `backend/` folder contains only `.gitkeep`. Backend development (Go microservices) starts in Phase 2. Do not create any Go files, Dockerfiles, or database configs during Phase 1 frontend work unless explicitly requested.

---

*Last updated: 2026-05-10. If you make architectural changes, update this file.*
