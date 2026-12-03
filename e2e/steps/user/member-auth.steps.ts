import assert from "node:assert/strict";
import { Given, Then, When } from "@cucumber/cucumber";
import {
  bootstrapOrgAdminSession,
  loginAsUser,
  seedOtpCode,
} from "../../support/auth";
import { TestClient } from "../../support/test-client";
import type { DomusWorld } from "../../support/world";

let currentInviteCode = "";
let lastCreatedPat = "";

When(
  "I request WhatsApp OTP on login for {string}",
  async function (this: DomusWorld, phone: string) {
    await this.pages.user.login.requestWhatsAppOtp(phone);
  },
);

Then(
  "I see login error containing {string}",
  async function (this: DomusWorld, text: string) {
    await this.pages.user.login.expectErrorAlert(text);
  },
);

Given(
  "an organization {string} has an active member invite",
  async function (this: DomusWorld, orgName: string) {
    const setupClient = new TestClient();
    const { paroki, org } = await bootstrapOrgAdminSession(setupClient, {
      orgName,
    });
    setupClient.setParokiId(paroki.id);
    const invRes = await setupClient.post<{
      data?: { id?: string; code?: string };
    }>(`/orgs/${org.id}/invites`, {
      role: "member",
      ttlSeconds: 86400,
    });
    assert.equal(invRes.status, 201);
    const code = invRes.data?.data?.code;
    assert.ok(code, "Expected invite code");
    currentInviteCode = code;
    this.activeOrgId = org.id;
    this.activeOrgName = org.name;
  },
);

Given(
  "an organization {string} has an active member invite with code {string}",
  async function (this: DomusWorld, orgName: string, customCode: string) {
    const setupClient = new TestClient();
    const { paroki, org } = await bootstrapOrgAdminSession(setupClient, {
      orgName,
    });
    setupClient.setParokiId(paroki.id);
    const invRes = await setupClient.post<{
      data?: { id?: string; code?: string };
    }>(`/orgs/${org.id}/invites`, {
      code: customCode,
      role: "member",
      ttlSeconds: 86400,
    });
    assert.equal(invRes.status, 201);
    const code = invRes.data?.data?.code;
    assert.ok(code, "Expected invite code");
    currentInviteCode = code;
    this.activeOrgId = org.id;
    this.activeOrgName = org.name;
  },
);

When(
  "I submit invite code {string} on the join page",
  async function (this: DomusWorld, code: string) {
    await this.pages.org.join.submitCodeEntry(code);
  },
);

When(
  "I request WhatsApp OTP on login for {string} with invite code {string}",
  async function (this: DomusWorld, phone: string, inviteCode: string) {
    await this.pages.user.login.requestWhatsAppOtpWithInvite({
      phone,
      inviteCode,
    });
  },
);

When(
  "I submit OTP code {string} on login",
  async function (this: DomusWorld, code: string) {
    await this.pages.user.login.submitOtpCode(code);
  },
);

Given(
  "an organization {string} has a revoked invite",
  async function (this: DomusWorld, orgName: string) {
    const setupClient = new TestClient();
    const { paroki, org } = await bootstrapOrgAdminSession(setupClient, {
      orgName,
    });
    setupClient.setParokiId(paroki.id);
    const invRes = await setupClient.post<{
      data?: { id?: string; code?: string };
    }>(`/orgs/${org.id}/invites`, {
      role: "member",
      ttlSeconds: 86400,
    });
    assert.equal(invRes.status, 201);
    const inviteId = invRes.data?.data?.id;
    const code = invRes.data?.data?.code;
    assert.ok(inviteId && code, "Expected invite id and code");

    const delRes = await setupClient.delete(
      `/orgs/${org.id}/invites/${inviteId}`,
    );
    assert.equal(delRes.status, 204);
    currentInviteCode = code;
    this.activeOrgId = org.id;
    this.activeOrgName = org.name;
  },
);

When("I open the organization invite link", async function (this: DomusWorld) {
  await this.pages.base.goto(`/org/join/${currentInviteCode}`);
});

Then(
  "I see invite preview for {string} with role {string}",
  async function (this: DomusWorld, orgName: string, roleBadge: string) {
    await this.pages.org.join.expectPreviewLoaded(orgName, {
      roleBadge,
    });
  },
);

When(
  "I request guest OTP with email {string}",
  async function (this: DomusWorld, email: string) {
    await this.pages.org.join.requestGuestOtp({
      channel: "email",
      target: email,
    });
  },
);

When(
  "a deterministic OTP {string} is seeded for {string}",
  async function (this: DomusWorld, code: string, email: string) {
    await seedOtpCode(email, code, "email");
  },
);

When(
  "a deterministic WhatsApp OTP {string} is seeded for {string}",
  async function (this: DomusWorld, code: string, phone: string) {
    await seedOtpCode(phone, code, "whatsapp");
  },
);

When(
  "I verify guest OTP {string} for {string}",
  async function (this: DomusWorld, code: string, orgName: string) {
    await this.pages.org.join.verifyGuestOtp(orgName, code);
  },
);

Then("I am redirected to onboarding", async function (this: DomusWorld) {
  await this.pages.base.expectPath("/onboarding");
  await this.pages.user.onboarding.expectLoaded();
});

Then("I see onboarding birth date bounds", async function (this: DomusWorld) {
  await this.pages.user.onboarding.expectBirthDateBounds();
});

When(
  "I complete onboarding with name {string}, phone {string}, gender {string}, and birth date {string}",
  async function (
    this: DomusWorld,
    name: string,
    phone: string,
    gender: string,
    birthDate: string,
  ) {
    await this.pages.user.onboarding.completeBiodataAndFinish({
      name,
      phone,
      gender: gender as "pria" | "wanita",
      birthDate,
    });
  },
);

When(
  "I complete onboarding with name {string}, phone {string}, gender {string}, birth date {string}, and timezone {string}",
  async function (
    this: DomusWorld,
    name: string,
    phone: string,
    gender: string,
    birthDate: string,
    timezone: string,
  ) {
    await this.pages.user.onboarding.completeBiodataAndFinish({
      name,
      phone,
      gender: gender as "pria" | "wanita",
      birthDate,
      timezone,
    });
  },
);

Then(
  "I am on the invited organization detail page {string}",
  async function (this: DomusWorld, orgName: string) {
    assert.ok(this.activeOrgId, "Expected activeOrgId");
    await this.pages.base.expectPath(`/org/${this.activeOrgId}`);
    await this.pages.org.detail.expectLoaded(orgName);
  },
);

Then(
  "I see revoked invite message {string}",
  async function (this: DomusWorld, message: string) {
    await this.pages.org.join.expectInvalidOrRevoked(message);
  },
);

Given(
  "a secondary session exists for {string}",
  async function (this: DomusWorld, email: string) {
    await loginAsUser({ email, name: "Regular User", onboarded: true });
  },
);

Then("I see the profile and security page", async function (this: DomusWorld) {
  await this.pages.user.me.expectLoaded();
});

When(
  "I update my profile to name {string}, phone {string}, gender {string}, and birth date {string}",
  async function (
    this: DomusWorld,
    name: string,
    phone: string,
    gender: string,
    birthDate: string,
  ) {
    await this.pages.user.me.updateProfile({
      name,
      phone,
      gender: gender as "pria" | "wanita",
      birthDate,
    });
  },
);

When(
  "I update my profile to name {string}, phone {string}, gender {string}, birth date {string}, and timezone {string}",
  async function (
    this: DomusWorld,
    name: string,
    phone: string,
    gender: string,
    birthDate: string,
    timezone: string,
  ) {
    await this.pages.user.me.updateProfile({
      name,
      phone,
      gender: gender as "pria" | "wanita",
      birthDate,
      timezone,
    });
  },
);

Then(
  "I see my profile shows gender {string} and birth date {string}",
  async function (this: DomusWorld, gender: string, birthDate: string) {
    await this.pages.user.me.expectProfileValues({ gender, birthDate });
  },
);

Then(
  "I see my profile shows gender {string}, birth date {string}, and timezone {string}",
  async function (
    this: DomusWorld,
    gender: string,
    birthDate: string,
    timezone: string,
  ) {
    await this.pages.user.me.expectProfileValues({
      gender,
      birthDate,
      timezone,
    });
  },
);

Then("I see profile saved message", async function (this: DomusWorld) {
  await this.pages.user.me.expectProfileSaved();
});

Then(
  "I see the device and notification card on profile",
  async function (this: DomusWorld) {
    await this.pages.user.me.expectDeviceNotificationCardVisible();
  },
);

When(
  "I toggle notification channel {string} off",
  async function (this: DomusWorld, label: string) {
    await this.pages.user.me.setNotificationChannel(label, false);
  },
);

When(
  "I toggle notification channel {string} on",
  async function (this: DomusWorld, label: string) {
    await this.pages.user.me.setNotificationChannel(label, true);
  },
);

Then(
  "notification channel {string} is unchecked",
  async function (this: DomusWorld, label: string) {
    await this.pages.user.me.expectNotificationChannelChecked(label, false);
  },
);

Then(
  "notification channel {string} is checked",
  async function (this: DomusWorld, label: string) {
    await this.pages.user.me.expectNotificationChannelChecked(label, true);
  },
);

When("I click test notification button", async function (this: DomusWorld) {
  await this.pages.user.me.sendTestNotification();
});

Then("I see test notification sent message", async function (this: DomusWorld) {
  await this.pages.user.me.expectTestNotificationSent();
});

Then(
  "I see current device session in active sessions",
  async function (this: DomusWorld) {
    await this.pages.user.me.expectCurrentSessionVisible();
  },
);

When("I revoke the secondary session", async function (this: DomusWorld) {
  await this.pages.user.me.revokeOtherSession();
});

Then("I see last linked account protection", async function (this: DomusWorld) {
  await this.pages.user.me.expectLastAccountProtected();
});

When("I log out from header menu", async function (this: DomusWorld) {
  await this.pages.user.me.logout();
});

When(
  "I create a personal access token named {string} with expiry {string}",
  async function (this: DomusWorld, name: string, expiry: string) {
    lastCreatedPat = await this.pages.user.me.createToken(name, expiry);
  },
);

Then(
  "I see the one-time personal access token banner and token {string} in the list",
  async function (this: DomusWorld, name: string) {
    assert.ok(lastCreatedPat.startsWith("dms_"));
    await this.pages.user.me.expectTokenVisible(name);
  },
);

Then(
  "I can authenticate GET {string} with the personal access token",
  async function (this: DomusWorld, apiPath: string) {
    const url = new URL(apiPath, this.page.url()).toString();
    const res = await fetch(url, {
      headers: { Authorization: `Bearer ${lastCreatedPat}` },
    });
    assert.equal(
      res.status,
      200,
      `Expected 200 from ${url}, got ${res.status}`,
    );
  },
);

When(
  "I revoke the personal access token {string}",
  async function (this: DomusWorld, name: string) {
    await this.pages.user.me.revokeToken(name);
  },
);

Then(
  "the personal access token {string} is rejected by {string}",
  async function (this: DomusWorld, _name: string, apiPath: string) {
    const url = new URL(apiPath, this.page.url()).toString();
    const res = await fetch(url, {
      headers: { Authorization: `Bearer ${lastCreatedPat}` },
    });
    assert.equal(
      res.status,
      401,
      `Expected 401 from ${url}, got ${res.status}`,
    );
  },
);

const FIXTURE_PNG_BUFFER = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=",
  "base64",
);

Then(
  "I see the verification CTA card on profile",
  async function (this: DomusWorld) {
    await this.pages.user.me.expectVerifyCtaVisible();
  },
);

Then(
  "I see the verified Data Umat card on profile",
  async function (this: DomusWorld) {
    await this.pages.user.me.expectVerifiedUmatCardVisible();
  },
);

When(
  "I complete KTP-only self-verification for {string} with nik {string}",
  async function (this: DomusWorld, nama: string, nik: string) {
    await this.page.route("**/api/me/verify/extract", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          data: {
            matchStatus: "new",
            extraction: {
              ktp: {
                nama,
                nik,
                jenisKelamin: "pria",
                tempatLahir: "Jakarta",
                tanggalLahir: "1995-05-10",
                alamat: "Jl. Katedral No. 7",
              },
            },
          },
        }),
      });
    });

    await this.page.getByRole("link", { name: "Verifikasi Data Umat" }).click();
    await this.pages.base.expectPath("/me/verify");

    await this.page.getByLabel("Foto KTP *").setInputFiles({
      name: "ktp.png",
      mimeType: "image/png",
      buffer: FIXTURE_PNG_BUFFER,
    });
    await this.page.getByRole("button", { name: "Lanjut ke Tinjauan" }).click();

    await this.page
      .getByText("Pendaftaran data umat baru", { exact: true })
      .waitFor({ state: "visible", timeout: 10_000 });
    await this.page
      .getByRole("button", { name: "Konfirmasi & Simpan" })
      .click();
    await this.pages.base.expectPath("/me");
  },
);

When(
  "I complete Kartu Pelajar and KK self-verification selecting {string} with nomorKk {string}",
  async function (this: DomusWorld, memberNama: string, nomorKk: string) {
    await this.page.route("**/api/me/verify/extract", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          data: {
            matchStatus: "new",
            extraction: {
              kk: {
                nomorKk,
                namaKeluarga: "Keluarga Pelajar E2E",
                alamat: "Jl. Gereja No. 2",
                anggota: [
                  {
                    nama: "Kepala Keluarga E2E",
                    nik: "3174010101702221",
                    hubunganKeluarga: "Kepala Keluarga",
                    jenisKelamin: "pria",
                    tempatLahir: "Jakarta",
                    tanggalLahir: "1970-01-01",
                  },
                  {
                    nama: memberNama,
                    nik: "3174010101082222",
                    hubunganKeluarga: "Anak",
                    jenisKelamin: "wanita",
                    tempatLahir: "Jakarta",
                    tanggalLahir: "2008-05-10",
                  },
                ],
              },
            },
          },
        }),
      });
    });

    await this.pages.base.goto("/me/verify");
    await this.page.getByLabel("Belum punya KTP (pelajar/anak)").check();
    await this.page
      .getByLabel("Foto Kartu Pelajar / KIA (opsional)")
      .setInputFiles({
        name: "kartu-pelajar.png",
        mimeType: "image/png",
        buffer: FIXTURE_PNG_BUFFER,
      });
    await this.page.getByLabel("Foto Kartu Keluarga (KK) *").setInputFiles({
      name: "kk.png",
      mimeType: "image/png",
      buffer: FIXTURE_PNG_BUFFER,
    });
    await this.page.getByRole("button", { name: "Lanjut ke Tinjauan" }).click();

    await this.page.getByRole("radio", { name: `Pilih ${memberNama}` }).check();
    await this.page
      .getByRole("button", { name: "Konfirmasi & Simpan" })
      .click();
    await this.pages.base.expectPath("/me");
  },
);

When(
  "I submit KTP self-verification that hits conflict {string}",
  async function (this: DomusWorld, code: string) {
    await this.page.route("**/api/me/verify/extract", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          data: {
            matchStatus: "conflict",
            extraction: {
              ktp: {
                nama: "Verify Conflict E2E",
                nik: "3174010101909999",
                jenisKelamin: "pria",
                tempatLahir: "Jakarta",
                tanggalLahir: "1990-01-01",
              },
            },
          },
        }),
      });
    });
    await this.page.route("**/api/me/verify/confirm", async (route) => {
      await route.fulfill({
        status: 409,
        contentType: "application/json",
        body: JSON.stringify({
          error: {
            code,
            message: "umat already linked",
          },
        }),
      });
    });

    await this.pages.base.goto("/me/verify");
    await this.page.getByLabel("Foto KTP *").setInputFiles({
      name: "ktp.png",
      mimeType: "image/png",
      buffer: FIXTURE_PNG_BUFFER,
    });
    await this.page.getByRole("button", { name: "Lanjut ke Tinjauan" }).click();
    await this.page
      .getByRole("button", { name: "Konfirmasi & Simpan" })
      .click();
  },
);

Then(
  "I see verification error containing {string}",
  async function (this: DomusWorld, text: string) {
    await this.page
      .getByRole("alert")
      .filter({ hasText: text })
      .waitFor({ state: "visible", timeout: 10_000 });
  },
);
