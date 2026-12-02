export const AGENT_ERRORS: Record<string, string> = {
  TENANT_REQUIRED: "Silakan pilih paroki aktif terlebih dahulu.",
  AGENT_PROVIDER_UNAVAILABLE:
    "Model AI belum dikonfigurasi atau penyedia LLM sedang tidak tersedia.",
  AGENT_PROVIDER_RATE_LIMITED:
    "Batas permintaan penyedia LLM tercapai. Coba lagi beberapa saat.",
  AGENT_SESSION_NOT_FOUND: "Percakapan tidak ditemukan.",
  AGENT_SESSION_BUSY:
    "Percakapan ini sedang memproses pesan sebelumnya. Tunggu sebentar.",
  AGENT_MEMORY_NOT_FOUND: "Memori tidak ditemukan.",
  AGENT_S3_UNAVAILABLE:
    "Penyimpanan berkas S3 belum dikonfigurasi oleh administrator.",
  AGENT_STREAM_ERROR:
    "Terjadi gangguan saat memproses respons AI. Silakan coba lagi.",
  SUPERVISOR_INIT_FAILED:
    "Gagal menginisialisasi asisten AI. Periksa konfigurasi penyedia LLM.",
  MCP_CONNECT_FAILED: "Gagal menghubungkan perangkat bantu internal asisten.",
  MCP_TOOLS_FAILED: "Gagal memuat perangkat bantu internal asisten.",
  MEMORY_TOOLS_FAILED: "Gagal memuat perangkat memori asisten.",
  UI_TOOLS_FAILED: "Gagal memuat perangkat antarmuka asisten.",
  INTERNAL_ERROR: "Terjadi kesalahan internal. Silakan coba lagi.",
  VALIDATION_ERROR: "Periksa kembali data yang Anda masukkan.",
  FORBIDDEN: "Anda tidak memiliki izin untuk mengakses fitur ini.",
};
