import assert from "node:assert/strict";
import { BasePage } from "../base.page";

export class OrgJoinPage extends BasePage {
  async submitCodeEntry(code: string): Promise<void> {
    await this.page.getByLabel("Kode Undangan").fill(code);
    await this.page.getByRole("button", { name: "Cek Kode Undangan" }).click();
  }

  async expectPreviewLoaded(
    orgName: string,
    options?: {
      roleBadge?: string;
      statusBadge?: string;
    },
  ): Promise<void> {
    await this.page
      .getByRole("heading", { name: orgName })
      .waitFor({ state: "visible", timeout: 10_000 });
    if (options?.roleBadge) {
      await this.page
        .getByText(options.roleBadge, { exact: true })
        .waitFor({ state: "visible", timeout: 10_000 });
    }
    if (options?.statusBadge) {
      await this.page
        .getByText(options.statusBadge, { exact: true })
        .waitFor({ state: "visible", timeout: 10_000 });
    }
  }

  async expectInvalidOrRevoked(textSubstring: string): Promise<void> {
    const body = this.page.locator("main");
    await body.waitFor({ state: "visible", timeout: 10_000 });
    await this.page
      .getByText(textSubstring, { exact: false })
      .waitFor({ state: "visible", timeout: 10_000 });
    assert.equal(
      await this.page.getByRole("button", { name: /^Gabung ke / }).count(),
      0,
    );
  }

  async requestGuestOtp(input: {
    channel?: "whatsapp" | "email";
    target: string;
  }): Promise<void> {
    const channel = input.channel ?? "email";
    const tabName = channel === "whatsapp" ? "WhatsApp" : "Email";
    const tab = this.page.getByRole("tab", { name: tabName });
    if ((await tab.count()) > 0) {
      await tab.click();
    }
    const label = channel === "whatsapp" ? "Nomor WhatsApp" : "Alamat email";
    await this.page.getByLabel(label).fill(input.target);
    await this.page.getByRole("button", { name: "Kirim Kode OTP" }).click();
    await this.page
      .getByLabel("Kode OTP")
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async verifyGuestOtp(orgName: string, code: string): Promise<void> {
    await this.page.getByLabel("Kode OTP").fill(code);
    await this.page
      .getByRole("button", { name: `Gabung ke ${orgName}` })
      .click();
  }

  async redeemAsAuthenticatedUser(orgName: string): Promise<void> {
    await this.page
      .getByRole("button", { name: `Gabung ke ${orgName}` })
      .click();
  }
}
