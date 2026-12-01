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
    await card.getByRole("button", { name: choiceLabel, exact: true }).click();
  }

  async expectFeedRsvpPressed(
    eventTitle: string,
    choiceLabel: string,
  ): Promise<void> {
    const card = this.page
      .getByRole("region", { name: "Jadwal & Kegiatan" })
      .locator("div.rounded-xl", {
        has: this.page.getByRole("link", { name: eventTitle }),
        hasText: "Kegiatan",
      });
    const btn = card.getByRole("button", { name: choiceLabel, exact: true });
    await btn.waitFor({ state: "visible", timeout: 10_000 });
    await this.page.waitForFunction(
      ([el]) => el?.getAttribute("aria-pressed") === "true",
      [await btn.elementHandle()],
    );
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
    await card
      .getByRole("button", { name: "Siap Bertugas", exact: true })
      .click();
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
