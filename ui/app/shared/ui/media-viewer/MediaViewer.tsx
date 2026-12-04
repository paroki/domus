import {
  AlertTriangle,
  ChevronLeft,
  ChevronRight,
  Download,
  FileText,
  Loader2,
  Maximize2,
  Minimize2,
  RotateCw,
  ZoomIn,
  ZoomOut,
} from "lucide-react";
import {
  lazy,
  Suspense,
  useCallback,
  useEffect,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { isTauri } from "~/shared/platform/runtime";
import type { PdfFitMode } from "./PdfViewer";

const LazyPdfViewer = lazy(() => import("./PdfViewer"));

export type MediaKind = "pdf" | "image" | "unknown";

export const MIN_ZOOM = 0.5;
export const MAX_ZOOM = 3.0;
export const ZOOM_STEP = 0.25;

const IMAGE_EXTENSIONS = new Set([
  ".png",
  ".jpg",
  ".jpeg",
  ".webp",
  ".gif",
  ".svg",
  ".avif",
  ".bmp",
]);

export interface MediaViewerProps {
  src: string;
  downloadSrc?: string;
  fileName?: string;
  mimeType?: string;
  title?: string;
  initialPage?: number;
  className?: string;
  onRetry?: () => void;
}

/**
 * Resolves media type from explicit MIME type (ignoring parameters) first,
 * then falls back to URL pathname extension (ignoring S3 query parameters).
 */
export function resolveMediaKind(mimeType?: string, src?: string): MediaKind {
  const baseMime = mimeType?.split(";")[0]?.trim().toLowerCase();
  if (baseMime === "application/pdf") return "pdf";
  if (baseMime?.startsWith("image/")) return "image";

  if (!src) return "unknown";
  let pathname = src;
  try {
    pathname = new URL(src, "https://placeholder.invalid").pathname;
  } catch {
    pathname = src.split(/[?#]/)[0] ?? src;
  }

  const dotIdx = pathname.lastIndexOf(".");
  if (dotIdx === -1) return "unknown";
  const ext = pathname.slice(dotIdx).toLowerCase();
  if (ext === ".pdf") return "pdf";
  if (IMAGE_EXTENSIONS.has(ext)) return "image";
  return "unknown";
}

export function clampZoom(scale: number): number {
  if (!Number.isFinite(scale)) return 1;
  const clamped = Math.min(Math.max(scale, MIN_ZOOM), MAX_ZOOM);
  return Math.round(clamped * 100) / 100;
}

export function isEditableTarget(target: EventTarget | null): boolean {
  if (!target || typeof target !== "object") return false;
  const el = target as {
    tagName?: string;
    isContentEditable?: boolean;
    getAttribute?: (name: string) => string | null;
  };
  const tag = el.tagName?.toUpperCase();
  if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") {
    return true;
  }
  if (el.isContentEditable) return true;
  const ce = el.getAttribute?.("contenteditable")?.toLowerCase();
  return ce === "" || ce === "true" || ce === "plaintext-only";
}

export function MediaViewer({
  src,
  downloadSrc,
  fileName,
  mimeType,
  title,
  initialPage = 1,
  className = "",
  onRetry,
}: MediaViewerProps) {
  const { t } = useTranslation();
  const containerRef = useRef<HTMLDivElement>(null);
  const kind = resolveMediaKind(mimeType, src);
  const resolvedDownload = downloadSrc || src;
  const nativeTauri = isTauri();

  const [currentPage, setCurrentPage] = useState(Math.max(1, initialPage));
  const [totalPages, setTotalPages] = useState(0);
  const [fitMode, setFitMode] = useState<PdfFitMode>("fit-width");
  const [zoom, setZoom] = useState(1);
  const [effectiveScale, setEffectiveScale] = useState(1);
  const [nativeFullscreen, setNativeFullscreen] = useState(false);
  const [cssFullscreen, setCssFullscreen] = useState(false);
  const [imgError, setImgError] = useState(false);
  const [imgReloadSeq, setImgReloadSeq] = useState(0);

  const isFullscreen = nativeFullscreen || cssFullscreen;

  useEffect(() => {
    setCurrentPage(Math.max(1, initialPage));
    setTotalPages(0);
    setImgError(false);
  }, [src, initialPage]);

  useEffect(() => {
    const onFullscreenChange = () => {
      setNativeFullscreen(
        typeof document !== "undefined" &&
          document.fullscreenElement === containerRef.current,
      );
    };
    document.addEventListener("fullscreenchange", onFullscreenChange);
    return () =>
      document.removeEventListener("fullscreenchange", onFullscreenChange);
  }, []);

  const handleToggleFullscreen = useCallback(async () => {
    if (isFullscreen) {
      if (
        typeof document !== "undefined" &&
        document.fullscreenElement === containerRef.current
      ) {
        await document.exitFullscreen().catch(() => {});
      }
      setCssFullscreen(false);
      return;
    }

    const el = containerRef.current;
    if (
      typeof document !== "undefined" &&
      document.fullscreenEnabled &&
      el?.requestFullscreen
    ) {
      try {
        await el.requestFullscreen();
        return;
      } catch {
        // Fallback for WebViews (e.g. iOS WKWebView) that reject requestFullscreen.
      }
    }
    setCssFullscreen(true);
  }, [isFullscreen]);

  const handleNativeDownload = useCallback(async () => {
    if (!resolvedDownload) return;
    const { openUrl } = await import("@tauri-apps/plugin-opener");
    await openUrl(resolvedDownload);
  }, [resolvedDownload]);

  const handleZoomOut = useCallback(() => {
    const base = fitMode === "custom" ? zoom : effectiveScale;
    setFitMode("custom");
    setZoom(clampZoom(base - ZOOM_STEP));
  }, [fitMode, zoom, effectiveScale]);

  const handleZoomIn = useCallback(() => {
    const base = fitMode === "custom" ? zoom : effectiveScale;
    setFitMode("custom");
    setZoom(clampZoom(base + ZOOM_STEP));
  }, [fitMode, zoom, effectiveScale]);

  const handlePrevPage = useCallback(() => {
    setCurrentPage((p) => Math.max(1, p - 1));
  }, []);

  const handleNextPage = useCallback(() => {
    setCurrentPage((p) => (totalPages > 0 ? Math.min(totalPages, p + 1) : p));
  }, [totalPages]);

  const handleShortcut = useCallback(
    (key: string, target: EventTarget | null, preventDefault: () => void) => {
      if (isEditableTarget(target)) return;
      if (key === "Escape" && cssFullscreen) {
        preventDefault();
        setCssFullscreen(false);
        return;
      }
      if (kind === "pdf") {
        if (key === "ArrowLeft") {
          preventDefault();
          handlePrevPage();
          return;
        }
        if (key === "ArrowRight") {
          preventDefault();
          handleNextPage();
          return;
        }
      }
      if (key === "+" || key === "=") {
        preventDefault();
        handleZoomIn();
      } else if (key === "-") {
        preventDefault();
        handleZoomOut();
      }
    },
    [
      cssFullscreen,
      kind,
      handlePrevPage,
      handleNextPage,
      handleZoomIn,
      handleZoomOut,
    ],
  );

  useEffect(() => {
    if (!isFullscreen) return;
    const onWindowKeyDown = (e: KeyboardEvent) => {
      handleShortcut(e.key, e.target, () => e.preventDefault());
    };
    window.addEventListener("keydown", onWindowKeyDown);
    return () => window.removeEventListener("keydown", onWindowKeyDown);
  }, [isFullscreen, handleShortcut]);

  const toolbarBtnClass =
    "inline-flex min-h-11 min-w-11 items-center justify-center gap-1 rounded-lg border border-line bg-canvas px-2.5 text-xs font-semibold text-fg transition-colors hover:bg-surface-2 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary disabled:cursor-not-allowed disabled:opacity-50";

  const activePresetClass =
    "border-primary bg-primary/10 text-primary hover:bg-primary/15";

  const shellClass = cssFullscreen
    ? "fixed inset-0 z-50 flex flex-col overflow-hidden bg-canvas pt-[env(safe-area-inset-top)] pr-[env(safe-area-inset-right)] pb-[env(safe-area-inset-bottom)] pl-[env(safe-area-inset-left)]"
    : `flex flex-col overflow-hidden rounded-lg border border-line bg-canvas ${
        nativeFullscreen ? "h-full w-full" : ""
      } ${className}`;

  const renderDownloadButton = () => {
    if (!resolvedDownload) return null;
    if (nativeTauri) {
      return (
        <button
          type="button"
          onClick={() => void handleNativeDownload()}
          aria-label={t("mediaViewer.download")}
          className={toolbarBtnClass}
        >
          <Download aria-hidden className="size-4" />
          <span className="hidden sm:inline">{t("mediaViewer.download")}</span>
        </button>
      );
    }
    return (
      <a
        href={resolvedDownload}
        download={fileName || true}
        target="_blank"
        rel="noopener noreferrer"
        aria-label={t("mediaViewer.download")}
        className={`${toolbarBtnClass} no-underline`}
      >
        <Download aria-hidden className="size-4" />
        <span className="hidden sm:inline">{t("mediaViewer.download")}</span>
      </a>
    );
  };

  return (
    // biome-ignore lint/a11y/noStaticElementInteractions: focusable viewer container scopes keyboard shortcuts
    <div
      ref={containerRef}
      // biome-ignore lint/a11y/noNoninteractiveTabindex: keyboard shortcuts require focusable viewer region
      tabIndex={0}
      onKeyDown={(e) => {
        if (isFullscreen) return;
        handleShortcut(e.key, e.target, () => e.preventDefault());
      }}
      className={`${shellClass} focus:outline-none focus-visible:ring-2 focus-visible:ring-primary`}
    >
      <div className="flex flex-wrap items-center justify-between gap-1.5 border-b border-line bg-surface px-2 py-2 sm:px-3">
        <div className="flex min-w-0 items-center gap-2">
          {title && (
            <span className="truncate text-sm font-semibold text-fg">
              {title}
            </span>
          )}
          {kind === "pdf" && totalPages > 0 && (
            <div className="flex items-center gap-1">
              <button
                type="button"
                onClick={handlePrevPage}
                disabled={currentPage <= 1}
                aria-label={t("mediaViewer.prevPage")}
                className={toolbarBtnClass}
              >
                <ChevronLeft aria-hidden className="size-4" />
              </button>
              <span className="min-w-12 text-center text-xs font-medium tabular-nums text-fg">
                {t("mediaViewer.pageIndicator", {
                  current: currentPage,
                  total: totalPages,
                })}
              </span>
              <button
                type="button"
                onClick={handleNextPage}
                disabled={currentPage >= totalPages}
                aria-label={t("mediaViewer.nextPage")}
                className={toolbarBtnClass}
              >
                <ChevronRight aria-hidden className="size-4" />
              </button>
            </div>
          )}
        </div>

        <div className="flex flex-wrap items-center gap-1">
          {kind !== "unknown" && (
            <>
              <button
                type="button"
                onClick={handleZoomOut}
                disabled={fitMode === "custom" && zoom <= MIN_ZOOM}
                aria-label={t("mediaViewer.zoomOut")}
                className={toolbarBtnClass}
              >
                <ZoomOut aria-hidden className="size-4" />
              </button>
              <button
                type="button"
                onClick={() => setFitMode("fit-width")}
                className={`${toolbarBtnClass} ${
                  fitMode === "fit-width" ? activePresetClass : ""
                }`}
              >
                {t("mediaViewer.fitWidth")}
              </button>
              <button
                type="button"
                onClick={() => setFitMode("fit-page")}
                className={`${toolbarBtnClass} ${
                  fitMode === "fit-page" ? activePresetClass : ""
                }`}
              >
                {t("mediaViewer.fitPage")}
              </button>
              <button
                type="button"
                onClick={() => {
                  setFitMode("custom");
                  setZoom(1);
                }}
                className={`${toolbarBtnClass} hidden sm:inline-flex ${
                  fitMode === "custom" && zoom === 1 ? activePresetClass : ""
                }`}
              >
                100%
              </button>
              <button
                type="button"
                onClick={() => {
                  setFitMode("custom");
                  setZoom(1.5);
                }}
                className={`${toolbarBtnClass} hidden sm:inline-flex ${
                  fitMode === "custom" && zoom === 1.5 ? activePresetClass : ""
                }`}
              >
                150%
              </button>
              <button
                type="button"
                onClick={handleZoomIn}
                disabled={fitMode === "custom" && zoom >= MAX_ZOOM}
                aria-label={t("mediaViewer.zoomIn")}
                className={toolbarBtnClass}
              >
                <ZoomIn aria-hidden className="size-4" />
              </button>
            </>
          )}

          <button
            type="button"
            onClick={() => void handleToggleFullscreen()}
            aria-label={
              isFullscreen
                ? t("mediaViewer.exitFullscreen")
                : t("mediaViewer.fullscreen")
            }
            className={toolbarBtnClass}
          >
            {isFullscreen ? (
              <Minimize2 aria-hidden className="size-4" />
            ) : (
              <Maximize2 aria-hidden className="size-4" />
            )}
          </button>

          {renderDownloadButton()}
        </div>
      </div>

      {kind === "pdf" && (
        <Suspense
          fallback={
            <div className="flex min-h-[20rem] flex-1 items-center justify-center bg-surface-2/40 p-6">
              <div className="flex items-center gap-2 text-sm text-muted">
                <Loader2
                  aria-hidden
                  className="size-4 animate-spin text-primary"
                />
                <span>{t("mediaViewer.loading")}</span>
              </div>
            </div>
          }
        >
          <LazyPdfViewer
            src={src}
            currentPage={currentPage}
            fitMode={fitMode}
            zoom={zoom}
            onTotalPagesChange={setTotalPages}
            onEffectiveScaleChange={setEffectiveScale}
            onDownload={() => void handleNativeDownload()}
            onRetry={onRetry}
            downloadHref={resolvedDownload}
            downloadFileName={fileName}
            isTauriEnv={nativeTauri}
          />
        </Suspense>
      )}

      {kind === "image" && (
        <div
          className={`flex min-h-[16rem] flex-1 items-start justify-center overflow-auto bg-surface-2/40 p-3 ${
            isFullscreen ? "h-full" : "max-h-[70vh]"
          }`}
        >
          {imgError ? (
            <div className="my-auto flex max-w-md flex-col items-center gap-3 rounded-lg border border-line bg-surface p-5 text-center">
              <AlertTriangle aria-hidden className="size-7 text-danger" />
              <p className="text-sm font-medium text-fg">
                {t("mediaViewer.errorLoad")}
              </p>
              <div className="flex flex-wrap items-center justify-center gap-2">
                <button
                  type="button"
                  onClick={() => {
                    setImgError(false);
                    setImgReloadSeq((n) => n + 1);
                    onRetry?.();
                  }}
                  className="inline-flex min-h-11 items-center justify-center gap-1.5 rounded-lg border border-line px-4 text-sm font-semibold text-fg hover:bg-surface-2"
                >
                  <RotateCw aria-hidden className="size-4" />
                  {t("mediaViewer.retry")}
                </button>
                {renderDownloadButton()}
              </div>
            </div>
          ) : (
            <img
              key={`${src}:${imgReloadSeq}`}
              src={src}
              alt={title || fileName || t("mediaViewer.imageAlt")}
              loading="lazy"
              onError={() => setImgError(true)}
              style={
                fitMode === "custom"
                  ? {
                      width: `${Math.round(zoom * 100)}%`,
                      maxWidth: "none",
                    }
                  : undefined
              }
              className={
                fitMode === "fit-page"
                  ? "max-h-full max-w-full rounded border border-line bg-canvas object-contain"
                  : fitMode === "fit-width"
                    ? "h-auto w-full rounded border border-line bg-canvas object-contain"
                    : "h-auto rounded border border-line bg-canvas"
              }
            />
          )}
        </div>
      )}

      {kind === "unknown" && (
        <div className="flex min-h-[14rem] flex-1 flex-col items-center justify-center gap-3 p-6 text-center">
          <FileText aria-hidden className="size-8 text-muted" />
          <p className="text-sm font-medium text-fg">
            {t("mediaViewer.unsupportedType")}
          </p>
          {renderDownloadButton()}
        </div>
      )}
    </div>
  );
}
