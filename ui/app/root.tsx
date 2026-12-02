import { QueryClientProvider } from "@tanstack/react-query";
import { PersistQueryClientProvider } from "@tanstack/react-query-persist-client";
import { useEffect, useState } from "react";
import {
  isRouteErrorResponse,
  Links,
  Meta,
  Outlet,
  Scripts,
  ScrollRestoration,
  useNavigate,
} from "react-router";

import type { Route } from "./+types/root";
import "./app.css";
import "~/shared/i18n";
import {
  createQueryClient,
  createQueryPersister,
  OFFLINE_CACHE_MAX_AGE_MS,
  shouldDehydrateOfflineQuery,
} from "~/shared/api/query-client";
import { exchangeOAuthCode, sessionKeys } from "~/shared/api/session";
import { hydrateAuthToken } from "~/shared/platform/authStorage";
import { initPwaInstallCapture, isTauri } from "~/shared/platform/runtime";
import { ThemeProvider, themeInitScript } from "~/shared/theme/theme";

export const links: Route.LinksFunction = () => [
  { rel: "manifest", href: "/manifest.webmanifest" },
  { rel: "icon", type: "image/svg+xml", href: "/logo.svg" },
  { rel: "icon", type: "image/png", sizes: "192x192", href: "/logo-192.png" },
  { rel: "apple-touch-icon", href: "/logo-192.png" },
  { rel: "preconnect", href: "https://fonts.googleapis.com" },
  {
    rel: "preconnect",
    href: "https://fonts.gstatic.com",
    crossOrigin: "anonymous",
  },
  {
    rel: "stylesheet",
    href: "https://fonts.googleapis.com/css2?family=IBM+Plex+Sans:ital,wght@0,400;0,500;0,600;0,700;1,400;1,600&display=swap",
  },
  {
    rel: "stylesheet",
    href: "https://fonts.googleapis.com/icon?family=Material+Icons",
  },
];

export function Layout({ children }: { children: React.ReactNode }) {
  return (
    // suppressHydrationWarning: themeInitScript sets data-theme/data-mode
    // before React hydrates.
    <html lang="id" suppressHydrationWarning>
      <head>
        <meta charSet="utf-8" />
        <meta
          name="viewport"
          content="width=device-width, initial-scale=1, viewport-fit=cover"
        />
        <meta name="theme-color" content="#1f4d3a" />
        <meta name="apple-mobile-web-app-capable" content="yes" />
        <meta name="mobile-web-app-capable" content="yes" />
        <meta name="apple-mobile-web-app-status-bar-style" content="default" />
        <meta name="apple-mobile-web-app-title" content="Domus" />
        <script dangerouslySetInnerHTML={{ __html: themeInitScript }} />
        <Meta />
        <Links />
      </head>
      <body>
        {children}
        <ScrollRestoration />
        <Scripts />
      </body>
    </html>
  );
}

export function HydrateFallback() {
  return (
    <div
      role="status"
      aria-live="polite"
      aria-label="Memuat aplikasi"
      className="fixed inset-0 z-50 flex flex-col items-center justify-center gap-5 bg-canvas px-4 pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)] text-fg"
    >
      <div className="flex size-20 items-center justify-center rounded-[20px] border border-line bg-surface">
        <svg
          xmlns="http://www.w3.org/2000/svg"
          viewBox="6 6 108 108"
          width={48}
          height={48}
          fill="none"
          strokeLinecap="round"
          strokeLinejoin="round"
          aria-hidden="true"
          className="size-12"
        >
          <path
            d="M28 56V100H92V56"
            strokeWidth={12}
            className="stroke-primary"
          />
          <path
            d="M12 62L60 20L108 62"
            strokeWidth={12}
            className="stroke-accent"
          />
          <path
            d="M60 66V92M49 75H71"
            strokeWidth={7}
            className="stroke-accent"
          />
        </svg>
      </div>
      <div className="flex flex-col items-center gap-3">
        <p className="text-lg font-bold tracking-tight text-fg">Domus</p>
        <div aria-hidden="true" className="flex items-center gap-1.5">
          <span className="size-2 animate-pulse rounded-full bg-primary [animation-delay:-0.3s] motion-reduce:animate-none" />
          <span className="size-2 animate-pulse rounded-full bg-primary [animation-delay:-0.15s] motion-reduce:animate-none" />
          <span className="size-2 animate-pulse rounded-full bg-primary motion-reduce:animate-none" />
        </div>
      </div>
    </div>
  );
}

export default function App() {
  const [queryClient] = useState(() => createQueryClient());
  const [persister] = useState(() => createQueryPersister());
  const [tauriReady, setTauriReady] = useState(() => !isTauri());
  const navigate = useNavigate();

  useEffect(() => {
    if (isTauri()) return;
    initPwaInstallCapture();

    if ("serviceWorker" in navigator) {
      void navigator.serviceWorker.register("/sw.js").catch(() => {
        // Ignore registration failures in unsupported contexts.
      });
    }

    const onPreloadError = () => {
      if (!navigator.onLine) return;
      try {
        const key = "domus:preload-reload-at";
        const last = Number(window.sessionStorage.getItem(key) ?? "0");
        const now = Date.now();
        if (now - last < 10_000) return;
        window.sessionStorage.setItem(key, String(now));
      } catch {
        // Ignore sessionStorage errors and proceed with reload.
      }
      window.location.reload();
    };
    window.addEventListener("vite:preloadError", onPreloadError);
    return () => {
      window.removeEventListener("vite:preloadError", onPreloadError);
    };
  }, []);

  useEffect(() => {
    if (!isTauri()) return;
    let active = true;
    const handledCodes = new Set<string>();
    let unlisten: (() => void) | undefined;

    async function handleDeepLinkUrls(urls: string[] | null) {
      if (!urls?.length) return;
      for (const rawUrl of urls) {
        let parsed: URL;
        try {
          parsed = new URL(rawUrl);
        } catch {
          continue;
        }
        if (parsed.protocol !== "domus:" || parsed.host !== "auth") {
          continue;
        }
        const code = parsed.searchParams.get("code")?.trim();
        if (!code || handledCodes.has(code)) {
          continue;
        }
        handledCodes.add(code);
        try {
          await exchangeOAuthCode(code);
          await queryClient.invalidateQueries({ queryKey: sessionKeys.me });
          if (active) {
            navigate("/", { replace: true });
          }
        } catch {
          // Ignore invalid/expired deep-link code; user stays on current screen.
        }
      }
    }

    void hydrateAuthToken().finally(() => {
      if (active) {
        setTauriReady(true);
      }
    });

    void (async () => {
      try {
        const { getCurrent, onOpenUrl } = await import(
          "@tauri-apps/plugin-deep-link"
        );
        await handleDeepLinkUrls(await getCurrent());
        const fn = await onOpenUrl((urls) => {
          void handleDeepLinkUrls(urls);
        });
        if (active) {
          unlisten = fn;
        } else {
          fn();
        }
      } catch {
        // Ignore when deep-link plugin is unavailable.
      }
    })();

    return () => {
      active = false;
      unlisten?.();
    };
  }, [navigate, queryClient]);

  if (isTauri()) {
    return (
      <QueryClientProvider client={queryClient}>
        <ThemeProvider>
          {tauriReady ? <Outlet /> : <HydrateFallback />}
        </ThemeProvider>
      </QueryClientProvider>
    );
  }

  return (
    <PersistQueryClientProvider
      client={queryClient}
      persistOptions={{
        persister,
        maxAge: OFFLINE_CACHE_MAX_AGE_MS,
        dehydrateOptions: {
          shouldDehydrateQuery: shouldDehydrateOfflineQuery,
        },
      }}
    >
      <ThemeProvider>
        {tauriReady ? <Outlet /> : <HydrateFallback />}
      </ThemeProvider>
    </PersistQueryClientProvider>
  );
}

export function ErrorBoundary({ error }: Route.ErrorBoundaryProps) {
  let message = "Oops!";
  let details = "An unexpected error occurred.";
  let stack: string | undefined;

  if (isRouteErrorResponse(error)) {
    message = error.status === 404 ? "404" : "Error";
    details =
      error.status === 404
        ? "The requested page could not be found."
        : error.statusText || details;
  } else if (import.meta.env.DEV && error && error instanceof Error) {
    details = error.message;
    stack = error.stack;
  }

  return (
    <main className="pt-16 p-4 container mx-auto">
      <h1>{message}</h1>
      <p>{details}</p>
      {stack && (
        <pre className="w-full p-4 overflow-x-auto">
          <code>{stack}</code>
        </pre>
      )}
    </main>
  );
}
