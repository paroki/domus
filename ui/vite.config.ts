import path from "node:path";
import { reactRouter } from "@react-router/dev/vite";
import tailwindcss from "@tailwindcss/vite";
import { sentryVitePlugin } from "@sentry/vite-plugin";
import { defineConfig, loadEnv } from "vite";
import istanbul from "vite-plugin-istanbul";

export default defineConfig(({ mode }) => {
  // Load VITE_* from repo root .env while letting shell process.env override.
  const env = loadEnv(mode, path.resolve(import.meta.dirname, ".."), "VITE_");
  const apiTarget =
    process.env.VITE_API_TARGET ?? env.VITE_API_TARGET ?? "http://127.0.0.1:8080";
  const rawAllowedHosts =
    process.env.VITE_ALLOWED_HOSTS ?? env.VITE_ALLOWED_HOSTS ?? "dev.itstoni.com";
  const allowedHosts = rawAllowedHosts
    .split(",")
    .map((h) => h.trim())
    .filter(Boolean);

  return {
    // Expose only APP_SENTRY_* (never APP_DB_URL etc.) to the client bundle.
    envPrefix: ["VITE_", "APP_SENTRY_"],
    build: { sourcemap: Boolean(process.env.APP_SENTRY_AUTH_TOKEN) },
    plugins: [
      tailwindcss(),
      reactRouter(),
      istanbul({
        include: ["app/**"],
        exclude: ["node_modules", "test/"],
        extension: [".js", ".ts", ".tsx"],
        requireEnv: true,
      }),
      // Uploads source maps only when APP_SENTRY_AUTH_TOKEN is set (CI/release build).
      sentryVitePlugin({
        org: "doyolabs",
        project: "domus-ui",
        authToken: process.env.APP_SENTRY_AUTH_TOKEN,
        disable: !process.env.APP_SENTRY_AUTH_TOKEN,
        release: { name: process.env.APP_SENTRY_RELEASE },
        sourcemaps: { filesToDeleteAfterUpload: ["build/client/**/*.map"] },
      }),
    ],
    resolve: {
      tsconfigPaths: true,
    },
    optimizeDeps: {
      include: ["pdfjs-dist", "uqr"],
    },
    // ponytail: targets default backend port 8080; override via VITE_API_TARGET for multi-port setups.
    server: {
      host: true,
      allowedHosts,
      proxy: {
        "/api": {
          target: apiTarget,
          // Preserve original Host header so backend OAuth c.BaseURL() sees the public domain.
          changeOrigin: false,
        },
        "/mcp": {
          target: apiTarget,
          changeOrigin: false,
        },
      },
    },
  };
});
