# media-viewer

## Overview

Shared, domain-agnostic client-side PDF and image viewer for Web browsers and Tauri v2 desktop/mobile WebViews.

## Interface

- `MediaViewerProps`, `MediaKind`, `MIN_ZOOM`, `MAX_ZOOM`, `ZOOM_STEP`, `resolveMediaKind`, `clampZoom`, `isEditableTarget`, `MediaViewer` [MediaViewer.tsx:MediaViewer] — Public facade resolving media kind (`"pdf" | "image" | "unknown"`), rendering a responsive `360px`-safe toolbar (`min-h-11` buttons), two-tier fullscreen container (native `requestFullscreen()` with `fixed inset-0 z-50` safe-area overlay fallback), `<img>` view, lazy-loaded `PdfViewer`, unknown-type fallback card, cross-platform download (`<a download>` on web; `@tauri-apps/plugin-opener` `openUrl` on Tauri), and input-guarded keyboard shortcuts.
- `PdfFitMode`, `PdfViewerProps`, `default` (`PdfViewer`) [PdfViewer.tsx:PdfViewer] — Code-split PDF renderer dynamically importing `pdfjs-dist` with local Vite `?url` worker (`pdf.worker.min.mjs`), single-page `<canvas>` rendering capped at `devicePixelRatio <= 2`, `ResizeObserver` fit scaling, and `RenderTask` / `PDFDocumentProxy` cleanup.

## Invariants

- Zero imports from `~/features/*` (shared layer isolation).
- `pdfjs-dist` is never imported statically at SPA boot; `MediaViewer.tsx` loads `PdfViewer.tsx` via `React.lazy`, and `PdfViewer.tsx` imports `pdfjs-dist` dynamically [MediaViewer.tsx:MediaViewer] [PdfViewer.tsx:PdfViewer].
- `devicePixelRatio` is capped at `2` when sizing the PDF `<canvas>` [PdfViewer.tsx:PdfViewer].
- Pending `RenderTask`s are cancelled and `pdfDocument.destroy()` is called on source change or unmount [PdfViewer.tsx:PdfViewer].
- Keyboard shortcuts ignore events originating from `INPUT`, `TEXTAREA`, `SELECT`, or `contentEditable` targets [MediaViewer.tsx:isEditableTarget].

## Side Effects

- Registers `fullscreenchange` and (when fullscreen) `window` `keydown` listeners, plus `ResizeObserver` on the PDF viewport container [MediaViewer.tsx:MediaViewer] [PdfViewer.tsx:PdfViewer].
- Fetches PDF bytes directly from S3 presigned URLs via `pdfjs-dist` (`getDocument({ url })`), and invokes `@tauri-apps/plugin-opener` (`openUrl`) on Tauri downloads [PdfViewer.tsx:PdfViewer] [MediaViewer.tsx:MediaViewer].

## Verification

- Run: `bun test --cwd ui app/shared/ui/media-viewer/MediaViewer.test.ts`
- Run: `mise run qc:ui`
