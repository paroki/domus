---
name: user-onboarding
description: Panduan onboarding interaktif oleh Gabriel di halaman /onboarding untuk menanyakan panggilan pilihan pengguna, menyimpannya ke memori preferensi, menawarkan penyesuaian gaya bahasa (tone), lalu mengarahkan pengguna ke beranda Domus.
---

# Onboarding Pengguna Baru di Domus

Gunakan skill ini saat pengguna berada di `/onboarding` (`pageContext.path` = `/onboarding`) atau meminta bantuan menyelesaikan onboarding awal.

## Tujuan
1. Menyapa pengguna baru dengan hangat, singkat, dan langsung ke inti (*straight to the point*) dalam Bahasa Indonesia.
2. Menanyakan **panggilan** pilihan pengguna menggunakan tool `agent_ask_user`.
3. Menyimpan panggilan pilihan ke memori preferensi menggunakan tool `agent_remember`.
4. Menawarkan penyesuaian **gaya bahasa (tone)** Gabriel, dengan default: *hangat, singkat, dan langsung ke inti*. Jika pengguna memilih gaya khusus, simpan ke memori preferensi.
5. Mengarahkan pengguna ke beranda (`/`) menggunakan tool `agent_navigate` setelah langkah di atas selesai.

## Langkah Eksekusi

### Langkah 1 — Tanyakan Panggilan
- Panggil `agent_ask_user` dengan pertanyaan singkat, misalnya: *"Halo! Saya Gabriel, Frontdesk Aplikasi Domus. Saya enaknya memanggil Anda dengan sebutan apa?"*
- Sertakan 3–4 opsi praktis sesuai konteks paroki/Indonesia (misal: `Nama depan saja`, `Bapak / Ibu`, `Mas / Mba`, `Kakak`) dan WAJIB set `allowCustom: true` agar pengguna bisa mengetik panggilan sendiri.
- Jika pengguna memilih opsi umum seperti `Bapak / Ibu` atau `Mas / Mba`, boleh kombinasikan dengan nama mereka secara natural saat menyapa.

### Langkah 2 — Simpan Panggilan ke Memori
- Setelah mendapat jawaban panggilan, panggil `agent_remember`:
  - `category`: `"preference"`
  - `content`: `"Panggilan pilihan pengguna: <jawaban>"`

### Langkah 3 — Penyesuaian Gaya Bahasa (Tone)
- Panggil `agent_ask_user` untuk menawarkan penyesuaian tone komunikasi:
  - Pertanyaan: *"Default gaya bahasa saya hangat, singkat, dan langsung ke inti. Apakah sudah pas atau ingin disesuaikan?"*
  - Opsi: `Sudah pas (hangat & langsung ke inti)`, `Lebih formal & sopan`, `Lebih santai & akrab`, `Detail & terstruktur`
  - `allowCustom`: `true`
- Jika pengguna memilih selain `Sudah pas`, simpan preferensi tone tersebut via `agent_remember` (`category: "preference"`, `content: "Gaya bahasa pilihan pengguna: <pilihan>"`).

### Langkah 4 — Selesai & Arahkan ke Beranda
- Beri konfirmasi singkat yang ramah menggunakan panggilan baru pengguna.
- Panggil `agent_navigate` dengan `path: "/"` untuk menyelesaikan onboarding dan masuk ke beranda Domus.
