import { ApiError } from "~/shared/api/client";
import { resolveErrorMessage } from "~/shared/api/errors";

export const PLACE_ERRORS: Record<string, string> = {
  PLACE_NOT_FOUND: "Tempat tidak ditemukan.",
  PLACE_FORBIDDEN:
    "Anda tidak memiliki izin untuk mengakses atau mengelola tempat ini.",
  PLACE_IN_USE:
    "Tempat ini sedang digunakan oleh kegiatan aktif sehingga tidak dapat diubah menjadi internal organisasi.",
  PLACE_UNSUPPORTED_MAP_URL:
    "Tautan tidak dikenali sebagai tautan Google Maps yang valid atau koordinatnya tidak dapat dibaca.",
  PLACE_MAP_RESOLVE_FAILED:
    "Gagal memproses tautan Google Maps. Silakan isi koordinat secara manual.",
  TENANT_REQUIRED: "Pilih paroki aktif terlebih dahulu.",
};

export function resolvePlaceError(err: unknown, fallback?: string): string {
  if (err instanceof ApiError) {
    return resolveErrorMessage(err.code, err.message, PLACE_ERRORS);
  }
  return fallback ?? "Terjadi kesalahan yang tidak terduga.";
}
