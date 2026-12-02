import assert from "node:assert/strict";
import { Then, When } from "@cucumber/cucumber";
import { loginAsUser } from "../../support/auth";
import type { DomusWorld } from "../../support/world";

When(
  "I onboard a {string} tenant for {string} with timezone {string}",
  async function (
    this: DomusWorld,
    scopeType: string,
    entityLabel: string,
    timezone: string,
  ) {
    await this.page
      .getByRole("heading", { name: "Aktifkan Tenant Baru" })
      .waitFor({ state: "visible", timeout: 10_000 });
    await this.page
      .locator("#create-tz")
      .waitFor({ state: "visible", timeout: 10_000 });
    const scopeSelect = this.page.locator("#create-scope");
    if ((await scopeSelect.count()) > 0) {
      await scopeSelect.selectOption(scopeType);
    }
    const combobox = this.page.locator(
      scopeType === "keuskupan" ? "#create-keuskupan" : "#create-paroki",
    );
    await combobox.click();
    await combobox.fill(entityLabel);
    const option = this.page.getByRole("option", { name: entityLabel }).first();
    await option.waitFor({ state: "visible", timeout: 10_000 });
    await option.click();
    await this.page.locator("#create-tz").selectOption(timezone);
    await this.page.getByRole("button", { name: "Aktifkan Tenant" }).click();
    await this.page.waitForURL(
      (url) =>
        /^\/tenant\/[^/]+$/.test(url.pathname) &&
        url.pathname !== "/tenant/new",
      { timeout: 10_000 },
    );
  },
);

Then(
  "I see the tenant detail page for {string}",
  async function (this: DomusWorld, name: string) {
    await this.page
      .getByRole("heading", { name })
      .waitFor({ state: "visible", timeout: 10_000 });
    await this.page
      .getByRole("heading", { name: "Identitas Operasional" })
      .waitFor({ state: "visible", timeout: 10_000 });
  },
);

When(
  "I add user to keuskupan {string} with role {string}",
  async function (this: DomusWorld, keuskupanName: string, roleLabel: string) {
    await this.pages.user.users.addToKeuskupan(
      keuskupanName,
      roleLabel as "Admin Keuskupan" | "Anggota Keuskupan",
    );
  },
);

Then(
  "I see user keuskupan membership {string} with role {string}",
  async function (this: DomusWorld, keuskupanName: string, roleLabel: string) {
    await this.pages.user.users.expectKeuskupanMembershipVisible(
      keuskupanName,
      roleLabel as "Admin Keuskupan" | "Anggota Keuskupan",
    );
  },
);

When(
  "I sign in as keuskupan admin {string} named {string} for keuskupan {string}",
  async function (
    this: DomusWorld,
    email: string,
    name: string,
    keuskupanKode: string,
  ) {
    const searchBody = /^\d+$/.test(keuskupanKode)
      ? { filter: { kode: Number(keuskupanKode) }, limit: 20 }
      : { q: keuskupanKode, limit: 20 };
    const searchRes = await this.client.post<{
      data?: Array<{ id?: string; kode?: number; slug?: string }>;
    }>("/ref/keuskupan/search", searchBody);
    const keuskupanId = searchRes.data?.data?.find(
      (k) => String(k.kode) === keuskupanKode || k.slug === keuskupanKode,
    )?.id;
    assert.ok(keuskupanId, `Expected keuskupanId for ${keuskupanKode}`);
    this.activeKeuskupanId = keuskupanId;

    const session = await loginAsUser({
      email,
      name,
      onboarded: true,
      activeKeuskupanId: keuskupanId,
    });
    await this.context.clearCookies();
    await this.context.addCookies(session.cookies);
    this.client.setToken(session.rawToken);
  },
);

When(
  "I click users filter button {string}",
  async function (this: DomusWorld, label: string) {
    await this.page.getByRole("button", { name: label, exact: true }).click();
  },
);
