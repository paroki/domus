import assert from "node:assert/strict";
import type { Locator } from "playwright";
import { BasePage } from "../base.page";

export class LiturgiPage extends BasePage {
  private async selectMemberFromCombobox(
    container: Locator,
    memberName: string,
    memberQuery?: string,
  ): Promise<void> {
    const combobox = container.locator('input[role="combobox"]');
    await combobox.click();
    if (memberQuery) {
      await combobox.fill(memberQuery);
    }
    const option = container
      .getByRole("option", { name: new RegExp(memberName) })
      .first();
    await option.waitFor({ state: "visible", timeout: 10_000 });
    await option.click();
  }
  async expectSchedulesLoaded(): Promise<void> {
    await this.page
      .getByRole("heading", { name: "Perayaan Liturgi & Jadwal Misa" })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectScheduleInDesktopMatrix(title: string): Promise<void> {
    await this.page.setViewportSize({ width: 1280, height: 800 });
    const table = this.page.locator("table");
    await table.waitFor({ state: "visible", timeout: 10_000 });
    const headers = await table.locator("thead th").allTextContents();
    assert.equal(
      headers.length,
      7,
      `Expected 7 columns in desktop matrix, got ${headers.length}: ${headers.join(", ")}`,
    );
    await table
      .getByRole("link", { name: title, exact: true })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectScheduleInMobileStack(title: string): Promise<void> {
    await this.page.setViewportSize({ width: 375, height: 812 });
    try {
      await this.page
        .locator("table")
        .waitFor({ state: "hidden", timeout: 10_000 });
      const mobileCard = this.page
        .locator("a")
        .filter({ has: this.page.getByRole("heading", { name: title }) });
      await mobileCard.first().waitFor({ state: "visible", timeout: 10_000 });
    } finally {
      await this.page.setViewportSize({ width: 1280, height: 720 });
    }
  }

  async filterSchedulesBy(
    label: "Semua Jadwal" | "Jadwal Tugas Saya" | "Perlu Pengganti",
  ): Promise<void> {
    await this.page.getByRole("button", { name: label, exact: true }).click();
  }

  async openScheduleFromList(title: string): Promise<void> {
    await this.page
      .locator("table")
      .getByRole("link", { name: title, exact: true })
      .click();
    await this.page.waitForURL(/\/event\/[^/?]+/, { timeout: 10_000 });
  }

  async expectMinistriesLoaded(): Promise<void> {
    await this.page
      .getByRole("heading", { name: "Pengaturan 6 Bidang Petugas Liturgi" })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async mapMinistry(
    roleLabel: string,
    opts: { orgName?: string; leaderQuery?: string; leaderName?: string },
  ): Promise<void> {
    const card = this.page.locator("div.flex.flex-col.gap-4.p-5").filter({
      has: this.page.getByRole("heading", { name: roleLabel, exact: true }),
    });
    await card.getByRole("button", { name: "Ubah Pemetaan" }).click();
    const form = card.locator("form");
    await form.waitFor({ state: "visible", timeout: 10_000 });

    if (opts.orgName) {
      const orgSelect = form.locator("select").nth(0);
      await orgSelect
        .locator("option", { hasText: opts.orgName })
        .waitFor({ state: "attached", timeout: 10_000 });
      await orgSelect.selectOption({ label: opts.orgName });
    }

    if (opts.leaderName) {
      await this.selectMemberFromCombobox(
        form,
        opts.leaderName,
        opts.leaderQuery ?? opts.leaderName,
      );
    }

    await form.getByRole("button", { name: "Simpan Pemetaan" }).click();
    await form.waitFor({ state: "detached", timeout: 10_000 });
  }

  async createSchedule(input: {
    title: string;
    location?: string;
    startAt: string;
    endAt: string;
    description?: string;
  }): Promise<string> {
    await this.page
      .getByRole("heading", { name: "Buat Kegiatan", level: 1 })
      .waitFor({ state: "visible", timeout: 10_000 });

    await this.page.getByLabel("Judul Kegiatan").fill(input.title);
    if (input.location) {
      await this.page
        .getByLabel("Lokasi (opsional)", { exact: true })
        .fill(input.location);
    }
    await this.page.getByLabel(/Waktu Mulai/).fill(input.startAt);
    await this.page.getByLabel(/Waktu Selesai/).fill(input.endAt);
    if (input.description) {
      await this.page
        .getByLabel("Deskripsi (opsional)")
        .fill(input.description);
    }

    await this.page.getByRole("button", { name: "Simpan Kegiatan" }).click();
    await this.page.waitForURL(/\/event\/(?!new$)[^/?]+(?:\?.*)?$/, {
      timeout: 10_000,
    });
    await this.expectDetailLoaded(input.title);
    const url = new URL(this.page.url());
    return url.pathname.split("/").pop() ?? "";
  }

  async expectDetailLoaded(title: string): Promise<void> {
    await this.page
      .getByRole("heading", { name: title, level: 1 })
      .waitFor({ state: "visible", timeout: 10_000 });
    await this.page
      .locator("#event-tab-petugas")
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async submitRsvp(choice: "Hadir" | "Mungkin" | "Tidak Hadir"): Promise<void> {
    const eventId = this.currentEventId();
    const rsvpPath = `/event/${eventId}/rsvp`;
    await this.goto(`${rsvpPath}?returnTo=${encodeURIComponent(rsvpPath)}`);
    await this.page.getByRole("radio", { name: choice, exact: true }).click();
    await this.page
      .getByRole("button", { name: "Simpan", exact: true })
      .click();
    await this.page
      .getByRole("button", { name: "Hapus Konfirmasi" })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  private currentEventId(): string {
    const parts = new URL(this.page.url()).pathname.split("/").filter(Boolean);
    const eventIdx = parts.indexOf("event");
    if (eventIdx !== -1 && parts[eventIdx + 1]) return parts[eventIdx + 1];
    const liturgiIdx = parts.indexOf("liturgi");
    if (liturgiIdx !== -1 && parts[liturgiIdx + 1])
      return parts[liturgiIdx + 1];
    return parts[parts.length - 1] ?? "";
  }

  private async ensureManagePetugasPage(): Promise<void> {
    const url = new URL(this.page.url());
    if (!/\/liturgi\/[^/]+\/petugas$/.test(url.pathname)) {
      await this.goto(`/liturgi/${this.currentEventId()}/petugas`);
    }
  }

  async openAddPetugas(): Promise<void> {
    await this.ensureManagePetugasPage();
    await this.page
      .getByRole("link", { name: "Tambah", exact: true })
      .first()
      .click();
    await this.page
      .getByRole("heading", { name: "Tambah Petugas Liturgi", level: 1 })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectAllowedRoleOptions(expectedLabels: string[]): Promise<void> {
    const select = this.page.getByLabel("Bidang Pelayanan");
    await select.waitFor({ state: "visible", timeout: 10_000 });
    const options = await select.locator("option").allTextContents();
    assert.deepEqual(
      options.map((o) => o.trim()),
      expectedLabels,
      `Expected role options ${JSON.stringify(expectedLabels)}, got ${JSON.stringify(options)}`,
    );
  }

  async assignPetugas(input: {
    roleLabel?: string;
    slotLabel?: string;
    mode: "user" | "org" | "manual";
    memberQuery?: string;
    memberName?: string;
    orgName?: string;
    manualName?: string;
  }): Promise<void> {
    if (input.roleLabel) {
      await this.page
        .getByLabel("Bidang Pelayanan")
        .selectOption({ label: input.roleLabel });
    }
    if (input.slotLabel) {
      await this.page
        .getByLabel("Peran / Slot Tugas (opsional)")
        .fill(input.slotLabel);
    }

    const modeButtonLabel =
      input.mode === "user"
        ? "Anggota Terdaftar"
        : input.mode === "org"
          ? "Organisasi / Kelompok Kor"
          : "Nama Manual";
    await this.page
      .getByRole("button", { name: modeButtonLabel, exact: true })
      .click();

    if (input.mode === "user" && input.memberName) {
      await this.selectMemberFromCombobox(
        this.page.locator("form"),
        input.memberName,
        input.memberQuery ?? input.memberName,
      );
    } else if (input.mode === "org" && input.orgName) {
      const orgSelect = this.page.locator("select").filter({
        has: this.page.locator("option", {
          hasText: "Pilih organisasi / kelompok",
        }),
      });
      await orgSelect.selectOption({ label: input.orgName });
    } else if (input.mode === "manual" && input.manualName) {
      await this.page.getByLabel("Nama Petugas").fill(input.manualName);
    }

    await this.page.getByRole("button", { name: "Simpan Petugas" }).click();
    await this.page.waitForURL(/\/(event|liturgi)\/[^/?]+/, {
      timeout: 10_000,
    });
  }

  private petugasRow(slotOrName: string) {
    return this.page
      .locator("li")
      .filter({ has: this.page.getByText(slotOrName, { exact: true }) })
      .first();
  }

  async expectPetugasVisible(slotLabel: string, name: string): Promise<void> {
    const row = this.petugasRow(slotLabel);
    await row.waitFor({ state: "visible", timeout: 10_000 });
    await row.getByText(name, { exact: true }).waitFor({
      state: "visible",
      timeout: 10_000,
    });
  }

  async openRespondForPetugas(slotOrName: string): Promise<void> {
    await this.goto("/?tab=duties");
    const row = this.page
      .locator("div.border-t")
      .filter({ hasText: slotOrName })
      .filter({
        has: this.page.getByRole("link", { name: "Konfirmasi", exact: true }),
      })
      .first();
    await row.waitFor({ state: "visible", timeout: 10_000 });
    await row.getByRole("link", { name: "Konfirmasi", exact: true }).click();
    await this.page
      .getByRole("heading", { name: "Konfirmasi Tugas & Usulan Pengganti" })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async submitDeclineWithSubstitute(input: {
    note: string;
    subMode: "user" | "manual";
    memberQuery?: string;
    memberName?: string;
    substituteName?: string;
  }): Promise<void> {
    await this.page
      .getByRole("button", { name: "Berhalangan", exact: true })
      .click();
    await this.page.getByLabel("Catatan / Alasan (opsional)").fill(input.note);

    if (input.subMode === "user" && input.memberName) {
      await this.page
        .getByRole("button", { name: "Anggota Terdaftar", exact: true })
        .click();
      await this.selectMemberFromCombobox(
        this.page.locator("form"),
        input.memberName,
        input.memberQuery ?? input.memberName,
      );
    } else if (input.subMode === "manual" && input.substituteName) {
      await this.page
        .getByRole("button", { name: "Nama Manual", exact: true })
        .click();
      await this.page
        .getByPlaceholder("Masukkan nama petugas atau kelompok")
        .fill(input.substituteName);
    }

    await this.page.getByRole("button", { name: "Kirim Konfirmasi" }).click();
    await this.page.waitForURL((url) => !url.pathname.endsWith("/respond"), {
      timeout: 10_000,
    });
  }

  async expectSubstituteCallout(
    slotOrName: string,
    substituteName: string,
  ): Promise<void> {
    await this.ensureManagePetugasPage();
    const row = this.petugasRow(slotOrName);
    await row
      .getByText(new RegExp(`Usulan Pengganti.*${substituteName}`))
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async approveSubstitute(slotOrName: string): Promise<void> {
    await this.ensureManagePetugasPage();
    const row = this.petugasRow(slotOrName);
    const btn = row.getByRole("button", { name: "Setujui Pengganti" });
    await btn.click();
    await btn.waitFor({ state: "detached", timeout: 10_000 });
  }

  async createSetlist(title: string): Promise<void> {
    await this.page
      .getByRole("heading", { name: "Buat Setlist Baru", level: 1 })
      .waitFor({ state: "visible", timeout: 10_000 });
    await this.page.getByLabel("Judul Setlist").fill(title);
    await this.page.getByRole("button", { name: "Simpan Setlist" }).click();
    await this.page.waitForURL(/\/cantus\/setlists\/(?!new$)[^/?]+$/, {
      timeout: 10_000,
    });
    await this.page
      .getByRole("heading", { name: title, level: 1 })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async openAddLagu(): Promise<void> {
    await this.page.getByRole("link", { name: "Tambah Lagu" }).first().click();
    await this.page
      .getByRole("heading", { name: "Tambah Lagu ke Setlist" })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async addLaguFromCantus(input: {
    bagian: string;
    searchQuery: string;
    cantusTitle: string;
    expectedSumber: string;
    expectedNomor: string;
    expectedNadaDasar: string;
  }): Promise<void> {
    await this.page
      .getByPlaceholder("Ketik judul atau nomor lagu (minimal 2 huruf)…")
      .fill(input.searchQuery);
    const resultBtn = this.page
      .locator("button")
      .filter({ hasText: input.cantusTitle })
      .first();
    await resultBtn.waitFor({ state: "visible", timeout: 10_000 });
    await resultBtn.click();

    await this.page
      .getByText("Terhubung ke Katalog:", { exact: false })
      .waitFor({ state: "visible", timeout: 10_000 });

    assert.equal(
      await this.page.getByLabel("Sumber").inputValue(),
      input.expectedSumber,
    );
    assert.equal(
      await this.page.getByLabel("Nomor").inputValue(),
      input.expectedNomor,
    );
    assert.equal(
      await this.page.getByLabel("Judul Lagu").inputValue(),
      input.cantusTitle,
    );
    assert.equal(
      await this.page.getByLabel("Nada Dasar").inputValue(),
      input.expectedNadaDasar,
    );

    await this.page.getByLabel("Bagian Liturgi").selectOption(input.bagian);
    await this.page.getByRole("button", { name: "Simpan Lagu" }).click();
    await this.page.waitForURL(/\/cantus\/setlists\/[^/?]+$/, {
      timeout: 10_000,
    });
  }

  async addLaguManual(input: {
    bagian: string;
    judul: string;
    sumber?: string;
    nomor?: string;
    nadaDasar?: string;
    note?: string;
  }): Promise<void> {
    await this.page.getByLabel("Bagian Liturgi").selectOption(input.bagian);
    if (input.sumber) {
      await this.page.getByLabel("Sumber").fill(input.sumber);
    }
    if (input.nomor) {
      await this.page.getByLabel("Nomor").fill(input.nomor);
    }
    await this.page.getByLabel("Judul Lagu").fill(input.judul);
    if (input.nadaDasar) {
      await this.page.getByLabel("Nada Dasar").fill(input.nadaDasar);
    }
    if (input.note) {
      await this.page.getByLabel("Catatan (opsional)").fill(input.note);
    }
    await this.page.getByRole("button", { name: "Simpan Lagu" }).click();
    await this.page.waitForURL(/\/cantus\/setlists\/[^/?]+$/, {
      timeout: 10_000,
    });
  }

  async attachSetlistToEvent(setlistTitle: string): Promise<void> {
    const setlistTab = this.page.locator("#event-tab-setlist");
    await setlistTab.waitFor({ state: "visible", timeout: 10_000 });
    if ((await setlistTab.getAttribute("aria-selected")) !== "true") {
      await setlistTab.click();
    }
    await this.page.waitForURL(/\/event\/[^/?]+\?tab=setlist/, {
      timeout: 10_000,
    });
    const select = this.page.getByLabel("Pilih Setlist");
    const opt = select.locator("option", { hasText: setlistTitle }).first();
    await opt.waitFor({ state: "attached", timeout: 10_000 });
    const val = await opt.getAttribute("value");
    assert.ok(val, `Expected setlist option for ${setlistTitle}`);
    await select.selectOption(val);
    await this.page.getByRole("button", { name: "Tautkan Setlist" }).click();
    await this.page
      .getByText("Setlist berhasil ditautkan ke kegiatan.", { exact: true })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async openSingMode(setlistTitle: string, songTitle: string): Promise<void> {
    await this.page.getByRole("link", { name: "Mode Nyanyi" }).click();
    await this.page.waitForURL(/\/cantus\/setlists\/[^/?]+\/sing$/, {
      timeout: 10_000,
    });
    await this.page
      .getByRole("heading", { name: setlistTitle, level: 1 })
      .waitFor({ state: "visible", timeout: 10_000 });
    await this.page
      .getByRole("heading", { name: "Susunan Lagu" })
      .waitFor({ state: "visible", timeout: 10_000 });
    await this.page
      .getByText(songTitle, { exact: false })
      .first()
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectLaguVisible(
    judul: string,
    opts?: { catalogLinked?: boolean },
  ): Promise<void> {
    await this.page
      .getByText(judul, { exact: true })
      .waitFor({ state: "visible", timeout: 10_000 });
    if (opts?.catalogLinked) {
      await this.page
        .locator("li", { hasText: judul })
        .locator('a[href^="/cantus/"]:not([href^="/cantus/setlists/"])')
        .waitFor({ state: "visible", timeout: 10_000 });
    }
  }
}
