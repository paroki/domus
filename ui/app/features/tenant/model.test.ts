import assert from "node:assert/strict";
import test from "node:test";
import {
  canAccessTenantWorkspace,
  canManageTenantsDirectory,
  formatTenantSettingsJson,
  getRefEntitySettingsPath,
  isKeuskupanAdmin,
  isParokiAdmin,
  isSuperAdmin,
  parseTenantSettingsJson,
  ROLE_KEUSKUPAN_ADMIN,
  ROLE_PAROKI_ADMIN,
  ROLE_PAROKI_ADMIN_LEGACY,
  ROLE_SUPER_ADMIN,
  slugifyCode,
  tenantScopeLabel,
  tenantStatusMeta,
  wilayahJenisLabel,
} from "./model";

test("role helpers detect super, keuskupan, and paroki admins including legacy alias", () => {
  assert.equal(isSuperAdmin([ROLE_SUPER_ADMIN]), true);
  assert.equal(isSuperAdmin([ROLE_KEUSKUPAN_ADMIN]), false);

  assert.equal(isKeuskupanAdmin([ROLE_KEUSKUPAN_ADMIN]), true);
  assert.equal(isKeuskupanAdmin([ROLE_PAROKI_ADMIN]), false);

  assert.equal(isParokiAdmin([ROLE_PAROKI_ADMIN]), true);
  assert.equal(isParokiAdmin([ROLE_PAROKI_ADMIN_LEGACY]), true);
  assert.equal(isParokiAdmin(["umat:admin"]), false);

  assert.equal(canAccessTenantWorkspace([ROLE_PAROKI_ADMIN]), true);
  assert.equal(canAccessTenantWorkspace([ROLE_KEUSKUPAN_ADMIN]), true);
  assert.equal(canAccessTenantWorkspace([ROLE_SUPER_ADMIN]), true);
  assert.equal(canAccessTenantWorkspace(["liturgi:admin"]), false);

  assert.equal(canManageTenantsDirectory([ROLE_SUPER_ADMIN]), true);
  assert.equal(canManageTenantsDirectory([ROLE_KEUSKUPAN_ADMIN]), true);
  assert.equal(canManageTenantsDirectory([ROLE_PAROKI_ADMIN]), false);
});

test("scope, status, jenis labels, and slugifyCode format expected Indonesian values", () => {
  assert.equal(tenantScopeLabel("keuskupan"), "Keuskupan");
  assert.equal(tenantScopeLabel("paroki"), "Paroki");

  assert.deepEqual(tenantStatusMeta("active"), {
    label: "Aktif",
    tone: "success",
  });
  assert.deepEqual(tenantStatusMeta("suspended"), {
    label: "Ditangguhkan",
    tone: "warning",
  });

  assert.equal(wilayahJenisLabel("stasi"), "Stasi");
  assert.equal(wilayahJenisLabel("wilayah"), "Wilayah");

  assert.equal(slugifyCode("Wilayah St. Petrus 1!"), "wilayah-st-petrus-1");
});

test("settings JSON helpers and getRefEntitySettingsPath behave safely", () => {
  assert.equal(formatTenantSettingsJson(undefined), "{}");
  assert.equal(formatTenantSettingsJson({ a: 1 }), '{\n  "a": 1\n}');

  assert.deepEqual(parseTenantSettingsJson(""), { ok: true, value: {} });
  assert.deepEqual(parseTenantSettingsJson('{"locale":"id"}'), {
    ok: true,
    value: { locale: "id" },
  });
  assert.equal(parseTenantSettingsJson("[1,2]").ok, false);
  assert.equal(parseTenantSettingsJson("{invalid").ok, false);

  assert.equal(
    getRefEntitySettingsPath({ scopeType: "keuskupan" }),
    "/settings/gerejawi/keuskupan",
  );
  assert.equal(
    getRefEntitySettingsPath({ scopeType: "paroki" }),
    "/settings/gerejawi/paroki",
  );
  assert.equal(getRefEntitySettingsPath(undefined), "/settings/gerejawi");
});
