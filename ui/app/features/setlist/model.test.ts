import assert from "node:assert/strict";
import test from "node:test";
import { ApiError } from "~/shared/api/client";
import { resolveSetlistError } from "./api/errors";
import {
  canCreateParishSetlist,
  DEFAULT_SETLIST_SONG_PARTS,
  defaultSongPartUrutan,
  mergeCantusIntoSetlistItem,
  resolveSongPartOptions,
  songPartLabel,
  sortSetlistItems,
} from "./model";
import setlistRoutes from "./routes";

test("song part helpers resolve defaults, custom lookups, and urutan", () => {
  assert.equal(DEFAULT_SETLIST_SONG_PARTS.length, 12);

  const options = resolveSongPartOptions([
    { code: "pembuka", label: "Lagu Pembuka", active: true },
    { code: "doa-umat", label: "Doa Umat", active: true },
    { code: "inactive", label: "Inactive Part", active: false },
  ]);

  assert.equal(
    options.find((o) => o.value === "pembuka")?.label,
    "Lagu Pembuka",
  );
  assert.equal(options.find((o) => o.value === "doa-umat")?.label, "Doa Umat");
  assert.equal(
    options.find((o) => o.value === "inactive"),
    undefined,
  );

  assert.equal(songPartLabel("pembuka"), "Pembuka");
  assert.equal(songPartLabel("Pembuka"), "Pembuka");
  assert.equal(songPartLabel("custom-part"), "custom-part");

  assert.equal(defaultSongPartUrutan("pembuka", options), 1);
  assert.equal(defaultSongPartUrutan("penutup", options), 12);
  assert.equal(defaultSongPartUrutan("unknown", options, 99), 99);
});

test("mergeCantusIntoSetlistItem auto-fills fields and preserves existing when absent", () => {
  const merged = mergeCantusIntoSetlistItem(
    {
      cantusId: "",
      sumber: "MB",
      nomor: "100",
      judul: "Lama",
      nadaDasar: "C",
    },
    {
      id: "cantus-1",
      sumber: "PS",
      nomor: "320",
      judul: "Bersoraklah Bagi Tuhan",
      nadaDasar: "D",
    },
  );
  assert.deepEqual(merged, {
    cantusId: "cantus-1",
    sumber: "PS",
    nomor: "320",
    judul: "Bersoraklah Bagi Tuhan",
    nadaDasar: "D",
  });

  const partial = mergeCantusIntoSetlistItem(
    {
      cantusId: "",
      sumber: "MB",
      nomor: "100",
      judul: "Lama",
      nadaDasar: "C",
    },
    { id: "cantus-2", judul: "Lagu Baru" },
  );
  assert.equal(partial.cantusId, "cantus-2");
  assert.equal(partial.sumber, "MB");
  assert.equal(partial.nomor, "100");
  assert.equal(partial.judul, "Lagu Baru");
  assert.equal(partial.nadaDasar, "");
});

test("canCreateParishSetlist checks parish, liturgi, kor, and organis roles", () => {
  assert.equal(canCreateParishSetlist(undefined), false);
  assert.equal(canCreateParishSetlist(["user:member"]), false);
  assert.equal(canCreateParishSetlist(["liturgi:kor"]), true);
  assert.equal(canCreateParishSetlist(["liturgi:organis"]), true);
  assert.equal(canCreateParishSetlist(["liturgi:admin"]), true);
  assert.equal(canCreateParishSetlist(["tenant:paroki-admin"]), true);
  assert.equal(canCreateParishSetlist(["user:super-admin"]), true);
});

test("sortSetlistItems sorts by urutan ascending then createdAt", () => {
  const sorted = sortSetlistItems([
    { id: "3", urutan: 2, createdAt: "2026-01-01T10:00:00Z" },
    { id: "1", urutan: 1, createdAt: "2026-01-01T11:00:00Z" },
    { id: "2", urutan: 1, createdAt: "2026-01-01T09:00:00Z" },
  ]);
  assert.deepEqual(
    sorted.map((s) => s.id),
    ["2", "1", "3"],
  );
});

test("resolveSetlistError maps setlist error codes and falls back safely", () => {
  assert.equal(
    resolveSetlistError(new ApiError(404, "SETLIST_NOT_FOUND", "not found")),
    "Setlist tidak ditemukan.",
  );
  assert.equal(
    resolveSetlistError(new ApiError(403, "SETLIST_FORBIDDEN", "forbidden")),
    "Anda tidak memiliki izin untuk mengelola setlist ini.",
  );
  assert.equal(resolveSetlistError(new Error("boom"), "Fallback"), "boom");
  assert.equal(resolveSetlistError(null, "Fallback"), "Fallback");
});

test("setlist routes register static /setlist/new before /setlist/:setlistId", () => {
  const paths = setlistRoutes.map((r) => r.path);
  assert.deepEqual(paths, [
    "setlist",
    "setlist/new",
    "setlist/:setlistId",
    "setlist/:setlistId/edit",
  ]);
});
