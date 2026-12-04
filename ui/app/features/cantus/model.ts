import type { CantusMedia } from "./api/types";

export const ROLE_CANTUS_ADMIN = "cantus:admin";

export const CANTUS_MEDIA_ACCEPT =
  "image/jpeg,image/png,image/webp,application/pdf,audio/mpeg,audio/mp4,audio/ogg,audio/wav,audio/webm,video/mp4,video/webm,.mp3,.m4a,.ogg,.wav,.mp4,.webm";

export const CANTUS_JENIS_OPTIONS = [
  { value: "lagu", label: "Lagu Liturgi" },
  { value: "mazmur", label: "Mazmur & BPI" },
  { value: "profan", label: "Lagu Non-Resmi (Profan)" },
] as const;

export const CANTUS_SUMBER_SUGGESTIONS = [
  "PS",
  "MB",
  "KA",
  "Mazmur",
  "Lainnya",
] as const;

export const CANTUS_KATEGORI_SUGGESTIONS = [
  "Pembuka",
  "Tuhan Kasihanilah",
  "Kemuliaan",
  "Mazmur Tanggapan",
  "Bait Pengantar Injil",
  "Persembahan",
  "Kudus",
  "Anak Domba Allah",
  "Komuni",
  "Madah Syukur",
  "Penutup",
  "Adven",
  "Natal",
  "Prapaskah",
  "Paskah",
  "Maria",
  "Umum",
] as const;

export const CANTUS_SIKLUS_OPTIONS = ["A", "B", "C", "I", "II"] as const;

export const CANTUS_MEDIA_TYPES = ["image", "pdf", "audio", "video"] as const;

export type CantusStatusFilter = "published" | "all" | "draft";

export interface CantusDirectoryFilters {
  q: string;
  jenis: string;
  sumber: string;
  kategori: string;
  tag: string;
  nadaDasar: string;
  status: CantusStatusFilter;
}

export function isCantusAdmin(
  me?: { globalRoles?: string[] | null; roles?: string[] | null } | null,
): boolean {
  return Boolean(
    me?.globalRoles?.includes(ROLE_CANTUS_ADMIN) ||
      me?.roles?.includes(ROLE_CANTUS_ADMIN),
  );
}

export function cantusJenisLabel(jenis?: string | null): string {
  switch (jenis) {
    case "lagu":
      return "Lagu Liturgi";
    case "mazmur":
      return "Mazmur & BPI";
    case "profan":
      return "Profan";
    default:
      return jenis || "-";
  }
}

export function slugifyCantus(
  sumber?: string | null,
  nomor?: string | null,
  judul?: string | null,
): string {
  const prefix = (nomor?.trim() || sumber?.trim() || "").trim();
  const title = (judul?.trim() || "").trim();
  const raw = [prefix, title].filter(Boolean).join(" ").toLowerCase();
  const normalized = raw
    .replace(/[^a-z0-9_-]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .replace(/-{2,}/g, "-");
  if (!normalized) return "";
  return normalized.slice(0, 64).replace(/-+$/g, "");
}

export interface MazmurMetaForm {
  perayaan?: string;
  siklusTahun?: string;
  masa?: string;
  refAlkitab?: string;
  ulangan?: string;
  bait?: string;
  bpi?: string;
}

export function parseMazmurMeta(
  meta?: Record<string, unknown> | null,
): MazmurMetaForm {
  if (!meta) return {};
  let bait: string | undefined;
  if (typeof meta.bait === "string") {
    bait = meta.bait;
  } else if (Array.isArray(meta.bait)) {
    bait = meta.bait
      .filter((item): item is string => typeof item === "string")
      .join("\n\n");
  }
  return {
    perayaan: typeof meta.perayaan === "string" ? meta.perayaan : undefined,
    siklusTahun:
      typeof meta.siklus_tahun === "string" ? meta.siklus_tahun : undefined,
    masa: typeof meta.masa === "string" ? meta.masa : undefined,
    refAlkitab:
      typeof meta.ref_alkitab === "string" ? meta.ref_alkitab : undefined,
    ulangan: typeof meta.ulangan === "string" ? meta.ulangan : undefined,
    bait,
    bpi: typeof meta.bpi === "string" ? meta.bpi : undefined,
  };
}

export function buildMazmurMeta(
  form: MazmurMetaForm,
  existingMeta?: Record<string, unknown> | null,
): Record<string, unknown> {
  const next: Record<string, unknown> = { ...(existingMeta ?? {}) };
  const setOrDelete = (key: string, val?: string) => {
    const trimmed = val?.trim();
    if (trimmed) next[key] = trimmed;
    else delete next[key];
  };
  setOrDelete("perayaan", form.perayaan);
  setOrDelete("siklus_tahun", form.siklusTahun);
  setOrDelete("masa", form.masa);
  setOrDelete("ref_alkitab", form.refAlkitab);
  setOrDelete("ulangan", form.ulangan);
  setOrDelete("bait", form.bait);
  setOrDelete("bpi", form.bpi);
  return next;
}

export interface LaguMetaForm {
  birama?: string;
  tempo?: string;
  notAwal?: string;
}

export function parseLaguMeta(
  meta?: Record<string, unknown> | null,
): LaguMetaForm {
  if (!meta) return {};
  return {
    birama: typeof meta.birama === "string" ? meta.birama : undefined,
    tempo: typeof meta.tempo === "string" ? meta.tempo : undefined,
    notAwal: typeof meta.not_awal === "string" ? meta.not_awal : undefined,
  };
}

export function buildLaguMeta(
  form: LaguMetaForm,
  existingMeta?: Record<string, unknown> | null,
): Record<string, unknown> {
  const next: Record<string, unknown> = { ...(existingMeta ?? {}) };
  const setOrDelete = (key: string, val?: string) => {
    const trimmed = val?.trim();
    if (trimmed) next[key] = trimmed;
    else delete next[key];
  };
  setOrDelete("birama", form.birama);
  setOrDelete("tempo", form.tempo);
  setOrDelete("not_awal", form.notAwal);
  return next;
}

export function parseCantusDirectoryFilters(
  params: URLSearchParams,
): CantusDirectoryFilters {
  const rawStatus = params.get("status");
  const status: CantusStatusFilter =
    rawStatus === "all" || rawStatus === "draft" ? rawStatus : "published";
  return {
    q: params.get("q") ?? "",
    jenis: params.get("jenis") ?? "",
    sumber: params.get("sumber") ?? "",
    kategori: params.get("kategori") ?? "",
    tag: params.get("tag") ?? "",
    nadaDasar: params.get("nadaDasar") ?? "",
    status,
  };
}

const CANTUS_SLUG_RE = /^[a-z0-9][a-z0-9_-]{1,63}$/;

export function validateCantusSlug(slug: string): boolean {
  return CANTUS_SLUG_RE.test(slug.trim().toLowerCase());
}

export function validateCantusMediaURL(raw: string): boolean {
  const trimmed = raw.trim();
  if (!trimmed) return true;
  try {
    const parsed = new URL(trimmed);
    return (
      (parsed.protocol === "http:" || parsed.protocol === "https:") &&
      Boolean(parsed.host)
    );
  } catch {
    return false;
  }
}

export function normalizeTagList(tags: string[]): string[] {
  const seen = new Set<string>();
  const out: string[] = [];
  for (const tag of tags) {
    const trimmed = tag.trim();
    if (!trimmed || seen.has(trimmed)) continue;
    seen.add(trimmed);
    out.push(trimmed);
  }
  return out;
}

export interface CantusKreditForm {
  lagu?: string;
  syair?: string;
  aransemen?: string;
}

export function parseCantusKredit(
  kredit?: Record<string, string> | null,
): CantusKreditForm {
  if (!kredit) return {};
  return {
    lagu: kredit.lagu,
    syair: kredit.syair,
    aransemen: kredit.aransemen,
  };
}

export function buildCantusKredit(
  form: CantusKreditForm,
  existingKredit?: Record<string, string> | null,
): Record<string, string> {
  const next: Record<string, string> = { ...(existingKredit ?? {}) };
  const setOrDelete = (key: string, val?: string) => {
    const trimmed = val?.trim();
    if (trimmed) next[key] = trimmed;
    else delete next[key];
  };
  setOrDelete("lagu", form.lagu);
  setOrDelete("syair", form.syair);
  setOrDelete("aransemen", form.aransemen);
  return next;
}

export function cleanCantusMediaList(media: CantusMedia[]): CantusMedia[] {
  return media
    .map((m) => ({
      type: m.type,
      ...(m.title?.trim() ? { title: m.title.trim() } : {}),
      ...(m.s3Key?.trim() ? { s3Key: m.s3Key.trim() } : {}),
      ...(m.viewUrl?.trim() ? { viewUrl: m.viewUrl.trim() } : {}),
      ...(m.downloadUrl?.trim() ? { downloadUrl: m.downloadUrl.trim() } : {}),
    }))
    .filter((m) => Boolean(m.s3Key || m.viewUrl || m.downloadUrl));
}

export function defaultCantusMediaTitleFromFilename(filename: string): string {
  const base = filename.trim().split(/[/\\]/).pop() ?? "";
  return base.replace(/\.[^.]+$/, "");
}

export const DEFAULT_SONG_PARTS = [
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

export type SetlistScopeFilter = "all" | "paroki" | "my_orgs";

function toSongPartCode(label: string): string {
  return label.trim().toLowerCase().replace(/\s+/g, "-");
}

export function resolveSongPartOptions(
  lookups?: Array<{ code?: string; label?: string; active?: boolean }>,
): Array<{ value: string; label: string }> {
  const merged = DEFAULT_SONG_PARTS.map((label) => ({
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

export interface SetlistItemFormValues {
  cantusId: string;
  sumber: string;
  nomor: string;
  judul: string;
  nadaDasar: string;
}

export function mergeCantusIntoLaguForm<T extends SetlistItemFormValues>(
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

export function canCreateParishSetlist(roles?: string[] | null): boolean {
  if (!roles?.length) return false;
  return (
    roles.includes("liturgi:admin") ||
    roles.includes("tenant:paroki-admin") ||
    roles.includes("user:super-admin") ||
    roles.includes("liturgi:kor") ||
    roles.includes("liturgi:organis")
  );
}

export function sortSetlistItems<
  T extends { urutan?: number; createdAt?: string },
>(items?: readonly T[]): T[] {
  return [...(items ?? [])].sort((a, b) => {
    const diff = (a.urutan ?? 0) - (b.urutan ?? 0);
    if (diff !== 0) return diff;
    return (a.createdAt ?? "").localeCompare(b.createdAt ?? "");
  });
}

export function filterSingViewMedia(
  media?: readonly CantusMedia[] | null,
): CantusMedia[] {
  return (media ?? []).filter(
    (m) =>
      (m.type === "pdf" || m.type === "image") &&
      Boolean(m.viewUrl || m.downloadUrl),
  );
}
