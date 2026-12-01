export type RuntimePlatform = "web" | "desktop" | "android" | "ios";

/**
 * Returns true when running inside a Tauri v2 native shell.
 */
export function isTauri(): boolean {
  if (typeof window === "undefined") {
    return false;
  }
  const win = window as unknown as { __TAURI_INTERNALS__?: unknown };
  return Boolean(win.__TAURI_INTERNALS__);
}

/**
 * Returns the active runtime platform.
 */
export function getPlatform(): RuntimePlatform {
  if (!isTauri()) {
    return "web";
  }
  if (typeof navigator !== "undefined") {
    const ua = navigator.userAgent;
    if (/android/i.test(ua)) {
      return "android";
    }
    if (/iphone|ipad|ipod/i.test(ua)) {
      return "ios";
    }
  }
  return "desktop";
}
