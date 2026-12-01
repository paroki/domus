import assert from "node:assert/strict";
import test from "node:test";
import {
  allowedPenugasanScopes,
  canManageKlerus,
  jabatanLabel,
  jabatanOptionsForScope,
  jenisLabel,
  ROLE_KEUSKUPAN_ADMIN,
  ROLE_PAROKI_ADMIN,
  ROLE_SUPER_ADMIN,
  statusLabel,
  statusTone,
  tahbisanLabel,
  toDateInputValue,
  toRfc3339Date,
  validateKlerusCore,
  validatePenugasanInput,
} from "./model";

test("role helpers enforce klerus management and penugasan scope boundaries", () => {
  assert.equal(canManageKlerus(["user:user"]), false);
  assert.equal(canManageKlerus([ROLE_PAROKI_ADMIN]), true);
  assert.equal(canManageKlerus([ROLE_KEUSKUPAN_ADMIN]), true);
  assert.equal(canManageKlerus([ROLE_SUPER_ADMIN]), true);

  assert.deepEqual(allowedPenugasanScopes(["user:user"]), []);
  assert.deepEqual(allowedPenugasanScopes([ROLE_PAROKI_ADMIN]), ["paroki"]);
  assert.deepEqual(allowedPenugasanScopes([ROLE_KEUSKUPAN_ADMIN]), [
    "paroki",
    "kevikepan",
    "keuskupan",
  ]);
  assert.deepEqual(allowedPenugasanScopes([ROLE_SUPER_ADMIN]), [
    "paroki",
    "kevikepan",
    "keuskupan",
  ]);
});

test("jabatanOptionsForScope filters jabatan by scopeType", () => {
  assert.deepEqual(
    jabatanOptionsForScope("paroki").map((o) => o.value),
    [
      "pastor_kepala",
      "pastor_rekan",
      "administrator_paroki",
      "diakon",
      "lainnya",
    ],
  );
  assert.deepEqual(
    jabatanOptionsForScope("kevikepan").map((o) => o.value),
    ["vikep", "lainnya"],
  );
  assert.deepEqual(
    jabatanOptionsForScope("keuskupan").map((o) => o.value),
    ["uskup", "vikjen", "sekjen", "ekonom", "lainnya"],
  );
});

test("label and formatting helpers produce expected Indonesian labels", () => {
  assert.equal(tahbisanLabel("imam"), "Imam");
  assert.equal(jenisLabel("diosesan"), "Diosesan");
  assert.equal(jenisLabel("religius"), "Religius");
  assert.equal(statusLabel("cuti_studi"), "Cuti Studi");
  assert.equal(statusTone("aktif"), "success");
  assert.equal(statusTone("emeritus"), "warning");
  assert.equal(jabatanLabel("pastor_kepala"), "Pastor Kepala Paroki");
  assert.equal(toDateInputValue("2025-08-15T00:00:00Z"), "2025-08-15");
  assert.equal(toRfc3339Date("2025-08-15"), "2025-08-15T00:00:00Z");
  assert.equal(toRfc3339Date(""), undefined);
});

test("validation helpers enforce nama, conditional kongregasi, and penugasan fields", () => {
  assert.match(
    validateKlerusCore({ nama: " ", jenis: "diosesan" }) ?? "",
    /Nama/,
  );
  assert.match(
    validateKlerusCore({
      nama: "Yohanes",
      jenis: "religius",
      kongregasi: "",
    }) ?? "",
    /Kongregasi/,
  );
  assert.equal(
    validateKlerusCore({
      nama: "Yohanes",
      jenis: "religius",
      kongregasi: "SJ",
    }),
    null,
  );
  assert.equal(validateKlerusCore({ nama: "Budi", jenis: "diosesan" }), null);

  assert.match(
    validatePenugasanInput({
      scopeType: "paroki",
      parokiId: "",
      jabatan: "pastor_kepala",
      tanggalMulai: "2025-01-01",
    }) ?? "",
    /Paroki/,
  );
  assert.equal(
    validatePenugasanInput({
      scopeType: "paroki",
      parokiId: "p-1",
      jabatan: "pastor_kepala",
      tanggalMulai: "2025-01-01",
    }),
    null,
  );
});
