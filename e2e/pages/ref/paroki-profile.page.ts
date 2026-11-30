import assert from "node:assert/strict";
import { BasePage } from "../base.page";

export interface ParokiProfileInput {
  timezone?: string;
  logoUrl?: string;
  kopSurat?: string;
}

export class ParokiProfilePage extends BasePage {
  async expectLoaded(): Promise<void> {
    await this.page
      .getByRole("heading", { name: "Identitas Operasional" })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async updateProfile(input: ParokiProfileInput): Promise<void> {
    if (input.timezone !== undefined) {
      await this.page.locator("#tenant-tz").selectOption(input.timezone);
    }
    if (input.logoUrl !== undefined) {
      await this.page.locator("#tenant-logo").fill(input.logoUrl);
    }
    if (input.kopSurat !== undefined) {
      await this.page.locator("#tenant-kop").fill(input.kopSurat);
    }
    await this.page
      .getByRole("button", { name: "Simpan Identitas Operasional" })
      .click();
    await this.expectSavedBanner();
  }

  async expectSavedBanner(): Promise<void> {
    await this.page
      .getByRole("status")
      .filter({ hasText: "Identitas operasional tenant berhasil disimpan." })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectProfileValues(expected: ParokiProfileInput): Promise<void> {
    if (expected.timezone !== undefined) {
      assert.equal(
        await this.page.locator("#tenant-tz").inputValue(),
        expected.timezone,
      );
    }
    if (expected.logoUrl !== undefined) {
      assert.equal(
        await this.page.locator("#tenant-logo").inputValue(),
        expected.logoUrl,
      );
    }
    if (expected.kopSurat !== undefined) {
      assert.equal(
        await this.page.locator("#tenant-kop").inputValue(),
        expected.kopSurat,
      );
    }
  }

  expectFieldValues(expected: ParokiProfileInput): Promise<void> {
    return this.expectProfileValues(expected);
  }
}
