import {
  infiniteQueryOptions,
  queryOptions,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import {
  api,
  setActiveParoki,
  setActiveKeuskupanId as setClientActiveKeuskupanId,
  unwrap,
  unwrapMeta,
  unwrapVoid,
} from "~/shared/api/client";
import type { components } from "~/shared/api/schema";
import { resolveApiUrl } from "~/shared/api/serverUrl";
import { clearAuthToken, setAuthToken } from "~/shared/platform/authStorage";
import { clearPersistedQueryCache } from "./query-client";

type SearchParokiRequest = components["schemas"]["domain.SearchParokiRequest"];
type SearchTenantsRequest =
  components["schemas"]["domain.SearchTenantsRequest"];
type SwitchSessionParokiRequest =
  components["schemas"]["domain.SwitchSessionParokiRequest"];

export const ACTIVE_KEUSKUPAN_KEY = "domus.activeKeuskupanId";

type ActiveKeuskupanListener = (keuskupanId: string | null) => void;
const activeKeuskupanListeners = new Set<ActiveKeuskupanListener>();

function readStoredKeuskupanId(): string | null {
  if (typeof window === "undefined" || !window.localStorage) {
    return null;
  }
  const value = window.localStorage.getItem(ACTIVE_KEUSKUPAN_KEY);
  return value && value.length > 0 ? value : null;
}

export function getActiveKeuskupanId(): string | null {
  return readStoredKeuskupanId();
}

export function setActiveKeuskupanId(keuskupanId: string | null): void {
  const normalized = keuskupanId && keuskupanId.length > 0 ? keuskupanId : null;
  const prev = readStoredKeuskupanId();
  setClientActiveKeuskupanId(normalized);
  if (typeof window !== "undefined" && window.localStorage) {
    if (normalized) {
      window.localStorage.setItem(ACTIVE_KEUSKUPAN_KEY, normalized);
    } else {
      window.localStorage.removeItem(ACTIVE_KEUSKUPAN_KEY);
    }
  }
  if (prev !== normalized) {
    for (const listener of activeKeuskupanListeners) {
      listener(normalized);
    }
  }
}

export function clearActiveKeuskupanId(): void {
  setActiveKeuskupanId(null);
}

export function onActiveKeuskupanChange(
  listener: ActiveKeuskupanListener,
): () => void {
  activeKeuskupanListeners.add(listener);
  return () => {
    activeKeuskupanListeners.delete(listener);
  };
}

export type SwitchTenantSessionInput = {
  activeKeuskupanId?: string | null;
  activeParokiId?: string | null;
};

export const sessionKeys = {
  me: ["user", "me"] as const,
  sessions: ["user", "sessions"] as const,
  ref: ["ref"] as const,
  tenantsRoot: ["tenant"] as const,
  paroki: (params: Omit<SearchParokiRequest, "cursor"> = {}) =>
    ["ref", "paroki", params] as const,
  tenants: (params: Omit<SearchTenantsRequest, "cursor"> = {}) =>
    ["tenant", "session", params] as const,
};

export function meQueryOptions() {
  return queryOptions({
    queryKey: sessionKeys.me,
    queryFn: () => unwrap(api.GET("/me")),
    networkMode: "offlineFirst",
    retry: false,
  });
}

export function useMe() {
  return useQuery(meQueryOptions());
}

export function useSwitchParoki() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (body: SwitchTenantSessionInput) => {
      await unwrapVoid(
        api.PATCH("/me/session", {
          body: body as SwitchSessionParokiRequest,
        }),
      );
      return body;
    },
    onSuccess: async (body) => {
      if ("activeParokiId" in body) {
        setActiveParoki(body.activeParokiId ?? null);
      }
      if ("activeKeuskupanId" in body) {
        setActiveKeuskupanId(body.activeKeuskupanId ?? null);
      } else if (body.activeParokiId) {
        clearActiveKeuskupanId();
      }
      await Promise.all([
        qc.invalidateQueries({ queryKey: sessionKeys.me }),
        qc.invalidateQueries({ queryKey: sessionKeys.sessions }),
        qc.invalidateQueries({ queryKey: sessionKeys.ref }),
        qc.invalidateQueries({ queryKey: sessionKeys.tenantsRoot }),
      ]);
    },
  });
}

export const useSwitchTenant = useSwitchParoki;

export function useLogout() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async () => {
      await api.POST("/auth/logout");
    },
    onSettled: async () => {
      await clearAuthToken();
      setActiveParoki(null);
      clearActiveKeuskupanId();
      clearPersistedQueryCache(qc);
      if (typeof navigator !== "undefined" && "serviceWorker" in navigator) {
        try {
          const reg = await navigator.serviceWorker.ready;
          const sub = await reg.pushManager?.getSubscription();
          await sub?.unsubscribe();
        } catch {
          // Best-effort unsubscribe on logout.
        }
      }
    },
  });
}

/**
 * Redeems a one-time OAuth deep-link exchange code and persists the Bearer token.
 */
export async function exchangeOAuthCode(code: string) {
  const session = await unwrap(api.POST("/auth/exchange", { body: { code } }));
  if (session.token) {
    await setAuthToken(session.token);
  }
  return session;
}

/**
 * Opens an OAuth authorization URL in the system browser with client=native for deep-link callback.
 */
export async function openNativeOAuth(oauthPath: string): Promise<void> {
  const sep = oauthPath.includes("?") ? "&" : "?";
  const resolved = resolveApiUrl(`${oauthPath}${sep}client=native`);
  const targetUrl = resolved.startsWith("http")
    ? resolved
    : `${window.location.origin}${resolved}`;
  const { openUrl } = await import("@tauri-apps/plugin-opener");
  await openUrl(targetUrl);
}

export function useSessionParoki(
  filter: Omit<SearchParokiRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery(
    infiniteQueryOptions({
      queryKey: sessionKeys.paroki(filter),
      initialPageParam: undefined as string | undefined,
      enabled,
      queryFn: ({ pageParam }) =>
        unwrapMeta(
          api.POST("/ref/paroki/search", {
            body: { ...filter, cursor: pageParam, limit: filter.limit ?? 50 },
          }),
        ),
      getNextPageParam: (lastPage) =>
        lastPage.meta?.hasMore ? lastPage.meta.nextCursor : undefined,
    }),
  );
}

export function useSessionTenants(
  filter: Omit<SearchTenantsRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery(
    infiniteQueryOptions({
      queryKey: sessionKeys.tenants(filter),
      initialPageParam: undefined as string | undefined,
      enabled,
      queryFn: ({ pageParam }) =>
        unwrapMeta(
          api.POST("/tenant/tenants/search", {
            body: { ...filter, cursor: pageParam, limit: filter.limit ?? 50 },
          }),
        ),
      getNextPageParam: (lastPage) =>
        lastPage.meta?.hasMore ? lastPage.meta.nextCursor : undefined,
    }),
  );
}
