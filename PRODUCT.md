# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

- **Primary**: Umat paroki umum (mobile-first) — memeriksa jadwal Misa dan kegiatan paroki, mendaftar kehadiran (RSVP), serta mengecek dan menjalankan jadwal tugas pelayanan liturgi.
- **Secondary**: Koordinator liturgi, pengurus organisasi/lingkungan/seksi (DPP/BGKP), dan sekretariat/admin paroki — mengelola data umat, struktur organisasi & periode kepengurusan, jadwal kegiatan, penugasan petugas liturgi, serta pengaturan sistem.

## Product Purpose

Domus (*"Administrasi Paroki Digital"*) mendigitalisasi administrasi dan kehidupan berkomunitas di paroki Katolik dalam satu platform web & PWA terpadu, sehingga umat mudah mengakses informasi dan terlibat dalam pelayanan, sementara pengurus dapat mengelola data dan jadwal tanpa bergantung pada spreadsheet terpisah atau grup chat yang tercecer.

Keberhasilan berarti umat dari berbagai usia dapat langsung menemukan jadwal Misa, merespons undangan kegiatan atau tugas pelayanan, dan berinteraksi dengan paroki lewat kanal harian mereka tanpa hambatan teknis.

## Positioning

AI-first dan native ke kanal chat harian umat (WhatsApp & Telegram) — menghadirkan asisten paroki multi-agen (**Gabriel** dan agen spesialis) yang sadar konteks halaman, autentikasi *passwordless* multi-kanal (OTP Email/WhatsApp/Telegram & OAuth), serta notifikasi instan dan pengingat terjadwal langsung ke WhatsApp, Telegram, dan Web Push.

## Operating Context

- **Penggunaan utama di perangkat mobile (PWA)**: Dapat diinstal di Android/iOS dengan *safe-area* dan target sentuh minimal 44×44px, sering digunakan di luar kantor paroki (di gereja, rapat lingkungan, atau perjalanan).
- **Multi-tenant lintas hierarki gerejawi**: Satu instalasi melayani struktur Keuskupan → Kevikepan → Paroki → Wilayah/Stasi → Lingkungan, dengan dukungan perpindahan paroki aktif (`active_paroki_id`).
- **Siklus pelayanan paroki**: Jadwal Misa dan kegiatan paroki (`public`), rapat/kegiatan organisasi (`private`), penugasan & penggantian petugas 6 bidang liturgi, daftar nyanyian (`cantus`), serta pencatatan Buku Induk Data Umat & sakramen.
- **Keterlibatan lewat chat**: Verifikasi OTP, tautan undangan organisasi, pengingat H-1/H-1 jam (dengan *quiet hours* 22:00–06:00 sesuai zona waktu pengguna), dan tanya-jawab dengan Gabriel.

## Capabilities and Constraints

- **Arsitektur & Deployment**: Single-binary Go Modular Monolith (Fiber v3 + Entgo + ParadeDB) dengan React Router v8 SPA (`ssr: false`) yang tertanam di dalam binary (`ui/embed.go`).
- **Terminologi domain Bahasa Indonesia**: Menggunakan istilah baku lokal yang dipahami umat (`keuskupan`, `kevikepan`, `paroki`, `wilayah`, `lingkungan`, `umat`, `keluarga`, `sakramen`, `liturgi`, `cantus`).
- **Keamanan & Privasi Data Umat (`G10`)**: Data sensitif (NIK, Nomor KK, dokumen identitas) terenkripsi AES-256-GCM at-rest dengan blind index.
- **Autentikasi & Onboarding**: *Passwordless* (OTP Email/WhatsApp/Telegram, Google/GitHub OAuth2), wizard onboarding 3 langkah, verifikasi identitas/KK berbasis AI Vision, dan Personal Access Token (`dms_`).
- **Fitur yang sudah berjalan vs direncanakan**: `user`, `ref`, `settings`, `org`, `event`, `umat`, dan `agent` aktif; `cantus`, `liturgi`, dan `pwa` memiliki spesifikasi dan struktur fitur yang terus dilengkapi.

## Brand Commitments

- **Nama**: Domus — *Administrasi Paroki Digital* (`github.com/paroki/domus`).
- **Suara & Nada (Voice)**: Hangat, akrab, jelas, dan *straight to the point* — Bahasa Indonesia sehari-hari yang mudah dipahami lintas usia tanpa basa-basi atau jargon teknis yang tidak perlu.
- **Aset Logo Resmi**: `ui/public/logo.svg`, `ui/public/logo.png`, `ui/public/logo-192.png`, `ui/public/logo-512.png`, `ui/public/logo-maskable-512.png`.

## Evidence on Hand

- Dokumentasi proyek & spesifikasi fitur di vault (`/home/toni/brain/20-Proyek/domus/README.md`, `FEATURES.md`, `CONVENTIONS.md`, `API.md`, `PWA.md`, `features/*.md`).
- Kode aplikasi & manifest PWA di `ui/public/manifest.webmanifest` (`name: "Domus"`, `lang: "id"`).
- Belum ada testimoni publik, studi kasus paroki, atau metrik adopsi produksi yang terdokumentasi — jangan mengarang klaim tersebut.

## Product Principles

1. **Umat-first & Mobile-ready**: Alur utama umat (jadwal Misa, RSVP, tugas pelayanan) harus cepat diakses di layar ponsel oleh berbagai rentang usia.
2. **Straight to the point**: Bahasa hangat, akrab, dan langsung ke aksi; hindari teks bertele-tele atau istilah teknis.
3. **Chat-native & Proaktif**: Hubungkan alur web dengan WhatsApp, Telegram, Web Push, dan asisten Gabriel agar umat tidak perlu terus membuka dashboard.
4. **Satu sumber kebenaran paroki**: Data umat, organisasi, kegiatan, dan liturgi terhubung dalam satu sistem multi-tenant yang aman.

## Accessibility & Inclusion

- Target sentuh minimal 44×44px untuk penggunaan mobile yang nyaman bagi umat lintas usia, termasuk lansia.
- Anti-auto-zoom input di iOS dan dukungan *safe-area* PWA.
- Bahasa antarmuka utama Bahasa Indonesia (`lang="id"`).
