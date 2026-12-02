# Shared Client-Side PDF & Image Viewer

*   **Author:** Anthonius
*   **Status:** Proposed
*   **Date:** 2026-12-02

--------------------------------------------------------------------------------

## Overview

A shared, client-side PDF and image viewer located in `ui/app/shared/ui/media-viewer/` for Domus ([ui/app/](../../ui/app/)). It enables users to view `cantus` sheet music (partitur) and `event` attachments inline or in a preview modal across desktop browsers, mobile browsers, and Tauri v2 desktop/mobile WebViews without relying on native browser PDF embeds or external applications.

## The Problem

Domus already supports uploading and storing PDF and image attachments in `cantus` and `event`, but has no inline PDF viewer. Relying on native `<iframe src=...>` or `<embed>` tags fails on Android and iOS Tauri WebViews, where inline PDF rendering is unsupported or triggers forced external downloads. Meanwhile, `cantus` choir members and liturgical planners need consistent zoom, page navigation, fullscreen reading, and download controls across all devices.

## Goals

*   Provide a single domain-agnostic `MediaViewer` component in `ui/app/shared/ui/media-viewer/` supporting both PDF documents and raster images.
*   Render PDFs single-page on HTML `<canvas>` via `pdfjs-dist` so output is consistent across web browsers and Tauri v2 desktop/mobile WebViews.
*   Support core reading controls: zoom (`0.5x`–`3.0x`, `0.25x` step), `Fit Width` / `Fit Page` scaling, page navigation (`Prev` / `Next`), two-tier fullscreen (native Fullscreen API + CSS viewport overlay fallback with safe-area padding), and cross-platform file download via `s3x` presigned `downloadUrl`.
*   Impose zero `pdfjs-dist` parsing or loading cost on initial SPA boot via dynamic `import("pdfjs-dist")` code-splitting, and cap `devicePixelRatio` at `2` to bound canvas memory allocation and mitigate mobile WebView OOM risk.

## Non-Goals

*   Backend file proxy endpoints (neither open `/api/proxy?url=...` nor resource-scoped `/api/.../file` streaming in v1; S3 bucket CORS handles direct client reads).
*   Multi-page continuous vertical scroll or sliding-window multi-canvas pre-rendering in v1 (single-page rendering keeps canvas memory bounded).
*   Sheet music annotation, freehand drawing, musical transposition, or persistent offline file caching in v1.
*   Bundling `pdfjs-dist` CJK `cmaps` (~3 MB) or `standard_fonts` into [ui/embed.go](../../ui/embed.go) unless real parish PDFs fail to render without them.
*   Feature-specific business logic inside `ui/app/shared/` (zero imports from `~/features/*`, per [AGENTS.md](../../AGENTS.md)).

## Critical User Journeys (CUJs)

### CUJ 1: View and Navigate Sheet Music on Mobile or Desktop

*   **Given**: A user opens a `cantus` song detail page or an `event` detail page containing a PDF or image attachment on a web browser or Tauri mobile/desktop app.
*   **When**: The user views the inline `cantus` partitur card or clicks View on an `event` attachment.
*   **Then**: `MediaViewer` lazy-loads `pdfjs-dist` (for PDFs) or renders the image, displays page `1 / N`, and supports zooming, single-page navigation (`Prev`/`Next` or keyboard arrows when focus is outside form inputs), and two-tier fullscreen without horizontal overflow or control clipping at `360px` viewport width.

### CUJ 2: Download Attachment Cross-Platform

*   **Given**: A user is viewing a PDF or image attachment in `cantus` or `event` with an `s3x` presigned `downloadUrl` (`response-content-disposition=attachment`).
*   **When**: The user clicks the Download button.
*   **Then**: On web browsers, an `<a href={downloadSrc} download={fileName}>` trigger downloads the file; on Tauri desktop/mobile, `@tauri-apps/plugin-opener` (`openUrl`) hands the `downloadUrl` to the OS downloader.

--------------------------------------------------------------------------------

## Technical Plan (Architecture)

### 1. Component Topology (`ui/app/shared/ui/media-viewer/`)

Following Domus feature isolation rules ([AGENTS.md](../../AGENTS.md)) and minimum-file principles, the viewer is consolidated into two primary UI modules plus a focused unit test:

*   **`MediaViewer.tsx`**: Public, domain-agnostic facade accepting `{ src: string; downloadSrc?: string; fileName?: string; mimeType?: string; title?: string; initialPage?: number; className?: string }`. Discriminates `"pdf" | "image" | "unknown"` from explicit `mimeType` (stripping MIME parameters) first, then URL pathname extension (case-insensitive, ignoring S3 query parameters). Renders:
    *   Responsive toolbar (`min-h-11` / `44x44px` touch targets, supporting viewports down to `360px` wide without horizontal overflow) using `useTranslation()` (`~/shared/i18n/`).
    *   Two-tier fullscreen container: attempts `requestFullscreen()` when `document.fullscreenEnabled` is true, falling back to a CSS viewport overlay (`fixed inset-0 z-50` with `env(safe-area-inset-*)` padding) for iOS WKWebView and restricted WebViews.
    *   Lazy-loaded `PdfViewer` (`React.lazy`) for PDFs, plain `<img>` inside the zoom/fullscreen container for images, and a clean fallback download/open card for `"unknown"` media types.
    *   Keyboard shortcuts (`ArrowLeft`, `ArrowRight`, `+`, `-`, `Escape`), guarded against firing when focus is inside `INPUT`, `TEXTAREA`, `SELECT`, or `contentEditable` elements.
*   **`PdfViewer.tsx`**: Dynamically imports `pdfjs-dist` and bundles the worker locally via Vite `?url` import so offline/restricted Tauri WebViews never depend on external CDNs. Loads directly from the CORS-enabled S3 presigned URL (`getDocument({ url: src })`) to enable HTTP `Range` streaming, renders the active page (`currentPage` only) to `<canvas>` with `devicePixelRatio` capped at `2`, uses `ResizeObserver` for `Fit Width` / `Fit Page` recalculation, and cancels pending `RenderTask`s and calls `pdfDocument.destroy()` on page/zoom change or unmount.
*   **`MediaViewer.test.ts`**: Unit tests (`bun test`) for MIME/extension discrimination (including presigned S3 query strings and MIME parameters), zoom clamping (`0.5`–`3.0`), and keyboard target guarding.

### 2. Data Flow

```mermaid
flowchart TD
    A["Feature (CantusSectionCards / EventDetailPage)"] -->|"src (viewUrl), downloadSrc (downloadUrl), mimeType, fileName"| B["MediaViewer (ui/app/shared/ui/media-viewer/)"]
    B -->|"image/*"| C["<img> in Fullscreen/Zoom Container"]
    B -->|"application/pdf (React.lazy)"| D["PdfViewer (pdfjs-dist + local worker)"]
    B -->|"unknown"| E["Download / Open Fallback Card"]
    D -->|"HTTP GET / Range"| F{"S3 Presigned URL (CORS)"}
    F -->|"200 / 206 OK"| G["Render Single Page to <canvas> (DPR <= 2)"]
    F -->|"Error / Corrupt / Password"| H["Error State + Retry / Download Link"]
```

### 3. Infrastructure & Backend Requirements

*   **S3 Bucket CORS**: Must allow `GET` and `HEAD` from web origins plus Tauri WebView origins (`tauri://localhost`, `http://tauri.localhost`, `https://tauri.localhost`), allow `AllowedHeaders: ["Range"]`, and expose `Accept-Ranges`, `Content-Length`, and `Content-Range` for `pdf.js` range streaming.
*   **CSP Compatibility**: [internal/app/fiber.go](../../internal/app/fiber.go) currently leaves `ContentSecurityPolicy` empty. If CSP is enabled later, `worker-src 'self' blob:` and `connect-src` for S3 origins must be permitted.

--------------------------------------------------------------------------------

## Alternatives Considered

### Alternative A: Native `<iframe>` / `<embed>` PDF Rendering

*   **Pros**: Zero new npm dependencies and zero increase to `build/client` / `go:embed` binary size.
*   **Cons**: Android and iOS Tauri WebViews do not reliably render inline PDFs inside `<iframe>` or `<embed>` tags, often showing blank frames or forcing external downloads.
*   **Reason for Rejection**: Inline viewing must work consistently across web browsers and Tauri desktop/mobile WebViews.

### Alternative B: External System App / New Tab Only (`@tauri-apps/plugin-opener`)

*   **Pros**: Delegates PDF rendering, zoom, and printing to the OS or browser's native PDF viewer with minimal UI code.
*   **Cons**: Breaks the in-app rehearsal and event workflow; users lose context and cannot use integrated controls or consistent UI across devices.
*   **Reason for Rejection**: Users need in-app sheet music and attachment viewing with zoom and page navigation.

### Alternative C: Backend File Proxy Endpoint + In-Memory `ArrayBuffer` / `Blob` Buffering

*   **Pros**: Eliminates S3 bucket CORS configuration for web and Tauri origins (`tauri://localhost`, `http://tauri.localhost`).
*   **Cons**: Neither `cantus` nor `event` currently has a streaming proxy endpoint, and routing all PDFs through the Go monolith increases server bandwidth and memory pressure while buffering `ArrayBuffer`/`Blob` bytes risks OOM on mobile WebViews.
*   **Reason for Rejection**: Direct S3 presigned URLs (`viewUrl` and `s3x` `downloadUrl`) with bucket CORS avoid server bottlenecks and client memory duplication.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Performance & Memory**: `PdfViewer` is lazy-loaded via `React.lazy` + dynamic `import("pdfjs-dist")` so initial SPA boot pays zero PDF parsing or loading cost. Single-page canvas rendering caps `devicePixelRatio` at `2` to bound canvas memory allocation on high-DPI mobile WebViews.
*   **Binary Footprint**: [ui/embed.go](../../ui/embed.go) embeds `all:build/client`. Only `pdfjs-dist` core and `pdf.worker.min.mjs` (~1.5–2 MB combined) are bundled; CJK `cmaps` (~3 MB) and `standard_fonts` are excluded.

## Risks & Limits

*   **`.mjs` MIME Type in `go:embed`**: `pdfjs-dist` emits an `.mjs` module worker under `/assets/`. Minimal container images lacking `.mjs` in `/etc/mime.types` could serve `text/plain` or `application/octet-stream`, breaking module worker initialization. Mitigation: verify `.mjs` returns `application/javascript` in `internal/app` tests.
*   **S3 CORS Misconfiguration**: If S3 bucket CORS omits Tauri origins or `AllowedHeaders: ["Range"]`, `pdf.js` cannot load PDFs directly. Mitigation: surface a clear error state with the `downloadUrl` fallback action.
*   **Corrupted or Password-Protected PDFs**: `pdfjs-dist` throws `PasswordException` or `InvalidPDFException`. Mitigation: catch load errors and render an actionable fallback message with the `downloadUrl` button.
*   **Resource & Render Leaks**: Rapid page/zoom changes or unmount during rendering can leak canvases or throw `RenderingCancelledException`. Mitigation: cancel active `RenderTask`s before starting a new render and call `pdfDocument.destroy()` on unmount.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Phase 1: Dependencies & Lockfile

#### 1. `ui/package.json` & `ui/bun.lock` (Modify)

*   **Type / Scope**: Frontend Dependency Configuration
*   **Proposed Changes**: Pin and install `pdfjs-dist` (`^5.x`, e.g., `bun add --cwd ui pdfjs-dist`) and commit updated `ui/bun.lock`.
*   **Phase 1 Checkpoint**: `bun install --cwd ui --frozen-lockfile` succeeds.

### Phase 2: Shared `MediaViewer` Component & EGM Contracts

#### 2. `ui/app/shared/ui/media-viewer/MediaViewer.tsx` (Create)

*   **Type / Scope**: React Shared Facade Component
*   **Proposed Changes**: Export `MediaViewer` accepting `{ src, downloadSrc?, fileName?, mimeType?, title?, initialPage?, className? }`. Implement pure helpers `resolveMediaKind(mimeType?, src?)` (MIME parameters stripped; case-insensitive pathname extension fallback) and `clampZoom(scale)` (`0.5`–`3.0`, step `0.25`). Render responsive toolbar (`min-h-11` buttons, `360px` safe without horizontal overflow or control clipping, `useTranslation()` labels, presets `Fit Width`, `Fit Page`, `100%`, `150%`), two-tier fullscreen container (native `requestFullscreen()` when supported, `fixed inset-0 z-50` CSS overlay with `env(safe-area-inset-*)` fallback), plain `<img>` view, `React.lazy` boundary for `PdfViewer`, `"unknown"` MIME download card, cross-platform download (`<a href={downloadSrc} download={fileName}>` on web; `openUrl(downloadSrc)` from `@tauri-apps/plugin-opener` when `isTauri()`), and input-guarded keyboard shortcuts (`ArrowLeft`, `ArrowRight`, `+`, `-`, `Escape`).

#### 3. `ui/app/shared/ui/media-viewer/PdfViewer.tsx` (Create)

*   **Type / Scope**: React Shared UI Component (Lazy-Loaded)
*   **Proposed Changes**: Dynamically import `pdfjs-dist` and set `GlobalWorkerOptions.workerSrc` from `pdfjs-dist/build/pdf.worker.min.mjs?url`. Load `getDocument({ url: src })`, track `totalPages`, render `currentPage` to `<canvas>` with `Math.min(window.devicePixelRatio || 1, 2)`, recalculate `Fit Width` / `Fit Page` via `ResizeObserver`, cancel active `RenderTask`s on state change/unmount, call `pdfDocument.destroy()` on unmount, and render an error/download state on `PasswordException` or load failure.

#### 4. `ui/app/shared/ui/media-viewer/MediaViewer.test.ts` (Create)

*   **Type / Scope**: Unit Test (`bun test`)
*   **Proposed Changes**: Test `resolveMediaKind` (MIME with `; charset=...`, presigned S3 URLs with query params, uppercase extensions, unknown types) and `clampZoom` (`0.5`–`3.0` bounds).

#### 5. `ui/app/shared/ui/media-viewer/EGM.md` & `ui/app/shared/ui/EGM.md` (Create / Modify)

*   **Type / Scope**: EGM Directory Contracts
*   **Proposed Changes**: Document `ui/app/shared/ui/media-viewer/` responsibilities and boundaries in `EGM.md` and register `./media-viewer/EGM.md` in [ui/app/shared/ui/EGM.md](../../ui/app/shared/ui/EGM.md).
*   **Phase 2 Checkpoint**: `mise run qc:ui` passes (`biome check ui/app`, typecheck, `bun test --cwd ui`, `vite build`).

### Phase 3: Feature Consumer Integration & i18n

#### 6. `ui/app/features/cantus/components/CantusSectionCards.tsx` (Modify)

*   **Type / Scope**: Feature Integration (`cantus`)
*   **Proposed Changes**: In the media list renderer (lines 993–1094), render `MediaViewer` inline for both `m.type === "image"` and `m.type === "pdf"` when `src` (`m.viewUrl || m.downloadUrl`) is present, mapping `CantusMedia` fields to `src={src}`, `downloadSrc={m.downloadUrl}`, `fileName={m.title}`, and `mimeType={m.type === "pdf" ? "application/pdf" : "image/*"}`.

#### 7. `ui/app/features/event/pages/EventDetailPage.tsx` (Modify)

*   **Type / Scope**: Feature Integration (`event`)
*   **Proposed Changes**: In the attachment list (lines 937–996), for `att.type === "pdf"` or `att.type === "image"` with `att.viewUrl`, open `MediaViewer` in a preview dialog/modal on clicking View (`event.viewAttachmentAction`) instead of `<a target="_blank">`, mapping `EventAttachment` fields to `src={att.viewUrl}`, `downloadSrc={att.downloadUrl || att.viewUrl}`, `fileName={att.title}`, and `mimeType={att.mimeType}`.

#### 8. `ui/app/shared/i18n/` Locale Files (Modify)

*   **Type / Scope**: Localization
*   **Proposed Changes**: Add `mediaViewer.*` translation keys (page indicator, zoom presets, fullscreen, download, error/retry) to the shared i18n bundles.

### Verification Plan

*   **UI Quality Control**: `mise run qc:ui` (runs `biome check ui/app`, TypeScript typecheck, `bun test --cwd ui`, and Vite production build).
*   **Embedded Binary & `.mjs` MIME Check**: `mise run build:ui` followed by `go test -race ./internal/app/...` to verify `go:embed all:build/client` serves the bundled `pdf.worker.min.mjs` asset with HTTP `200` and `application/javascript`.
*   **Manual Cross-Device Check**: Verify PDF and image rendering, zoom, two-tier fullscreen, and download in desktop browser, mobile viewport (`360px`), and Tauri desktop/mobile WebView.

--------------------------------------------------------------------------------

*Drafted with EGM*
