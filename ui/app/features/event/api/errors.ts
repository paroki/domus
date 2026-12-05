import { ApiError } from "~/shared/api/client";
import { resolveErrorMessage } from "~/shared/api/errors";

export const EVENT_ERRORS: Record<string, string> = {
  EVENT_NOT_FOUND: "Kegiatan tidak ditemukan.",
  EVENT_FORBIDDEN:
    "Anda tidak memiliki izin untuk mengakses atau mengelola kegiatan ini.",
  EVENT_INVALID_TIME_RANGE:
    "Waktu selesai harus setelah waktu mulai, dan batas RSVP tidak boleh melewati waktu selesai.",
  EVENT_RSVP_CLOSED:
    "Konfirmasi kehadiran (RSVP) untuk kegiatan ini sudah ditutup.",
  EVENT_NOT_RECURRING: "Kegiatan ini bukan bagian dari seri berulang.",
  SERIES_CHANGED:
    "Seri kegiatan telah berubah oleh pengguna lain. Muat ulang halaman lalu coba lagi.",
  RECURRENCE_LIMIT_EXCEEDED:
    "Jumlah pertemuan melebihi batas maksimal seri (maksimal 52 per perpanjangan atau 260 pertemuan mendatang).",
  CROSSES_MIDNIGHT:
    "Perubahan jadwal seri ke depan tidak boleh melewati tengah malam ke hari kalender lain.",
  EVENT_STORAGE_UNCONFIGURED:
    "Penyimpanan S3 belum dikonfigurasi di Pengaturan Sistem.",
  PLACE_NOT_FOUND: "Tempat yang dipilih tidak ditemukan.",
  PLACE_FORBIDDEN:
    "Anda tidak memiliki izin untuk menggunakan tempat ini pada kegiatan tersebut.",
  TENANT_REQUIRED: "Pilih paroki aktif terlebih dahulu.",
};

export function resolveEventError(err: unknown, fallback?: string): string {
  if (err instanceof ApiError) {
    for (const detail of err.details) {
      const mapped = detail.code ? EVENT_ERRORS[detail.code] : undefined;
      if (mapped) {
        return mapped;
      }
    }
    return resolveErrorMessage(err.code, err.message, EVENT_ERRORS);
  }
  return fallback ?? "Terjadi kesalahan yang tidak terduga.";
}
