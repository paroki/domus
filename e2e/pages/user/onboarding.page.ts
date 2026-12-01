import assert from "node:assert/strict";
import { BasePage } from "../base.page";

function isoYearsAgo(years: number): string {
  const d = new Date();
  d.setUTCFullYear(d.getUTCFullYear() - years);
  return d.toISOString().slice(0, 10);
}

export class OnboardingPage extends BasePage {
  async expectLoaded(): Promise<void> {
    await this.page
      .getByRole("heading", { name: "Selamat Datang di Domus" })
      .waitFor({ state: "visible", timeout: 10_000 });
    await this.page
      .getByLabel("Nama lengkap")
      .waitFor({ state: "visible", timeout: 10_000 });
    await this.page
      .getByLabel("Alamat email")
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectBirthDateBounds(): Promise<void> {
    const input = this.page.getByLabel("Tanggal lahir");
    const min = await input.getAttribute("min");
    const max = await input.getAttribute("max");
    assert.equal(min, isoYearsAgo(120));
    assert.equal(max, isoYearsAgo(13));
  }

  async completeBiodataAndFinish(input: {
    name: string;
    email?: string;
    phone?: string;
    gender?: "pria" | "wanita";
    birthDate?: string;
    timezone?: string;
  }): Promise<void> {
    await this.page.getByLabel("Nama lengkap").fill(input.name);
    if (input.email !== undefined) {
      await this.page.getByLabel("Alamat email").fill(input.email);
    }
    if (input.phone !== undefined) {
      await this.page.getByLabel("Nomor telepon (opsional)").fill(input.phone);
    }
    await this.page
      .getByLabel("Jenis kelamin")
      .selectOption(input.gender ?? "pria");
    await this.page
      .getByLabel("Tanggal lahir")
      .fill(input.birthDate ?? "1995-05-10");
    if (input.timezone !== undefined) {
      const tzSelect = this.page.getByLabel("Zona waktu");
      if ((await tzSelect.count()) === 0) {
        await this.page.getByRole("button", { name: "Ubah" }).click();
      }
      await tzSelect.selectOption(input.timezone);
    }

    const finishBtn = this.page.getByRole("button", {
      name: "Simpan & Masuk ke Beranda",
    });
    if ((await finishBtn.count()) > 0) {
      await finishBtn.click();
    } else {
      await this.page.getByRole("button", { name: "Simpan & Lanjut" }).click();
      for (let i = 0; i < 4; i++) {
        if (!new URL(this.page.url()).pathname.startsWith("/onboarding")) {
          break;
        }
        const skipBtn = this.page
          .getByRole("button", { name: /Lewati|Selesai|Beranda/ })
          .first();
        try {
          await Promise.race([
            this.page.waitForURL(
              (url) => !url.pathname.startsWith("/onboarding"),
              { timeout: 5_000 },
            ),
            skipBtn.waitFor({ state: "visible", timeout: 5_000 }),
          ]);
        } catch {
          break;
        }
        if (!new URL(this.page.url()).pathname.startsWith("/onboarding")) {
          break;
        }
        if ((await skipBtn.isVisible()) && (await skipBtn.isEnabled())) {
          await skipBtn.click();
          await this.page
            .waitForURL((url) => !url.pathname.startsWith("/onboarding"), {
              timeout: 2_000,
            })
            .catch(() => {});
        }
      }
    }

    await this.page.waitForURL(
      (url) => !url.pathname.startsWith("/onboarding"),
      { timeout: 10_000 },
    );
  }
}
