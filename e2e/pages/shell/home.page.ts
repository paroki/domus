import assert from "node:assert/strict";
import { BasePage } from "../base.page";

export class HomePage extends BasePage {
  async openFeedsTab(): Promise<void> {
    const tab = this.page.locator("#home-tab-feeds");
    await tab.waitFor({ state: "visible", timeout: 10_000 });
    if ((await tab.getAttribute("aria-selected")) !== "true") {
      await tab.click();
    }
  }

  async openDutiesTab(): Promise<void> {
    const tab = this.page.locator("#home-tab-duties");
    await tab.waitFor({ state: "visible", timeout: 10_000 });
    if ((await tab.getAttribute("aria-selected")) !== "true") {
      await tab.click();
    }
  }

  async openMenuTab(): Promise<void> {
    const tab = this.page.locator("#home-tab-menu");
    await tab.waitFor({ state: "visible", timeout: 10_000 });
    if ((await tab.getAttribute("aria-selected")) !== "true") {
      await tab.click();
    }
  }

  async expectRendered(): Promise<void> {
    await this.openMenuTab();

    const menus = ["Organisasi", "Kegiatan", "Pengguna"];
    for (const label of menus) {
      await this.page
        .getByRole("link", { name: new RegExp(label) })
        .waitFor({ state: "visible", timeout: 10_000 });
    }
  }

  async expectVisibleTiles(labels: string[]): Promise<void> {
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
    await this.openFeedsTab();
    const section = this.page.getByRole("region", {
      name: "Kegiatan Mendatang",
    });
    await section.waitFor({ state: "visible", timeout: 10_000 });
    await section
      .locator("div.rounded-xl", {
        has: this.page.getByRole("link", { name: title }),
      })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async clickFeedRsvp(eventTitle: string, choiceLabel: string): Promise<void> {
    await this.openFeedsTab();
    const card = this.page
      .getByRole("region", { name: "Kegiatan Mendatang" })
      .locator("div.rounded-xl", {
        has: this.page.getByRole("link", { name: eventTitle }),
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
    await this.openFeedsTab();
    const section = this.page.getByRole("region", {
      name: "Kegiatan Mendatang",
    });
    const card = section.locator("div.rounded-xl", {
      has: this.page.getByRole("link", { name: eventTitle }),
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
    await this.openDutiesTab();
    const section = this.page.getByRole("region", {
      name: "Tugas Liturgi",
    });
    await section.waitFor({ state: "visible", timeout: 10_000 });
    await section
      .locator("div.rounded-xl", {
        has: this.page.getByRole("link", { name: massTitle }),
      })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async confirmLiturgicalDuty(massTitle: string): Promise<void> {
    await this.openDutiesTab();
    const card = this.page
      .getByRole("region", { name: "Tugas Liturgi" })
      .locator("div.rounded-xl", {
        has: this.page.getByRole("link", { name: massTitle }),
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
    await this.openDutiesTab();
    const section = this.page.getByRole("region", {
      name: "Tugas Liturgi",
    });
    const card = section.locator("div.rounded-xl", {
      has: this.page.getByRole("link", { name: massTitle }),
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
