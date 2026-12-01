import { isTauri } from "~/shared/platform/runtime";

export const SERVER_URL_STORAGE_KEY = "domus.server_url";

export type ServerUrlFailureReason =
  | "empty"
  | "invalid_url"
  | "insecure_scheme"
  | "unreachable"
  | "unhealthy";

export type ValidateServerUrlResult =
  | { valid: true; url: string }
  | { valid: false; reason: "empty" | "invalid_url" | "insecure_scheme" };

export type ProbeServerUrlResult =
  | { ok: true; url: string }
  | { ok: false; reason: ServerUrlFailureReason; status?: number };

function normalizeServerUrl(raw: string): string {
  return raw.trim().replace(/\/+$/, "");
}

function readStoredServerUrl(): string {
  if (typeof localStorage === "undefined") {
    return "";
  }
  try {
    return normalizeServerUrl(
      localStorage.getItem(SERVER_URL_STORAGE_KEY) ?? "",
    );
  } catch {
    return "";
  }
}

export function getDefaultServerUrl(): string {
  if (!isTauri()) {
    return "";
  }
  return normalizeServerUrl(import.meta.env?.VITE_DEFAULT_API_URL ?? "");
}

/**
 * Returns the active API base URL (empty string for same-origin web SPA).
 */
export function getServerUrl(): string {
  if (!isTauri()) {
    return "";
  }
  return readStoredServerUrl() || getDefaultServerUrl();
}

export function hasCustomServerUrl(): boolean {
  return isTauri() && Boolean(readStoredServerUrl());
}

export function setServerUrl(url: string): void {
  const normalized = normalizeServerUrl(url);
  if (!normalized) {
    resetServerUrl();
    return;
  }
  if (typeof localStorage !== "undefined") {
    localStorage.setItem(SERVER_URL_STORAGE_KEY, normalized);
  }
}

export function resetServerUrl(): void {
  if (typeof localStorage !== "undefined") {
    localStorage.removeItem(SERVER_URL_STORAGE_KEY);
  }
}

export function validateServerUrl(
  raw: string,
  opts?: { isDev?: boolean },
): ValidateServerUrlResult {
  const normalized = normalizeServerUrl(raw);
  if (!normalized) {
    return { valid: false, reason: "empty" };
  }

  let parsed: URL;
  try {
    parsed = new URL(normalized);
  } catch {
    return { valid: false, reason: "invalid_url" };
  }

  const isDev = opts?.isDev ?? Boolean(import.meta.env?.DEV);
  const isLocalhost =
    parsed.hostname === "localhost" || parsed.hostname === "127.0.0.1";

  if (parsed.protocol === "https:") {
    return { valid: true, url: normalized };
  }
  if (parsed.protocol === "http:" && isDev && isLocalhost) {
    return { valid: true, url: normalized };
  }

  return { valid: false, reason: "insecure_scheme" };
}

export async function validateAndProbeServerUrl(
  raw: string,
  opts?: {
    isDev?: boolean;
    fetchFn?: typeof fetch;
    signal?: AbortSignal;
  },
): Promise<ProbeServerUrlResult> {
  const validation = validateServerUrl(raw, { isDev: opts?.isDev });
  if (!validation.valid) {
    return { ok: false, reason: validation.reason };
  }

  const fetchImpl = opts?.fetchFn ?? fetch;
  const signal = opts?.signal ?? AbortSignal.timeout(8000);

  try {
    const res = await fetchImpl(`${validation.url}/api/health`, {
      method: "GET",
      credentials: "omit",
      signal,
    });
    if (res.status !== 200) {
      return { ok: false, reason: "unhealthy", status: res.status };
    }
    return { ok: true, url: validation.url };
  } catch {
    return { ok: false, reason: "unreachable" };
  }
}

/**
 * Resolves an API path (e.g. "/api/health") against the active server base URL.
 */
export function resolveApiUrl(path: string): string {
  const normalizedPath = path.startsWith("/") ? path : `/${path}`;
  const base = getServerUrl();
  return base ? `${base}${normalizedPath}` : normalizedPath;
}
