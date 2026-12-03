import assert from "node:assert/strict";
import { BasePage } from "../base.page";

export class LoginPage extends BasePage {
  async expectLoaded(): Promise<void> {
    await this.page
      .getByRole("heading", { name: "Masuk ke Domus" })
      .waitFor({ state: "visible", timeout: 10_000 });
    await this.page
      .getByRole("button", { name: /Sudah Punya Akun/ })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async requestWhatsAppOtp(phone: string): Promise<void> {
    await this.page.getByRole("button", { name: /Sudah Punya Akun/ }).click();
    await this.page.getByLabel("Nomor WhatsApp").fill(phone);
    await this.page.getByRole("button", { name: "Kirim Kode OTP" }).click();
  }

  async requestWhatsAppOtpWithInvite(input: {
    phone: string;
    inviteCode: string;
  }): Promise<void> {
    await this.page.getByRole("button", { name: /User Baru/ }).click();
    await this.page.getByLabel("Kode Undangan").fill(input.inviteCode);
    await this.page.getByRole("button", { name: "Lanjutkan" }).click();
    const targetInput = this.page.getByLabel("Nomor WhatsApp");
    await targetInput.waitFor({ state: "visible", timeout: 10_000 });
    await targetInput.fill(input.phone);
    await Promise.all([
      this.page.waitForResponse(
        (res) =>
          res.url().includes("/api/auth/otp") &&
          res.request().method() === "POST",
      ),
      this.page.getByRole("button", { name: "Kirim Kode OTP" }).click(),
    ]);
  }

  async submitOtpCode(code: string): Promise<void> {
    await this.page.getByLabel("Kode OTP").fill(code);
    await this.page.getByRole("button", { name: "Masuk" }).click();
  }

  async expectErrorAlert(textSubstring: string): Promise<void> {
    const alert = this.page.getByRole("alert");
    await alert.waitFor({ state: "visible", timeout: 10_000 });
    const text = (await alert.textContent()) ?? "";
    assert.ok(
      text.includes(textSubstring),
      `Expected alert "${text}" to include "${textSubstring}"`,
    );
    assert.equal(await this.page.getByLabel("Kode OTP").count(), 0);
  }
}
