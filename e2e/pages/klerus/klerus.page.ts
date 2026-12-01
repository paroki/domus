import assert from "node:assert/strict";
import { BasePage } from "../base.page";

export class KlerusPage extends BasePage {
  async expectDirectoryLoaded(): Promise<void> {
    await this.page
      .getByRole("heading", { level: 1, name: "Direktori Klerus" })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectScopeChipActive(label: string): Promise<void> {
    const btn = this.page.getByRole("button", { name: label, exact: true });
    await btn.waitFor({ state: "visible", timeout: 10_000 });
    const cls = await btn.getAttribute("class");
    assert.ok(
      cls?.includes("bg-primary"),
      `Expected scope chip "${label}" to be active, got class="${cls}"`,
    );
  }

  async clickScopeChip(label: string): Promise<void> {
    await this.page.getByRole("button", { name: label, exact: true }).click();
  }

  async expectKlerusInDirectory(namaTampilan: string): Promise<void> {
    await this.page
      .getByRole("heading", { level: 2, name: namaTampilan })
      .first()
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async openKlerusFromDirectory(namaTampilan: string): Promise<void> {
    await this.page
      .getByRole("link", { name: new RegExp(namaTampilan) })
      .first()
      .click();
    await this.page.waitForURL(/\/klerus\/[^/]+$/, { timeout: 10_000 });
  }

  async createKlerusWithInitialParokiAssignment(opts: {
    nama: string;
    tahbisan: string;
    jenis: string;
    parokiId: string;
    jabatan: string;
    tanggalMulai: string;
    nomorSk?: string;
  }): Promise<string> {
    await this.page
      .getByRole("heading", { level: 1, name: "Tambah Klerus" })
      .waitFor({ state: "visible", timeout: 10_000 });

    await this.page.locator("#klerus-nama").fill(opts.nama);
    await this.page.locator("#klerus-tahbisan").selectOption(opts.tahbisan);
    await this.page.locator("#klerus-jenis").selectOption(opts.jenis);

    await this.page
      .getByRole("checkbox", { name: "Tambahkan penugasan awal sekarang" })
      .check();

    await this.page.locator("#awal-scope").selectOption("paroki");
    const parokiSelect = this.page.locator("#awal-paroki");
    await parokiSelect
      .locator(`option[value="${opts.parokiId}"]`)
      .waitFor({ state: "attached", timeout: 10_000 });
    await parokiSelect.selectOption(opts.parokiId);

    await this.page.locator("#awal-jabatan").selectOption(opts.jabatan);
    await this.page.locator("#awal-tanggal-mulai").fill(opts.tanggalMulai);
    if (opts.nomorSk) {
      await this.page.locator("#awal-nomor-sk").fill(opts.nomorSk);
    }

    await this.page.getByRole("button", { name: "Simpan Klerus" }).click();
    await this.page.waitForURL(/\/klerus\/(?!new$)[^/]+$/, { timeout: 10_000 });
    const match = this.page.url().match(/\/klerus\/([^/]+)$/);
    assert.ok(match?.[1], `Expected klerus detail URL, got ${this.page.url()}`);
    return match[1];
  }

  async expectDetailTitle(namaTampilan: string): Promise<void> {
    await this.page
      .getByRole("heading", { level: 1, name: namaTampilan })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectPenugasanBadge(
    jabatanLabel: string,
    badgeLabel: "Aktif" | "Riwayat",
  ): Promise<void> {
    const row = this.page
      .locator("div.rounded-xl.border.border-line.bg-canvas")
      .filter({ hasText: jabatanLabel })
      .filter({ hasText: badgeLabel });
    await row.first().waitFor({ state: "visible", timeout: 10_000 });
  }

  async openAddPenugasan(): Promise<void> {
    await this.page.getByRole("link", { name: "Tambah Penugasan" }).click();
    await this.page.waitForURL(/\/klerus\/[^/]+\/penugasan\/new$/, {
      timeout: 10_000,
    });
  }

  async submitPenugasan(opts: {
    parokiId: string;
    jabatan: string;
    tanggalMulai: string;
    nomorSk?: string;
  }): Promise<void> {
    await this.page.locator("#penugasan-scope").selectOption("paroki");
    const parokiSelect = this.page.locator("#penugasan-paroki");
    await parokiSelect
      .locator(`option[value="${opts.parokiId}"]`)
      .waitFor({ state: "attached", timeout: 10_000 });
    await parokiSelect.selectOption(opts.parokiId);
    await this.page.locator("#penugasan-jabatan").selectOption(opts.jabatan);
    await this.page.locator("#penugasan-mulai").fill(opts.tanggalMulai);
    if (opts.nomorSk) {
      await this.page.locator("#penugasan-nomor-sk").fill(opts.nomorSk);
    }
    await this.page.getByRole("button", { name: "Simpan Penugasan" }).click();
    await this.page.waitForURL(/\/klerus\/[^/]+$/, { timeout: 10_000 });
  }
}
