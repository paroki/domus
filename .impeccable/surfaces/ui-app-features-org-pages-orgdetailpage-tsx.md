---
version: 1
slug: "ui-app-features-org-pages-orgdetailpage-tsx"
primary_target: "ui/app/features/org/pages/OrgDetailPage.tsx"
related_targets: ["ui/app/features/org/components/OrgProfileSection.tsx"]
---

# Surface Brief: /org/:orgId (`OrgDetailPage`)

- **Mode**: Operate
- **Audience**: Pengurus organisasi (admin organisasi), admin paroki (`tenant:paroki-admin`), dan anggota organisasi di Domus.
- **Job**: Menavigasi kepengurusan (periode & struktur jabatan), daftar anggota, tautan undangan, serta profil 14-field dan tindakan administratif organisasi melalui tab terstruktur tanpa tumpukan vertikal panjang atau kolom sempit.

## Direction contract

- **THESIS**: Sacristy Tabbed Workspace — menggantikan tata letak 2-kolom 7/5 dengan satu bar tab horizontal (`?tab=kepengurusan|anggota|undangan|profil`, default `kepengurusan` untuk anggota/admin dan `profil` untuk non-anggota) agar setiap ruang kerja mendapat lebar penuh dan fokus tunggal.
- **OWN-WORLD**: Domus "The Digital Sacristy" — `#f3f5f1` canvas, `#ffffff` flat surface cards dengan `border-line` (`#d9dfd6`) tanpa drop shadow statis, `#1f4d3a` primary forest green untuk tab aktif (`border-b-2 border-primary text-primary`) & aksi utama, `#8a5f12` gold accent untuk badge peran, `Inter` dengan `tabular-nums` pada penghitung tab dan kode/tanggal/kuota, target sentuh minimal 44px (`min-h-11`), serta input `text-base sm:text-sm`.
- **STORY**: Pengurus langsung melihat identitas & peran organisasi di header, lalu berpindah antar ruang kerja (**Kepengurusan**, **Anggota**, **Undangan**, **Profil**) lewat tab dengan jumlah item pada badge dan state URL `?tab=` yang persisten saat refresh atau dibagikan.
- **FIRST VIEWPORT**: `InductivePageHeader` (breadcrumbs `Beranda / Organisasi / <Nama>`, judul, kode & slug, badge status & peran) diikuti `role="tablist"` horizontal dengan underline aktif `border-primary` dan langsung menampilkan panel tab aktif (default: **Kepengurusan** berisi `OrgPeriodeSection` & `OrgJabatanSection`, atau **Profil** jika pengguna tidak memiliki akses internal).
- **FORM**: Sacristy Tabbed Workspace (URL-synced single-column tabbed workspace) — `seed: none (pinned)` "redesign /org/:id pakai tab aja".
- **FINISH**: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
