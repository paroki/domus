import assert from "node:assert/strict";
import test from "node:test";

import type { LiturgiJadwal } from "~/features/liturgi/api/types";
import {
  buildUnifiedFeedItems,
  deriveAutoRsvpStatus,
  groupEventsByHorizon,
  matchDutiesForFeed,
  mergeFeedEvents,
  partitionDutiesForFeed,
  summarizeMemberConfirmations,
} from "./HomeEventFeeds";

test("matchDutiesForFeed filters user/substitute/org assignments and puts pending first", () => {
  const jadwalItems: LiturgiJadwal[] = [
    {
      id: "ev-1",
      title: "Misa Pagi",
      petugas: [
        {
          id: "p-confirmed",
          userId: "u-1",
          role: "lektor",
          status: "confirmed",
        },
        { id: "p-other", userId: "u-99", role: "misdinar", status: "assigned" },
      ],
    },
    {
      id: "ev-2",
      title: "Misa Sore",
      petugas: [
        {
          id: "p-sub-user",
          userId: "u-2",
          substituteUserId: "u-1",
          role: "pemazmur",
          status: "assigned",
        },
        {
          id: "p-org",
          orgId: "org-1",
          role: "paduan_suara",
          status: "assigned",
        },
        {
          id: "p-sub-org",
          orgId: "org-9",
          substituteOrgId: "org-2",
          role: "tatib",
          status: "declined",
        },
      ],
    },
  ];

  const matched = matchDutiesForFeed(
    jadwalItems,
    "u-1",
    new Set(["org-1", "org-2"]),
  );

  assert.deepEqual(
    matched.map((item) => item.petugas.id),
    ["p-sub-user", "p-org", "p-confirmed", "p-sub-org"],
  );
});

test("groupEventsByHorizon buckets today, thisWeek, and upcoming in parish timezone", () => {
  const nowMs = Date.parse("2026-12-01T04:00:00Z"); // 11:00 WIB on 2026-12-01
  const items = [
    { id: "e-today", startAt: "2026-12-01T10:00:00Z" },
    { id: "e-week", startAt: "2026-12-05T02:00:00Z" },
    { id: "e-later", startAt: "2026-12-15T02:00:00Z" },
  ];

  const grouped = groupEventsByHorizon(items, nowMs, "Asia/Jakarta");

  assert.deepEqual(
    grouped.map((g) => [g.horizon, g.items.map((i) => i.id)]),
    [
      ["today", ["e-today"]],
      ["thisWeek", ["e-week"]],
      ["upcoming", ["e-later"]],
    ],
  );
});

test("partitionDutiesForFeed splits pending and settled independently", () => {
  const matched = [
    { jadwal: { id: "1" }, petugas: { id: "p1", status: "assigned" } },
    { jadwal: { id: "2" }, petugas: { id: "p2", status: "assigned" } },
    { jadwal: { id: "3" }, petugas: { id: "p3", status: "assigned" } },
    { jadwal: { id: "4" }, petugas: { id: "p4", status: "assigned" } },
    { jadwal: { id: "5" }, petugas: { id: "p5", status: "confirmed" } },
    { jadwal: { id: "6" }, petugas: { id: "p6", status: "declined" } },
  ];

  const result = partitionDutiesForFeed(matched, 4);

  assert.deepEqual(
    result.pending.map((d) => d.petugas.id),
    ["p1", "p2", "p3", "p4"],
  );
  assert.deepEqual(
    result.settled.map((d) => d.petugas.id),
    ["p5", "p6"],
  );
});

test("buildUnifiedFeedItems merges duties and events by eventId and sorts chronologically with duties first on ties", () => {
  const duties = [
    {
      jadwal: { id: "d-late", startAt: "2026-12-02T10:00:00Z" },
      petugas: { id: "p1", status: "assigned" },
    },
    {
      jadwal: { id: "ev-shared", startAt: "2026-12-01T10:00:00Z" },
      petugas: { id: "p2", status: "assigned" },
    },
    {
      jadwal: { id: "ev-shared", startAt: "2026-12-01T10:00:00Z" },
      petugas: { id: "p3", status: "confirmed" },
    },
  ];
  const events = [
    {
      id: "ev-shared",
      title: "Minggu Biasa XXIII",
      startAt: "2026-12-01T10:00:00Z",
    },
    { id: "e-tie", startAt: "2026-12-01T10:00:00Z" },
    { id: "e-early", startAt: "2026-12-01T08:00:00Z" },
  ];

  const unified = buildUnifiedFeedItems(duties, events);

  assert.deepEqual(
    unified.map((item) => ({
      eventId: item.eventId,
      dutyCount: item.duties.length,
      hasEvent: Boolean(item.event),
    })),
    [
      { eventId: "e-early", dutyCount: 0, hasEvent: true },
      { eventId: "ev-shared", dutyCount: 2, hasEvent: true },
      { eventId: "e-tie", dutyCount: 0, hasEvent: true },
      { eventId: "d-late", dutyCount: 1, hasEvent: false },
    ],
  );
});

test("deriveAutoRsvpStatus maps confirmed->going and declined->not_going when RSVP is open", () => {
  assert.equal(
    deriveAutoRsvpStatus({ rsvpEnabled: true, rsvpOpen: true }, "confirmed"),
    "going",
  );
  assert.equal(
    deriveAutoRsvpStatus({ rsvpEnabled: true, rsvpOpen: true }, "declined"),
    "not_going",
  );
  assert.equal(
    deriveAutoRsvpStatus(
      { rsvpEnabled: true, rsvpOpen: true, myRsvp: { status: "going" } },
      "confirmed",
    ),
    null,
  );
  assert.equal(
    deriveAutoRsvpStatus({ rsvpEnabled: true, rsvpOpen: false }, "confirmed"),
    null,
  );
  assert.equal(
    deriveAutoRsvpStatus({ rsvpEnabled: false, rsvpOpen: true }, "declined"),
    null,
  );
});

test("mergeFeedEvents combines org and paroki events without duplicates", () => {
  const orgEvents = [
    { id: "e-org-1", title: "Rapat OMK" },
    { id: "e-shared", title: "Shared" },
  ];
  const parokiEvents = [
    { id: "e-shared", title: "Shared Dup" },
    { id: "e-paroki-1", title: "Misa Syukur Paroki" },
  ];

  const merged = mergeFeedEvents(orgEvents, parokiEvents);

  assert.deepEqual(
    merged.map((e) => e.id),
    ["e-org-1", "e-shared", "e-paroki-1"],
  );
});

test("summarizeMemberConfirmations counts confirmed and declined member responses", () => {
  assert.deepEqual(
    summarizeMemberConfirmations({
      id: "p-org",
      role: "kor",
      status: "assigned",
      orgId: "org-1",
      canConfirmMember: true,
      memberConfirmations: [
        {
          id: "mc-1",
          petugasId: "p-org",
          userId: "u-1",
          userName: "Ana",
          status: "confirmed",
          respondedAt: "2026-12-01T10:00:00Z",
        },
        {
          id: "mc-2",
          petugasId: "p-org",
          userId: "u-2",
          userName: "Budi",
          status: "confirmed",
          respondedAt: "2026-12-01T10:05:00Z",
        },
        {
          id: "mc-3",
          petugasId: "p-org",
          userId: "u-3",
          userName: "Cici",
          status: "declined",
          respondedAt: "2026-12-01T10:10:00Z",
        },
      ],
    }),
    { confirmed: 2, declined: 1 },
  );
  assert.deepEqual(
    summarizeMemberConfirmations({
      id: "p-empty",
      role: "lektor",
      status: "assigned",
    }),
    { confirmed: 0, declined: 0 },
  );
});
