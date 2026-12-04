import assert from "node:assert/strict";
import test from "node:test";
import {
  buildCantusKredit,
  buildLaguMeta,
  buildMazmurMeta,
  canCreateParishSetlist,
  cantusJenisLabel,
  cleanCantusMediaList,
  DEFAULT_SONG_PARTS,
  defaultCantusMediaTitleFromFilename,
  defaultSongPartUrutan,
  filterSingViewMedia,
  isCantusAdmin,
  mergeCantusIntoLaguForm,
  normalizeTagList,
  parseCantusDirectoryFilters,
  parseCantusKredit,
  parseLaguMeta,
  parseMazmurMeta,
  ROLE_CANTUS_ADMIN,
  resolveSongPartOptions,
  slugifyCantus,
  songPartLabel,
  sortSetlistItems,
  validateCantusMediaURL,
  validateCantusSlug,
} from "./model";
import cantusRoutes from "./routes";

test("isCantusAdmin checks globalRoles and roles for cantus:admin", () => {
  assert.equal(isCantusAdmin({ globalRoles: [ROLE_CANTUS_ADMIN] }), true);
  assert.equal(isCantusAdmin({ roles: [ROLE_CANTUS_ADMIN] }), true);
  assert.equal(isCantusAdmin({ roles: ["user:super-admin"] }), false);
  assert.equal(isCantusAdmin(null), false);
});

test("cantusJenisLabel formats known jenis values", () => {
  assert.equal(cantusJenisLabel("lagu"), "Lagu Liturgi");
  assert.equal(cantusJenisLabel("mazmur"), "Mazmur & BPI");
  assert.equal(cantusJenisLabel("profan"), "Profan");
  assert.equal(cantusJenisLabel(""), "-");
});

test("slugifyCantus builds deterministic lowercase slug <= 64 chars", () => {
  assert.equal(
    slugifyCantus("PS", "PS-320", "Tuhan Kasihanilah Kami!"),
    "ps-320-tuhan-kasihanilah-kami",
  );
  assert.equal(
    slugifyCantus("MB", "", "Madah Syukur Agung"),
    "mb-madah-syukur-agung",
  );
  const longSlug = slugifyCantus(
    "PS",
    "PS-999",
    "Lagu Yang Sangat Panjang Sekali Untuk Menguji Batas Maksimum Enam Puluh Empat Karakter",
  );
  assert.ok(longSlug.length <= 64);
  assert.match(longSlug, /^[a-z0-9][a-z0-9_-]{1,63}$/);
});

test("parseMazmurMeta and buildMazmurMeta preserve unknown keys", () => {
  const existing = { custom_key: "keep-me", masa: "Adven" };
  const built = buildMazmurMeta(
    {
      perayaan: "Minggu Adven I",
      siklusTahun: "A",
      refAlkitab: "Mzm 25:4-5",
      ulangan: "Kepada-Mu ya Tuhan",
      bpi: "Alleluya",
    },
    existing,
  );
  assert.equal(built.custom_key, "keep-me");
  assert.equal(built.siklus_tahun, "A");
  assert.equal(built.masa, undefined);

  const parsed = parseMazmurMeta(built);
  assert.equal(parsed.perayaan, "Minggu Adven I");
  assert.equal(parsed.siklusTahun, "A");
  assert.equal(parsed.refAlkitab, "Mzm 25:4-5");
  assert.equal(parsed.ulangan, "Kepada-Mu ya Tuhan");
  assert.equal(parsed.bpi, "Alleluya");
});

test("parseLaguMeta and buildLaguMeta preserve unknown keys", () => {
  const built = buildLaguMeta(
    { birama: "4/4", tempo: "Andante", notAwal: "1=D" },
    { source_note: "edisi 2020" },
  );
  assert.equal(built.source_note, "edisi 2020");
  assert.equal(built.not_awal, "1=D");

  const parsed = parseLaguMeta(built);
  assert.equal(parsed.birama, "4/4");
  assert.equal(parsed.tempo, "Andante");
  assert.equal(parsed.notAwal, "1=D");
});

test("parseCantusDirectoryFilters parses URLSearchParams with published default", () => {
  const defaults = parseCantusDirectoryFilters(new URLSearchParams());
  assert.equal(defaults.status, "published");
  assert.equal(defaults.jenis, "");

  const custom = parseCantusDirectoryFilters(
    new URLSearchParams("q=syukur&jenis=lagu&tag=Adven&status=draft"),
  );
  assert.equal(custom.q, "syukur");
  assert.equal(custom.jenis, "lagu");
  assert.equal(custom.tag, "Adven");
  assert.equal(custom.status, "draft");

  const all = parseCantusDirectoryFilters(new URLSearchParams("status=all"));
  assert.equal(all.status, "all");
});

test("validateCantusSlug, validateCantusMediaURL, and normalizeTagList enforce constraints", () => {
  assert.equal(validateCantusSlug("ps-320-tuhan"), true);
  assert.equal(validateCantusSlug("a"), false);
  assert.equal(validateCantusSlug("Invalid Slug!"), false);

  assert.equal(validateCantusMediaURL(""), true);
  assert.equal(validateCantusMediaURL("https://cdn.example.com/a.pdf"), true);
  assert.equal(validateCantusMediaURL("http://localhost:8080/a.mp3"), true);
  assert.equal(validateCantusMediaURL("javascript:alert(1)"), false);
  assert.equal(validateCantusMediaURL("data:text/plain,hi"), false);
  assert.equal(validateCantusMediaURL("/relative.pdf"), false);

  assert.deepEqual(normalizeTagList(["adven", " ", "adven", "tahun-a"]), [
    "adven",
    "tahun-a",
  ]);
});

test("parseCantusKredit and buildCantusKredit preserve extra keys", () => {
  const built = buildCantusKredit(
    { lagu: "Antonius", syair: "Tim PS", aransemen: "" },
    { penerjemah: "Yohanes" },
  );
  assert.equal(built.penerjemah, "Yohanes");
  assert.equal(built.lagu, "Antonius");
  assert.equal(built.aransemen, undefined);

  const parsed = parseCantusKredit(built);
  assert.equal(parsed.lagu, "Antonius");
  assert.equal(parsed.syair, "Tim PS");
  assert.equal(parsed.aransemen, undefined);
});

test("cleanCantusMediaList preserves s3Key without manual URLs and filters empty rows", () => {
  const cleaned = cleanCantusMediaList([
    { type: "pdf", title: "  Partitur ", s3Key: " cantus/2026/05/a.pdf " },
    { type: "audio", title: "Kosong", viewUrl: "", downloadUrl: "" },
    {
      type: "video",
      viewUrl: " https://example.com/v.mp4 ",
      downloadUrl: " https://example.com/d.mp4 ",
    },
  ]);
  assert.deepEqual(cleaned, [
    { type: "pdf", title: "Partitur", s3Key: "cantus/2026/05/a.pdf" },
    {
      type: "video",
      viewUrl: "https://example.com/v.mp4",
      downloadUrl: "https://example.com/d.mp4",
    },
  ]);
});

test("defaultCantusMediaTitleFromFilename strips extension", () => {
  assert.equal(
    defaultCantusMediaTitleFromFilename("Partitur SATB.pdf"),
    "Partitur SATB",
  );
  assert.equal(defaultCantusMediaTitleFromFilename("lagu.mp3"), "lagu");
});

test("parseMazmurMeta supports array bait", () => {
  const parsed = parseMazmurMeta({ bait: ["Bait 1", "Bait 2"] });
  assert.equal(parsed.bait, "Bait 1\n\nBait 2");
});

test("song part helpers resolve defaults, custom lookups, and urutan", () => {
  assert.equal(DEFAULT_SONG_PARTS.length, 12);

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

test("mergeCantusIntoLaguForm auto-fills fields and preserves existing when absent", () => {
  const merged = mergeCantusIntoLaguForm(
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

  const partial = mergeCantusIntoLaguForm(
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

test("canCreateParishSetlist and sortSetlistItems behave consistently", () => {
  assert.equal(canCreateParishSetlist(undefined), false);
  assert.equal(canCreateParishSetlist(["user:member"]), false);
  assert.equal(canCreateParishSetlist(["liturgi:kor"]), true);
  assert.equal(canCreateParishSetlist(["liturgi:organis"]), true);
  assert.equal(canCreateParishSetlist(["liturgi:admin"]), true);
  assert.equal(canCreateParishSetlist(["tenant:paroki-admin"]), true);
  assert.equal(canCreateParishSetlist(["user:super-admin"]), true);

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

test("filterSingViewMedia keeps only pdf and image entries with viewable URLs", () => {
  const filtered = filterSingViewMedia([
    { type: "pdf", title: "Partitur", viewUrl: "https://s3.example.com/a.pdf" },
    {
      type: "image",
      title: "Halaman 1",
      downloadUrl: "https://s3.example.com/a.png",
    },
    {
      type: "audio",
      title: "Latihan",
      viewUrl: "https://s3.example.com/a.mp3",
    },
    { type: "video", title: "Video", viewUrl: "https://s3.example.com/a.mp4" },
    { type: "pdf", title: "Tanpa URL" },
  ]);
  assert.equal(filtered.length, 2);
  assert.deepEqual(
    filtered.map((m) => m.type),
    ["pdf", "image"],
  );
  assert.deepEqual(filterSingViewMedia(null), []);
});

test("cantus routes register all /cantus/setlists* routes before /cantus/:cantusId", () => {
  const paths = cantusRoutes.map((r) => r.path);
  const dynamicIdx = paths.indexOf("cantus/:cantusId");
  assert.ok(dynamicIdx > 0);
  const setlistPaths = paths.filter((p) => p?.startsWith("cantus/setlists"));
  assert.equal(setlistPaths.length, 8);
  for (const p of setlistPaths) {
    assert.ok(
      paths.indexOf(p) < dynamicIdx,
      `${p} must appear before cantus/:cantusId`,
    );
  }
});
