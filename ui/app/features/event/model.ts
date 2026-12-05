import type { BadgeTone } from "~/shared/ui/Badge";

export type EventLifecycle = "upcoming" | "ongoing" | "completed" | "cancelled";
export type EventScope = "organisasi" | "paroki" | "terbuka";
export type EventStatus = "scheduled" | "cancelled";
export type RSVPStatus = "going" | "maybe" | "not_going";
export type RecurrenceFreq = "daily" | "weekly" | "monthly";
export type EventApplyTo = "single" | "future";
export type WeekdayCode = "MO" | "TU" | "WE" | "TH" | "FR" | "SA" | "SU";
export type WeekOfMonth = 1 | 2 | 3 | 4 | -1;

export const MAX_RECURRENCE_OCCURRENCES = 52;
export const EXTEND_COUNT_PRESETS = [4, 12, 26, 52] as const;

export const WEEKDAY_CODES: readonly WeekdayCode[] = [
  "MO",
  "TU",
  "WE",
  "TH",
  "FR",
  "SA",
  "SU",
];

export const WEEKDAY_SHORT_LABELS: Record<WeekdayCode, string> = {
  MO: "Sen",
  TU: "Sel",
  WE: "Rab",
  TH: "Kam",
  FR: "Jum",
  SA: "Sab",
  SU: "Min",
};

export const WEEKDAY_LABELS: Record<WeekdayCode, string> = {
  MO: "Senin",
  TU: "Selasa",
  WE: "Rabu",
  TH: "Kamis",
  FR: "Jumat",
  SA: "Sabtu",
  SU: "Minggu",
};

export const WEEK_OF_MONTH_OPTIONS: readonly WeekOfMonth[] = [1, 2, 3, 4, -1];

export const WEEK_OF_MONTH_LABELS: Record<WeekOfMonth, string> = {
  1: "Pertama",
  2: "Kedua",
  3: "Ketiga",
  4: "Keempat",
  [-1]: "Terakhir",
};

const JS_DAY_TO_WEEKDAY_CODE: readonly WeekdayCode[] = [
  "SU",
  "MO",
  "TU",
  "WE",
  "TH",
  "FR",
  "SA",
];

/**
 * Derives default weekly weekday and monthly nth-weekday position from a
 * YYYY-MM-DD(THH:mm) local datetime input string.
 */
export function deriveRecurrenceDefaultsFromLocalDatetime(localVal: string): {
  weekday: WeekdayCode;
  weekOfMonth: WeekOfMonth;
} | null {
  const match = /^(\d{4})-(\d{2})-(\d{2})/.exec(localVal.trim());
  if (!match) return null;
  const year = Number(match[1]);
  const month = Number(match[2]);
  const day = Number(match[3]);
  const d = new Date(year, month - 1, day);
  if (
    Number.isNaN(d.getTime()) ||
    d.getFullYear() !== year ||
    d.getMonth() !== month - 1 ||
    d.getDate() !== day
  ) {
    return null;
  }
  const weekday = JS_DAY_TO_WEEKDAY_CODE[d.getDay()] ?? "MO";
  const nth = Math.ceil(day / 7);
  const weekOfMonth: WeekOfMonth =
    nth >= 1 && nth <= 4 ? (nth as 1 | 2 | 3 | 4) : -1;
  return { weekday, weekOfMonth };
}

export function recurrenceFreqLabel(freq?: string): string {
  switch (freq) {
    case "daily":
      return "Harian";
    case "weekly":
      return "Mingguan";
    case "monthly":
      return "Bulanan";
    default:
      return freq || "";
  }
}

export function formatRecurrenceBadge(event: {
  seriesId?: string;
  recurrenceFreq?: string;
  seriesIndex?: number;
  seriesCount?: number;
}): string | null {
  if (!event.seriesId || !event.recurrenceFreq) return null;
  const label = recurrenceFreqLabel(event.recurrenceFreq);
  if (event.seriesIndex && event.seriesCount) {
    return `${label} · #${event.seriesIndex}/${event.seriesCount}`;
  }
  return label;
}

export function formatRecurrenceSummary(
  event: {
    recurrenceFreq?: string;
    recurrenceInterval?: number;
    recurrenceByWeekday?: string[];
    recurrenceWeekOfMonth?: number;
    recurrenceUntil?: string;
    startAt?: string;
  },
  timeZone = DEFAULT_PAROKI_TIMEZONE,
): string | null {
  const freq = event.recurrenceFreq;
  if (!freq) return null;

  const interval =
    event.recurrenceInterval && event.recurrenceInterval > 1
      ? event.recurrenceInterval
      : 1;

  let base: string;
  if (freq === "daily") {
    base = interval === 1 ? "Setiap hari" : `Setiap ${interval} hari`;
  } else if (freq === "weekly") {
    const prefix =
      interval === 1 ? "Setiap minggu" : `Setiap ${interval} minggu`;
    const days = (event.recurrenceByWeekday ?? [])
      .map((code) => WEEKDAY_LABELS[code as WeekdayCode] ?? code)
      .filter(Boolean);
    base = days.length > 0 ? `${prefix} (${days.join(", ")})` : prefix;
  } else if (freq === "monthly") {
    const prefix = interval === 1 ? "Setiap bulan" : `Setiap ${interval} bulan`;
    const wom = event.recurrenceWeekOfMonth;
    const firstDayCode = event.recurrenceByWeekday?.[0];
    if (wom != null && firstDayCode) {
      const ordinal = WEEK_OF_MONTH_LABELS[wom as WeekOfMonth]?.toLowerCase();
      const dayLabel =
        WEEKDAY_LABELS[firstDayCode as WeekdayCode] ?? firstDayCode;
      base = ordinal
        ? `${prefix} (${dayLabel} ${ordinal})`
        : `${prefix} (${dayLabel})`;
    } else if (event.startAt) {
      const start = new Date(event.startAt);
      if (!Number.isNaN(start.getTime())) {
        const dayNum = Number(getTimeZoneParts(start, timeZone).day);
        base = `${prefix} (tanggal ${dayNum})`;
      } else {
        base = `${prefix} (tanggal yang sama)`;
      }
    } else {
      base = `${prefix} (tanggal yang sama)`;
    }
  } else {
    base = recurrenceFreqLabel(freq);
  }

  if (event.recurrenceUntil) {
    const until = new Date(event.recurrenceUntil);
    if (!Number.isNaN(until.getTime())) {
      const untilLabel = new Intl.DateTimeFormat("id-ID", {
        day: "numeric",
        month: "short",
        year: "numeric",
        timeZone,
      }).format(until);
      return `${base} · sampai ${untilLabel}`;
    }
  }

  return base;
}

export interface EventTypeOption {
  code: string;
  label: string;
}

export const DEFAULT_EVENT_TYPES: readonly EventTypeOption[] = [
  { code: "misa", label: "Misa / Ekaristi" },
  { code: "ibadat", label: "Ibadat" },
  { code: "rapat", label: "Rapat" },
  { code: "latihan", label: "Latihan" },
  { code: "rekoleksi", label: "Rekoleksi / Retret" },
  { code: "katekese", label: "Katekese / Pembinaan" },
  { code: "bakti-sosial", label: "Bakti Sosial" },
  { code: "lainnya", label: "Lainnya" },
];

export function mergeEventTypeOptions(
  lookups?: Array<{ code?: string; label?: string }>,
): EventTypeOption[] {
  const byCode = new Map<string, string>();
  for (const item of DEFAULT_EVENT_TYPES) {
    byCode.set(item.code, item.label);
  }
  for (const row of lookups ?? []) {
    const code = row.code?.trim().toLowerCase();
    const label = row.label?.trim();
    if (code && label) {
      byCode.set(code, label);
    }
  }
  return Array.from(byCode, ([code, label]) => ({ code, label }));
}

export function eventTypeLabel(
  code?: string,
  lookups?: Array<{ code?: string; label?: string }>,
): string {
  if (!code) return "";
  const normalized = code.trim().toLowerCase();
  const matched = (lookups ?? []).find(
    (row) => row.code?.trim().toLowerCase() === normalized && row.label?.trim(),
  );
  if (matched?.label) return matched.label.trim();
  const def = DEFAULT_EVENT_TYPES.find((item) => item.code === normalized);
  return def?.label ?? code;
}

export function computeEventLifecycle(
  event: { status?: string; startAt?: string; endAt?: string },
  nowMs = Date.now(),
): EventLifecycle {
  if (event.status === "cancelled") {
    return "cancelled";
  }
  const startMs = event.startAt ? new Date(event.startAt).getTime() : NaN;
  const endMs = event.endAt ? new Date(event.endAt).getTime() : NaN;
  if (!Number.isNaN(endMs) && nowMs > endMs) {
    return "completed";
  }
  if (
    !Number.isNaN(startMs) &&
    !Number.isNaN(endMs) &&
    nowMs >= startMs &&
    nowMs <= endMs
  ) {
    return "ongoing";
  }
  return "upcoming";
}

export function lifecycleMeta(lifecycle: EventLifecycle): {
  label: string;
  tone: BadgeTone;
} {
  switch (lifecycle) {
    case "upcoming":
      return { label: "Akan Datang", tone: "neutral" };
    case "ongoing":
      return { label: "Berlangsung", tone: "success" };
    case "completed":
      return { label: "Selesai", tone: "neutral" };
    case "cancelled":
      return { label: "Dibatalkan", tone: "danger" };
  }
}

export function scopeMeta(scope: string): {
  label: string;
  tone: BadgeTone;
} {
  switch (scope) {
    case "organisasi":
      return { label: "Internal Organisasi", tone: "warning" };
    case "paroki":
      return { label: "Paroki", tone: "info" };
    case "terbuka":
      return { label: "Terbuka (Publik)", tone: "success" };
    default:
      return { label: scope, tone: "neutral" };
  }
}

export function rsvpStatusMeta(status: string): {
  label: string;
  tone: BadgeTone;
} {
  switch (status) {
    case "going":
      return { label: "Hadir", tone: "success" };
    case "maybe":
      return { label: "Mungkin", tone: "warning" };
    case "not_going":
      return { label: "Tidak Hadir", tone: "danger" };
    default:
      return { label: status, tone: "neutral" };
  }
}

export const DEFAULT_PAROKI_TIMEZONE = "Asia/Makassar";

export function formatParokiTimezoneShort(tz?: string): string {
  switch (tz) {
    case "Asia/Jakarta":
      return "WIB";
    case "Asia/Makassar":
      return "WITA";
    case "Asia/Jayapura":
      return "WIT";
    default:
      return tz || "WITA";
  }
}

function getTimeZoneParts(date: Date, timeZone: string) {
  const parts = new Intl.DateTimeFormat("en-CA", {
    timeZone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hour12: false,
  }).formatToParts(date);
  const get = (type: Intl.DateTimeFormatPartTypes) =>
    parts.find((p) => p.type === type)?.value ?? "00";
  const hour = get("hour") === "24" ? "00" : get("hour");
  return {
    year: get("year"),
    month: get("month"),
    day: get("day"),
    hour,
    minute: get("minute"),
    second: get("second"),
  };
}

export function toLocalDatetimeInputValue(
  iso?: string,
  timeZone = DEFAULT_PAROKI_TIMEZONE,
): string {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  const p = getTimeZoneParts(d, timeZone);
  return `${p.year}-${p.month}-${p.day}T${p.hour}:${p.minute}`;
}

export function fromLocalDatetimeInputValue(
  localVal: string,
  timeZone = DEFAULT_PAROKI_TIMEZONE,
): string {
  if (!localVal) return "";
  const match = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})(?::(\d{2}))?$/.exec(
    localVal,
  );
  if (!match) {
    const d = new Date(localVal);
    return Number.isNaN(d.getTime()) ? "" : d.toISOString();
  }
  const [, y, m, day, h, min, sec = "00"] = match;
  const utcGuess = Date.UTC(
    Number(y),
    Number(m) - 1,
    Number(day),
    Number(h),
    Number(min),
    Number(sec),
  );
  const p = getTimeZoneParts(new Date(utcGuess), timeZone);
  const tzAsUtc = Date.UTC(
    Number(p.year),
    Number(p.month) - 1,
    Number(p.day),
    Number(p.hour),
    Number(p.minute),
    Number(p.second),
  );
  const actualUtc = utcGuess - (tzAsUtc - utcGuess);
  return new Date(actualUtc).toISOString();
}

export function formatEventRange(
  startAt?: string,
  endAt?: string,
  timeZone = DEFAULT_PAROKI_TIMEZONE,
): string {
  if (!startAt) return "";
  const start = new Date(startAt);
  if (Number.isNaN(start.getTime())) return "";
  const tzShort = formatParokiTimezoneShort(timeZone);
  const dateFmt = new Intl.DateTimeFormat("id-ID", {
    weekday: "short",
    day: "numeric",
    month: "short",
    year: "numeric",
    timeZone,
  });
  const timeFmt = new Intl.DateTimeFormat("id-ID", {
    hour: "2-digit",
    minute: "2-digit",
    timeZone,
  });
  if (!endAt) {
    return `${dateFmt.format(start)}, ${timeFmt.format(start)} ${tzShort}`;
  }
  const end = new Date(endAt);
  if (Number.isNaN(end.getTime())) {
    return `${dateFmt.format(start)}, ${timeFmt.format(start)} ${tzShort}`;
  }
  const sp = getTimeZoneParts(start, timeZone);
  const ep = getTimeZoneParts(end, timeZone);
  const sameDay =
    sp.year === ep.year && sp.month === ep.month && sp.day === ep.day;
  if (sameDay) {
    return `${dateFmt.format(start)} · ${timeFmt.format(start)} – ${timeFmt.format(end)} ${tzShort}`;
  }
  return `${dateFmt.format(start)}, ${timeFmt.format(start)} – ${dateFmt.format(end)}, ${timeFmt.format(end)} ${tzShort}`;
}

export type EventDetailTab =
  | "info"
  | "petugas"
  | "setlist"
  | "dokumen"
  | "rsvp";

export function isParishMassEvent(ev?: {
  orgId?: string | null;
  jenis?: string | null;
}): boolean {
  return Boolean(ev && !ev.orgId && ev.jenis === "misa");
}

export function canCreateParishMisa(roles?: string[] | null): boolean {
  if (!roles?.length) return false;
  return (
    roles.includes("liturgi:admin") ||
    roles.includes("tenant:paroki-admin") ||
    roles.includes("user:super-admin")
  );
}

export function parseEventDetailTab(
  raw: string | null,
  allowedTabs: readonly EventDetailTab[],
): EventDetailTab {
  if (raw && allowedTabs.includes(raw as EventDetailTab)) {
    return raw as EventDetailTab;
  }
  return allowedTabs[0] ?? "info";
}
