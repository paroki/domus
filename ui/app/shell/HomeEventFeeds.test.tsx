import assert from "node:assert/strict";
import test from "node:test";

import type { LiturgiJadwal } from "~/features/liturgi/api/types";
import {
  groupEventsByHorizon,
  matchDutiesForFeed,
  partitionDutiesForFeed,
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
