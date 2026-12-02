import {
  FileText,
  Image as ImageIcon,
  Loader2,
  Paperclip,
  Send,
  Square,
  X,
} from "lucide-react";
import {
  type ClipboardEvent,
  type DragEvent,
  type FormEvent,
  type KeyboardEvent,
  memo,
  useEffect,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { uploadAgentFile } from "../api/http";
import type { UploadAgentFileResponse } from "../api/types";
import {
  AGENT_ACCEPTED_EXTENSIONS,
  formatFileSize,
  MAX_AGENT_FILE_BYTES,
  MAX_CHAT_ATTACHMENTS,
  MAX_CHAT_MESSAGE_CHARS,
  validateChatMessage,
} from "../model";

interface PendingUploadItem {
  id: string;
  filename: string;
  mimeType: string;
  sizeBytes: number;
  status: "uploading" | "done" | "error";
  progress: number;
  uploaded?: UploadAgentFileResponse;
  error?: string;
}

interface ChatComposerProps {
  streaming: boolean;
  disabled?: boolean;
  compact?: boolean;
  focusKey?: string;
  draftRestore?: {
    key: number;
    text: string;
    attachments?: UploadAgentFileResponse[];
  } | null;
  onSend: (message: string, attachments?: UploadAgentFileResponse[]) => void;
  onStop: () => void;
}

export const ChatComposer = memo(function ChatComposer({
  streaming,
  disabled,
  compact = false,
  focusKey,
  draftRestore,
  onSend,
  onStop,
}: ChatComposerProps) {
  const { t } = useTranslation();
  const [text, setText] = useState("");
  const [err, setErr] = useState<string | null>(null);
  const [items, setItems] = useState<PendingUploadItem[]>([]);
  const [isDragging, setIsDragging] = useState(false);
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const resizeRafRef = useRef<number | null>(null);
  const lastRestoreKeyRef = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (resizeRafRef.current !== null) {
        cancelAnimationFrame(resizeRafRef.current);
      }
    };
  }, []);

  useEffect(() => {
    if (!draftRestore || lastRestoreKeyRef.current === draftRestore.key) return;
    lastRestoreKeyRef.current = draftRestore.key;
    setText((prev) => (prev.trim() ? prev : draftRestore.text));
    if (draftRestore.attachments && draftRestore.attachments.length > 0) {
      const restored: PendingUploadItem[] = draftRestore.attachments.map(
        (att, idx) => ({
          id: `restored-${draftRestore.key}-${idx}`,
          filename: att.filename,
          mimeType: att.mimeType,
          sizeBytes: att.sizeBytes,
          status: "done",
          progress: 100,
          uploaded: att,
        }),
      );
      setItems((prev) => (prev.length > 0 ? prev : restored));
    }
    requestAnimationFrame(() => {
      const el = textareaRef.current;
      if (!el) return;
      el.style.height = "auto";
      el.style.height = `${Math.min(el.scrollHeight, 144)}px`;
    });
  }, [draftRestore]);

  useEffect(() => {
    if (disabled) return;
    if (
      typeof window !== "undefined" &&
      window.matchMedia?.("(pointer: coarse)").matches
    ) {
      return;
    }
    textareaRef.current?.focus();
  }, [focusKey, disabled]);

  function resizeTextarea() {
    if (resizeRafRef.current !== null) {
      cancelAnimationFrame(resizeRafRef.current);
    }
    resizeRafRef.current = requestAnimationFrame(() => {
      resizeRafRef.current = null;
      const el = textareaRef.current;
      if (!el) return;
      el.style.height = "auto";
      el.style.height = `${Math.min(el.scrollHeight, 144)}px`;
    });
  }

  const readyAttachments = items
    .filter(
      (
        item,
      ): item is PendingUploadItem & { uploaded: UploadAgentFileResponse } =>
        item.status === "done" && Boolean(item.uploaded),
    )
    .map((item) => item.uploaded);
  const isUploading = items.some((item) => item.status === "uploading");

  async function enqueueFiles(fileList: FileList | File[]) {
    const files = Array.from(fileList);
    if (files.length === 0 || disabled) return;

    const activeCount = items.filter((item) => item.status !== "error").length;
    if (activeCount + files.length > MAX_CHAT_ATTACHMENTS) {
      setErr(t("agent.maxAttachmentsError"));
      return;
    }

    setErr(null);
    for (const file of files) {
      if (file.size > MAX_AGENT_FILE_BYTES) {
        setErr(t("agent.fileTooLargeError"));
        continue;
      }

      const id = `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
      setItems((prev) => [
        ...prev,
        {
          id,
          filename: file.name || t("agent.defaultAttachmentName"),
          mimeType: file.type || "application/octet-stream",
          sizeBytes: file.size,
          status: "uploading",
          progress: 0,
        },
      ]);

      try {
        const uploaded = await uploadAgentFile(file, (pct) => {
          const rounded = Math.round(pct);
          setItems((prev) =>
            prev.some((it) => it.id === id && it.progress !== rounded)
              ? prev.map((it) =>
                  it.id === id ? { ...it, progress: rounded } : it,
                )
              : prev,
          );
        });
        setItems((prev) =>
          prev.map((it) =>
            it.id === id
              ? {
                  ...it,
                  status: "done",
                  progress: 100,
                  uploaded,
                  filename: uploaded.filename,
                  mimeType: uploaded.mimeType,
                  sizeBytes: uploaded.sizeBytes,
                }
              : it,
          ),
        );
      } catch (uploadErr) {
        const msg =
          uploadErr instanceof Error
            ? uploadErr.message
            : t("agent.uploadFailedError");
        setItems((prev) =>
          prev.map((it) =>
            it.id === id ? { ...it, status: "error", error: msg } : it,
          ),
        );
        setErr(msg);
      }
    }
  }

  function removeItem(id: string) {
    setItems((prev) => prev.filter((it) => it.id !== id));
    if (err) setErr(null);
  }

  function submit() {
    if (streaming || disabled || isUploading) return;
    const validationErr = validateChatMessage(
      text,
      readyAttachments.length > 0,
    );
    if (validationErr) {
      setErr(validationErr);
      return;
    }
    setErr(null);
    const trimmed = text.trim();
    const attsToSend =
      readyAttachments.length > 0 ? readyAttachments : undefined;
    setText("");
    setItems([]);
    if (textareaRef.current) {
      textareaRef.current.style.height = "auto";
    }
    onSend(trimmed, attsToSend);
  }

  function handleSubmit(e: FormEvent) {
    e.preventDefault();
    submit();
  }

  function handleKeyDown(e: KeyboardEvent<HTMLTextAreaElement>) {
    if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
      e.preventDefault();
      if (!streaming) {
        submit();
      }
    }
  }

  function handlePaste(e: ClipboardEvent<HTMLTextAreaElement>) {
    const files = e.clipboardData?.files;
    if (files && files.length > 0) {
      e.preventDefault();
      void enqueueFiles(files);
    }
  }

  function handleDragOver(e: DragEvent<HTMLFormElement>) {
    if (disabled) return;
    e.preventDefault();
    if (!isDragging) setIsDragging(true);
  }

  function handleDragLeave(e: DragEvent<HTMLFormElement>) {
    if (e.currentTarget.contains(e.relatedTarget as Node | null)) return;
    setIsDragging(false);
  }

  function handleDrop(e: DragEvent<HTMLFormElement>) {
    e.preventDefault();
    setIsDragging(false);
    if (disabled) return;
    if (e.dataTransfer?.files && e.dataTransfer.files.length > 0) {
      void enqueueFiles(e.dataTransfer.files);
    }
  }

  const showCharCount = text.length > MAX_CHAT_MESSAGE_CHARS * 0.8;
  const canSend =
    !disabled &&
    !isUploading &&
    (text.trim().length > 0 || readyAttachments.length > 0);

  return (
    <form
      onSubmit={handleSubmit}
      onDragOver={handleDragOver}
      onDragLeave={handleDragLeave}
      onDrop={handleDrop}
      className="border-t border-line bg-surface px-3 pt-1.5 pb-[max(0.375rem,env(safe-area-inset-bottom))] sm:px-5 sm:py-2"
    >
      <div className="mx-auto flex max-w-3xl flex-col gap-1">
        {err ? (
          <p role="alert" className="px-1 text-xs text-danger">
            {err}
          </p>
        ) : null}

        <div
          className={`flex flex-col rounded-2xl border bg-canvas transition-colors hover:border-primary/40 focus-within:border-primary/60 focus-within:ring-2 focus-within:ring-primary/15 ${
            isDragging
              ? "border-primary bg-primary/5 ring-2 ring-primary/20"
              : "border-line"
          }`}
        >
          {items.length > 0 ? (
            <div className="flex flex-wrap gap-1.5 px-3 pt-2.5">
              {items.map((item) => {
                const isImage = item.mimeType.startsWith("image/");
                return (
                  <div
                    key={item.id}
                    className={`inline-flex max-w-full items-center gap-2 rounded-xl border py-1 pr-1.5 pl-2.5 text-xs ${
                      item.status === "error"
                        ? "border-danger/40 bg-danger-bg text-danger-fg"
                        : "border-line bg-surface text-fg"
                    }`}
                  >
                    {item.status === "uploading" ? (
                      <Loader2
                        aria-hidden
                        className="size-3.5 shrink-0 animate-spin text-primary"
                      />
                    ) : isImage ? (
                      <ImageIcon
                        aria-hidden
                        className="size-3.5 shrink-0 text-primary"
                      />
                    ) : (
                      <FileText
                        aria-hidden
                        className="size-3.5 shrink-0 text-primary"
                      />
                    )}
                    <span className="max-w-40 truncate font-medium">
                      {item.filename}
                    </span>
                    <span className="shrink-0 text-[11px] text-muted tabular-nums">
                      {item.status === "uploading"
                        ? `${item.progress}%`
                        : formatFileSize(item.sizeBytes)}
                    </span>
                    <button
                      type="button"
                      onClick={() => removeItem(item.id)}
                      aria-label={t("agent.removeAttachment")}
                      title={t("agent.removeAttachment")}
                      className="inline-flex min-h-11 min-w-11 shrink-0 items-center justify-center rounded-md text-muted transition-colors hover:bg-fg/10 hover:text-fg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary sm:min-h-8 sm:min-w-8"
                    >
                      <X aria-hidden className="size-3.5" />
                    </button>
                  </div>
                );
              })}
            </div>
          ) : null}

          {isDragging ? (
            <div className="px-3 pt-2 text-xs font-medium text-primary">
              {t("agent.attachDropHint")}
            </div>
          ) : null}

          <input
            ref={fileInputRef}
            type="file"
            multiple
            accept={AGENT_ACCEPTED_EXTENSIONS}
            className="hidden"
            onChange={(e) => {
              if (e.target.files) {
                void enqueueFiles(e.target.files);
              }
              e.target.value = "";
            }}
          />

          <textarea
            ref={textareaRef}
            rows={1}
            value={text}
            maxLength={MAX_CHAT_MESSAGE_CHARS}
            disabled={disabled}
            aria-label={t("agent.composerPlaceholder")}
            onChange={(e) => {
              setText(e.target.value);
              if (err) setErr(null);
              resizeTextarea();
            }}
            onKeyDown={handleKeyDown}
            onPaste={handlePaste}
            placeholder={t("agent.composerPlaceholder")}
            className="min-h-11 max-h-36 w-full resize-none bg-transparent px-3 pt-2 pb-1 text-base leading-6 text-fg placeholder:text-muted focus:outline-none focus-visible:outline-none disabled:opacity-60 sm:min-h-9 sm:text-sm sm:leading-5"
          />

          <div className="flex items-center justify-between gap-2 px-2 pb-1.5">
            <div className="flex items-center gap-2 text-xs text-muted">
              <button
                type="button"
                disabled={disabled || streaming}
                title={t("agent.attachFileHint")}
                onClick={() => fileInputRef.current?.click()}
                className="inline-flex min-h-11 shrink-0 items-center gap-1.5 rounded-lg border border-line bg-surface px-2.5 text-xs font-medium text-fg transition-colors hover:bg-fg/6 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary disabled:cursor-not-allowed disabled:opacity-45 sm:min-h-9"
              >
                <Paperclip aria-hidden className="size-3.5 text-muted" />
                {t("agent.attachFile")}
              </button>
              {!compact ? (
                <span className="hidden sm:inline">
                  {t("agent.composerHint")}
                </span>
              ) : null}
              {showCharCount ? (
                <span className="tabular-nums">
                  {text.length} / {MAX_CHAT_MESSAGE_CHARS}
                </span>
              ) : null}
            </div>

            {streaming ? (
              <button
                type="button"
                onClick={onStop}
                className="inline-flex min-h-11 shrink-0 items-center gap-1.5 rounded-lg border border-primary/30 bg-primary/10 px-3 text-xs font-semibold text-primary transition-colors hover:bg-primary/20 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary sm:min-h-9"
              >
                <Square aria-hidden className="size-3 fill-current" />
                {t("agent.stop")}
              </button>
            ) : (
              <button
                type="submit"
                disabled={!canSend}
                className="inline-flex min-h-11 shrink-0 items-center gap-1.5 rounded-lg bg-primary px-3 text-xs font-semibold text-on-primary transition-all hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary disabled:cursor-not-allowed disabled:bg-fg/10 disabled:text-muted/45 sm:min-h-9"
              >
                <Send aria-hidden className="size-3.5" />
                {t("agent.send")}
              </button>
            )}
          </div>
        </div>
      </div>
    </form>
  );
});
