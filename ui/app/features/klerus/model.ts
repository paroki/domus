import type { BadgeTone } from "~/shared/ui/Badge";
import type {
  CreateKlerusPenugasanRequest,
  CreateKlerusRequest,
  KlerusPenugasan,
} from "./api/types";

export const ROLE_SUPER_ADMIN = "user:super-admin";
export const ROLE_KEUSKUPAN_ADMIN = "tenant:keuskupan-admin";
export const ROLE_PAROKI_ADMIN = "tenant:paroki-admin";

export type KlerusTahbisan = CreateKlerusRequest["tahbisan"];
export type KlerusJenis = CreateKlerusRequest["jenis"];
export type KlerusStatus = NonNullable<CreateKlerusRequest["status"]>;
export type KlerusScopeType = CreateKlerusPenugasanRequest["scopeType"];
export type KlerusJabatan = CreateKlerusPenugasanRequest["jabatan"];

export const KLERUS_TAHBISAN_OPTIONS: {
  value: KlerusTahbisan;
  label: string;
}[] = [
  { value: "imam", label: "Imam" },
  { value: "diakon", label: "Diakon" },
  { value: "uskup", label: "Uskup" },
];

export const KLERUS_JENIS_OPTIONS: { value: KlerusJenis; label: string }[] = [
  { value: "diosesan", label: "Diosesan (Projo)" },
  { value: "religius", label: "Religius (Tarekat / Kongregasi)" },
];

export const KLERUS_STATUS_OPTIONS: { value: KlerusStatus; label: string }[] = [
  { value: "aktif", label: "Aktif" },
  { value: "cuti_studi", label: "Cuti Studi" },
  { value: "emeritus", label: "Emeritus" },
  { value: "wafat", label: "Wafat" },
  { value: "nonaktif", label: "Nonaktif" },
];

export const KLERUS_SCOPE_OPTIONS: {
  value: KlerusScopeType;
  label: string;
}[] = [
  { value: "paroki", label: "Paroki" },
  { value: "kevikepan", label: "Kevikepan" },
  { value: "keuskupan", label: "Keuskupan" },
];

export const KLERUS_JABATAN_BY_SCOPE: Record<
  KlerusScopeType,
  { value: KlerusJabatan; label: string }[]
> = {
  paroki: [
    { value: "pastor_kepala", label: "Pastor Kepala Paroki" },
    { value: "pastor_rekan", label: "Pastor Rekan" },
    { value: "administrator_paroki", label: "Administrator Paroki" },
    { value: "diakon", label: "Diakon" },
    { value: "lainnya", label: "Lainnya" },
  ],
  kevikepan: [
    { value: "vikep", label: "Vikaris Episkopal (Vikep)" },
    { value: "lainnya", label: "Lainnya" },
  ],
  keuskupan: [
    { value: "uskup", label: "Uskup" },
    { value: "vikjen", label: "Vikaris Jenderal (Vikjen)" },
    { value: "sekjen", label: "Sekretaris Jenderal (Sekjen)" },
    { value: "ekonom", label: "Ekonom Keuskupan" },
    { value: "lainnya", label: "Lainnya" },
  ],
};

export const ALL_KLERUS_JABATAN_OPTIONS: {
  value: KlerusJabatan;
  label: string;
}[] = [
  { value: "uskup", label: "Uskup" },
  { value: "vikjen", label: "Vikaris Jenderal (Vikjen)" },
  { value: "sekjen", label: "Sekretaris Jenderal (Sekjen)" },
  { value: "ekonom", label: "Ekonom Keuskupan" },
  { value: "vikep", label: "Vikaris Episkopal (Vikep)" },
  { value: "pastor_kepala", label: "Pastor Kepala Paroki" },
  { value: "pastor_rekan", label: "Pastor Rekan" },
  { value: "administrator_paroki", label: "Administrator Paroki" },
  { value: "diakon", label: "Diakon" },
  { value: "lainnya", label: "Lainnya" },
];

export function canManageKlerusProfile(roles?: string[] | null): boolean {
  if (!roles) return false;
  return (
    roles.includes(ROLE_SUPER_ADMIN) || roles.includes(ROLE_KEUSKUPAN_ADMIN)
  );
}

export function canManageKlerus(roles?: string[] | null): boolean {
  if (!roles) return false;
  return (
    roles.includes(ROLE_SUPER_ADMIN) ||
    roles.includes(ROLE_KEUSKUPAN_ADMIN) ||
    roles.includes(ROLE_PAROKI_ADMIN)
  );
}

export function allowedPenugasanScopes(
  roles?: string[] | null,
): KlerusScopeType[] {
  if (!roles) return [];
  if (
    roles.includes(ROLE_SUPER_ADMIN) ||
    roles.includes(ROLE_KEUSKUPAN_ADMIN)
  ) {
    return ["paroki", "kevikepan", "keuskupan"];
  }
  if (roles.includes(ROLE_PAROKI_ADMIN)) {
    return ["paroki"];
  }
  return [];
}

export function jabatanOptionsForScope(
  scopeType: KlerusScopeType,
): { value: KlerusJabatan; label: string }[] {
  return KLERUS_JABATAN_BY_SCOPE[scopeType] ?? [];
}

export function tahbisanLabel(tahbisan?: string | null): string {
  return (
    KLERUS_TAHBISAN_OPTIONS.find((o) => o.value === tahbisan)?.label ??
    tahbisan ??
    "-"
  );
}

export function jenisLabel(jenis?: string | null): string {
  if (jenis === "diosesan") return "Diosesan";
  if (jenis === "religius") return "Religius";
  return jenis || "-";
}

export function statusLabel(status?: string | null): string {
  return (
    KLERUS_STATUS_OPTIONS.find((o) => o.value === status)?.label ??
    status ??
    "-"
  );
}

export function statusTone(status?: string | null): BadgeTone {
  switch (status) {
    case "aktif":
      return "success";
    case "cuti_studi":
    case "emeritus":
      return "warning";
    case "wafat":
    case "nonaktif":
      return "neutral";
    default:
      return "neutral";
  }
}

export function jabatanLabel(jabatan?: string | null): string {
  return (
    ALL_KLERUS_JABATAN_OPTIONS.find((o) => o.value === jabatan)?.label ??
    jabatan ??
    "-"
  );
}

export function scopeTypeLabel(scopeType?: string | null): string {
  return (
    KLERUS_SCOPE_OPTIONS.find((o) => o.value === scopeType)?.label ??
    scopeType ??
    "-"
  );
}

export function toDateInputValue(iso?: string | null): string {
  if (!iso) return "";
  return iso.slice(0, 10);
}

export function toRfc3339Date(dateStr?: string | null): string | undefined {
  const trimmed = dateStr?.trim();
  if (!trimmed) return undefined;
  if (trimmed.includes("T")) return trimmed;
  return `${trimmed}T00:00:00Z`;
}

export function formatDateId(iso?: string | null): string {
  if (!iso) return "-";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso.slice(0, 10);
  return d.toLocaleDateString("id-ID", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}

export function activePenugasanList(
  list?: KlerusPenugasan[] | null,
): KlerusPenugasan[] {
  return (list ?? []).filter((p) => p.aktif);
}

export function validateKlerusCore(input: {
  nama: string;
  jenis: KlerusJenis;
  kongregasi?: string;
}): string | null {
  if (!input.nama.trim()) {
    return "Nama lengkap klerus wajib diisi.";
  }
  if (input.jenis === "religius" && !input.kongregasi?.trim()) {
    return "Kongregasi / tarekat wajib dipilih untuk klerus religius.";
  }
  return null;
}

export function validatePenugasanInput(input: {
  scopeType: KlerusScopeType;
  keuskupanId?: string;
  kevikepanId?: string;
  parokiId?: string;
  jabatan?: string;
  tanggalMulai?: string;
}): string | null {
  if (input.scopeType === "keuskupan" && !input.keuskupanId?.trim()) {
    return "Keuskupan tujuan wajib dipilih.";
  }
  if (input.scopeType === "kevikepan" && !input.kevikepanId?.trim()) {
    return "Kevikepan tujuan wajib dipilih.";
  }
  if (input.scopeType === "paroki" && !input.parokiId?.trim()) {
    return "Paroki tujuan wajib dipilih.";
  }
  if (!input.jabatan?.trim()) {
    return "Jabatan penugasan wajib dipilih.";
  }
  if (!input.tanggalMulai?.trim()) {
    return "Tanggal mulai penugasan wajib diisi.";
  }
  return null;
}
