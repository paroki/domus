import assert from "node:assert/strict";
import test from "node:test";
import { isIosDevice, isStandalonePwa } from "./runtime";

test("isIosDevice detects iPhone and iPadOS desktop-mode Safari", () => {
  const origNav = globalThis.navigator;
  try {
    Object.defineProperty(globalThis, "navigator", {
      configurable: true,
      value: {
        userAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)",
        platform: "iPhone",
        maxTouchPoints: 5,
      },
    });
    assert.equal(isIosDevice(), true);

    Object.defineProperty(globalThis, "navigator", {
      configurable: true,
      value: {
        userAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)",
        platform: "MacIntel",
        maxTouchPoints: 5,
      },
    });
    assert.equal(isIosDevice(), true);

    Object.defineProperty(globalThis, "navigator", {
      configurable: true,
      value: {
        userAgent: "Mozilla/5.0 (Linux; Android 14; Pixel 8)",
        platform: "Linux armv8l",
        maxTouchPoints: 5,
      },
    });
    assert.equal(isIosDevice(), false);
  } finally {
    Object.defineProperty(globalThis, "navigator", {
      configurable: true,
      value: origNav,
    });
  }
});

test("isStandalonePwa detects navigator.standalone and display-mode standalone", () => {
  const origWin = globalThis.window;
  try {
    Object.defineProperty(globalThis, "window", {
      configurable: true,
      value: {
        navigator: { standalone: true },
        matchMedia: () => ({ matches: false }),
      },
    });
    assert.equal(isStandalonePwa(), true);

    Object.defineProperty(globalThis, "window", {
      configurable: true,
      value: {
        navigator: {},
        matchMedia: (q: string) => ({
          matches: q === "(display-mode: standalone)",
        }),
      },
    });
    assert.equal(isStandalonePwa(), true);

    Object.defineProperty(globalThis, "window", {
      configurable: true,
      value: {
        navigator: {},
        matchMedia: () => ({ matches: false }),
      },
    });
    assert.equal(isStandalonePwa(), false);
  } finally {
    Object.defineProperty(globalThis, "window", {
      configurable: true,
      value: origWin,
    });
  }
});
