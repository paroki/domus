import { ApiError } from "~/shared/api/client";

const DAFTAR_LAGU_ERROR_MESSAGES: Record<string, string> = {
  DAFTAR_LAGU_NOT_FOUND: "Daftar Lagu tidak ditemukan.",
  DAFTAR_LAGU_ITEM_NOT_FOUND: "Lagu dalam Daftar Lagu tidak ditemukan.",
  DAFTAR_LAGU_FORBIDDEN:
    "Anda tidak memiliki izin untuk mengelola Daftar Lagu ini.",
  INVALID_CURSOR: "Kursor halaman tidak valid.",
};

export function resolveDaftarLaguError(
  err: unknown,
  fallback = "Terjadi kesalahan saat memproses data Daftar Lagu.",
): string {
  if (err instanceof ApiError) {
    if (err.code && DAFTAR_LAGU_ERROR_MESSAGES[err.code]) {
      return DAFTAR_LAGU_ERROR_MESSAGES[err.code];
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
