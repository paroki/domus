import assert from "node:assert/strict";
import { BasePage } from "../base.page";

export class OrgDetailPage extends BasePage {
  private async selectTab(
    label: "Kepengurusan" | "Anggota" | "Undangan" | "Profil",
  ): Promise<void> {
    const tab = this.page.getByRole("tab", {
      name: new RegExp(`^${label}`),
    });
    await tab.waitFor({ state: "visible", timeout: 10_000 });
    if ((await tab.getAttribute("aria-selected")) !== "true") {
      await tab.click();
    }
  }

  private profileCard() {
    return this.page.locator("div").filter({
      has: this.page.getByRole("heading", { name: "Profil Organisasi" }),
    });
  }

  private inviteRows() {
    return this.page.locator("ul.divide-y > li").filter({
      has: this.page.getByRole("button", { name: "Salin Kode" }),
    });
  }

  async expectLoaded(orgName: string): Promise<void> {
    await this.page
      .getByRole("heading", { name: orgName })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectEditAndDeleteVisibility(options: {
    canEdit: boolean;
    canDelete: boolean;
  }): Promise<void> {
    await this.selectTab("Profil");
    const editBtn = this.profileCard().getByRole("button", {
      name: "Ubah",
    });
    const deleteBtn = this.page.getByRole("button", {
      name: "Hapus Organisasi",
    });

    if (options.canEdit) {
      await editBtn.waitFor({ state: "visible", timeout: 10_000 });
    } else {
      assert.equal(await editBtn.count(), 0);
    }

    if (options.canDelete) {
      await deleteBtn.waitFor({ state: "visible", timeout: 10_000 });
    } else {
      assert.equal(await deleteBtn.count(), 0);
    }
  }

  async updateProfile(input: {
    name?: string;
    description?: string;
    active?: boolean;
  }): Promise<void> {
    await this.selectTab("Profil");
    await this.profileCard().getByRole("button", { name: "Ubah" }).click();
    if (input.name !== undefined) {
      await this.page.getByLabel("Nama Organisasi").fill(input.name);
    }
    if (input.description !== undefined) {
      await this.page.getByLabel("Deskripsi").fill(input.description);
    }
    if (input.active !== undefined) {
      const checkbox = this.page.getByLabel("Organisasi Aktif");
      if (input.active) await checkbox.check();
      else await checkbox.uncheck();
    }
    await this.page.getByRole("button", { name: "Simpan Perubahan" }).click();
    await this.page
      .getByRole("button", { name: "Simpan Perubahan" })
      .waitFor({ state: "detached", timeout: 10_000 });
  }

  async expectDescriptionVisible(text: string): Promise<void> {
    await this.selectTab("Profil");
    await this.page
      .getByText(text, { exact: true })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectRosterReadOnly(memberName: string): Promise<void> {
    await this.selectTab("Anggota");
    await this.page
      .getByRole("heading", { name: "Daftar Anggota" })
      .waitFor({ state: "visible", timeout: 10_000 });
    await this.page
      .getByText(memberName, { exact: true })
      .waitFor({ state: "visible", timeout: 10_000 });

    for (const forbidden of [
      "Tambah Anggota",
      "Ubah Jabatan",
      "Jadikan Admin",
      "Jadikan Anggota",
    ]) {
      assert.equal(
        await this.page.getByRole("button", { name: forbidden }).count(),
        0,
        `Expected "${forbidden}" button not to be rendered on /org/:orgId`,
      );
    }

    await this.selectTab("Profil");
    await this.page
      .getByRole("button", { name: "Keluar dari Organisasi" })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async createInvite(input: {
    code?: string;
    roleLabel?: "Anggota (member)" | "Admin Organisasi (admin)";
    ttlLabel?: string;
    maxUses?: number;
  }): Promise<void> {
    await this.selectTab("Undangan");
    await this.page.getByRole("link", { name: "Buat Kode Undangan" }).click();
    await this.page
      .getByRole("heading", { name: "Buat Kode Undangan" })
      .waitFor({ state: "visible", timeout: 10_000 });

    if (input.code !== undefined) {
      await this.page.getByLabel("Kode Undangan (opsional)").fill(input.code);
    }
    if (input.roleLabel) {
      await this.page
        .getByLabel("Peran Anggota")
        .selectOption({ label: input.roleLabel });
    }
    if (input.ttlLabel) {
      await this.page
        .getByLabel("Masa Berlaku")
        .selectOption({ label: input.ttlLabel });
    }
    if (input.maxUses !== undefined) {
      await this.page
        .getByPlaceholder("Maks. pakai (opsional)")
        .fill(String(input.maxUses));
    }
    await this.page.getByRole("button", { name: "Buat Kode Undangan" }).click();
    await this.page.waitForURL(/\/org\/[^/]+/, { timeout: 10_000 });
    await this.selectTab("Undangan");
    await this.page
      .getByRole("heading", { name: "Kode Undangan", exact: true })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectInviteVisible(options: {
    statusLabel: string;
    maxUsesText?: string;
  }): Promise<string> {
    await this.selectTab("Undangan");
    let row = this.inviteRows().filter({
      has: this.page.getByText(options.statusLabel, { exact: true }),
    });
    if (options.maxUsesText) {
      row = row.filter({ hasText: options.maxUsesText });
    }
    const target = row.first();
    await target.waitFor({ state: "visible", timeout: 10_000 });
    const codeText = await target.locator("span.font-mono").textContent();
    return (codeText ?? "").trim();
  }

  async revokeInvite(code?: string): Promise<void> {
    const rows = this.inviteRows();
    const scope = code ? rows.filter({ hasText: code }) : rows;
    await scope.first().getByRole("button", { name: "Cabut Kode" }).click();
    await this.page
      .getByRole("dialog")
      .getByRole("button", { name: "Cabut Kode" })
      .click();
  }

  async leaveOrganization(): Promise<void> {
    await this.selectTab("Profil");
    await this.page
      .getByRole("button", { name: "Keluar dari Organisasi" })
      .click();
    await this.page
      .getByRole("dialog")
      .getByRole("button", { name: "Keluar dari Organisasi" })
      .click();
  }

  async expectErrorAlert(message: string): Promise<void> {
    await this.page
      .getByRole("alert")
      .filter({ hasText: message })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectInvitesSectionVisible(visible: boolean): Promise<void> {
    if (visible) {
      await this.selectTab("Undangan");
      await this.page
        .getByRole("heading", { name: "Tautan Undangan" })
        .waitFor({ state: "visible", timeout: 10_000 });
    } else {
      assert.equal(
        await this.page.getByRole("tab", { name: /^Undangan/ }).count(),
        0,
      );
      assert.equal(
        await this.page
          .getByRole("heading", { name: "Tautan Undangan" })
          .count(),
        0,
      );
    }
  }

  async expectRosterRestrictedBanner(): Promise<void> {
    await this.page
      .getByRole("heading", { name: "Profil Organisasi" })
      .waitFor({ state: "visible", timeout: 10_000 });
    assert.equal(
      await this.page.getByRole("tab", { name: /^Anggota/ }).count(),
      0,
    );
    assert.equal(
      await this.page.getByRole("heading", { name: "Daftar Anggota" }).count(),
      0,
    );
  }

  private periodeCard() {
    return this.page.locator("div").filter({
      has: this.page.getByRole("heading", { name: "Periode Kepengurusan" }),
    });
  }

  private periodeRow(name: string) {
    return this.periodeCard()
      .locator("ul.divide-y > li")
      .filter({ hasText: name })
      .first();
  }

  private jabatanCard() {
    return this.page.locator("div").filter({
      has: this.page.getByRole("heading", {
        name: "Struktur & Jabatan Organisasi",
      }),
    });
  }

  private jabatanRow(jabatan: string) {
    return this.jabatanCard()
      .locator("ul.divide-y > li")
      .filter({ hasText: jabatan })
      .first();
  }

  async openNewPeriodeForm(): Promise<void> {
    await this.page.getByRole("link", { name: "Tambah Periode" }).click();
    await this.page
      .getByRole("heading", { name: "Tambah Periode Kepengurusan" })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async fillAndSubmitPeriodeForm(input: {
    nama: string;
    kode?: string;
    tanggalMulai: string;
    tanggalSelesai: string;
    isCurrent?: boolean;
  }): Promise<void> {
    await this.page.getByLabel("Nama Periode").fill(input.nama);
    if (input.kode !== undefined) {
      await this.page.getByLabel("Kode Periode").fill(input.kode);
    }
    await this.page.getByLabel("Tanggal Mulai").fill(input.tanggalMulai);
    await this.page.getByLabel("Tanggal Selesai").fill(input.tanggalSelesai);
    if (input.isCurrent !== undefined) {
      const cb = this.page.getByLabel("Jadikan sebagai Periode Aktif saat ini");
      if (input.isCurrent) await cb.check();
      else await cb.uncheck();
    }
    await this.page.getByRole("button", { name: "Simpan Periode" }).click();
  }

  async expectPeriodeVisible(
    name: string,
    options?: { status?: "Terbuka" | "Ditutup"; isCurrent?: boolean },
  ): Promise<void> {
    const row = this.periodeRow(name);
    await row.waitFor({ state: "visible", timeout: 10_000 });
    if (options?.status) {
      await row
        .getByText(options.status, { exact: true })
        .waitFor({ state: "visible", timeout: 10_000 });
    }
    if (options?.isCurrent === true) {
      await row
        .getByText("Periode Aktif", { exact: true })
        .waitFor({ state: "visible", timeout: 10_000 });
    } else if (options?.isCurrent === false) {
      assert.equal(
        await row.getByText("Periode Aktif", { exact: true }).count(),
        0,
        `Expected "${name}" not to have Periode Aktif badge`,
      );
    }
  }

  async expectPeriodeNotVisible(name: string): Promise<void> {
    await this.periodeRow(name).waitFor({
      state: "detached",
      timeout: 10_000,
    });
  }

  async makePeriodeCurrent(name: string): Promise<void> {
    await this.periodeRow(name)
      .getByRole("button", { name: "Jadikan Aktif" })
      .click();
  }

  async togglePeriodeStatus(
    name: string,
    buttonLabel: "Tutup" | "Buka",
  ): Promise<void> {
    await this.periodeRow(name)
      .getByRole("button", { name: new RegExp(`^${buttonLabel}\\b`) })
      .click();
  }

  async deletePeriode(name: string): Promise<void> {
    await this.periodeRow(name).getByRole("button", { name: "Hapus" }).click();
    await this.page
      .getByRole("dialog")
      .getByRole("button", { name: "Hapus" })
      .click();
  }

  async createJabatan(input: {
    parentJabatan?: string;
    jabatan: string;
    source: "member" | "umat" | "manual";
    memberName?: string;
    umatName?: string;
    manualNama?: string;
    urutan?: number;
  }): Promise<void> {
    if (input.parentJabatan) {
      await this.jabatanRow(input.parentJabatan)
        .getByRole("link", { name: "Tambah Sub-Jabatan" })
        .click();
    } else {
      await this.page.getByRole("link", { name: "Tambah Jabatan" }).click();
    }
    await this.page
      .getByRole("heading", { name: "Tambah Jabatan Organisasi" })
      .waitFor({ state: "visible", timeout: 10_000 });

    await this.page.getByLabel("Nama Jabatan").fill(input.jabatan);

    if (input.source === "member") {
      await this.page
        .getByRole("radio", { name: "Pilih dari Anggota Organisasi" })
        .check();
      const select = this.page.getByRole("combobox", {
        name: /Anggota Organisasi/,
      });
      await select.waitFor({ state: "visible", timeout: 10_000 });
      const opt = select
        .locator("option", { hasText: input.memberName ?? "" })
        .first();
      await opt.waitFor({ state: "attached", timeout: 10_000 });
      const val = await opt.getAttribute("value");
      assert.ok(val, `Expected option value for member ${input.memberName}`);
      await select.selectOption(val);
    } else if (input.source === "umat") {
      await this.page
        .getByRole("radio", { name: "Pilih dari Data Umat Paroki" })
        .check();
      if (input.umatName) {
        await this.page.getByLabel("Cari Nama Umat").fill(input.umatName);
      }
      const select = this.page.getByRole("combobox", {
        name: /Pilih Data Umat/,
      });
      const opt = select
        .locator("option", { hasText: input.umatName ?? "" })
        .first();
      await opt.waitFor({ state: "attached", timeout: 10_000 });
      const val = await opt.getAttribute("value");
      assert.ok(val, `Expected option value for umat ${input.umatName}`);
      await select.selectOption(val);
    } else {
      await this.page.getByLabel("Ketik Nama Manual / Kosongkan").check();
      if (input.manualNama !== undefined) {
        await this.page
          .getByLabel(
            "Nama Pengurus (opsional — kosongkan jika jabatan lowong)",
          )
          .fill(input.manualNama);
      }
    }

    if (input.urutan !== undefined) {
      await this.page.getByLabel("Urutan Tampil").fill(String(input.urutan));
    }
    await this.page.getByRole("button", { name: "Simpan Jabatan" }).click();
    await this.page
      .getByRole("heading", { name: "Struktur & Jabatan Organisasi" })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectJabatanVisible(
    jabatan: string,
    holderName?: string,
    isChild = false,
  ): Promise<void> {
    const row = this.jabatanRow(jabatan);
    await row.waitFor({ state: "visible", timeout: 10_000 });
    if (holderName) {
      await row
        .getByText(holderName, { exact: false })
        .waitFor({ state: "visible", timeout: 10_000 });
    }
    if (isChild) {
      await row
        .getByText("↳", { exact: true })
        .waitFor({ state: "visible", timeout: 10_000 });
    }
  }

  async expectJabatanNotVisible(jabatan: string): Promise<void> {
    await this.jabatanRow(jabatan).waitFor({
      state: "detached",
      timeout: 10_000,
    });
  }

  async deleteJabatan(jabatan: string): Promise<void> {
    await this.jabatanRow(jabatan)
      .getByRole("button", { name: "Hapus" })
      .click();
    await this.page
      .getByRole("dialog")
      .getByRole("button", { name: "Hapus" })
      .click();
  }
}
