import assert from "node:assert/strict";
import test from "node:test";
import { ApiError } from "~/shared/api/client";
import { resolveEventError } from "./api/errors";
import {
  canCreateParishMisa,
  computeEventLifecycle,
  DEFAULT_EVENT_TYPES,
  DEFAULT_PAROKI_TIMEZONE,
  deriveRecurrenceDefaultsFromLocalDatetime,
  EXTEND_COUNT_PRESETS,
  eventTypeLabel,
  formatEventRange,
  formatParokiTimezoneShort,
  formatRecurrenceBadge,
  formatRecurrenceSummary,
  fromLocalDatetimeInputValue,
  isParishMassEvent,
  lifecycleMeta,
  mergeEventTypeOptions,
  parseEventDetailTab,
  recurrenceFreqLabel,
  rsvpStatusMeta,
  scopeMeta,
  toLocalDatetimeInputValue,
} from "./model";
import eventRoutes from "./routes";

test("computeEventLifecycle derives cancelled, completed, ongoing, and upcoming", () => {
  const now = Date.parse("2026-11-21T10:00:00Z");

  assert.equal(
    computeEventLifecycle(
      {
        status: "cancelled",
        startAt: "2026-11-21T09:00:00Z",
        endAt: "2026-11-21T11:00:00Z",
      },
      now,
    ),
    "cancelled",
  );
  assert.equal(
    computeEventLifecycle(
      {
        status: "scheduled",
        startAt: "2026-11-21T07:00:00Z",
        endAt: "2026-11-21T09:00:00Z",
      },
      now,
    ),
    "completed",
  );
  assert.equal(
    computeEventLifecycle(
      {
        status: "scheduled",
        startAt: "2026-11-21T09:00:00Z",
        endAt: "2026-11-21T11:00:00Z",
      },
      now,
    ),
    "ongoing",
  );
  assert.equal(
    computeEventLifecycle(
      {
        status: "scheduled",
        startAt: "2026-11-21T12:00:00Z",
        endAt: "2026-11-21T14:00:00Z",
      },
      now,
    ),
    "upcoming",
  );
});

test("metadata helpers return expected Indonesian labels and Badge tones", () => {
  assert.deepEqual(lifecycleMeta("upcoming"), {
    label: "Akan Datang",
    tone: "neutral",
  });
  assert.deepEqual(lifecycleMeta("ongoing"), {
    label: "Berlangsung",
    tone: "success",
  });
  assert.deepEqual(lifecycleMeta("completed"), {
    label: "Selesai",
    tone: "neutral",
  });
  assert.deepEqual(lifecycleMeta("cancelled"), {
    label: "Dibatalkan",
    tone: "danger",
  });

  assert.deepEqual(scopeMeta("organisasi"), {
    label: "Internal Organisasi",
    tone: "warning",
  });
  assert.deepEqual(scopeMeta("paroki"), {
    label: "Paroki",
    tone: "info",
  });
  assert.deepEqual(scopeMeta("terbuka"), {
    label: "Terbuka (Publik)",
    tone: "success",
  });

  assert.deepEqual(rsvpStatusMeta("going"), {
    label: "Hadir",
    tone: "success",
  });
  assert.deepEqual(rsvpStatusMeta("maybe"), {
    label: "Mungkin",
    tone: "warning",
  });
  assert.deepEqual(rsvpStatusMeta("not_going"), {
    label: "Tidak Hadir",
    tone: "danger",
  });
});

test("datetime-local conversion helpers round-trip valid ISO timestamps in paroki timezone", () => {
  const iso = "2026-11-21T08:30:00.000Z";
  assert.equal(DEFAULT_PAROKI_TIMEZONE, "Asia/Makassar");
  assert.equal(formatParokiTimezoneShort("Asia/Jakarta"), "WIB");
  assert.equal(formatParokiTimezoneShort("Asia/Makassar"), "WITA");
  assert.equal(formatParokiTimezoneShort("Asia/Jayapura"), "WIT");
  assert.equal(formatParokiTimezoneShort(undefined), "WITA");

  const localWita = toLocalDatetimeInputValue(iso, "Asia/Makassar");
  assert.equal(localWita, "2026-11-21T16:30");
  assert.equal(fromLocalDatetimeInputValue(localWita, "Asia/Makassar"), iso);

  const localWib = toLocalDatetimeInputValue(iso, "Asia/Jakarta");
  assert.equal(localWib, "2026-11-21T15:30");
  assert.equal(fromLocalDatetimeInputValue(localWib, "Asia/Jakarta"), iso);

  assert.equal(toLocalDatetimeInputValue(undefined), "");
  assert.equal(fromLocalDatetimeInputValue(""), "");

  const range = formatEventRange(
    "2026-12-01T00:00:00Z",
    "2026-12-01T01:30:00Z",
    "Asia/Makassar",
  );
  assert.match(range, /WITA$/);
  assert.match(range, /08[.:]00/);
});

test("resolveEventError maps known event error codes and falls back safely", () => {
  assert.equal(
    resolveEventError(new ApiError(409, "EVENT_RSVP_CLOSED", "closed")),
    "Konfirmasi kehadiran (RSVP) untuk kegiatan ini sudah ditutup.",
  );
  assert.equal(
    resolveEventError(new ApiError(403, "EVENT_FORBIDDEN", "forbidden")),
    "Anda tidak memiliki izin untuk mengakses atau mengelola kegiatan ini.",
  );
  assert.equal(
    resolveEventError(
      new ApiError(422, "EVENT_NOT_RECURRING", "not recurring"),
    ),
    "Kegiatan ini bukan bagian dari seri berulang.",
  );
  assert.equal(
    resolveEventError(new ApiError(409, "SERIES_CHANGED", "changed")),
    "Seri kegiatan telah berubah oleh pengguna lain. Muat ulang halaman lalu coba lagi.",
  );
  assert.equal(
    resolveEventError(
      new ApiError(422, "VALIDATION_ERROR", "validation failed", undefined, [
        {
          field: "count",
          code: "RECURRENCE_LIMIT_EXCEEDED",
          message: "too many occurrences",
        },
      ]),
    ),
    "Jumlah pertemuan melebihi batas maksimal seri (maksimal 52 per perpanjangan atau 260 pertemuan mendatang).",
  );
  assert.equal(resolveEventError(new Error("boom"), "Fallback"), "Fallback");

  const newCodes = [
    "EVENT_CAPACITY_FULL",
    "EVENT_CHECKIN_CLOSED",
    "EVENT_REGISTRATION_CLOSED",
    "EVENT_RSVP_NOT_GOING",
    "EVENT_ALREADY_CHECKED_IN",
    "EVENT_GUEST_NOT_FOUND",
    "EVENT_GUEST_NOT_APPROVED",
    "EVENT_GUEST_REJECTED",
    "EVENT_GUEST_CONFLICT",
    "EVENT_INVALID_TICKET",
    "EVENT_PUBLIC_GUEST_DISABLED",
    "EVENT_VENUE_QR_PRIVATE",
  ];
  for (const code of newCodes) {
    const msg = resolveEventError(new ApiError(400, code, "raw"));
    assert.notEqual(
      msg,
      "raw",
      `Expected mapped Indonesian message for ${code}`,
    );
    assert.ok(msg.length > 0);
  }
});

test("event type helpers merge built-in defaults and custom lookups", () => {
  assert.equal(DEFAULT_EVENT_TYPES.length, 8);
  const merged = mergeEventTypeOptions([
    { code: "misa", label: "Perayaan Ekaristi" },
    { code: "ziarah", label: "Ziarah Rohani" },
  ]);
  assert.equal(
    merged.find((o) => o.code === "misa")?.label,
    "Perayaan Ekaristi",
  );
  assert.equal(merged.find((o) => o.code === "ziarah")?.label, "Ziarah Rohani");
  assert.equal(eventTypeLabel("misa"), "Misa / Ekaristi");
  assert.equal(
    eventTypeLabel("ziarah", [{ code: "ziarah", label: "Ziarah Rohani" }]),
    "Ziarah Rohani",
  );
  assert.equal(eventTypeLabel("custom_code"), "custom_code");
});

test("event routes register /event/new before /event/:eventId/extend and /event/:eventId/rsvp", () => {
  const paths = eventRoutes.map((r) => r.path);
  assert.deepEqual(paths, [
    "event",
    "event/new",
    "event/:eventId/extend",
    "event/:eventId/rsvp",
    "event/:eventId/checkin",
    "event/:eventId/checkin/poster",
  ]);
});

test("recurrence helpers format Indonesian frequency labels and series badges", () => {
  assert.equal(recurrenceFreqLabel("daily"), "Harian");
  assert.equal(recurrenceFreqLabel("weekly"), "Mingguan");
  assert.equal(recurrenceFreqLabel("monthly"), "Bulanan");
  assert.deepEqual([...EXTEND_COUNT_PRESETS], [4, 12, 26, 52]);
  assert.equal(
    formatRecurrenceBadge({
      seriesId: "s-1",
      recurrenceFreq: "weekly",
      seriesIndex: 2,
      seriesCount: 12,
    }),
    "Mingguan · #2/12",
  );
  assert.equal(formatRecurrenceBadge({ recurrenceFreq: "weekly" }), null);
});

test("formatRecurrenceSummary formats daily, weekly, monthly, and recurrenceUntil patterns", () => {
  assert.equal(formatRecurrenceSummary({}), null);

  assert.equal(
    formatRecurrenceSummary({ recurrenceFreq: "daily", recurrenceInterval: 1 }),
    "Setiap hari",
  );
  assert.equal(
    formatRecurrenceSummary({ recurrenceFreq: "daily", recurrenceInterval: 3 }),
    "Setiap 3 hari",
  );

  assert.equal(
    formatRecurrenceSummary({
      recurrenceFreq: "weekly",
      recurrenceByWeekday: ["FR"],
    }),
    "Setiap minggu (Jumat)",
  );
  assert.equal(
    formatRecurrenceSummary({
      recurrenceFreq: "weekly",
      recurrenceInterval: 2,
      recurrenceByWeekday: ["TU", "TH"],
    }),
    "Setiap 2 minggu (Selasa, Kamis)",
  );

  assert.equal(
    formatRecurrenceSummary(
      {
        recurrenceFreq: "monthly",
        startAt: "2026-05-15T10:00:00Z",
      },
      "Asia/Makassar",
    ),
    "Setiap bulan (tanggal 15)",
  );
  assert.equal(
    formatRecurrenceSummary({
      recurrenceFreq: "monthly",
      recurrenceWeekOfMonth: 1,
      recurrenceByWeekday: ["FR"],
    }),
    "Setiap bulan (Jumat pertama)",
  );
  assert.equal(
    formatRecurrenceSummary({
      recurrenceFreq: "monthly",
      recurrenceInterval: 2,
      recurrenceWeekOfMonth: 4,
      recurrenceByWeekday: ["WE"],
    }),
    "Setiap 2 bulan (Rabu keempat)",
  );
  assert.equal(
    formatRecurrenceSummary({
      recurrenceFreq: "monthly",
      recurrenceWeekOfMonth: -1,
      recurrenceByWeekday: ["SU"],
      recurrenceUntil: "2026-12-31T15:59:59Z",
    }),
    "Setiap bulan (Minggu terakhir) · sampai 31 Des 2026",
  );
});

test("deriveRecurrenceDefaultsFromLocalDatetime derives weekday and weekOfMonth", () => {
  assert.equal(deriveRecurrenceDefaultsFromLocalDatetime(""), null);
  assert.deepEqual(
    deriveRecurrenceDefaultsFromLocalDatetime("2026-05-01T18:00"),
    { weekday: "FR", weekOfMonth: 1 },
  );
  assert.deepEqual(
    deriveRecurrenceDefaultsFromLocalDatetime("2026-05-29T18:00"),
    { weekday: "FR", weekOfMonth: -1 },
  );
});

test("unified event detail helpers identify parish mass, creation role, and tab parsing", () => {
  assert.equal(isParishMassEvent(undefined), false);
  assert.equal(isParishMassEvent({ orgId: null, jenis: "misa" }), true);
  assert.equal(isParishMassEvent({ orgId: "org-1", jenis: "misa" }), false);
  assert.equal(isParishMassEvent({ orgId: null, jenis: "rapat" }), false);

  assert.equal(canCreateParishMisa(undefined), false);
  assert.equal(canCreateParishMisa([]), false);
  assert.equal(canCreateParishMisa(["user:member"]), false);
  assert.equal(canCreateParishMisa(["liturgi:admin"]), true);
  assert.equal(canCreateParishMisa(["tenant:paroki-admin"]), true);
  assert.equal(canCreateParishMisa(["user:super-admin"]), true);

  assert.equal(
    parseEventDetailTab("petugas", ["info", "petugas", "setlist", "rsvp"]),
    "petugas",
  );
  assert.equal(
    parseEventDetailTab("setlist", ["info", "petugas", "setlist", "rsvp"]),
    "setlist",
  );
  assert.equal(
    parseEventDetailTab("dokumen", ["info", "dokumen", "rsvp"]),
    "dokumen",
  );
  assert.equal(parseEventDetailTab("setlist", ["info", "rsvp"]), "info");
  assert.equal(parseEventDetailTab("lagu", ["info", "setlist"]), "info");
  assert.equal(parseEventDetailTab("daftar-lagu", ["info", "setlist"]), "info");
  assert.equal(parseEventDetailTab(null, ["info", "rsvp"]), "info");
  assert.equal(parseEventDetailTab("unknown", ["info"]), "info");
});
