import { AlertTriangle, Download, Loader2, RotateCw } from "lucide-react";
import type {
  PDFDocumentLoadingTask,
  PDFDocumentProxy,
  RenderTask,
} from "pdfjs-dist";
import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";

export type PdfFitMode = "custom" | "fit-width" | "fit-page";

export interface PdfViewerProps {
  src: string;
  currentPage: number;
  fitMode: PdfFitMode;
  zoom: number;
  onTotalPagesChange: (total: number) => void;
  onEffectiveScaleChange?: (scale: number) => void;
  onDownload?: () => void;
  onRetry?: () => void;
  downloadHref?: string;
  downloadFileName?: string;
  isTauriEnv?: boolean;
}

const MAX_DPR = 2;
const VIEWPORT_PADDING_PX = 24;

function isCancellationError(err: unknown): boolean {
  return (
    err instanceof Error &&
    (err.name === "RenderingCancelledException" ||
      err.message.toLowerCase().includes("rendering cancelled"))
  );
}

function isPasswordError(err: unknown): boolean {
  return (
    err instanceof Error &&
    (err.name === "PasswordException" ||
      err.message.toLowerCase().includes("password"))
  );
}

export default function PdfViewer({
  src,
  currentPage,
  fitMode,
  zoom,
  onTotalPagesChange,
  onEffectiveScaleChange,
  onDownload,
  onRetry,
  downloadHref,
  downloadFileName,
  isTauriEnv = false,
}: PdfViewerProps) {
  const { t } = useTranslation();
  const containerRef = useRef<HTMLDivElement>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const loadingTaskRef = useRef<PDFDocumentLoadingTask | null>(null);
  const pdfDocRef = useRef<PDFDocumentProxy | null>(null);
  const renderTaskRef = useRef<RenderTask | null>(null);

  const [loadingDoc, setLoadingDoc] = useState(true);
  const [renderingPage, setRenderingPage] = useState(false);
  const [errorKey, setErrorKey] = useState<string | null>(null);
  const [reloadSeq, setReloadSeq] = useState(0);
  const [containerSize, setContainerSize] = useState({ width: 0, height: 0 });
  const [docVersion, setDocVersion] = useState(0);

  const onTotalPagesRef = useRef(onTotalPagesChange);
  onTotalPagesRef.current = onTotalPagesChange;
  const onEffectiveScaleRef = useRef(onEffectiveScaleChange);
  onEffectiveScaleRef.current = onEffectiveScaleChange;

  useEffect(() => {
    const el = containerRef.current;
    if (!el) return;

    const updateSize = () => {
      setContainerSize({
        width: el.clientWidth,
        height: el.clientHeight,
      });
    };
    updateSize();

    if (typeof ResizeObserver === "undefined") return;
    const observer = new ResizeObserver(updateSize);
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    let cancelled = false;
    setLoadingDoc(true);
    setErrorKey(null);
    onTotalPagesRef.current(0);

    const loadDocument = async () => {
      try {
        const [pdfjs, workerMod] = await Promise.all([
          import("pdfjs-dist"),
          import("pdfjs-dist/build/pdf.worker.min.mjs?url"),
        ]);

        if (cancelled) return;
        pdfjs.GlobalWorkerOptions.workerSrc = workerMod.default;

        const loadingTask = pdfjs.getDocument({ url: src });
        loadingTaskRef.current = loadingTask;
        const doc = await loadingTask.promise;

        if (cancelled) {
          await loadingTask.destroy();
          return;
        }

        if (pdfDocRef.current && pdfDocRef.current !== doc) {
          await pdfDocRef.current.cleanup();
        }
        pdfDocRef.current = doc;
        onTotalPagesRef.current(doc.numPages);
        setDocVersion((v) => v + 1);
      } catch (err) {
        if (cancelled) return;
        setErrorKey(
          isPasswordError(err)
            ? "mediaViewer.errorPassword"
            : "mediaViewer.errorLoad",
        );
      } finally {
        if (!cancelled) {
          setLoadingDoc(false);
        }
      }
    };

    void loadDocument();

    return () => {
      cancelled = true;
      renderTaskRef.current?.cancel();
      renderTaskRef.current = null;
      const doc = pdfDocRef.current;
      pdfDocRef.current = null;
      if (doc) {
        void doc.cleanup();
      }
      const task = loadingTaskRef.current;
      loadingTaskRef.current = null;
      if (task && !task.destroyed) {
        void task.destroy();
      }
    };
  }, [src, reloadSeq]);

  const renderPage = useCallback(async () => {
    const doc = pdfDocRef.current;
    const canvas = canvasRef.current;
    if (!doc || !canvas || docVersion === 0) return;

    const safePage = Math.min(Math.max(1, currentPage), doc.numPages);
    renderTaskRef.current?.cancel();
    renderTaskRef.current = null;

    setRenderingPage(true);

    let activeTask: RenderTask | null = null;
    try {
      const page = await doc.getPage(safePage);
      if (pdfDocRef.current !== doc) return;

      const baseViewport = page.getViewport({ scale: 1 });
      const availWidth = Math.max(
        containerSize.width - VIEWPORT_PADDING_PX,
        240,
      );
      const availHeight = Math.max(
        containerSize.height - VIEWPORT_PADDING_PX,
        240,
      );

      let scale = zoom;
      if (fitMode === "fit-width") {
        scale = availWidth / baseViewport.width;
      } else if (fitMode === "fit-page") {
        scale = Math.min(
          availWidth / baseViewport.width,
          availHeight / baseViewport.height,
        );
      }
      scale = Math.min(Math.max(scale, 0.25), 4);
      onEffectiveScaleRef.current?.(scale);

      const viewport = page.getViewport({ scale });
      const dpr = Math.min(window.devicePixelRatio || 1, MAX_DPR);

      canvas.width = Math.max(1, Math.floor(viewport.width * dpr));
      canvas.height = Math.max(1, Math.floor(viewport.height * dpr));
      canvas.style.width = `${Math.floor(viewport.width)}px`;
      canvas.style.height = `${Math.floor(viewport.height)}px`;

      activeTask = page.render({
        canvas,
        viewport,
        transform: dpr !== 1 ? [dpr, 0, 0, dpr, 0, 0] : undefined,
      });
      renderTaskRef.current = activeTask;
      await activeTask.promise;
    } catch (err) {
      if (!isCancellationError(err)) {
        setErrorKey("mediaViewer.errorRender");
      }
    } finally {
      if (renderTaskRef.current === activeTask) {
        renderTaskRef.current = null;
      }
      setRenderingPage(false);
    }
  }, [
    docVersion,
    currentPage,
    fitMode,
    zoom,
    containerSize.width,
    containerSize.height,
  ]);

  useEffect(() => {
    void renderPage();
    return () => {
      renderTaskRef.current?.cancel();
      renderTaskRef.current = null;
    };
  }, [renderPage]);

  const handleRetry = () => {
    setErrorKey(null);
    setReloadSeq((n) => n + 1);
    onRetry?.();
  };

  return (
    <div
      ref={containerRef}
      className="relative flex min-h-[20rem] flex-1 items-start justify-center overflow-auto bg-surface-2/40 p-3"
    >
      {(loadingDoc || renderingPage) && !errorKey && (
        <div
          aria-live="polite"
          className="pointer-events-none absolute inset-0 z-10 flex items-center justify-center bg-canvas/50"
        >
          <div className="flex items-center gap-2 rounded-lg border border-line bg-surface px-3 py-2 text-sm text-fg shadow-sm">
            <Loader2 aria-hidden className="size-4 animate-spin text-primary" />
            <span>{t("mediaViewer.loading")}</span>
          </div>
        </div>
      )}

      {errorKey ? (
        <div className="my-auto flex max-w-md flex-col items-center gap-3 rounded-lg border border-line bg-surface p-5 text-center">
          <AlertTriangle aria-hidden className="size-7 text-danger" />
          <p className="text-sm font-medium text-fg">{t(errorKey)}</p>
          <div className="flex flex-wrap items-center justify-center gap-2">
            <button
              type="button"
              onClick={handleRetry}
              className="inline-flex min-h-11 items-center justify-center gap-1.5 rounded-lg border border-line px-4 text-sm font-semibold text-fg hover:bg-surface-2"
            >
              <RotateCw aria-hidden className="size-4" />
              {t("mediaViewer.retry")}
            </button>
            {downloadHref &&
              (isTauriEnv ? (
                <button
                  type="button"
                  onClick={onDownload}
                  className="inline-flex min-h-11 items-center justify-center gap-1.5 rounded-lg bg-primary px-4 text-sm font-semibold text-on-primary hover:opacity-90"
                >
                  <Download aria-hidden className="size-4" />
                  {t("mediaViewer.download")}
                </button>
              ) : (
                <a
                  href={downloadHref}
                  download={downloadFileName || true}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex min-h-11 items-center justify-center gap-1.5 rounded-lg bg-primary px-4 text-sm font-semibold text-on-primary no-underline hover:opacity-90"
                >
                  <Download aria-hidden className="size-4" />
                  {t("mediaViewer.download")}
                </a>
              ))}
          </div>
        </div>
      ) : (
        <canvas
          ref={canvasRef}
          aria-label={t("mediaViewer.pdfCanvasLabel", { page: currentPage })}
          className="mx-auto block rounded border border-line bg-white shadow-sm"
        />
      )}
    </div>
  );
}
