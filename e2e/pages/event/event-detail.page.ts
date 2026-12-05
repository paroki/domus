import assert from "node:assert/strict";
import { BasePage } from "../base.page";

export class EventDetailPage extends BasePage {
  async expectLoaded(title: string): Promise<void> {
    await this.page
      .getByRole("heading", { name: title, level: 1 })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectBadges(badges: string[]): Promise<void> {
    for (const badge of badges) {
      await this.page
        .locator("span")
        .filter({ hasText: new RegExp(`^${badge}$`) })
        .first()
        .waitFor({ state: "visible", timeout: 10_000 });
    }
  }

  async expectLocationVisible(location: string): Promise<void> {
    await this.page
      .getByText(location, { exact: true })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectTimezoneVisible(tzLabel: string): Promise<void> {
    await this.page
      .getByText(tzLabel, { exact: false })
      .first()
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectSummaryDenominatorText(text: string): Promise<void> {
    await this.page
      .getByText(text, { exact: false })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectAdminActionsVisible(visible: boolean): Promise<void> {
    const editBtn = this.page.getByRole("button", {
      name: "Ubah",
      exact: true,
    });
    const deleteBtn = this.page.getByRole("button", { name: "Hapus Kegiatan" });
    if (visible) {
      await editBtn.waitFor({ state: "visible", timeout: 10_000 });
      await deleteBtn.waitFor({ state: "visible", timeout: 10_000 });
    } else {
      assert.equal(await editBtn.count(), 0);
      assert.equal(await deleteBtn.count(), 0);
    }
  }

  async editEvent(input: {
    title?: string;
    jenisLabel?: string;
    location?: string;
    visibilityLabel?: "Publik Paroki" | "Internal Organisasi";
    description?: string;
    rsvpEnabled?: boolean;
    scope?: "single" | "future";
  }): Promise<void> {
    await this.page.getByRole("button", { name: "Ubah", exact: true }).click();
    const form = this.page.locator("form").filter({
      has: this.page.getByRole("button", { name: "Simpan Perubahan" }),
    });
    await form.waitFor({ state: "visible", timeout: 10_000 });

    if (input.title !== undefined) {
      await form.getByLabel("Judul Kegiatan").fill(input.title);
    }
    if (input.jenisLabel !== undefined) {
      await form
        .getByLabel("Jenis Kegiatan")
        .selectOption({ label: input.jenisLabel });
    }
    if (input.location !== undefined) {
      await form.getByLabel("Lokasi", { exact: true }).fill(input.location);
    }
    if (input.visibilityLabel) {
      const visSelect = form.getByLabel("Jangkauan");
      if (await visSelect.isEnabled()) {
        await visSelect.selectOption({ label: input.visibilityLabel });
      }
    }
    if (input.description !== undefined) {
      await form.getByLabel("Deskripsi").fill(input.description);
    }
    if (input.rsvpEnabled !== undefined) {
      const checkbox = form.getByLabel("Aktifkan konfirmasi kehadiran");
      if (input.rsvpEnabled) await checkbox.check();
      else await checkbox.uncheck();
    }
    if (input.scope) {
      const scopeLabel =
        input.scope === "future"
          ? "Kegiatan ini dan semua jadwal berikutnya"
          : "Hanya kegiatan ini";
      await form.getByLabel(scopeLabel).check();
    }

    await form.getByRole("button", { name: "Simpan Perubahan" }).click();
    await form.waitFor({ state: "detached", timeout: 10_000 });
  }

  async editNote(note: string): Promise<void> {
    await this.openTab("dokumen");
    await this.page
      .getByRole("button", { name: /^(Tambah Notulensi|Ubah Catatan)$/ })
      .click();
    const form = this.page.locator("form").filter({
      has: this.page.getByRole("button", { name: "Simpan Catatan" }),
    });
    await form.waitFor({ state: "visible", timeout: 10_000 });
    await form.locator("textarea").fill(note);
    await form.getByRole("button", { name: "Simpan Catatan" }).click();
    await form.waitFor({ state: "detached", timeout: 10_000 });
  }

  async expectNoteVisible(note: string): Promise<void> {
    await this.openTab("dokumen");
    await this.page
      .getByText(note, { exact: true })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectLocationUrlLink(url: string): Promise<void> {
    const link = this.page.getByRole("link", {
      name: "Tautan Lokasi / Rapat",
    });
    await link.waitFor({ state: "visible", timeout: 10_000 });
    const href = await link.getAttribute("href");
    assert.equal(href, url);
  }

  async verifyIcsDownload(
    expectedSummary: string,
    expectedLocationUrl?: string,
  ): Promise<void> {
    await this.page.getByRole("button", { name: "Aksi lainnya" }).click();
    const link = this.page.getByRole("menuitem", {
      name: "Simpan ke Kalender",
    });
    await link.waitFor({ state: "visible", timeout: 10_000 });
    const href = await link.getAttribute("href");
    await this.page.keyboard.press("Escape");
    if (!href?.endsWith("/ics")) {
      assert.fail(`expected /ics href, got ${href}`);
    }
    const resp = await this.page.request.get(href);
    assert.equal(resp.status(), 200);
    const contentType = resp.headers()["content-type"] ?? "";
    assert.ok(
      contentType.includes("text/calendar"),
      `expected text/calendar, got ${contentType}`,
    );
    const body = await resp.text();
    assert.ok(body.includes("BEGIN:VCALENDAR"), "missing BEGIN:VCALENDAR");
    assert.ok(body.includes("BEGIN:VEVENT"), "missing BEGIN:VEVENT");
    assert.ok(
      body.includes(`SUMMARY:${expectedSummary}`),
      `missing SUMMARY:${expectedSummary}`,
    );
    if (expectedLocationUrl) {
      assert.ok(
        body.includes(`URL:${expectedLocationUrl}`),
        `missing URL:${expectedLocationUrl}`,
      );
    }
  }

  async cancelEvent(): Promise<void> {
    await this.ensureInfoTab();
    await this.page.getByRole("button", { name: "Batalkan Kegiatan" }).click();
    const dialog = this.page.getByRole("dialog");
    await dialog.waitFor({ state: "visible", timeout: 10_000 });
    await dialog.getByRole("button", { name: "Batalkan Kegiatan" }).click();
    await dialog.waitFor({ state: "detached", timeout: 10_000 });
  }

  async rescheduleEvent(): Promise<void> {
    await this.ensureInfoTab();
    await this.page.getByRole("button", { name: "Jadwalkan Kembali" }).click();
    const dialog = this.page.getByRole("dialog");
    await dialog.waitFor({ state: "visible", timeout: 10_000 });
    await dialog.getByRole("button", { name: "Jadwalkan Kembali" }).click();
    await dialog.waitFor({ state: "detached", timeout: 10_000 });
  }

  async deleteEvent(scope?: "single" | "future"): Promise<void> {
    await this.ensureInfoTab();
    await this.page.getByRole("button", { name: "Hapus Kegiatan" }).click();
    const dialog = this.page.getByRole("dialog");
    await dialog.waitFor({ state: "visible", timeout: 10_000 });
    if (scope) {
      const scopeLabel =
        scope === "future"
          ? "Kegiatan ini dan semua jadwal berikutnya"
          : "Hanya kegiatan ini";
      await dialog.getByLabel(scopeLabel).check();
    }
    await dialog.getByRole("button", { name: "Hapus Kegiatan" }).click();
  }

  async openTab(
    tabId: "info" | "petugas" | "setlist" | "dokumen",
  ): Promise<void> {
    const tab = this.page.locator(`#event-tab-${tabId}`);
    await tab.waitFor({ state: "visible", timeout: 10_000 });
    if ((await tab.getAttribute("aria-selected")) !== "true") {
      await tab.click();
    }
  }

  private currentEventId(): string {
    const parts = new URL(this.page.url()).pathname.split("/").filter(Boolean);
    const idx = parts.indexOf("event");
    if (idx !== -1 && parts[idx + 1]) return parts[idx + 1];
    return parts[parts.length - 1] ?? "";
  }

  private async openRsvpPage(): Promise<string> {
    const eventId = this.currentEventId();
    const rsvpPath = `/event/${eventId}/rsvp`;
    if (!new URL(this.page.url()).pathname.endsWith("/rsvp")) {
      await this.goto(`${rsvpPath}?returnTo=${encodeURIComponent(rsvpPath)}`);
    }
    return eventId;
  }

  private async ensureInfoTab(): Promise<void> {
    if (new URL(this.page.url()).pathname.endsWith("/rsvp")) {
      await this.goto(`/event/${this.currentEventId()}`);
    }
    const tab = this.page.locator("#event-tab-info");
    if (
      (await tab.count()) > 0 &&
      (await tab.isVisible()) &&
      (await tab.getAttribute("aria-selected")) !== "true"
    ) {
      await tab.click();
    }
  }

  async submitRsvp(
    label: "Hadir" | "Mungkin" | "Tidak Hadir",
    note?: string,
  ): Promise<void> {
    await this.openRsvpPage();
    await this.page.getByRole("radio", { name: label, exact: true }).click();
    if (note !== undefined && label !== "Hadir") {
      await this.page
        .getByPlaceholder("Catatan kehadiran (opsional)")
        .fill(note);
    }
    await this.page
      .getByRole("button", { name: "Simpan", exact: true })
      .click();
    await this.page
      .getByRole("button", { name: "Hapus Konfirmasi" })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async removeRsvp(): Promise<void> {
    await this.openRsvpPage();
    await this.page.getByRole("button", { name: "Hapus Konfirmasi" }).click();
    const dialog = this.page.getByRole("dialog");
    await dialog.waitFor({ state: "visible", timeout: 10_000 });
    await dialog.getByRole("button", { name: "Hapus Konfirmasi" }).click();
    await dialog.waitFor({ state: "detached", timeout: 10_000 });
  }

  async expectRsvpClosed(): Promise<void> {
    await this.openRsvpPage();
    const msg = this.page.getByText("Konfirmasi kehadiran telah ditutup");
    if (!(await msg.isVisible())) {
      await this.page.evaluate(() => {
        window.localStorage.removeItem("domus:query-cache:v1");
      });
      await this.page.reload({ waitUntil: "domcontentloaded" });
    }
    await msg.waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectRsvpOpen(): Promise<void> {
    await this.openRsvpPage();
    await this.page
      .getByRole("radio", { name: "Hadir", exact: true })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectRsvpRestrictedBanner(): Promise<void> {
    await this.openRsvpPage();
    await this.page
      .getByRole("heading", { name: "Khusus Anggota Organisasi" })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectSummaryCounts(counts: {
    going: number;
    maybe: number;
    notGoing: number;
    unresponded?: number;
  }): Promise<void> {
    const eventId = await this.openRsvpPage();
    const title = (await this.page.locator("h2").first().textContent())?.trim();
    assert.ok(title, "Expected event title on RSVP page");
    await this.goto("/event");
    const allBtn = this.page.getByRole("button", {
      name: "Semua Kegiatan",
      exact: true,
    });
    if (await allBtn.isVisible()) {
      await allBtn.click();
    }
    const card = this.page.locator("div.space-y-4 > div").filter({
      has: this.page.getByRole("link", { name: title, exact: true }),
    });
    await card.waitFor({ state: "visible", timeout: 10_000 });
    const summaryText = `Hadir: ${counts.going} · Mungkin: ${counts.maybe} · Tidak Hadir: ${counts.notGoing}`;
    await card
      .getByText(summaryText, { exact: false })
      .waitFor({ state: "visible", timeout: 10_000 });
    const rsvpPath = `/event/${eventId}/rsvp`;
    await this.goto(`${rsvpPath}?returnTo=${encodeURIComponent(rsvpPath)}`);
  }

  async expectAttendeeVisible(
    name: string,
    statusLabel: string,
    note?: string,
  ): Promise<void> {
    await this.openRsvpPage();
    const row = this.page
      .locator("div.divide-y > div")
      .filter({ hasText: name });
    await row.waitFor({ state: "visible", timeout: 10_000 });
    await row
      .getByText(statusLabel, { exact: true })
      .waitFor({ state: "visible", timeout: 10_000 });
    if (note) {
      await row
        .getByText(note, { exact: true })
        .waitFor({ state: "visible", timeout: 10_000 });
    }
  }

  async expectRsvpStatus(statusLabel: string, note?: string): Promise<void> {
    await this.openRsvpPage();
    await this.page
      .getByText(statusLabel, { exact: true })
      .first()
      .waitFor({ state: "visible", timeout: 10_000 });
    if (note) {
      const val = await this.page
        .getByPlaceholder("Catatan kehadiran (opsional)")
        .inputValue();
      assert.equal(val, note);
    }
  }

  async expectRsvpRemoved(_memberName: string): Promise<void> {
    await this.openRsvpPage();
    await this.page
      .getByRole("button", { name: "Hapus Konfirmasi" })
      .waitFor({ state: "detached", timeout: 10_000 });
  }

  async expectLiturgiShortcutVisible(): Promise<void> {
    await this.page
      .locator("#event-tab-petugas")
      .waitFor({ state: "visible", timeout: 10_000 });
    await this.page
      .locator("#event-tab-setlist")
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async clickLiturgiShortcut(): Promise<void> {
    await this.openTab("petugas");
    await this.page.waitForURL(/\/event\/[^/?]+\?tab=petugas/, {
      timeout: 10_000,
    });
  }
}
