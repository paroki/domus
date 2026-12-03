import assert from "node:assert/strict";
import test from "node:test";
import type { Query } from "@tanstack/react-query";
import {
  clearPersistedQueryCache,
  createQueryClient,
  OFFLINE_CACHE_KEY,
  shouldDehydrateOfflineQuery,
} from "./query-client";

function fakeQuery(
  queryKey: readonly unknown[],
  status: "success" | "error" = "success",
): Query {
  return {
    queryKey,
    state: { status },
  } as unknown as Query;
}

test("shouldDehydrateOfflineQuery allowlists me, event, and liturgi while excluding member and cantus searches", () => {
  assert.equal(shouldDehydrateOfflineQuery(fakeQuery(["user", "me"])), true);
  assert.equal(
    shouldDehydrateOfflineQuery(fakeQuery(["user", "sessions"])),
    false,
  );
  assert.equal(
    shouldDehydrateOfflineQuery(fakeQuery(["event", "list", {}])),
    true,
  );
  assert.equal(
    shouldDehydrateOfflineQuery(fakeQuery(["event", "paroki-members", "p1"])),
    false,
  );
  assert.equal(
    shouldDehydrateOfflineQuery(fakeQuery(["event", "org-members", "o1"])),
    false,
  );
  assert.equal(
    shouldDehydrateOfflineQuery(fakeQuery(["liturgi", "jadwal-list", {}])),
    true,
  );
  assert.equal(
    shouldDehydrateOfflineQuery(fakeQuery(["liturgi", "cantus-search", "ave"])),
    false,
  );
  assert.equal(
    shouldDehydrateOfflineQuery(
      fakeQuery(["liturgi", "paroki-members", "p1", ""]),
    ),
    false,
  );
  assert.equal(
    shouldDehydrateOfflineQuery(fakeQuery(["event", "list", {}], "error")),
    false,
  );
});

test("clearPersistedQueryCache removes persisted storage and clears QueryClient", () => {
  const store = new Map<string, string>([
    [OFFLINE_CACHE_KEY, '{"cached":true}'],
  ]);
  const origWin = globalThis.window;
  try {
    Object.defineProperty(globalThis, "window", {
      configurable: true,
      writable: true,
      value: {
        localStorage: {
          getItem: (k: string) => store.get(k) ?? null,
          setItem: (k: string, v: string) => store.set(k, v),
          removeItem: (k: string) => store.delete(k),
        },
      },
    });
    const qc = createQueryClient();
    qc.setQueryData(["user", "me"], { id: "u1" });
    qc.setQueryData(["event", "list", {}], { items: [] });

    clearPersistedQueryCache(qc, { keepMe: true });
    assert.equal(store.has(OFFLINE_CACHE_KEY), false);
    assert.deepEqual(qc.getQueryData(["user", "me"]), { id: "u1" });
    assert.equal(qc.getQueryData(["event", "list", {}]), undefined);

    store.set(OFFLINE_CACHE_KEY, "stale");
    clearPersistedQueryCache(qc);
    assert.equal(store.has(OFFLINE_CACHE_KEY), false);
    assert.equal(qc.getQueryData(["user", "me"]), undefined);
  } finally {
    Object.defineProperty(globalThis, "window", {
      configurable: true,
      writable: true,
      value: origWin,
    });
  }
});
