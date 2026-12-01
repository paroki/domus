import { ApiError } from "~/shared/api/client";

const KLERUS_ERROR_MESSAGES: Record<string, string> = {
  KLERUS_FORBIDDEN: "Anda tidak memiliki izin untuk mengelola data klerus.",
  KLERUS_NOT_FOUND: "Data klerus tidak ditemukan.",
  KLERUS_PENUGASAN_NOT_FOUND: "Data penugasan klerus tidak ditemukan.",
  KLERUS_CODE_CONFLICT: "Kode klerus sudah digunakan oleh profil lain.",
  KLERUS_USER_ALREADY_LINKED:
    "Akun pengguna Domus tersebut sudah tertaut ke profil klerus lain.",
  KLERUS_IN_USE:
    "Klerus masih memiliki penugasan aktif dan tidak dapat dihapus.",
  INVALID_CURSOR: "Kursor halaman tidak valid.",
};

export function resolveKlerusErrorMessage(
  err: unknown,
  fallback = "Terjadi kesalahan saat memproses data klerus.",
): string {
  if (err instanceof ApiError) {
    if (err.code && KLERUS_ERROR_MESSAGES[err.code]) {
      return KLERUS_ERROR_MESSAGES[err.code];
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
