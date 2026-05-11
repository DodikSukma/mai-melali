/* ============================================================
   MaiMelali Docs — Shared JavaScript
   Handles: theme, search, AI chat (Gemini), copy, anchors, nav
   ============================================================ */

'use strict';

/* ── Search Index ──────────────────────────────────────────────────── */
const SEARCH_INDEX = [
  // API Endpoints — Auth
  { title: 'POST /api/v1/register', path: 'api/auth.html#register', desc: 'Daftarkan user baru (guide / business_owner)', group: 'Auth Service' },
  { title: 'POST /api/v1/login', path: 'api/auth.html#login', desc: 'Login dan dapatkan access + refresh token', group: 'Auth Service' },
  { title: 'POST /api/v1/logout', path: 'api/auth.html#logout', desc: 'Invalidate refresh token, hapus cookie', group: 'Auth Service' },
  { title: 'POST /api/v1/refresh', path: 'api/auth.html#refresh', desc: 'Perbarui access token menggunakan refresh token', group: 'Auth Service' },
  { title: 'GET /api/v1/me', path: 'api/auth.html#me', desc: 'Ambil profil user yang sedang login', group: 'Auth Service' },
  { title: 'PUT /api/v1/me', path: 'api/auth.html#update-me', desc: 'Update profil user (nama, bio, foto)', group: 'Auth Service' },
  { title: 'POST /api/v1/change-password', path: 'api/auth.html#change-password', desc: 'Ganti password dengan verifikasi password lama', group: 'Auth Service' },
  // API Endpoints — Point
  { title: 'GET /api/v1/points/balance', path: 'api/point.html#balance', desc: 'Total saldo poin guide di semua usaha', group: 'Point Service' },
  { title: 'GET /api/v1/points/balance/:biz_id', path: 'api/point.html#balance-biz', desc: 'Saldo poin guide di satu usaha tertentu', group: 'Point Service' },
  { title: 'POST /api/v1/points/earn', path: 'api/point.html#earn', desc: 'Tambah poin setelah scan QR kunjungan', group: 'Point Service' },
  { title: 'GET /api/v1/points/transactions', path: 'api/point.html#transactions', desc: 'Riwayat semua transaksi poin guide', group: 'Point Service' },
  { title: 'POST /api/v1/points/redeem', path: 'api/point.html#redeem', desc: 'Request penukaran poin jadi reward', group: 'Point Service' },
  { title: 'GET /api/v1/points/redemptions', path: 'api/point.html#redemptions', desc: 'Daftar permintaan redeem milik guide', group: 'Point Service' },
  { title: 'PUT /api/v1/points/redemptions/:id/approve', path: 'api/point.html#approve', desc: 'Business owner setujui permintaan redeem', group: 'Point Service' },
  { title: 'PUT /api/v1/points/redemptions/:id/reject', path: 'api/point.html#reject', desc: 'Business owner tolak permintaan redeem', group: 'Point Service' },
  { title: 'GET /api/v1/points/rules/:biz_id', path: 'api/point.html#rules-get', desc: 'Lihat aturan poin sebuah usaha', group: 'Point Service' },
  { title: 'POST /api/v1/points/rules', path: 'api/point.html#rules-create', desc: 'Buat aturan poin baru untuk usaha', group: 'Point Service' },
  { title: 'PUT /api/v1/points/rules/:id', path: 'api/point.html#rules-update', desc: 'Update aturan poin yang sudah ada', group: 'Point Service' },
  // API Endpoints — Business
  { title: 'POST /api/v1/businesses', path: 'api/business.html#create', desc: 'Buat usaha baru (business_owner)', group: 'Business Service' },
  { title: 'GET /api/v1/businesses', path: 'api/business.html#list', desc: 'Daftar semua usaha yang terdaftar', group: 'Business Service' },
  { title: 'GET /api/v1/businesses/my', path: 'api/business.html#my', desc: 'Daftar usaha milik business_owner yang login', group: 'Business Service' },
  { title: 'GET /api/v1/businesses/:id', path: 'api/business.html#get-one', desc: 'Detail satu usaha berdasarkan ID', group: 'Business Service' },
  { title: 'PUT /api/v1/businesses/:id', path: 'api/business.html#update', desc: 'Update info usaha', group: 'Business Service' },
  { title: 'DELETE /api/v1/businesses/:id', path: 'api/business.html#delete', desc: 'Soft-delete usaha', group: 'Business Service' },
  { title: 'GET /api/v1/businesses/:id/guides', path: 'api/business.html#guides', desc: 'Daftar guide yang terdaftar di usaha ini', group: 'Business Service' },
  { title: 'POST /api/v1/businesses/:id/join', path: 'api/business.html#join', desc: 'Guide mendaftar ke usaha', group: 'Business Service' },
  { title: 'GET /api/v1/offers', path: 'api/business.html#offers-list', desc: 'Daftar penawaran aktif dengan filter kategori', group: 'Business Service' },
  { title: 'POST /api/v1/offers', path: 'api/business.html#offers-create', desc: 'Buat penawaran reward baru', group: 'Business Service' },
  // API Endpoints — Visit
  { title: 'POST /api/v1/qr', path: 'api/visit.html#qr-create', desc: 'Generate QR code baru untuk usaha', group: 'Visit Service' },
  { title: 'GET /api/v1/qr/:business_id', path: 'api/visit.html#qr-list', desc: 'Daftar QR code milik sebuah usaha', group: 'Visit Service' },
  { title: 'PUT /api/v1/qr/:id', path: 'api/visit.html#qr-update', desc: 'Aktifkan/nonaktifkan atau update QR code', group: 'Visit Service' },
  { title: 'DELETE /api/v1/qr/:id', path: 'api/visit.html#qr-delete', desc: 'Hapus QR code', group: 'Visit Service' },
  { title: 'GET /api/v1/qr/scan/:code', path: 'api/visit.html#qr-validate', desc: 'Validasi QR code sebelum scan (cek aktif/kadaluarsa)', group: 'Visit Service' },
  { title: 'POST /api/v1/visits', path: 'api/visit.html#visit-create', desc: 'Catat kunjungan dari hasil scan QR', group: 'Visit Service' },
  { title: 'GET /api/v1/visits/guide', path: 'api/visit.html#visit-guide', desc: 'Statistik kunjungan guide yang sedang login', group: 'Visit Service' },
  { title: 'GET /api/v1/visits/business/:id', path: 'api/visit.html#visit-biz', desc: 'Statistik kunjungan sebuah usaha', group: 'Visit Service' },
  // Frontend pages
  { title: 'Landing Page', path: 'frontend/pages.html#landing', desc: 'app/page.tsx — halaman utama publik', group: 'Frontend Pages' },
  { title: 'Dashboard Guide', path: 'frontend/pages.html#dash-guide', desc: 'app/dashboard/guide/page.tsx — overview poin & kunjungan', group: 'Frontend Pages' },
  { title: 'Scan QR', path: 'frontend/pages.html#scan', desc: 'app/dashboard/guide/scan/page.tsx — BarcodeDetector API', group: 'Frontend Pages' },
  { title: 'Penawaran Guide', path: 'frontend/pages.html#offers-guide', desc: 'app/dashboard/guide/offers/page.tsx — browse & join usaha', group: 'Frontend Pages' },
  { title: 'Dashboard Business', path: 'frontend/pages.html#dash-biz', desc: 'app/dashboard/business/page.tsx — kelola usaha & guide', group: 'Frontend Pages' },
  { title: 'Daftar Usaha (Multi-step)', path: 'frontend/pages.html#create-biz', desc: 'app/dashboard/business/create/page.tsx — form 4 langkah', group: 'Frontend Pages' },
  // Components
  { title: 'Navbar Component', path: 'frontend/components.html#navbar', desc: 'components/Navbar.tsx — sticky nav dengan mobile drawer', group: 'Components' },
  { title: 'HeroSection Component', path: 'frontend/components.html#hero', desc: 'components/HeroSection.tsx — two-column hero', group: 'Components' },
  { title: 'Pricing Component', path: 'frontend/components.html#pricing', desc: 'components/Pricing.tsx — Free & Usaha tier cards', group: 'Components' },
  // Database tables
  { title: 'Tabel users', path: 'database/schema.html#users', desc: 'Auth Service — data user, roles, credentials', group: 'Database' },
  { title: 'Tabel point_transactions', path: 'database/schema.html#point-transactions', desc: 'Point Service — riwayat earn/redeem poin', group: 'Database' },
  { title: 'Tabel businesses', path: 'database/schema.html#businesses', desc: 'Business Service — data usaha pariwisata', group: 'Database' },
  { title: 'Tabel visits', path: 'database/schema.html#visits', desc: 'Visit Service — rekap kunjungan dari scan QR', group: 'Database' },
  { title: 'Tabel qr_codes', path: 'database/schema.html#qr-codes', desc: 'Visit Service — QR code aktif per usaha', group: 'Database' },
  // Flows
  { title: 'Alur Guide End-to-End', path: 'flow/guide.html', desc: 'Dari daftar → scan QR → terima poin → redeem reward', group: 'User Flows' },
  { title: 'Alur Pemilik Usaha', path: 'flow/business.html', desc: 'Dari daftar → buat usaha → monitor → approve redeem', group: 'User Flows' },
];

/* ── Shared Navigation Tree ─────────────────────────────────────────── */
/* NAV_TREE uses {ROOT} as a placeholder prefix, replaced at runtime */
const NAV_TREE = `
<div class="nav-section">
  <div class="nav-section-title">Mulai</div>
  <a href="{ROOT}index.html" class="nav-item" data-path="index.html">
    <span class="nav-icon">🏠</span> Beranda
  </a>
</div>
<div class="nav-divider"></div>
<div class="nav-section">
  <div class="nav-section-title">API Reference</div>
  <a href="{ROOT}api/auth.html" class="nav-item" data-path="api/auth.html">
    <span class="nav-icon">🔐</span> Auth Service
  </a>
  <a class="nav-sub-item" href="{ROOT}api/auth.html#endpoints">Endpoints</a>
  <a href="{ROOT}api/point.html" class="nav-item" data-path="api/point.html">
    <span class="nav-icon">⭐</span> Point Service
  </a>
  <a class="nav-sub-item" href="{ROOT}api/point.html#endpoints">Endpoints</a>
  <a href="{ROOT}api/business.html" class="nav-item" data-path="api/business.html">
    <span class="nav-icon">🏪</span> Business Service
  </a>
  <a class="nav-sub-item" href="{ROOT}api/business.html#endpoints">Endpoints</a>
  <a href="{ROOT}api/visit.html" class="nav-item" data-path="api/visit.html">
    <span class="nav-icon">📱</span> Visit Service
  </a>
  <a class="nav-sub-item" href="{ROOT}api/visit.html#endpoints">Endpoints</a>
</div>
<div class="nav-divider"></div>
<div class="nav-section">
  <div class="nav-section-title">Frontend</div>
  <a href="{ROOT}frontend/overview.html" class="nav-item" data-path="frontend/overview.html">
    <span class="nav-icon">⚛️</span> Overview
  </a>
  <a href="{ROOT}frontend/components.html" class="nav-item" data-path="frontend/components.html">
    <span class="nav-icon">🧩</span> Components
  </a>
  <a href="{ROOT}frontend/pages.html" class="nav-item" data-path="frontend/pages.html">
    <span class="nav-icon">📄</span> Pages & Routes
  </a>
</div>
<div class="nav-divider"></div>
<div class="nav-section">
  <div class="nav-section-title">User Flows</div>
  <a href="{ROOT}flow/guide.html" class="nav-item" data-path="flow/guide.html">
    <span class="nav-icon">🧭</span> Alur Guide
  </a>
  <a href="{ROOT}flow/business.html" class="nav-item" data-path="flow/business.html">
    <span class="nav-icon">🏨</span> Alur Pemilik Usaha
  </a>
</div>
<div class="nav-divider"></div>
<div class="nav-section">
  <div class="nav-section-title">Database</div>
  <a href="{ROOT}database/schema.html" class="nav-item" data-path="database/schema.html">
    <span class="nav-icon">🗄️</span> Schema & ERD
  </a>
</div>
`;

/* ── AI System Prompt ───────────────────────────────────────────────── */
const SYSTEM_PROMPT = `Kamu adalah MaiMelali Docs Assistant — seorang ahli pada codebase MaiMelali.

MaiMelali adalah platform loyalty point untuk ekosistem pariwisata Bali. Tech stack:
- Backend: Go (Gin framework), 4 microservices:
  * Auth Service    :8001 — JWT auth, users, roles (guide / business_owner)
  * Point Service   :8002 — poin, transaksi, redemption
  * Business Service:8003 — usaha, reward, offers, guide-business links
  * Visit Service   :8004 — QR codes, kunjungan, statistik
- Frontend: Next.js 14 App Router, TypeScript, Tailwind CSS, port 3000
- Database: PostgreSQL (database: maimelali_dev), 13 tabel
- Auth: JWT access token (15 menit) + refresh token (7 hari), disimpan di HttpOnly cookie
- Arsitektur: Clean Architecture — Handler → Service → Repository

Struktur folder backend (setiap service sama):
  cmd/main.go, internal/handler/, internal/service/, internal/repository/, internal/utils/, migrations/, tests/

Struktur frontend:
  app/ (Next.js App Router), components/, lib/api.ts (axios instances), lib/auth.ts

Database tables:
  Auth: users, roles, user_roles, refresh_tokens
  Point: point_rules, point_transactions, redemptions
  Business: businesses, guide_business_links, rewards, offers
  Visit: qr_codes, visits

Kamu membantu developer memahami:
- Cara menggunakan API endpoints
- Dimana menemukan dan mengedit kode spesifik
- Bagaimana database schema bekerja
- Bagaimana alur pengguna (guide dan business owner) bekerja
- Cara menambah fitur baru
- Cara men-debug masalah umum

Selalu jawab dalam Bahasa Indonesia kecuali diminta lain.
Jawaban singkat, spesifik, dan cantumkan path file aktual bila relevan.
Format jawaban dengan markdown — gunakan code block untuk kode, bullet point untuk langkah-langkah.`;

/* ── Init ──────────────────────────────────────────────────────────── */
document.addEventListener('DOMContentLoaded', () => {
  initTheme();
  renderNavigation();
  highlightActiveNav();
  buildRightSidebar();
  initCopyButtons();
  initSearch();
  initCollapsibles();
  initChatWidget();
  initKeyboardShortcuts();
});

/* ── Theme ─────────────────────────────────────────────────────────── */
function initTheme() {
  const saved = localStorage.getItem('mm-theme') || 'dark';
  applyTheme(saved);

  const btn = document.getElementById('themeToggle');
  if (!btn) return;
  btn.addEventListener('click', () => {
    const cur = document.body.classList.contains('theme-light') ? 'light' : 'dark';
    applyTheme(cur === 'light' ? 'dark' : 'light');
  });
}

function applyTheme(theme) {
  document.body.classList.remove('theme-dark', 'theme-light');
  document.body.classList.add(`theme-${theme}`);
  localStorage.setItem('mm-theme', theme);
  const btn = document.getElementById('themeToggle');
  if (btn) btn.textContent = theme === 'dark' ? '☀️' : '🌙';
}

/* ── Navigation ────────────────────────────────────────────────────── */
function renderNavigation() {
  const container = document.getElementById('sidebarNav');
  if (!container) return;

  // Determine depth: 0 for docs/index.html, 1 for docs/api/*, etc.
  const depth = getCurrentDepth();
  // Build the correct relative prefix to reach docs/ root
  const prefix = depth === 0 ? '' : '../'.repeat(depth);
  // Replace all {ROOT} placeholders with the correct prefix
  const html = NAV_TREE.replace(/\{ROOT\}/g, prefix);

  container.innerHTML = html;

  // Mobile sidebar toggle
  const toggle = document.getElementById('sidebarToggle');
  const sidebar = document.getElementById('sidebar');
  if (toggle && sidebar) {
    toggle.addEventListener('click', () => sidebar.classList.toggle('open'));
    document.addEventListener('click', e => {
      if (!sidebar.contains(e.target) && !toggle.contains(e.target)) {
        sidebar.classList.remove('open');
      }
    });
  }
}

function getCurrentDepth() {
  // Determine how many directory levels deep we are from docs/
  // docs/index.html          → depth 0
  // docs/api/auth.html        → depth 1
  // docs/frontend/pages.html  → depth 1
  const path = window.location.pathname;
  const parts = path.split('/').filter(Boolean);
  const docsIdx = parts.lastIndexOf('docs');
  if (docsIdx === -1) return 0;
  // Subtract 1 for the filename itself, only count intermediate directories
  const depth = parts.length - docsIdx - 2;
  return Math.max(0, depth);
}

function highlightActiveNav() {
  const currentPath = window.location.pathname;
  const filename = currentPath.split('/').pop() || 'index.html';
  const dirName = currentPath.split('/').slice(-2)[0];
  const pagePath = (dirName === 'docs' || !dirName)
    ? filename
    : `${dirName}/${filename}`;

  document.querySelectorAll('.nav-item[data-path]').forEach(el => {
    if (el.dataset.path === pagePath) {
      el.classList.add('active');
    }
  });
}

/* ── Right Sidebar (On this page) ───────────────────────────────────── */
function buildRightSidebar() {
  const container = document.getElementById('rightSidebarNav');
  if (!container) return;

  const headings = document.querySelectorAll('.content-inner h2[id], .content-inner h3[id]');
  if (headings.length === 0) return;

  const links = [];
  headings.forEach(h => {
    const link = document.createElement('a');
    link.href = `#${h.id}`;
    link.className = `toc-link${h.tagName === 'H3' ? ' toc-h3' : ''}`;
    link.textContent = h.textContent.replace(/^#\s*/, '');
    container.appendChild(link);
    links.push({ el: h, link });
  });

  // Intersection observer for active state
  const obs = new IntersectionObserver(entries => {
    entries.forEach(entry => {
      const found = links.find(l => l.el === entry.target);
      if (found) found.link.classList.toggle('active', entry.isIntersecting);
    });
  }, { rootMargin: '-56px 0px -60% 0px' });

  headings.forEach(h => obs.observe(h));
}

/* ── Copy Code Buttons ──────────────────────────────────────────────── */
function initCopyButtons() {
  document.querySelectorAll('.code-block').forEach(block => {
    const header = block.querySelector('.code-block-header');
    if (!header) return;
    if (header.querySelector('.copy-btn')) return;

    const btn = document.createElement('button');
    btn.className = 'copy-btn';
    btn.innerHTML = '📋 Copy';
    header.appendChild(btn);

    btn.addEventListener('click', () => {
      const code = block.querySelector('code');
      if (!code) return;
      navigator.clipboard.writeText(code.innerText).then(() => {
        btn.innerHTML = '✓ Copied';
        btn.classList.add('copied');
        setTimeout(() => {
          btn.innerHTML = '📋 Copy';
          btn.classList.remove('copied');
        }, 2000);
      });
    });
  });
}

/* ── Collapsible Sections ──────────────────────────────────────────── */
function initCollapsibles() {
  document.querySelectorAll('.collapsible-toggle').forEach(btn => {
    const targetId = btn.dataset.target;
    const target = targetId ? document.getElementById(targetId) : btn.nextElementSibling;
    if (!target) return;

    btn.addEventListener('click', () => {
      const open = target.classList.toggle('open');
      btn.classList.toggle('open', open);
      const arrow = btn.querySelector('.toggle-arrow');
      if (arrow) arrow.textContent = open ? '▾' : '▸';
    });
  });
}

/* ── Search ─────────────────────────────────────────────────────────── */
let searchOpen = false;
let searchHighlighted = -1;

function initSearch() {
  const triggerBtns = document.querySelectorAll('.search-trigger, #searchTrigger');
  const overlay = document.getElementById('searchOverlay');
  const input = document.getElementById('searchInput');
  const results = document.getElementById('searchResults');

  if (!overlay) return;

  triggerBtns.forEach(btn => btn.addEventListener('click', openSearch));

  overlay.addEventListener('click', e => {
    if (e.target === overlay) closeSearch();
  });

  if (input) {
    input.addEventListener('input', () => {
      searchHighlighted = -1;
      renderSearchResults(input.value.trim(), results);
    });

    input.addEventListener('keydown', e => {
      const items = overlay.querySelectorAll('.search-result-item');
      if (e.key === 'ArrowDown') {
        e.preventDefault();
        searchHighlighted = Math.min(searchHighlighted + 1, items.length - 1);
        updateSearchHighlight(items);
      } else if (e.key === 'ArrowUp') {
        e.preventDefault();
        searchHighlighted = Math.max(searchHighlighted - 1, -1);
        updateSearchHighlight(items);
      } else if (e.key === 'Enter' && searchHighlighted >= 0) {
        items[searchHighlighted]?.click();
      } else if (e.key === 'Escape') {
        closeSearch();
      }
    });
  }
}

function openSearch() {
  const overlay = document.getElementById('searchOverlay');
  const input = document.getElementById('searchInput');
  if (!overlay) return;
  overlay.classList.add('open');
  searchOpen = true;
  setTimeout(() => input?.focus(), 50);
  renderSearchResults('', document.getElementById('searchResults'));
}

function closeSearch() {
  const overlay = document.getElementById('searchOverlay');
  if (!overlay) return;
  overlay.classList.remove('open');
  searchOpen = false;
  searchHighlighted = -1;
  const input = document.getElementById('searchInput');
  if (input) input.value = '';
}

function renderSearchResults(query, container) {
  if (!container) return;

  if (!query) {
    // Show recent/suggested
    container.innerHTML = `
      <div class="search-group-title">Halaman Utama</div>
      ${SEARCH_INDEX.slice(0, 6).map(item => resultHTML(item)).join('')}
    `;
    attachResultListeners(container);
    return;
  }

  const q = query.toLowerCase();
  const matches = SEARCH_INDEX.filter(item =>
    item.title.toLowerCase().includes(q) ||
    item.desc.toLowerCase().includes(q) ||
    item.group.toLowerCase().includes(q)
  );

  if (matches.length === 0) {
    container.innerHTML = `<div class="search-empty">Tidak ada hasil untuk "<strong>${escapeHtml(query)}</strong>"</div>`;
    return;
  }

  // Group by category
  const groups = {};
  matches.forEach(item => {
    if (!groups[item.group]) groups[item.group] = [];
    groups[item.group].push(item);
  });

  let html = '';
  Object.entries(groups).forEach(([group, items]) => {
    html += `<div class="search-group-title">${escapeHtml(group)}</div>`;
    html += items.slice(0, 5).map(item => resultHTML(item, query)).join('');
  });

  container.innerHTML = html;
  attachResultListeners(container);
}

function resultHTML(item, query = '') {
  const depth = getCurrentDepth();
  const prefix = depth === 0 ? '' : '../'.repeat(depth);
  const href = prefix + item.path;
  const titleHighlighted = query ? highlightMatch(escapeHtml(item.title), query) : escapeHtml(item.title);
  const descHighlighted = query ? highlightMatch(escapeHtml(item.desc), query) : escapeHtml(item.desc);

  return `<a href="${href}" class="search-result-item">
    <span class="search-result-title">${titleHighlighted}</span>
    <span class="search-result-path">${escapeHtml(item.path.split('#')[0])}</span>
    <span class="search-result-desc">${descHighlighted}</span>
  </a>`;
}

function attachResultListeners(container) {
  container.querySelectorAll('.search-result-item').forEach(item => {
    item.addEventListener('click', () => closeSearch());
  });
}

function updateSearchHighlight(items) {
  items.forEach((item, idx) => {
    item.classList.toggle('highlighted', idx === searchHighlighted);
    if (idx === searchHighlighted) item.scrollIntoView({ block: 'nearest' });
  });
}

function highlightMatch(str, query) {
  const re = new RegExp(`(${escapeRegex(query)})`, 'gi');
  return str.replace(re, '<mark>$1</mark>');
}

function escapeRegex(s) {
  return s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function escapeHtml(str) {
  return str.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
}

/* ── AI Chat Widget ─────────────────────────────────────────────────── */
let chatHistory = [];
let chatOpen = false;
let chatWaiting = false;
const MAX_HISTORY = 10;

function initChatWidget() {
  const fab = document.getElementById('chatFab');
  const panel = document.getElementById('chatPanel');
  const input = document.getElementById('chatInput');
  const sendBtn = document.getElementById('chatSend');
  const clearBtn = document.getElementById('chatClear');
  const closeBtn = document.getElementById('chatClose');

  if (!fab) return;

  fab.addEventListener('click', toggleChat);
  if (closeBtn) closeBtn.addEventListener('click', () => closeChat());
  if (clearBtn) clearBtn.addEventListener('click', clearChat);
  if (sendBtn) sendBtn.addEventListener('click', sendMessage);

  if (input) {
    input.addEventListener('keydown', e => {
      if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); sendMessage(); }
    });
  }

  // Quick action buttons
  document.querySelectorAll('.quick-action-btn').forEach(btn => {
    btn.addEventListener('click', () => {
      if (input) input.value = btn.textContent.trim();
      sendMessage();
    });
  });

  // API key setup
  const saveKeyBtn = document.getElementById('saveApiKey');
  if (saveKeyBtn) {
    saveKeyBtn.addEventListener('click', () => {
      const keyInput = document.getElementById('apiKeyInput');
      if (keyInput && keyInput.value.trim()) {
        localStorage.setItem('mm-gemini-key', keyInput.value.trim());
        renderChatInterface();
      }
    });
  }
}

function toggleChat() {
  chatOpen ? closeChat() : openChat();
}

function openChat() {
  chatOpen = true;
  document.getElementById('chatPanel')?.classList.add('open');
  document.getElementById('chatFab')?.classList.add('open');
  renderChatInterface();
}

function closeChat() {
  chatOpen = false;
  document.getElementById('chatPanel')?.classList.remove('open');
  document.getElementById('chatFab')?.classList.remove('open');
}

function getApiKey() {
  // Check localStorage first, fallback to embedded OpenRouter key
  return localStorage.getItem('mm-openrouter-key') || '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';
}

function renderChatInterface() {
  const apiKey = getApiKey();
  const panel = document.getElementById('chatPanel');
  if (!panel) return;

  const keyPrompt = panel.querySelector('.chat-api-key-prompt');
  const mainUi = panel.querySelector('.chat-main-ui');

  // Always show main UI since we have an embedded key
  if (keyPrompt) keyPrompt.style.display = 'none';
  if (mainUi) mainUi.style.display = 'flex';
  setTimeout(() => document.getElementById('chatInput')?.focus(), 50);
}

async function sendMessage() {
  const input = document.getElementById('chatInput');
  const text = input?.value.trim();
  if (!text || chatWaiting) return;

  const apiKey = getApiKey();
  if (!apiKey) { openChat(); return; }

  input.value = '';
  chatWaiting = true;

  const pageCtx = document.querySelector('meta[name="page-context"]')?.content || 'MaiMelali Docs';
  appendChatMessage('user', text);
  showTypingIndicator();

  // Store in OpenAI-compatible format for chatHistory
  chatHistory.push({ role: 'user', content: text });
  if (chatHistory.length > MAX_HISTORY) chatHistory = chatHistory.slice(-MAX_HISTORY);

  // Build messages array with system prompt + history
  const messages = [
    { role: 'system', content: SYSTEM_PROMPT + `\n\nKamu sedang membantu dari halaman: ${pageCtx}` },
    ...chatHistory
  ];

  // Free models to try in order — fallback if one is rate-limited
  const FREE_MODELS = [
    'meta-llama/llama-3.3-70b-instruct:free',
    'minimax/minimax-m2.5:free',
    'google/gemma-4-31b-it:free',
    'qwen/qwen3-coder:free',
    'nousresearch/hermes-3-llama-3.1-405b:free'
  ];

  for (let attempt = 0; attempt < FREE_MODELS.length; attempt++) {
    const model = FREE_MODELS[attempt];

    const payload = {
      model: model,
      messages: messages,
      temperature: 0.7,
      max_tokens: 1024
    };

    try {
      const resp = await fetch('https://openrouter.ai/api/v1/chat/completions', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${apiKey}`,
          'HTTP-Referer': window.location.href,
          'X-Title': 'MaiMelali Docs'
        },
        body: JSON.stringify(payload)
      });

      // Handle rate limit (429) — try next model
      if (resp.status === 429 && attempt < FREE_MODELS.length - 1) {
        updateTypingText(`⏳ ${model.split('/')[1].split(':')[0]} sibuk, mencoba model lain...`);
        await new Promise(r => setTimeout(r, 1000));
        continue;
      }

      removeTypingIndicator();

      if (!resp.ok) {
        const err = await resp.json().catch(() => ({}));
        const msg = err?.error?.message || `HTTP ${resp.status}`;
        if (resp.status === 401) {
          appendChatMessage('assistant', '⚠️ API key tidak valid atau sudah expired.');
        } else if (resp.status === 429) {
          appendChatMessage('assistant',
            '⏳ **Semua model sedang sibuk** — tunggu sekitar **30–60 detik** lalu coba lagi. 😊',
            true
          );
        } else {
          appendChatMessage('assistant', `⚠️ Error: ${msg}`);
        }
        break;
      }

      const data = await resp.json();
      const reply = data?.choices?.[0]?.message?.content || '(tidak ada respons)';
      chatHistory.push({ role: 'assistant', content: reply });
      appendChatMessage('assistant', reply, true);
      break;

    } catch (e) {
      removeTypingIndicator();
      appendChatMessage('assistant', `⚠️ Gagal menghubungi API: ${e.message}`);
      break;
    }
  }

  chatWaiting = false;
}

function updateTypingText(text) {
  const typing = document.getElementById('chatTyping');
  if (!typing) return;
  typing.innerHTML = `<div class="chat-bubble" style="font-size:12px;color:var(--text-muted);padding:8px 12px;">${text}</div>`;
}

function appendChatMessage(role, text, useMarkdown = false) {
  const container = document.getElementById('chatMessages');
  if (!container) return;

  const div = document.createElement('div');
  div.className = `chat-message ${role} fade-in`;

  const bubble = document.createElement('div');
  bubble.className = 'chat-bubble';

  if (useMarkdown && typeof marked !== 'undefined') {
    bubble.innerHTML = marked.parse(text);
    // Apply highlight.js to code blocks in response
    bubble.querySelectorAll('pre code').forEach(block => {
      if (typeof hljs !== 'undefined') hljs.highlightElement(block);
    });
  } else {
    bubble.textContent = text;
  }

  div.appendChild(bubble);
  container.appendChild(div);
  container.scrollTop = container.scrollHeight;
}

function showTypingIndicator() {
  const container = document.getElementById('chatMessages');
  if (!container) return;
  const div = document.createElement('div');
  div.id = 'chatTyping';
  div.className = 'chat-message assistant fade-in';
  div.innerHTML = `<div class="chat-typing">
    <div class="typing-dot"></div>
    <div class="typing-dot"></div>
    <div class="typing-dot"></div>
  </div>`;
  container.appendChild(div);
  container.scrollTop = container.scrollHeight;
}

function removeTypingIndicator() {
  document.getElementById('chatTyping')?.remove();
}

function clearChat() {
  chatHistory = [];
  const container = document.getElementById('chatMessages');
  if (container) container.innerHTML = '';
  appendChatMessage('assistant', 'Halo! Saya MaiMelali Docs Assistant. Tanya apapun tentang API, frontend, database, atau cara menggunakan MaiMelali. 😊');
}

/* ── Keyboard Shortcuts ──────────────────────────────────────────────── */
function initKeyboardShortcuts() {
  document.addEventListener('keydown', e => {
    // Cmd/Ctrl+K → search
    if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
      e.preventDefault();
      searchOpen ? closeSearch() : openSearch();
    }
    // Cmd/Ctrl+/ → toggle chat
    if ((e.metaKey || e.ctrlKey) && e.key === '/') {
      e.preventDefault();
      toggleChat();
    }
    // Escape → close overlays
    if (e.key === 'Escape') {
      if (searchOpen) closeSearch();
      else if (chatOpen) closeChat();
    }
  });
}

/* ── highlight.js init ──────────────────────────────────────────────── */
document.addEventListener('DOMContentLoaded', () => {
  if (typeof hljs !== 'undefined') {
    hljs.configure({ ignoreUnescapedHTML: true });
    document.querySelectorAll('pre code').forEach(el => hljs.highlightElement(el));
  }
});
