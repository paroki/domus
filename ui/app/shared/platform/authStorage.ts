import { isTauri } from "~/shared/platform/runtime";

export type TauriInvokeFn = <T>(
  cmd: string,
  args?: Record<string, unknown>,
) => Promise<T>;

let cachedToken: string | null = null;
let invokeOverride: TauriInvokeFn | null = null;

async function getInvoke(): Promise<TauriInvokeFn> {
  if (invokeOverride) {
    return invokeOverride;
  }
  const { invoke } = await import("@tauri-apps/api/core");
  return invoke;
}

/**
 * Overrides the Tauri invoke implementation (for unit tests only).
 */
export function setAuthStorageInvokeForTest(fn: TauriInvokeFn | null): void {
  invokeOverride = fn;
  cachedToken = null;
}

/**
 * Returns the cached Bearer token synchronously when running in Tauri, or null on Web SPA.
 */
export function getAuthTokenSync(): string | null {
  if (!isTauri()) {
    return null;
  }
  return cachedToken;
}

/**
 * Hydrates the in-memory Bearer token cache from OS secure storage (no-op on Web SPA).
 */
export async function hydrateAuthToken(): Promise<string | null> {
  if (!isTauri()) {
    cachedToken = null;
    return null;
  }
  try {
    const invoke = await getInvoke();
    const token = await invoke<string | null>("get_auth_token");
    cachedToken = token?.trim() || null;
    return cachedToken;
  } catch {
    cachedToken = null;
    return null;
  }
}

/**
 * Persists the Bearer session token in OS secure storage and updates the sync cache (no-op on Web SPA).
 */
export async function setAuthToken(token: string): Promise<void> {
  const normalized = token.trim();
  if (!isTauri() || !normalized) {
    return;
  }
  cachedToken = normalized;
  const invoke = await getInvoke();
  await invoke<void>("set_auth_token", { token: normalized });
}

/**
 * Clears the Bearer session token from OS secure storage and the sync cache.
 */
export async function clearAuthToken(): Promise<void> {
  cachedToken = null;
  if (!isTauri()) {
    return;
  }
  try {
    const invoke = await getInvoke();
    await invoke<void>("clear_auth_token");
  } catch {
    // Ignore errors when clearing already-absent credentials.
  }
}
