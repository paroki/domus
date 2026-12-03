import {
  Building2,
  Church,
  Compass,
  type LucideIcon,
  MapPin,
  Network,
} from "lucide-react";

export const ROLE_SUPER_ADMIN = "user:super-admin";
export const ROLE_KEUSKUPAN_ADMIN = "tenant:keuskupan-admin";
export const ROLE_PAROKI_ADMIN = "tenant:paroki-admin";

export const LOOKUP_CATEGORIES = [
  "status_paroki",
  "org_position",
  "event_type",
  "liturgi_song_part",
  "kongregasi",
  "agama",
  "golongan_darah",
  "suku",
  "hubungan_keluarga",
  "status_pernikahan",
  "status_rumah",
  "status_ekonomi",
  "pendidikan",
  "pekerjaan",
  "profesi",
  "disabilitas",
  "aktivitas_sosial",
] as const;

export type LookupCategory = (typeof LOOKUP_CATEGORIES)[number];

export interface LookupCategoryMeta {
  slug: LookupCategory;
  label: string;
  description: string;
}

export const LOOKUP_CATEGORY_META: LookupCategoryMeta[] = [
  {
    slug: "status_paroki",
    label: "Status Paroki",
    description: "Klasifikasi status kanonik paroki dan stasi.",
  },
  {
    slug: "org_position",
    label: "Jabatan Organisasi",
    description: "Jabatan pengurus organisasi dan dewan paroki.",
  },
  {
    slug: "event_type",
    label: "Jenis Kegiatan",
    description:
      "Klasifikasi jenis kegiatan paroki dan organisasi (Misa, Ibadat, Rapat, Latihan, dll.).",
  },
  {
    slug: "liturgi_song_part",
    label: "Bagian Lagu Liturgi",
    description:
      "Bagian nyanyian dalam tata perayaan liturgi Misa (Pembuka, Kyrie, Gloria, Mazmur, BPI, Persembahan, Sanctus, Agnus Dei, Komuni, Madah Syukur, Penutup).",
  },
  {
    slug: "kongregasi",
    label: "Kongregasi / Tarekat",
    description:
      "Tarekat religius atau kongregasi klerus (mis. SJ, MSF, OFM, SVD, SCJ, OMI).",
  },
  {
    slug: "agama",
    label: "Agama",
    description: "Referensi agama untuk data individu umat.",
  },
  {
    slug: "golongan_darah",
    label: "Golongan Darah",
    description: "Referensi golongan darah individu umat (A, B, AB, O).",
  },
  {
    slug: "suku",
    label: "Suku / Etnis",
    description: "Referensi suku atau etnis individu umat.",
  },
  {
    slug: "hubungan_keluarga",
    label: "Hubungan Keluarga",
    description:
      "Status hubungan dalam Kartu Keluarga (Kepala Keluarga, Istri, Anak, dll.).",
  },
  {
    slug: "status_pernikahan",
    label: "Status Pernikahan",
    description:
      "Status perkawinan individu umat (Belum Menikah, Menikah, dll.).",
  },
  {
    slug: "status_rumah",
    label: "Status Rumah",
    description: "Status kepemilikan tempat tinggal Kartu Keluarga.",
  },
  {
    slug: "status_ekonomi",
    label: "Status Ekonomi",
    description: "Klasifikasi tingkat ekonomi rumah tangga / Kartu Keluarga.",
  },
  {
    slug: "pendidikan",
    label: "Pendidikan Terakhir",
    description: "Jenjang pendidikan terakhir individu umat.",
  },
  {
    slug: "pekerjaan",
    label: "Pekerjaan",
    description: "Bidang pekerjaan utama individu umat.",
  },
  {
    slug: "profesi",
    label: "Profesi",
    description: "Profesi atau keahlian khusus individu umat.",
  },
  {
    slug: "disabilitas",
    label: "Disabilitas",
    description: "Klasifikasi kebutuhan khusus atau disabilitas umat.",
  },
  {
    slug: "aktivitas_sosial",
    label: "Aktivitas Sosial",
    description: "Keterlibatan sosial dan kemasyarakatan individu umat.",
  },
];

export function getLookupCategoryLabel(slug: string): string {
  return LOOKUP_CATEGORY_META.find((c) => c.slug === slug)?.label ?? slug;
}

export function isSuperAdmin(roles?: string[]): boolean {
  return Boolean(roles?.includes(ROLE_SUPER_ADMIN));
}

export function isKeuskupanAdmin(roles?: string[]): boolean {
  return Boolean(roles?.includes(ROLE_KEUSKUPAN_ADMIN));
}

export function isParokiAdmin(roles?: string[]): boolean {
  return Boolean(roles?.includes(ROLE_PAROKI_ADMIN));
}

export function canManageGerejawi(roles?: string[]): boolean {
  return isSuperAdmin(roles) || isKeuskupanAdmin(roles);
}

export function canManageGlobalLookups(roles?: string[]): boolean {
  return isSuperAdmin(roles) || isKeuskupanAdmin(roles);
}

export function hasAnyRefAdminRole(roles?: string[]): boolean {
  return isSuperAdmin(roles) || isKeuskupanAdmin(roles) || isParokiAdmin(roles);
}

export function slugifyCode(raw: string): string {
  return raw
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9_-]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 64);
}

export interface HubStepDef {
  id: string;
  path: string;
  title: string;
  description: string;
  icon: LucideIcon;
  plate: 1 | 2 | 3 | 4 | 5 | 6;
}

export const GEREJAWI_STEPS: HubStepDef[] = [
  {
    id: "keuskupan",
    path: "/settings/gerejawi/keuskupan",
    title: "Keuskupan",
    description: "Kelola data keuskupan sebagai induk wilayah gerejawi.",
    icon: Building2,
    plate: 1,
  },
  {
    id: "kevikepan",
    path: "/settings/gerejawi/kevikepan",
    title: "Kevikepan",
    description: "Kelola kevikepan di bawah masing-masing keuskupan.",
    icon: Network,
    plate: 2,
  },
  {
    id: "paroki",
    path: "/settings/gerejawi/paroki",
    title: "Paroki",
    description: "Kelola tenant paroki di bawah keuskupan dan kevikepan.",
    icon: Church,
    plate: 3,
  },
];

export const SIPIL_STEPS: HubStepDef[] = [
  {
    id: "kota",
    path: "/settings/sipil/kota",
    title: "Kota / Kabupaten",
    description: "Data referensi kota dan kabupaten tingkat II.",
    icon: Building2,
    plate: 1,
  },
  {
    id: "kecamatan",
    path: "/settings/sipil/kecamatan",
    title: "Kecamatan",
    description: "Data referensi kecamatan di bawah kota/kabupaten.",
    icon: MapPin,
    plate: 2,
  },
  {
    id: "kelurahan",
    path: "/settings/sipil/kelurahan",
    title: "Kelurahan / Desa",
    description: "Data referensi kelurahan atau desa beserta kode pos.",
    icon: Compass,
    plate: 3,
  },
];

export const NIL_UUID = "00000000-0000-0000-0000-000000000000";
export const DEFAULT_PAROKI_TIMEZONE = "Asia/Makassar";

export const PAROKI_TIMEZONES = [
  { value: "Asia/Jakarta", label: "Asia/Jakarta (WIB)", short: "WIB" },
  { value: "Asia/Makassar", label: "Asia/Makassar (WITA)", short: "WITA" },
  { value: "Asia/Jayapura", label: "Asia/Jayapura (WIT)", short: "WIT" },
] as const;

export function formatParokiTimezone(tz?: string): string {
  if (!tz) return "WITA";
  return PAROKI_TIMEZONES.find((item) => item.value === tz)?.short ?? tz;
}

export function validateCoordinatePair(
  latStr: string,
  lngStr: string,
): {
  valid: boolean;
  latitude?: number;
  longitude?: number;
  error?: string;
} {
  const latTrim = latStr.trim();
  const lngTrim = lngStr.trim();
  if (!latTrim && !lngTrim) {
    return { valid: true };
  }
  if (!latTrim || !lngTrim) {
    return {
      valid: false,
      error: "Latitude dan longitude harus diisi berpasangan.",
    };
  }
  const latitude = Number(latTrim);
  const longitude = Number(lngTrim);
  if (!Number.isFinite(latitude) || latitude < -90 || latitude > 90) {
    return { valid: false, error: "Latitude harus antara -90 dan 90." };
  }
  if (!Number.isFinite(longitude) || longitude < -180 || longitude > 180) {
    return { valid: false, error: "Longitude harus antara -180 dan 180." };
  }
  return { valid: true, latitude, longitude };
}
