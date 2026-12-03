import assert from "node:assert/strict";
import type { Page } from "playwright";

export class BasePage {
  constructor(protected readonly page: Page) {}

  async goto(path: string): Promise<void> {
    if (this.page.url().startsWith("http")) {
      await this.page
        .evaluate(() => {
          window.localStorage.removeItem("domus:query-cache:v1");
          // Block throttled TanStack persister writes on the outgoing page before unload.
          const origSetItem = window.localStorage.setItem.bind(
            window.localStorage,
          );
          window.localStorage.setItem = (key: string, value: string) => {
            if (key === "domus:query-cache:v1") return;
            origSetItem(key, value);
          };
        })
        .catch(() => undefined);
    }
    await this.page.goto(path, { waitUntil: "domcontentloaded" });
  }

  async expectPath(expectedPath: string): Promise<void> {
    await this.page.waitForURL((url) => url.pathname === expectedPath, {
      timeout: 10_000,
    });
    const current = new URL(this.page.url());
    assert.equal(current.pathname, expectedPath);
  }
}
