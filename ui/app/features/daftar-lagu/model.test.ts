import assert from "node:assert/strict";
import test from "node:test";
import { ApiError } from "~/shared/api/client";
import { resolveDaftarLaguError } from "./api/errors";
import {
  canCreateParishDaftarLagu,
  DEFAULT_DAFTAR_LAGU_SONG_PARTS,
  defaultSongPartUrutan,
  mergeCantusIntoDaftarLaguItem,
  resolveSongPartOptions,
  songPartLabel,
  sortDaftarLaguItems,
} from "./model";
import daftarLaguRoutes from "./routes";

test("song part helpers resolve defaults, custom lookups, and urutan", () => {
  assert.equal(DEFAULT_DAFTAR_LAGU_SONG_PARTS.length, 12);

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

test("mergeCantusIntoDaftarLaguItem auto-fills fields and preserves existing when absent", () => {
  const merged = mergeCantusIntoDaftarLaguItem(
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

  const partial = mergeCantusIntoDaftarLaguItem(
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

test("canCreateParishDaftarLagu checks parish, liturgi, kor, and organis roles", () => {
  assert.equal(canCreateParishDaftarLagu(undefined), false);
  assert.equal(canCreateParishDaftarLagu(["user:member"]), false);
  assert.equal(canCreateParishDaftarLagu(["liturgi:kor"]), true);
  assert.equal(canCreateParishDaftarLagu(["liturgi:organis"]), true);
  assert.equal(canCreateParishDaftarLagu(["liturgi:admin"]), true);
  assert.equal(canCreateParishDaftarLagu(["tenant:paroki-admin"]), true);
  assert.equal(canCreateParishDaftarLagu(["user:super-admin"]), true);
});

test("sortDaftarLaguItems sorts by urutan ascending then createdAt", () => {
  const sorted = sortDaftarLaguItems([
    { id: "3", urutan: 2, createdAt: "2026-01-01T10:00:00Z" },
    { id: "1", urutan: 1, createdAt: "2026-01-01T11:00:00Z" },
    { id: "2", urutan: 1, createdAt: "2026-01-01T09:00:00Z" },
  ]);
  assert.deepEqual(
    sorted.map((s) => s.id),
    ["2", "1", "3"],
  );
});

test("resolveDaftarLaguError maps daftar lagu error codes and falls back safely", () => {
  assert.equal(
    resolveDaftarLaguError(
      new ApiError(404, "DAFTAR_LAGU_NOT_FOUND", "not found"),
    ),
    "Daftar Lagu tidak ditemukan.",
  );
  assert.equal(
    resolveDaftarLaguError(
      new ApiError(403, "DAFTAR_LAGU_FORBIDDEN", "forbidden"),
    ),
    "Anda tidak memiliki izin untuk mengelola Daftar Lagu ini.",
  );
  assert.equal(resolveDaftarLaguError(new Error("boom"), "Fallback"), "boom");
  assert.equal(resolveDaftarLaguError(null, "Fallback"), "Fallback");
});

test("daftar lagu routes register static /daftar-lagu/new before /daftar-lagu/:daftarLaguId", () => {
  const paths = daftarLaguRoutes.map((r) => r.path);
  assert.deepEqual(paths, [
    "daftar-lagu",
    "daftar-lagu/new",
    "daftar-lagu/:daftarLaguId",
    "daftar-lagu/:daftarLaguId/edit",
  ]);
});
