import assert from "node:assert/strict";
import { BasePage } from "../base.page";

export class AgentWorkspacePage extends BasePage {
  async expectLoaded(): Promise<void> {
    await this.page
      .getByRole("button", { name: "Percakapan Baru" })
      .waitFor({ state: "visible", timeout: 10_000 });
    await this.page
      .getByPlaceholder(
        "Tanyakan jadwal kegiatan, organisasi, atau informasi paroki…",
      )
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async sendMessage(text: string): Promise<void> {
    const composer = this.page.getByPlaceholder(
      "Tanyakan jadwal kegiatan, organisasi, atau informasi paroki…",
    );
    await composer.fill(text);
    await this.page.getByRole("button", { name: "Kirim" }).click();
  }

  async expectHandoff(from: string, to: string): Promise<void> {
    await this.page
      .locator("span")
      .filter({ hasText: from })
      .filter({ hasText: to })
      .first()
      .waitFor({ state: "visible", timeout: 15_000 });
  }

  async expectToolBadge(toolName: string): Promise<void> {
    const label = toolName
      .replace(/[_-]+/g, " ")
      .trim()
      .replace(/\b\w/g, (c) => c.toUpperCase());
    const badge = this.page.getByText(label, { exact: true }).first();
    const collapsedCards = this.page
      .locator('button[aria-expanded="false"]')
      .filter({ hasText: "aktivitas" });

    await Promise.race([
      badge.waitFor({ state: "visible", timeout: 15_000 }),
      collapsedCards.last().waitFor({ state: "visible", timeout: 15_000 }),
    ]);

    if (!(await badge.isVisible())) {
      const count = await collapsedCards.count();
      for (let i = 0; i < count; i++) {
        await collapsedCards.first().click();
      }
      await badge.waitFor({ state: "visible", timeout: 10_000 });
    }
  }

  async expectAssistantReply(textIncludes: string): Promise<void> {
    await this.page
      .getByText(textIncludes)
      .first()
      .waitFor({ state: "visible", timeout: 15_000 });
  }

  async expectSessionUrlAndReload(expectedReply: string): Promise<void> {
    await this.page.waitForURL(/\/agent\/sessions\/[0-9a-f-]+$/, {
      timeout: 15_000,
    });
    await this.page
      .getByRole("button", { name: "Kirim" })
      .waitFor({ state: "visible", timeout: 15_000 });
    await this.page.reload({ waitUntil: "domcontentloaded" });
    await this.expectAssistantReply(expectedReply);
  }

  async sendSlowStreamAndAbort(text: string): Promise<void> {
    await this.sendMessage(text);
    const stopBtn = this.page.getByRole("button", { name: "Hentikan" });
    await stopBtn.waitFor({ state: "visible", timeout: 10_000 });
    await stopBtn.click();
    await stopBtn.waitFor({ state: "detached", timeout: 10_000 });
    await this.page
      .getByRole("button", { name: "Kirim" })
      .waitFor({ state: "visible", timeout: 10_000 });
    await this.page.waitForTimeout(300);
    const alertCount = await this.page
      .locator("main")
      .getByRole("alert")
      .count();
    assert.equal(
      alertCount,
      0,
      "Expected no error banner after clicking Hentikan",
    );
  }

  async renameActiveSession(newTitle: string): Promise<void> {
    const row = this.page.locator("aside li").first();
    await row.hover();
    await row.getByRole("button", { name: "Ubah Judul" }).click();
    const input = this.page.locator("aside li input[type='text']").first();
    await input.fill(newTitle);
    await input.press("Enter");
    await this.page
      .locator("aside")
      .getByRole("link", { name: newTitle })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async deleteActiveSession(title: string): Promise<void> {
    const row = this.page
      .locator("aside li")
      .filter({ hasText: title })
      .first();
    await row.hover();
    await row.getByRole("button", { name: "Hapus" }).click();
    const dialog = this.page.getByRole("dialog");
    await dialog.waitFor({ state: "visible", timeout: 10_000 });
    await dialog.getByRole("button", { name: "Hapus" }).click();
    await this.page.waitForURL(/\/agent$/, { timeout: 10_000 });
  }

  async openMemoryDrawer(): Promise<void> {
    await this.page.getByRole("button", { name: "Memori AI" }).click();
    const manageLink = this.page.locator('a[href="/agent/memories"]');
    await manageLink.waitFor({ state: "visible", timeout: 10_000 });
    await manageLink.click();
    await this.page.waitForURL(/\/agent\/memories$/, { timeout: 10_000 });
    await this.page
      .getByRole("heading", { name: "Memori AI" })
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async addMemory(content: string): Promise<void> {
    await this.page
      .getByRole("link", { name: "Tambah Memori" })
      .first()
      .click();
    await this.page.waitForURL(/\/agent\/memories\/new$/, { timeout: 10_000 });
    await this.page
      .getByPlaceholder("Tulis fakta atau preferensi (maks. 2000 karakter)…")
      .fill(content);
    await Promise.all([
      this.page.waitForResponse(
        (r) =>
          r.url().endsWith("/api/agent/memories") &&
          r.request().method() === "POST" &&
          r.status() === 201,
      ),
      this.page.getByRole("button", { name: "Tambah Memori" }).click(),
    ]);
    await this.page.waitForURL(/\/agent\/memories$/, { timeout: 10_000 });
    await this.page
      .getByText(content)
      .first()
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async searchMemory(query: string, expectedText: string): Promise<void> {
    await this.page.getByPlaceholder("Cari memori…").fill(query);
    await this.page
      .getByText(expectedText)
      .first()
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async editMemory(oldText: string, newContent: string): Promise<void> {
    const item = this.page.locator("li").filter({ hasText: oldText }).first();
    await item.getByRole("link", { name: "Ubah Memori" }).click();
    await this.page.waitForURL(/\/agent\/memories\/[^/]+\/edit$/, {
      timeout: 10_000,
    });
    await this.page
      .getByPlaceholder("Tulis fakta atau preferensi (maks. 2000 karakter)…")
      .fill(newContent);
    await Promise.all([
      this.page.waitForResponse(
        (r) =>
          r.url().includes("/api/agent/memories/") &&
          r.request().method() === "PATCH" &&
          r.status() === 200,
      ),
      this.page.getByRole("button", { name: "Simpan Memori" }).click(),
    ]);
    await this.page.waitForURL(/\/agent\/memories$/, { timeout: 10_000 });
    await this.page
      .getByText(newContent)
      .first()
      .waitFor({ state: "visible", timeout: 10_000 });
  }

  async deleteMemory(text: string): Promise<void> {
    const item = this.page.locator("li").filter({ hasText: text }).first();
    await item.getByRole("button", { name: "Hapus" }).click();
    const dialog = this.page.getByRole("dialog");
    await dialog.waitFor({ state: "visible", timeout: 10_000 });
    await Promise.all([
      this.page.waitForResponse(
        (r) =>
          r.url().includes("/api/agent/memories/") &&
          r.request().method() === "DELETE" &&
          r.status() === 204,
      ),
      dialog.getByRole("button", { name: "Hapus" }).click(),
    ]);
    await item.waitFor({ state: "detached", timeout: 10_000 });
  }

  async filterMemoryByCategory(categoryLabel: string): Promise<void> {
    await this.page
      .getByRole("group", { name: "Kategori" })
      .getByRole("button", { name: categoryLabel, exact: true })
      .click();
  }

  async clickQuickReplyOption(label: string): Promise<void> {
    const btn = this.page
      .getByRole("button", { name: label, exact: true })
      .first();
    await btn.waitFor({ state: "visible", timeout: 15_000 });
    await btn.click();
  }

  private get dock() {
    return this.page.getByRole("dialog", { name: "Gabriel" });
  }

  async openBottomDock(): Promise<void> {
    await this.page
      .getByRole("button", { name: "Tanya Gabriel tentang halaman ini…" })
      .click();
    await this.dock.waitFor({ state: "visible", timeout: 10_000 });
  }

  async expectBottomDockOpen(): Promise<void> {
    await this.dock.waitFor({ state: "visible", timeout: 10_000 });
  }

  async sendDockMessage(text: string): Promise<void> {
    const dock = this.dock;
    const composer = dock.getByPlaceholder(
      "Tanyakan jadwal kegiatan, organisasi, atau informasi paroki…",
    );
    await composer.waitFor({ state: "visible", timeout: 10_000 });
    await composer.fill(text);
    await Promise.all([
      this.page.waitForResponse(
        (r) =>
          r.url().includes("/api/agent/chat") &&
          r.request().method() === "POST" &&
          r.status() === 200,
      ),
      dock.getByRole("button", { name: "Kirim" }).click(),
    ]);
  }

  async expectDockReply(textIncludes: string): Promise<void> {
    await this.dock
      .getByText(textIncludes)
      .first()
      .waitFor({ state: "visible", timeout: 15_000 });
  }

  async clickDockOpenFull(): Promise<void> {
    await this.dock.getByRole("link", { name: "Buka Penuh" }).click();
    await this.page.waitForURL(/\/agent\/sessions\/[0-9a-f-]+$/, {
      timeout: 15_000,
    });
  }
}
