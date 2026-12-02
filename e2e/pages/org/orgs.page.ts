import assert from "node:assert/strict";
import { BasePage } from "../base.page";

export class OrgsPage extends BasePage {
  private cardFor(name: string) {
    return this.page
      .locator("div.grid > div")
      .filter({ has: this.page.getByRole("link", { name, exact: true }) });
  }

  async expectLoaded(): Promise<void> {
    await this.page
      .getByRole("heading", { name: "Direktori Organisasi" })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectCreateButtonVisible(visible: boolean): Promise<void> {
    const link = this.page.getByRole("link", { name: "Tambah Organisasi" });
    if (visible) {
      await link.waitFor({ state: "visible", timeout: 10_000 });
    } else {
      assert.equal(await link.count(), 0);
    }
  }

  async createOrg(input: {
    kindLabel?: string;
    name: string;
    code?: string;
    parentLabel?: string;
    wilayahLabel?: string;
    lingkunganLabel?: string;
    description?: string;
    selfAssign?: boolean;
    initialAdminEmail?: string;
    initialAdminName?: string;
  }): Promise<void> {
    const createHeading = this.page.getByRole("heading", {
      name: "Tambah Organisasi Baru",
    });
    if ((await createHeading.count()) === 0) {
      await this.page
        .getByRole("link", { name: "Tambah Organisasi" })
        .first()
        .click();
      await createHeading.waitFor({ state: "visible", timeout: 10_000 });
    }
    const submitBtn = this.page.getByRole("button", {
      name: "Simpan Organisasi",
    });

    if (input.kindLabel) {
      await this.page
        .getByLabel("Jenis Organisasi")
        .selectOption({ label: input.kindLabel });
    }
    await this.page.getByLabel("Nama Organisasi").fill(input.name);
    if (input.code !== undefined) {
      await this.page.getByLabel("Kode").fill(input.code);
    }
    if (input.parentLabel) {
      const parentSelect = this.page.getByLabel("Induk Organisasi (opsional)");
      await parentSelect
        .locator("option", { hasText: input.parentLabel })
        .waitFor({ state: "attached", timeout: 10_000 });
      await parentSelect.selectOption({ label: input.parentLabel });
    }
    if (input.wilayahLabel) {
      const wilayahSelect = this.page.getByLabel("Wilayah / Stasi (opsional)");
      await wilayahSelect
        .locator("option", { hasText: input.wilayahLabel })
        .waitFor({ state: "attached", timeout: 10_000 });
      await wilayahSelect.selectOption({ label: input.wilayahLabel });
    }
    if (input.lingkunganLabel) {
      const lingkunganSelect = this.page.getByLabel("Lingkungan (opsional)");
      await lingkunganSelect
        .locator("option", { hasText: input.lingkunganLabel })
        .waitFor({ state: "attached", timeout: 10_000 });
      await lingkunganSelect.selectOption({ label: input.lingkunganLabel });
    }
    if (input.description) {
      await this.page
        .getByLabel("Deskripsi (opsional)")
        .fill(input.description);
    }
    if (input.selfAssign) {
      await this.page.getByLabel("Jadikan saya Admin Organisasi ini").check();
    } else {
      if (input.initialAdminEmail) {
        await this.page
          .getByLabel("Email Admin Awal (opsional)")
          .fill(input.initialAdminEmail);
      }
      if (input.initialAdminName) {
        await this.page
          .getByLabel("Nama Admin Awal (opsional)")
          .fill(input.initialAdminName);
      }
    }

    await Promise.all([
      this.page.waitForResponse(
        (r) => r.url().includes("/api/orgs") && r.request().method() === "POST",
      ),
      submitBtn.click(),
    ]);
    await this.expectLoaded();
  }

  async filterByKind(kindLabel: string): Promise<void> {
    await this.page
      .getByLabel("Semua Jenis")
      .selectOption({ label: kindLabel });
  }

  async search(query: string): Promise<void> {
    await this.page
      .getByPlaceholder("Cari nama atau kode organisasi…")
      .fill(query);
  }

  async toggleMyOrgs(myOrgsOnly: boolean): Promise<void> {
    await this.page
      .getByRole("button", {
        name: myOrgsOnly ? "Organisasi Saya" : "Semua Organisasi",
      })
      .click();
  }

  async expectOrgCardVisible(
    name: string,
    options?: {
      code?: string;
      kindBadge?: string;
      roleBadge?: "Admin Organisasi" | "Anggota";
    },
  ): Promise<void> {
    const card = this.cardFor(name);
    await card.waitFor({ state: "visible", timeout: 10_000 });
    assert.equal(
      await card.getByRole("button", { name: "Masuk sebagai Admin" }).count(),
      0,
    );
    if (options?.code) {
      await card
        .getByText(`#${options.code}`, { exact: true })
        .waitFor({ state: "visible", timeout: 10_000 });
    }
    if (options?.kindBadge) {
      await card
        .getByText(options.kindBadge, { exact: true })
        .waitFor({ state: "visible", timeout: 10_000 });
    }
    if (options?.roleBadge) {
      await card
        .getByText(options.roleBadge, { exact: true })
        .waitFor({ state: "visible", timeout: 10_000 });
    }
  }

  async openOrgDetail(name: string): Promise<void> {
    await this.page.getByRole("link", { name, exact: true }).click();
  }
}
