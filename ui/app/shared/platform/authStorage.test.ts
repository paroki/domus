import assert from "node:assert/strict";
import test from "node:test";
import {
  clearAuthToken,
  getAuthTokenSync,
  hydrateAuthToken,
  setAuthStorageInvokeForTest,
  setAuthToken,
} from "./authStorage";

async function withMockTauri(
  enabled: boolean,
  fn: () => Promise<void>,
): Promise<void> {
  const g = globalThis as unknown as { window?: Record<string, unknown> };
  const prevWindow = g.window;
  Object.defineProperty(globalThis, "window", {
    configurable: true,
    writable: true,
    value: enabled ? { __TAURI_INTERNALS__: {} } : {},
  });
  try {
    await fn();
  } finally {
    setAuthStorageInvokeForTest(null);
    Object.defineProperty(globalThis, "window", {
      configurable: true,
      writable: true,
      value: prevWindow,
    });
  }
}

test("authStorage is a no-op on Web SPA (!isTauri)", async () => {
  let called = false;
  setAuthStorageInvokeForTest(async () => {
    called = true;
    return null as never;
  });

  await withMockTauri(false, async () => {
    await setAuthToken("secret-token");
    assert.equal(getAuthTokenSync(), null);
    assert.equal(await hydrateAuthToken(), null);
    await clearAuthToken();
    assert.equal(called, false);
  });
});

test("authStorage persists, hydrates, and clears token in Tauri mode", async () => {
  let stored: string | null = null;
  setAuthStorageInvokeForTest(async (cmd, args) => {
    if (cmd === "set_auth_token") {
      stored = String(args?.token ?? "");
      return undefined as never;
    }
    if (cmd === "get_auth_token") {
      return stored as never;
    }
    if (cmd === "clear_auth_token") {
      stored = null;
      return undefined as never;
    }
    throw new Error(`unexpected cmd: ${cmd}`);
  });

  await withMockTauri(true, async () => {
    assert.equal(getAuthTokenSync(), null);
    await setAuthToken("  bearer-123  ");
    assert.equal(stored, "bearer-123");
    assert.equal(getAuthTokenSync(), "bearer-123");

    // Simulate fresh startup hydration
    const hydrated = await hydrateAuthToken();
    assert.equal(hydrated, "bearer-123");
    assert.equal(getAuthTokenSync(), "bearer-123");

    await clearAuthToken();
    assert.equal(stored, null);
    assert.equal(getAuthTokenSync(), null);
  });
});
