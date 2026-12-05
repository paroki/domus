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
  EVENT_CAPACITY_FULL: "Kapasitas peserta kegiatan sudah penuh.",
  EVENT_CHECKIN_CLOSED: "Check-in untuk kegiatan ini sedang ditutup.",
  EVENT_REGISTRATION_CLOSED: "Pendaftaran untuk kegiatan ini sudah ditutup.",
  EVENT_RSVP_NOT_GOING:
    "Anda harus mengonfirmasi kehadiran (Hadir) terlebih dahulu untuk check-in.",
  EVENT_ALREADY_CHECKED_IN: "Peserta sudah tercatat check-in.",
  EVENT_GUEST_NOT_FOUND: "Data pendaftaran tamu tidak ditemukan.",
  EVENT_GUEST_NOT_APPROVED: "Pendaftaran tamu belum disetujui oleh panitia.",
  EVENT_GUEST_REJECTED: "Pendaftaran tamu telah ditolak.",
  EVENT_GUEST_CONFLICT:
    "Nomor telepon dan email terdaftar pada data tamu yang berbeda.",
  EVENT_INVALID_TICKET: "Kode tiket atau QR tidak valid.",
  EVENT_PUBLIC_GUEST_DISABLED:
    "Pendaftaran tamu publik tidak diaktifkan untuk kegiatan ini.",
  EVENT_VENUE_QR_PRIVATE:
    "Poster QR lokasi tidak tersedia untuk kegiatan internal organisasi.",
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
