# MaiMelali

> **"Ayo Jalan-Jalan, Dapat Reward"**

MaiMelali (from Balinese: *Mai* = come/let's, *Melali* = travel/explore) is a loyalty point platform built for Bali's tourism ecosystem. It connects local guides with tourism business owners — enabling guides to earn real rewards every time they bring guests to a registered venue, and giving business owners a transparent, data-driven way to retain their best-performing guide partners.

---

## Documentation

| File | Description |
|------|-------------|
| [maimelali.md](./maimelali.md) | Product vision, features, user roles, and roadmap |
| [frontend.md](./frontend.md) | Frontend architecture, components, and deployment |
| [backend.md](./backend.md) | Backend microservices design and deployment (Phase 2) |

---

## Tech Stack

| Layer | Technology |
|-------|-----------|
| **Frontend** | Next.js 14, TypeScript, Tailwind CSS, Lucide React |
| **Backend** | Go (Golang), Gin/Fiber, Microservices |
| **Database** | PostgreSQL (local), Azure SQL (production) |
| **Auth** | JWT + Azure AD SSO |
| **Cloud** | Azure Static Web Apps (frontend), Azure Container Apps (backend) |
| **Font** | Plus Jakarta Sans (Google Fonts) |

---

## Project Structure

```
web/
├── frontend/                   ← Next.js landing page & web app
│   ├── app/
│   │   ├── layout.tsx          ← Root layout with font & metadata
│   │   ├── page.tsx            ← Landing page composition
│   │   └── globals.css         ← Global styles & CSS variables
│   ├── components/
│   │   ├── Navbar.tsx
│   │   ├── HeroSection.tsx
│   │   ├── HowItWorks.tsx
│   │   ├── Features.tsx
│   │   ├── ForWho.tsx
│   │   ├── Pricing.tsx
│   │   ├── CTASection.tsx
│   │   └── Footer.tsx
│   ├── public/
│   ├── tailwind.config.ts
│   ├── next.config.ts
│   ├── tsconfig.json
│   └── package.json
├── backend/                    ← Go microservices (Phase 2)
│   └── .gitkeep
├── README.md
├── maimelali.md
├── frontend.md
└── backend.md
```

---

## Getting Started

### Prerequisites

- Node.js >= 18.x
- npm >= 9.x
- Git

### Clone & Setup

```bash
# Clone the repository
git clone https://github.com/your-org/maimelali.git
cd maimelali/web

# Navigate into the frontend
cd frontend

# Install dependencies
npm install

# Copy environment variables
cp .env.example .env.local

# Start the development server
npm run dev
```

Open [http://localhost:3000](http://localhost:3000) in your browser.

---

## Team

| Name | Role |
|------|------|
| Indri Regita | Product & Project Lead |
| Bli Dodik | Tech Lead |

---

## Domain

- **Web:** [maimelali.com](https://maimelali.com)
- **Mobile App:** MyMelali *(coming Phase 2)*

---

## License

MIT © 2026 MaiMelali. Dibuat dengan ❤️ di Bali.
