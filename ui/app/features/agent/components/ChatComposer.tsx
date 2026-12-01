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
  useEffect,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { Button } from "~/shared/ui/Button";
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
  focusKey?: string;
  onSend: (message: string, attachments?: UploadAgentFileResponse[]) => void;
  onStop: () => void;
}

export function ChatComposer({
  streaming,
  disabled,
  focusKey,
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
    const el = textareaRef.current;
    if (!el) return;
    el.style.height = "auto";
    el.style.height = `${Math.min(el.scrollHeight, 176)}px`;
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
          filename: file.name || "lampiran",
          mimeType: file.type || "application/octet-stream",
          sizeBytes: file.size,
          status: "uploading",
          progress: 0,
        },
      ]);

      try {
        const uploaded = await uploadAgentFile(file, (pct) => {
          setItems((prev) =>
            prev.map((it) => (it.id === id ? { ...it, progress: pct } : it)),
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
            : "Gagal mengunggah berkas.";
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
      className="border-t border-line bg-surface px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] sm:px-6"
    >
      <div className="mx-auto flex max-w-3xl flex-col gap-1.5">
        {err ? <p className="text-xs text-danger">{err}</p> : null}

        <div
          className={`flex flex-col rounded-2xl border bg-canvas shadow-2xs transition-colors focus-within:border-primary/60 focus-within:ring-2 focus-within:ring-primary/15 ${
            isDragging
              ? "border-primary bg-primary/5 ring-2 ring-primary/20"
              : "border-line"
          }`}
        >
          {items.length > 0 ? (
            <div className="flex flex-wrap gap-2 px-3.5 pt-3">
              {items.map((item) => {
                const isImage = item.mimeType.startsWith("image/");
                return (
                  <div
                    key={item.id}
                    className={`inline-flex max-w-full items-center gap-2 rounded-xl border px-2.5 py-1.5 text-xs ${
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
                      className="inline-flex size-5 shrink-0 items-center justify-center rounded-md text-muted hover:bg-fg/10 hover:text-fg"
                    >
                      <X aria-hidden className="size-3" />
                    </button>
                  </div>
                );
              })}
            </div>
          ) : null}

          {isDragging ? (
            <div className="px-3.5 pt-2 text-xs font-medium text-primary">
              {t("agent.attachDropHint")}
            </div>
          ) : null}

          <textarea
            ref={textareaRef}
            rows={1}
            value={text}
            maxLength={MAX_CHAT_MESSAGE_CHARS}
            disabled={disabled}
            onChange={(e) => {
              setText(e.target.value);
              if (err) setErr(null);
              resizeTextarea();
            }}
            onKeyDown={handleKeyDown}
            onPaste={handlePaste}
            placeholder={t("agent.composerPlaceholder")}
            className="min-h-11 max-h-44 w-full resize-none bg-transparent px-3.5 pt-3 pb-1 text-base text-fg placeholder:text-muted/70 focus:outline-none disabled:opacity-60 sm:text-sm"
          />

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

          <div className="flex items-center justify-between gap-2 px-3 pb-2">
            <div className="flex items-center gap-2 text-[11px] text-muted/80">
              <button
                type="button"
                disabled={disabled || streaming}
                onClick={() => fileInputRef.current?.click()}
                aria-label={t("agent.attachFile")}
                title={t("agent.attachFile")}
                className="inline-flex min-h-11 min-w-11 items-center justify-center rounded-lg text-muted transition-colors hover:bg-fg/8 hover:text-fg disabled:opacity-50"
              >
                <Paperclip aria-hidden className="size-4" />
              </button>
              <span className="hidden sm:inline">
                {t("agent.composerHint")}
              </span>
              {showCharCount ? (
                <span className="tabular-nums">
                  {text.length} / {MAX_CHAT_MESSAGE_CHARS}
                </span>
              ) : null}
            </div>

            {streaming ? (
              <Button
                type="button"
                variant="outline"
                onClick={onStop}
                className="h-11 shrink-0 gap-1.5 rounded-lg px-4 text-xs sm:text-sm"
              >
                <Square aria-hidden className="size-3.5" />
                {t("agent.stop")}
              </Button>
            ) : (
              <Button
                type="submit"
                disabled={!canSend}
                className="h-11 shrink-0 gap-1.5 rounded-lg px-4 text-xs sm:text-sm"
              >
                <Send aria-hidden className="size-3.5" />
                {t("agent.send")}
              </Button>
            )}
          </div>
        </div>
      </div>
    </form>
  );
}
