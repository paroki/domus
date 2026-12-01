import { QueryClientProvider } from "@tanstack/react-query";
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
import { createQueryClient } from "~/shared/api/query-client";
import { exchangeOAuthCode, sessionKeys } from "~/shared/api/session";
import { hydrateAuthToken } from "~/shared/platform/authStorage";
import { isTauri } from "~/shared/platform/runtime";
import { ThemeProvider, themeInitScript } from "~/shared/theme/theme";

export const links: Route.LinksFunction = () => [
  { rel: "icon", type: "image/svg+xml", href: "/logo.svg" },
  { rel: "icon", type: "image/png", sizes: "192x192", href: "/logo-192.png" },
  { rel: "apple-touch-icon", href: "/logo-192.png" },
  { rel: "manifest", href: "/manifest.webmanifest" },
  { rel: "preconnect", href: "https://fonts.googleapis.com" },
  {
    rel: "preconnect",
    href: "https://fonts.gstatic.com",
    crossOrigin: "anonymous",
  },
  {
    rel: "stylesheet",
    href: "https://fonts.googleapis.com/css2?family=Inter:ital,opsz,wght@0,14..32,100..900;1,14..32,100..900&display=swap",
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
        <meta name="theme-color" content="#1e40af" />
        <meta name="apple-mobile-web-app-capable" content="yes" />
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

export default function App() {
  const [queryClient] = useState(() => createQueryClient());
  const [tauriReady, setTauriReady] = useState(() => !isTauri());
  const navigate = useNavigate();

  useEffect(() => {
    if ("serviceWorker" in navigator) {
      navigator.serviceWorker.register("/sw.js").catch(() => {});
    }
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

  return (
    <QueryClientProvider client={queryClient}>
      <ThemeProvider>{tauriReady ? <Outlet /> : null}</ThemeProvider>
    </QueryClientProvider>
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
