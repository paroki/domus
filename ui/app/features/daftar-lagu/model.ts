export const DEFAULT_DAFTAR_LAGU_SONG_PARTS = [
  "Pembuka",
  "Kyrie",
  "Gloria",
  "Mazmur",
  "BPI",
  "Persembahan",
  "Sanctus",
  "Pater Noster",
  "Agnus Dei",
  "Komuni",
  "Madah Syukur",
  "Penutup",
] as const;

export type DaftarLaguScopeFilter = "all" | "paroki" | "my_orgs";

function toSongPartCode(label: string): string {
  return label.trim().toLowerCase().replace(/\s+/g, "-");
}

export function resolveSongPartOptions(
  lookups?: Array<{ code?: string; label?: string; active?: boolean }>,
): Array<{ value: string; label: string }> {
  const merged = DEFAULT_DAFTAR_LAGU_SONG_PARTS.map((label) => ({
    value: toSongPartCode(label),
    label: label as string,
  }));
  const indexByCode = new Map(
    merged.map((opt, idx) => [opt.value.toLowerCase(), idx]),
  );

  for (const item of lookups ?? []) {
    if (item.active === false || !item.code || !item.label) continue;
    const key = item.code.toLowerCase();
    const existingIdx = indexByCode.get(key);
    if (existingIdx !== undefined) {
      merged[existingIdx] = { value: item.code, label: item.label };
    } else {
      indexByCode.set(key, merged.length);
      merged.push({ value: item.code, label: item.label });
    }
  }
  return merged;
}

export function songPartLabel(
  bagian?: string,
  lookups?: Array<{ code?: string; label?: string; active?: boolean }>,
): string {
  if (!bagian) return "";
  const options = resolveSongPartOptions(lookups);
  const found = options.find(
    (opt) =>
      opt.value.toLowerCase() === bagian.toLowerCase() ||
      opt.label.toLowerCase() === bagian.toLowerCase(),
  );
  return found?.label ?? bagian;
}

export function defaultSongPartUrutan(
  bagian: string,
  options: Array<{ value: string; label: string }> = resolveSongPartOptions(),
  fallback = 1,
): number {
  const key = bagian.trim().toLowerCase();
  const idx = options.findIndex(
    (opt) => opt.value.toLowerCase() === key || opt.label.toLowerCase() === key,
  );
  return idx >= 0 ? idx + 1 : fallback;
}

export interface DaftarLaguItemFormValues {
  cantusId: string;
  sumber: string;
  nomor: string;
  judul: string;
  nadaDasar: string;
}

export function mergeCantusIntoDaftarLaguItem<
  T extends DaftarLaguItemFormValues,
>(
  prev: T,
  cantus: {
    id?: string;
    sumber?: string;
    nomor?: string;
    judul?: string;
    nadaDasar?: string;
  },
): T {
  return {
    ...prev,
    cantusId: cantus.id ?? "",
    sumber: cantus.sumber ?? prev.sumber,
    nomor: cantus.nomor ?? prev.nomor,
    judul: cantus.judul ?? prev.judul,
    nadaDasar: cantus.nadaDasar ?? "",
  };
}

export function canCreateParishDaftarLagu(roles?: string[] | null): boolean {
  if (!roles?.length) return false;
  return (
    roles.includes("liturgi:admin") ||
    roles.includes("tenant:paroki-admin") ||
    roles.includes("user:super-admin") ||
    roles.includes("liturgi:kor") ||
    roles.includes("liturgi:organis")
  );
}

export function sortDaftarLaguItems<
  T extends { urutan?: number; createdAt?: string },
>(items?: readonly T[]): T[] {
  return [...(items ?? [])].sort((a, b) => {
    const diff = (a.urutan ?? 0) - (b.urutan ?? 0);
    if (diff !== 0) return diff;
    return (a.createdAt ?? "").localeCompare(b.createdAt ?? "");
  });
}
