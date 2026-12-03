import assert from "node:assert/strict";
import { BasePage } from "../base.page";

export class HomePage extends BasePage {
  async openFeedsTab(): Promise<void> {
    const tab = this.page.getByRole("tab", { name: "Event Feeds" });
    await tab.waitFor({ state: "visible", timeout: 10_000 });
    await tab.click();
  }

  async openMenuTab(): Promise<void> {
    const tab = this.page.getByRole("tab", { name: "Menu" });
    await tab.waitFor({ state: "visible", timeout: 10_000 });
    await tab.click();
  }

  async expectRendered(): Promise<void> {
    await this.page
      .getByRole("heading", {
        level: 1,
        name: /^(Halo,|Selamat datang di Domus)/,
      })
      .waitFor({ state: "visible", timeout: 10_000 });

    await this.openMenuTab();

    const menus = ["Organisasi", "Kegiatan", "Pengguna"];
    for (const label of menus) {
      await this.page
        .getByRole("link", { name: new RegExp(label) })
        .waitFor({ state: "visible", timeout: 10_000 });
    }
  }

  async expectVisibleTiles(labels: string[]): Promise<void> {
    await this.page
      .getByRole("heading", {
        level: 1,
        name: /^(Halo,|Selamat datang di Domus)/,
      })
      .waitFor({ state: "visible", timeout: 10_000 });
    await this.openMenuTab();
    for (const label of labels) {
      await this.page
        .getByRole("link", { name: new RegExp(label) })
        .waitFor({ state: "visible", timeout: 10_000 });
    }
  }

  async expectHiddenTiles(labels: string[]): Promise<void> {
    await this.openMenuTab();
    for (const label of labels) {
      const count = await this.page
        .getByRole("link", { name: new RegExp(label) })
        .count();
      assert.equal(count, 0, `Expected launcher tile "${label}" to be hidden`);
    }
  }

  async openTile(label: string): Promise<void> {
    await this.openMenuTab();
    await this.page.getByRole("link", { name: new RegExp(label) }).click();
  }

  async expectFeedEventVisible(title: string): Promise<void> {
    const section = this.page.getByRole("region", {
      name: "Jadwal & Kegiatan",
    });
    await section.waitFor({ state: "visible", timeout: 10_000 });
    await section
      .locator("div.rounded-xl", {
        has: this.page.getByRole("link", { name: title }),
        hasText: "Kegiatan",
      })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async clickFeedRsvp(eventTitle: string, choiceLabel: string): Promise<void> {
    const card = this.page
      .getByRole("region", { name: "Jadwal & Kegiatan" })
      .locator("div.rounded-xl", {
        has: this.page.getByRole("link", { name: eventTitle }),
        hasText: "Kegiatan",
      });
    await card.getByRole("link", { name: "Isi RSVP", exact: true }).click();
    await this.page
      .getByRole("radio", { name: choiceLabel, exact: true })
      .click();
    await this.page
      .getByRole("button", { name: "Simpan", exact: true })
      .click();
    await this.expectPath("/");
  }

  async expectFeedRsvpPressed(
    eventTitle: string,
    choiceLabel: string,
  ): Promise<void> {
    const section = this.page.getByRole("region", {
      name: "Jadwal & Kegiatan",
    });
    const card = section.locator("div.rounded-xl", {
      has: this.page.getByRole("link", { name: eventTitle }),
      hasText: "Kegiatan",
    });
    const settledToggle = section.locator('button[aria-expanded="false"]');
    await Promise.race([
      card
        .getByText(choiceLabel, { exact: true })
        .waitFor({ state: "visible", timeout: 10_000 }),
      settledToggle.first().waitFor({ state: "visible", timeout: 10_000 }),
    ]);
    if ((await settledToggle.count()) > 0 && (await card.count()) === 0) {
      await settledToggle.first().click();
    }
    await card
      .getByText(choiceLabel, { exact: true })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectLiturgicalDutyVisible(massTitle: string): Promise<void> {
    const section = this.page.getByRole("region", {
      name: "Jadwal & Kegiatan",
    });
    await section.waitFor({ state: "visible", timeout: 10_000 });
    await section
      .locator("div.rounded-xl", {
        has: this.page.getByRole("link", { name: massTitle }),
        hasText: "Tugas Liturgi",
      })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async confirmLiturgicalDuty(massTitle: string): Promise<void> {
    const card = this.page
      .getByRole("region", { name: "Jadwal & Kegiatan" })
      .locator("div.rounded-xl", {
        has: this.page.getByRole("link", { name: massTitle }),
        hasText: "Tugas Liturgi",
      });
    await card.getByRole("link", { name: "Konfirmasi", exact: true }).click();
    await this.page
      .getByRole("button", { name: "Siap Tugas", exact: true })
      .click();
    await this.page.getByRole("button", { name: "Kirim Konfirmasi" }).click();
    await this.expectPath("/");
  }

  async expectLiturgicalDutyStatus(
    massTitle: string,
    statusLabel: string,
  ): Promise<void> {
    const section = this.page.getByRole("region", {
      name: "Jadwal & Kegiatan",
    });
    const card = section.locator("div.rounded-xl", {
      has: this.page.getByRole("link", { name: massTitle }),
      hasText: "Tugas Liturgi",
    });
    const settledToggle = section.locator('button[aria-expanded="false"]');
    await Promise.race([
      card
        .getByText(statusLabel, { exact: true })
        .waitFor({ state: "visible", timeout: 10_000 }),
      settledToggle.first().waitFor({ state: "visible", timeout: 10_000 }),
    ]);
    if ((await settledToggle.count()) > 0 && (await card.count()) === 0) {
      await settledToggle.first().click();
    }
    await card
      .getByText(statusLabel, { exact: true })
      .waitFor({ state: "visible", timeout: 10_000 });
  }
}
