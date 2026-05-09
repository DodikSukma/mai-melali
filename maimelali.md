# MaiMelali — Product Documentation

> Platform loyalty point untuk ekosistem pariwisata Bali

---

## Product Vision & Mission

**Vision:**
Menjadi platform loyalty point #1 di Bali yang menghubungkan seluruh ekosistem pariwisata — dari guide lokal, pemilik usaha, hingga wisatawan.

**Mission:**
Memberdayakan guide lokal Bali dengan sistem reward yang transparan dan menguntungkan, sekaligus membantu pemilik usaha pariwisata membangun loyalitas guide melalui data yang nyata.

---

## Problem Statement

### Pain Points — Guide Pariwisata

- Guide membawa tamu ke usaha tertentu berulang kali, namun tidak mendapat insentif formal
- Tidak ada sistem pencatatan kunjungan yang akurat dan bisa diverifikasi
- Komisi sering tidak transparan atau dibayar tidak konsisten
- Tidak ada rekap riwayat kunjungan yang bisa dijadikan portofolio
- Sulit terhubung secara resmi dengan banyak usaha pariwisata sekaligus

### Pain Points — Pemilik Usaha Pariwisata

- Tidak ada cara terstruktur untuk memberi reward kepada guide yang produktif
- Sulit mengidentifikasi guide mana yang paling banyak membawa tamu
- Tidak ada data historis kunjungan yang akurat dari masing-masing guide
- Program referral dan komisi dikelola manual — rawan kesalahan dan tidak scalable
- Tidak bisa memantau performa guide secara real-time

---

## Solution Overview

MaiMelali menyediakan infrastruktur digital berbasis loyalty point yang:

1. **Mencatat setiap kunjungan** guide ke usaha pariwisata secara real-time via QR code
2. **Mengakumulasi poin** otomatis setiap kali guide membawa tamu
3. **Memungkinkan redemption** poin menjadi reward nyata (voucher, komisi, hadiah)
4. **Menyediakan analytics** lengkap untuk pemilik usaha
5. **Memberikan transparansi penuh** kepada guide tentang saldo dan riwayat poin

---

## User Roles

### 1. Guide (Gratis)
Pemandu wisata lokal Bali yang aktif membawa tamu ke berbagai usaha pariwisata.

**Capabilities:**
- Daftar akun gratis, verifikasi identitas
- Terhubung ke banyak usaha sekaligus
- Scan QR code saat membawa tamu
- Pantau saldo poin real-time
- Lihat riwayat kunjungan lengkap
- Tukar poin dengan reward yang tersedia
- Terima notifikasi poin masuk dan reward baru

### 2. Business Owner / Pemilik Usaha (Berbayar)
Pemilik atau pengelola usaha pariwisata di Bali (restoran, spa, gallery, aktivitas, dll).

**Capabilities:**
- Daftar akun bisnis, verifikasi usaha
- Buat QR code unik per venue/event
- Set aturan pemberian poin (nilai poin, threshold kunjungan, dll)
- Kelola daftar reward yang tersedia
- Pantau guide yang terhubung
- Approve atau reject redemption
- Akses analytics dashboard (guide terbaik, tren kunjungan, dll)
- Terima notifikasi setiap kunjungan baru

### 3. Admin (Internal)
Tim internal MaiMelali untuk moderasi dan operasional platform.

**Capabilities:**
- Verifikasi akun guide dan usaha
- Moderasi reward dan dispute
- Pantau seluruh aktivitas platform
- Manajemen konten dan notifikasi broadcast
- Akses full analytics platform-wide

---

## Core Features

| Feature | Deskripsi |
|---------|-----------|
| QR Code Visit Tracking | Setiap usaha punya QR code unik. Guide scan saat tiba bersama tamu untuk mencatat kunjungan. |
| Real-time Point Balance | Saldo poin guide diperbarui otomatis segera setelah kunjungan terverifikasi. |
| Flexible Reward Rules | Pemilik usaha bebas mengatur nilai poin per kunjungan, minimum tamu, hari/jam tertentu, dll. |
| Multi-Business Support | Satu akun guide bisa terhubung dan kumpulkan poin dari puluhan usaha berbeda. |
| Instant Notifications | Push notification (web & mobile) untuk setiap event penting: poin masuk, reward baru, redemption. |
| Analytics Dashboard | Pemilik usaha lihat performa per guide, heatmap kunjungan, trend bulanan, dan data redemption. |
| Reward Redemption | Guide pilih reward dari catalog usaha dan submit redemption. Usaha approve → reward dikirim. |
| Guide Leaderboard | Opsional: pemilik usaha bisa tampilkan leaderboard guide untuk gamifikasi. |

---

## System Flow

Berikut adalah alur kerja sistem loyalty point MaiMelali dari awal sampai akhir:

```
1. REGISTRASI
   ├── Guide daftar akun gratis (nama, foto, no. HP, verifikasi)
   └── Pemilik usaha daftar akun bisnis (nama usaha, alamat, jenis usaha, bayar langganan)

2. SETUP (Pemilik Usaha)
   ├── Buat profil usaha lengkap
   ├── Generate QR code unik untuk venue
   └── Set aturan poin: berapa poin per kunjungan, threshold minimum, dll

3. KONEKSI
   └── Guide request bergabung ke usaha → Pemilik usaha approve

4. KUNJUNGAN (Visit Event)
   ├── Guide tiba di usaha bersama tamu
   ├── Guide buka aplikasi MaiMelali, pilih usaha
   ├── Scan QR code usaha
   └── Sistem catat: timestamp, guide ID, usaha ID, jumlah tamu (opsional)

5. POINT ACCUMULATION
   ├── Sistem validasi kunjungan (anti-fraud: minimum interval antar scan)
   ├── Poin dihitung berdasarkan aturan usaha
   └── Saldo poin guide diperbarui otomatis + notifikasi terkirim

6. REWARD REDEMPTION
   ├── Guide lihat catalog reward dari usaha
   ├── Guide submit redemption request (pilih reward, jumlah poin)
   ├── Pemilik usaha terima notifikasi dan approve/reject
   └── Jika approve: poin dipotong, reward dikirimkan ke guide

7. ANALYTICS (Pemilik Usaha)
   └── Dashboard menampilkan: top guides, total kunjungan, redemption history, trend
```

---

## Business Model

### Pricing

| Plan | Target | Harga | Keterangan |
|------|--------|-------|------------|
| **Gratis** | Guide | Rp 0 / selamanya | Semua fitur guide, tidak ada biaya tersembunyi |
| **Usaha** | Pemilik Usaha | Rp 200.000 / bulan | Termasuk QR, analytics, kelola guide & reward |

**Promo Launch:** 3 bulan pertama gratis untuk pemilik usaha yang daftar di periode early access.

### Revenue Streams
1. Subscription bulanan dari pemilik usaha
2. (Future) Premium plan dengan fitur advanced analytics
3. (Future) Marketplace komisi untuk reward dari partner

---

## Roadmap

### Phase 1 — Web MVP (Current)
- [x] Landing page (maimelali.com)
- [ ] Autentikasi guide & pemilik usaha
- [ ] QR code generation & scanning (web)
- [ ] Point engine (kalkulasi & akumulasi)
- [ ] Dashboard guide (saldo, riwayat)
- [ ] Dashboard pemilik usaha (kelola reward, analytics dasar)
- [ ] Sistem notifikasi (email + web push)
- [ ] Subscription billing (Midtrans/Xendit)

### Phase 2 — Mobile App
- [ ] MyMelali mobile app (iOS + Android)
- [ ] Push notification native
- [ ] QR scanner native via kamera HP
- [ ] Offline mode untuk area dengan sinyal lemah
- [ ] Guide leaderboard & gamifikasi
- [ ] Advanced analytics untuk pemilik usaha
- [ ] Multi-language (ID, EN, JP, ZH)

---

## Domain & Branding

- **Web App:** [maimelali.com](https://maimelali.com)
- **Mobile App:** MyMelali
- **Instagram:** [@maimelali](https://instagram.com/maimelali)
- **Brand Colors:** Teal `#0F6E56`, Amber `#BA7517`, Cream `#FAF8F3`
- **Font:** Plus Jakarta Sans
