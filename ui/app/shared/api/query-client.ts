import { createSyncStoragePersister } from "@tanstack/query-sync-storage-persister";
import { QueryCache, QueryClient } from "@tanstack/react-query";
import type { Persister } from "@tanstack/react-query-persist-client";
import { ApiError } from "./client";

export const OFFLINE_CACHE_KEY = "domus:query-cache:v1";
export const OFFLINE_CACHE_MAX_AGE_MS = 24 * 60 * 60 * 1000;

const noopPersister: Persister = {
  persistClient: async () => undefined,
  restoreClient: async () => undefined,
  removeClient: async () => undefined,
};

const quotaSafeStorage = {
  getItem(key: string): string | null {
    try {
      return window.localStorage.getItem(key);
    } catch {
      return null;
    }
  },
  setItem(key: string, value: string): void {
    try {
      window.localStorage.setItem(key, value);
    } catch {
      // Ignore QuotaExceededError or private browsing storage blocks.
    }
  },
  removeItem(key: string): void {
    try {
      window.localStorage.removeItem(key);
    } catch {
      // Ignore storage errors.
    }
  },
};

export function createQueryPersister(): Persister {
  if (typeof window === "undefined") {
    return noopPersister;
  }
  return createSyncStoragePersister({
    storage: quotaSafeStorage,
    key: OFFLINE_CACHE_KEY,
  });
}

export function shouldDehydrateOfflineQuery(query: {
  queryKey: readonly unknown[];
  state: { status: string };
}): boolean {
  if (query.state.status !== "success") {
    return false;
  }
  const key = query.queryKey;
  if (!Array.isArray(key) || key.length === 0) {
    return false;
  }
  const root = key[0];
  const sub = key[1];

  if (root === "user" && sub === "me") {
    return true;
  }
  if (root === "event") {
    return sub !== "paroki-members" && sub !== "org-members";
  }
  if (root === "liturgi") {
    return sub !== "cantus-search" && sub !== "paroki-members";
  }
  return false;
}

export function clearPersistedQueryCache(
  qc: QueryClient,
  options?: { keepMe?: boolean },
): void {
  quotaSafeStorage.removeItem(OFFLINE_CACHE_KEY);
  if (options?.keepMe) {
    qc.removeQueries({
      predicate: (query) =>
        query.queryKey[0] !== "user" || query.queryKey[1] !== "me",
    });
    return;
  }
  qc.clear();
}

export function createQueryClient(): QueryClient {
  const qc = new QueryClient({
    queryCache: new QueryCache({
      onError(error) {
        if (error instanceof ApiError && error.status === 401) {
          clearPersistedQueryCache(qc, { keepMe: true });
        }
      },
    }),
    defaultOptions: {
      queries: {
        staleTime: 30_000,
        gcTime: OFFLINE_CACHE_MAX_AGE_MS,
        retry(failureCount, error) {
          if (
            error instanceof ApiError &&
            error.status >= 400 &&
            error.status < 500
          ) {
            return false;
          }
          return failureCount < 2;
        },
      },
    },
  });
  return qc;
}
