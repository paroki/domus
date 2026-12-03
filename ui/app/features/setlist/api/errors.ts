import { ApiError } from "~/shared/api/client";

const SETLIST_ERROR_MESSAGES: Record<string, string> = {
  SETLIST_NOT_FOUND: "Setlist tidak ditemukan.",
  SETLIST_ITEM_NOT_FOUND: "Lagu dalam setlist tidak ditemukan.",
  SETLIST_FORBIDDEN: "Anda tidak memiliki izin untuk mengelola setlist ini.",
  INVALID_CURSOR: "Kursor halaman tidak valid.",
};

export function resolveSetlistError(
  err: unknown,
  fallback = "Terjadi kesalahan saat memproses data setlist.",
): string {
  if (err instanceof ApiError) {
    if (err.code && SETLIST_ERROR_MESSAGES[err.code]) {
      return SETLIST_ERROR_MESSAGES[err.code];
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
