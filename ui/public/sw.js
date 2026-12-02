const SHELL_CACHE = "domus-shell-v1";
const ASSETS_CACHE = "domus-assets-v1";
const MAX_ASSET_ENTRIES = 100;
const NAVIGATE_TIMEOUT_MS = 4000;

self.addEventListener("install", (event) => {
  event.waitUntil(
    caches
      .open(SHELL_CACHE)
      .then((cache) => cache.add(new Request("/", { cache: "reload" })))
      .catch(() => undefined)
      .then(() => self.skipWaiting()),
  );
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((keys) =>
        Promise.all(
          keys
            .filter((k) => k !== SHELL_CACHE && k !== ASSETS_CACHE)
            .map((k) => caches.delete(k)),
        ),
      )
      .then(() => self.clients.claim()),
  );
});

async function putAssetBounded(request, response) {
  const cache = await caches.open(ASSETS_CACHE);
  const existing = await cache.match(request);
  if (!existing) {
    const keys = await cache.keys();
    while (keys.length >= MAX_ASSET_ENTRIES) {
      const oldest = keys.shift();
      if (oldest) {
        await cache.delete(oldest);
      }
    }
  }
  await cache.put(request, response);
}

self.addEventListener("fetch", (event) => {
  const { request } = event;
  if (request.method !== "GET") return;

  const url = new URL(request.url);
  if (url.origin !== self.location.origin) return;
  if (url.pathname.startsWith("/api/") || url.pathname === "/api") return;
  if (url.pathname.startsWith("/mcp/") || url.pathname === "/mcp") return;
  if (request.headers.get("accept")?.includes("text/event-stream")) return;

  if (request.mode === "navigate") {
    event.respondWith(
      (async () => {
        const controller = new AbortController();
        const timer = setTimeout(() => controller.abort(), NAVIGATE_TIMEOUT_MS);
        try {
          const networkResp = await fetch(request, {
            signal: controller.signal,
          });
          clearTimeout(timer);
          if (networkResp.ok) {
            const cache = await caches.open(SHELL_CACHE);
            await cache.put("/", networkResp.clone());
          }
          return networkResp;
        } catch {
          clearTimeout(timer);
          const cache = await caches.open(SHELL_CACHE);
          const cached = await cache.match("/");
          if (cached) return cached;
          return new Response("Offline", {
            status: 503,
            statusText: "Service Unavailable",
            headers: { "Content-Type": "text/plain; charset=utf-8" },
          });
        }
      })(),
    );
    return;
  }

  if (url.pathname.startsWith("/assets/")) {
    event.respondWith(
      (async () => {
        const cache = await caches.open(ASSETS_CACHE);
        const cached = await cache.match(request);
        if (cached) return cached;
        const networkResp = await fetch(request);
        if (networkResp.status === 200) {
          await putAssetBounded(request, networkResp.clone());
        }
        return networkResp;
      })(),
    );
  }
});

self.addEventListener("push", (event) => {
  let title = "Domus";
  let body = "";
  let url = "/";

  if (event.data) {
    try {
      const payload = event.data.json();
      if (payload && typeof payload === "object") {
        if (typeof payload.title === "string" && payload.title.trim()) {
          title = payload.title;
        }
        if (typeof payload.body === "string") {
          body = payload.body;
        }
        if (typeof payload.url === "string" && payload.url.trim()) {
          url = payload.url;
        }
      }
    } catch {
      body = event.data.text();
    }
  }

  event.waitUntil(
    self.registration.showNotification(title, {
      body,
      icon: "/logo-192.png",
      badge: "/logo-192.png",
      data: { url },
    }),
  );
});

self.addEventListener("notificationclick", (event) => {
  event.notification.close();
  const targetUrl =
    (event.notification.data && event.notification.data.url) || "/";

  event.waitUntil(
    self.clients
      .matchAll({ type: "window", includeUncontrolled: true })
      .then((clientsList) => {
        for (const client of clientsList) {
          if ("focus" in client) {
            if ("navigate" in client && targetUrl) {
              void client.navigate(targetUrl);
            }
            return client.focus();
          }
        }
        if (self.clients.openWindow) {
          return self.clients.openWindow(targetUrl);
        }
        return undefined;
      }),
  );
});
