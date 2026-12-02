export const AGENT_ERRORS: Record<string, string> = {
  TENANT_REQUIRED: "Silakan pilih paroki aktif terlebih dahulu.",
  AGENT_PROVIDER_UNAVAILABLE:
    "Layanan asisten AI sedang tidak tersedia. Silakan coba lagi nanti.",
  AGENT_PROVIDER_RATE_LIMITED:
    "Asisten sedang sibuk. Silakan tunggu sebentar lalu coba lagi.",
  AGENT_SESSION_NOT_FOUND: "Percakapan tidak ditemukan.",
  AGENT_SESSION_BUSY:
    "Percakapan ini sedang memproses pesan sebelumnya. Tunggu sebentar.",
  AGENT_MEMORY_NOT_FOUND: "Memori tidak ditemukan.",
  AGENT_S3_UNAVAILABLE:
    "Unggah berkas belum tersedia saat ini. Hubungi admin paroki.",
  AGENT_STREAM_ERROR:
    "Terjadi gangguan saat memproses respons AI. Silakan coba lagi.",
  SUPERVISOR_INIT_FAILED:
    "Gagal memulai asisten AI. Silakan coba lagi beberapa saat.",
  MCP_CONNECT_FAILED:
    "Gagal menghubungkan layanan data paroki. Silakan coba lagi.",
  MCP_TOOLS_FAILED:
    "Gagal memuat data paroki untuk asisten. Silakan coba lagi.",
  MEMORY_TOOLS_FAILED: "Gagal memuat perangkat memori asisten.",
  UI_TOOLS_FAILED: "Gagal memuat perangkat antarmuka asisten.",
  INTERNAL_ERROR: "Terjadi kesalahan internal. Silakan coba lagi.",
  VALIDATION_ERROR: "Periksa kembali data yang Anda masukkan.",
  FORBIDDEN: "Anda tidak memiliki izin untuk mengakses fitur ini.",
};
