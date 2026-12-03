import assert from "node:assert/strict";
import test from "node:test";
import { getPlatform, isTauri } from "~/shared/platform/runtime";
import {
  getServerUrl,
  hasCustomServerUrl,
  resetServerUrl,
  resolveApiUrl,
  SERVER_URL_STORAGE_KEY,
  setServerUrl,
  validateAndProbeServerUrl,
  validateServerUrl,
} from "./serverUrl";

function withMockTauri(
  enabled: boolean,
  fn: () => void | Promise<void>,
  userAgent = "Mozilla/5.0",
): void | Promise<void> {
  const g = globalThis as unknown as {
    window?: Record<string, unknown>;
    navigator?: { userAgent: string };
    localStorage?: Storage;
  };
  const prevWindow = g.window;
  const prevNavigator = g.navigator;
  const prevStorage = g.localStorage;

  const store = new Map<string, string>();
  const mockStorage = {
    get length() {
      return store.size;
    },
    clear: () => store.clear(),
    getItem: (k: string) => store.get(k) ?? null,
    key: (i: number) => Array.from(store.keys())[i] ?? null,
    removeItem: (k: string) => {
      store.delete(k);
    },
    setItem: (k: string, v: string) => {
      store.set(k, v);
    },
  };
  Object.defineProperty(globalThis, "localStorage", {
    configurable: true,
    writable: true,
    value: mockStorage,
  });
  Object.defineProperty(globalThis, "window", {
    configurable: true,
    writable: true,
    value: enabled ? { __TAURI_INTERNALS__: {} } : {},
  });
  Object.defineProperty(globalThis, "navigator", {
    configurable: true,
    writable: true,
    value: { userAgent },
  });

  const restore = () => {
    Object.defineProperty(globalThis, "window", {
      configurable: true,
      writable: true,
      value: prevWindow,
    });
    Object.defineProperty(globalThis, "navigator", {
      configurable: true,
      writable: true,
      value: prevNavigator,
    });
    Object.defineProperty(globalThis, "localStorage", {
      configurable: true,
      writable: true,
      value: prevStorage,
    });
  };

  try {
    const result = fn();
    if (result && typeof (result as Promise<void>).then === "function") {
      return (result as Promise<void>).finally(restore);
    }
    restore();
  } catch (err) {
    restore();
    throw err;
  }
}

test("isTauri and getPlatform detect web vs desktop/mobile", () => {
  withMockTauri(false, () => {
    assert.equal(isTauri(), false);
    assert.equal(getPlatform(), "web");
  });

  withMockTauri(
    true,
    () => {
      assert.equal(isTauri(), true);
      assert.equal(getPlatform(), "desktop");
    },
    "Mozilla/5.0 (X11; Linux x86_64)",
  );

  withMockTauri(
    true,
    () => {
      assert.equal(getPlatform(), "android");
    },
    "Mozilla/5.0 (Linux; Android 14)",
  );

  withMockTauri(
    true,
    () => {
      assert.equal(getPlatform(), "ios");
    },
    "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0)",
  );
});

test("resolveApiUrl returns relative path in web mode and base+path in Tauri", () => {
  withMockTauri(false, () => {
    assert.equal(getServerUrl(), "");
    assert.equal(resolveApiUrl("/api/health"), "/api/health");
    assert.equal(resolveApiUrl("api/health"), "/api/health");
  });

  withMockTauri(true, () => {
    setServerUrl("https://paroki.example.org/");
    assert.equal(getServerUrl(), "https://paroki.example.org");
    assert.equal(hasCustomServerUrl(), true);
    assert.equal(
      resolveApiUrl("/api/health"),
      "https://paroki.example.org/api/health",
    );

    resetServerUrl();
    assert.equal(hasCustomServerUrl(), false);
    assert.equal(localStorage.getItem(SERVER_URL_STORAGE_KEY), null);
  });
});

test("validateServerUrl enforces https and allows localhost http only in dev", () => {
  assert.deepEqual(validateServerUrl(""), { valid: false, reason: "empty" });
  assert.deepEqual(validateServerUrl("not a url"), {
    valid: false,
    reason: "invalid_url",
  });
  assert.deepEqual(validateServerUrl("http://domus.example.org"), {
    valid: false,
    reason: "insecure_scheme",
  });
  assert.deepEqual(
    validateServerUrl("http://localhost:8080", { isDev: false }),
    { valid: false, reason: "insecure_scheme" },
  );
  assert.deepEqual(
    validateServerUrl("http://localhost:8080/", { isDev: true }),
    { valid: true, url: "http://localhost:8080" },
  );
  assert.deepEqual(
    validateServerUrl("http://127.0.0.1:8080", { isDev: true }),
    { valid: true, url: "http://127.0.0.1:8080" },
  );
  assert.deepEqual(
    validateServerUrl("https://domus.example.org/", { isDev: false }),
    { valid: true, url: "https://domus.example.org" },
  );
});

test("validateAndProbeServerUrl checks GET /api/health returns 200", async () => {
  let probedUrl = "";
  const okResult = await validateAndProbeServerUrl(
    "https://domus.example.org/",
    {
      isDev: false,
      fetchFn: (async (input: RequestInfo | URL) => {
        probedUrl = String(input);
        return new Response("{}", { status: 200 });
      }) as typeof fetch,
    },
  );
  assert.deepEqual(okResult, { ok: true, url: "https://domus.example.org" });
  assert.equal(probedUrl, "https://domus.example.org/api/health");

  const badStatus = await validateAndProbeServerUrl(
    "https://domus.example.org",
    {
      isDev: false,
      fetchFn: (async () =>
        new Response("err", { status: 503 })) as typeof fetch,
    },
  );
  assert.deepEqual(badStatus, {
    ok: false,
    reason: "unhealthy",
    status: 503,
  });

  const networkErr = await validateAndProbeServerUrl(
    "https://domus.example.org",
    {
      isDev: false,
      fetchFn: (async () => {
        throw new Error("ECONNREFUSED");
      }) as typeof fetch,
    },
  );
  assert.deepEqual(networkErr, { ok: false, reason: "unreachable" });
});
