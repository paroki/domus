import { ApiError } from "~/shared/api/client";

const CANTUS_ERROR_MESSAGES: Record<string, string> = {
  CANTUS_FORBIDDEN: "Anda tidak memiliki izin Admin Nyanyian (cantus:admin).",
  CANTUS_NOT_FOUND: "Data nyanyian tidak ditemukan.",
  CANTUS_CODE_CONFLICT: "Slug nyanyian sudah digunakan oleh entri lain.",
  CANTUS_IN_USE:
    "Nyanyian ini sedang digunakan pada jadwal kegiatan dan tidak dapat dihapus.",
  CANTUS_STORAGE_UNCONFIGURED:
    "Penyimpanan S3 belum dikonfigurasi di Pengaturan Sistem.",
  INVALID_MIME:
    "Format berkas tidak didukung. Gunakan JPG, PNG, WebP, PDF, MP3, M4A, OGG, WAV, MP4, atau WebM.",
  FILE_TOO_LARGE: "Ukuran berkas melebihi batas maksimum 20 MiB.",
  INVALID_S3_KEY: "Kunci S3 tidak valid.",
  INVALID_URL:
    "URL media harus menggunakan http:// atau https:// dengan host yang valid.",
  MEDIA_URL_OR_KEY_REQUIRED:
    "Item media harus memiliki s3Key, viewUrl, atau downloadUrl.",
  INVALID_CURSOR: "Kursor halaman tidak valid.",
  CANTUS_SETLIST_FORBIDDEN:
    "Anda tidak memiliki izin untuk mengelola Setlist ini.",
  CANTUS_SETLIST_NOT_FOUND: "Setlist tidak ditemukan.",
  CANTUS_SETLIST_ITEM_NOT_FOUND: "Lagu dalam Setlist tidak ditemukan.",
  CANTUS_SETLIST_IN_USE:
    "Setlist ini sedang ditautkan pada jadwal kegiatan mendatang atau berlangsung.",
  TENANT_REQUIRED: "Pilih paroki aktif terlebih dahulu.",
  VALIDATION_ERROR:
    "Data yang dikirim tidak valid. Periksa kembali isian Anda.",
};

export function resolveCantusErrorMessage(
  err: unknown,
  fallback = "Terjadi kesalahan saat memproses data nyanyian.",
): string {
  if (err instanceof ApiError) {
    if (err.code && CANTUS_ERROR_MESSAGES[err.code]) {
      return CANTUS_ERROR_MESSAGES[err.code];
    }
    if (err.details.length > 0 && err.details[0]?.message) {
      return err.details[0].message;
    }
    if (err.message) return err.message;
  }
  if (err instanceof Error && err.message) {
    return err.message;
  }
  return fallback;
}
