export type RuntimePlatform = "web" | "desktop" | "android" | "ios";

export interface BeforeInstallPromptEvent extends Event {
  prompt(): Promise<void>;
  userChoice: Promise<{ outcome: "accepted" | "dismissed"; platform: string }>;
}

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
 * Returns true when running as an installed standalone PWA (display-mode: standalone or iOS navigator.standalone).
 */
export function isStandalonePwa(): boolean {
  if (typeof window === "undefined") {
    return false;
  }
  const nav = window.navigator as Navigator & { standalone?: boolean };
  if (nav.standalone === true) {
    return true;
  }
  return Boolean(window.matchMedia?.("(display-mode: standalone)")?.matches);
}

/**
 * Returns true on iOS/iPadOS browsers (including iPadOS desktop-mode Safari).
 */
export function isIosDevice(): boolean {
  if (typeof navigator === "undefined") {
    return false;
  }
  const ua = navigator.userAgent;
  if (/iphone|ipad|ipod/i.test(ua)) {
    return true;
  }
  return navigator.platform === "MacIntel" && navigator.maxTouchPoints > 1;
}

let deferredInstallPrompt: BeforeInstallPromptEvent | null = null;
const installPromptListeners = new Set<() => void>();
let installCaptureInitialized = false;

function notifyInstallPromptListeners() {
  for (const listener of installPromptListeners) {
    listener();
  }
}

/**
 * Captures the browser's deferred beforeinstallprompt event once per runtime.
 */
export function initPwaInstallCapture(): void {
  if (typeof window === "undefined" || installCaptureInitialized || isTauri()) {
    return;
  }
  installCaptureInitialized = true;
  window.addEventListener("beforeinstallprompt", (event) => {
    event.preventDefault();
    deferredInstallPrompt = event as BeforeInstallPromptEvent;
    notifyInstallPromptListeners();
  });
  window.addEventListener("appinstalled", () => {
    deferredInstallPrompt = null;
    notifyInstallPromptListeners();
  });
}

export function getDeferredInstallPrompt(): BeforeInstallPromptEvent | null {
  return deferredInstallPrompt;
}

export function subscribeInstallPrompt(listener: () => void): () => void {
  installPromptListeners.add(listener);
  return () => {
    installPromptListeners.delete(listener);
  };
}

export async function promptPwaInstall(): Promise<boolean> {
  if (!deferredInstallPrompt) {
    return false;
  }
  const promptEvent = deferredInstallPrompt;
  deferredInstallPrompt = null;
  notifyInstallPromptListeners();
  await promptEvent.prompt();
  const choice = await promptEvent.userChoice;
  return choice.outcome === "accepted";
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
