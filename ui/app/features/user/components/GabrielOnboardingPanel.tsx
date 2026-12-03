import { ArrowLeft, Check, CheckCircle2 } from "lucide-react";
import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "~/shared/ui/Button";

interface QuestionOption {
  label: string;
  value: string;
  description?: string;
}

interface QuestionData {
  question: string;
  options: QuestionOption[];
  allowCustom: boolean;
  multiSelect: boolean;
  placeholder?: string;
}

function parseQuestionOptions(raw: unknown): QuestionOption[] {
  if (!Array.isArray(raw)) return [];
  const options: QuestionOption[] = [];
  for (const item of raw) {
    if (typeof item === "string" && item.trim()) {
      options.push({ label: item, value: item });
      continue;
    }
    if (item && typeof item === "object") {
      const opt = item as Record<string, unknown>;
      if (typeof opt.label === "string" && opt.label.trim()) {
        options.push({
          label: opt.label,
          value:
            typeof opt.value === "string" && opt.value.trim()
              ? opt.value
              : opt.label,
          ...(typeof opt.description === "string" && opt.description.trim()
            ? { description: opt.description }
            : {}),
        });
      }
    }
  }
  return options;
}

interface NavigateData {
  path: string;
  label?: string;
  autoRedirect?: boolean;
}

interface ChatMessage {
  role: "user" | "assistant";
  content: string;
}

interface GabrielOnboardingPanelProps {
  onComplete: (targetPath?: string) => Promise<void> | void;
  onFallbackSkip: () => Promise<void> | void;
  onPrevious?: () => void;
  completing?: boolean;
}

export function GabrielOnboardingPanel({
  onComplete,
  onFallbackSkip,
  onPrevious,
  completing = false,
}: GabrielOnboardingPanelProps) {
  const { t } = useTranslation();
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [streamingText, setStreamingText] = useState("");
  const [streaming, setStreaming] = useState(false);
  const [question, setQuestion] = useState<QuestionData | null>(null);
  const [selectedOptions, setSelectedOptions] = useState<string[]>([]);
  const [showCustom, setShowCustom] = useState(false);
  const [customInput, setCustomInput] = useState("");
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [readyPath, setReadyPath] = useState<string | null>(null);
  const [lastMsg, setLastMsg] = useState(
    "Halo Gabriel, saya pengguna baru dan ingin memulai onboarding.",
  );
  const redirectTimerRef = useRef<number | null>(null);

  const sessionIdRef = useRef<string | undefined>(undefined);
  const startedRef = useRef(false);
  const abortRef = useRef<AbortController | null>(null);
  const completedRef = useRef(false);

  const sendTurn = useCallback(
    async (text: string, appendUserBubble = true) => {
      const trimmed = text.trim();
      if (!trimmed || completedRef.current) return;

      abortRef.current?.abort();
      const controller = new AbortController();
      abortRef.current = controller;

      setLastMsg(trimmed);
      setErrorMsg(null);
      setQuestion(null);
      setSelectedOptions([]);
      setShowCustom(false);
      setCustomInput("");
      setStreaming(true);
      setStreamingText("");
      if (appendUserBubble) {
        setMessages((prev) => [...prev, { role: "user", content: trimmed }]);
      }

      let accText = "";
      let sawError = false;

      try {
        const res = await fetch("/api/agent/chat", {
          method: "POST",
          credentials: "include",
          headers: {
            "Content-Type": "application/json",
            Accept: "text/event-stream",
          },
          body: JSON.stringify({
            sessionId: sessionIdRef.current,
            message: trimmed,
            pageContext: { path: "/onboarding", title: "Onboarding" },
          }),
          signal: controller.signal,
        });

        if (!res.ok || !res.body) {
          throw new Error(`HTTP ${res.status}`);
        }

        const reader = res.body.getReader();
        const decoder = new TextDecoder();
        let buffer = "";

        while (true) {
          const { value, done } = await reader.read();
          if (done) break;
          buffer += decoder.decode(value, { stream: true });

          const blocks = buffer.split("\n\n");
          buffer = blocks.pop() ?? "";

          for (const block of blocks) {
            if (!block.trim()) continue;
            let eventName = "message";
            const dataLines: string[] = [];
            for (const line of block.split("\n")) {
              if (line.startsWith("event:")) {
                eventName = line.slice(6).trim();
              } else if (line.startsWith("data:")) {
                dataLines.push(line.slice(5).trim());
              }
            }
            if (dataLines.length === 0) continue;
            const rawData = dataLines.join("\n");
            let parsed: Record<string, unknown> = {};
            try {
              parsed = JSON.parse(rawData) as Record<string, unknown>;
            } catch {
              continue;
            }

            switch (eventName) {
              case "session": {
                if (typeof parsed.sessionId === "string") {
                  sessionIdRef.current = parsed.sessionId;
                }
                break;
              }
              case "token": {
                if (typeof parsed.delta === "string") {
                  accText += parsed.delta;
                  setStreamingText(accText);
                }
                break;
              }
              case "question": {
                if (abortRef.current !== controller) break;
                setSelectedOptions([]);
                setShowCustom(false);
                setQuestion({
                  question:
                    typeof parsed.question === "string" ? parsed.question : "",
                  options: parseQuestionOptions(parsed.options),
                  allowCustom: parsed.allowCustom !== false,
                  multiSelect: parsed.multiSelect === true,
                  placeholder:
                    typeof parsed.placeholder === "string"
                      ? parsed.placeholder
                      : undefined,
                });
                break;
              }
              case "navigate": {
                const nav = parsed as unknown as NavigateData;
                if (typeof nav.path === "string" && !completedRef.current) {
                  completedRef.current = true;
                  if (accText.trim()) {
                    setMessages((prev) => [
                      ...prev,
                      { role: "assistant", content: accText.trim() },
                    ]);
                    accText = "";
                    setStreamingText("");
                  }
                  setReadyPath(nav.path);
                  redirectTimerRef.current = window.setTimeout(() => {
                    void onComplete(nav.path);
                  }, 700);
                  return;
                }
                break;
              }
              case "error": {
                sawError = true;
                setErrorMsg(
                  typeof parsed.message === "string" && parsed.message
                    ? parsed.message
                    : t("onboarding.aiError"),
                );
                break;
              }
            }
          }
        }

        if (!sawError && accText.trim() && abortRef.current === controller) {
          setMessages((prev) => [
            ...prev,
            { role: "assistant", content: accText.trim() },
          ]);
        }
      } catch (err) {
        if (
          (err instanceof DOMException && err.name === "AbortError") ||
          abortRef.current !== controller
        ) {
          return;
        }
        setErrorMsg(t("onboarding.aiError"));
      } finally {
        if (abortRef.current === controller) {
          setStreaming(false);
          setStreamingText("");
        }
      }
    },
    [onComplete, t],
  );

  const sendTurnRef = useRef(sendTurn);
  sendTurnRef.current = sendTurn;

  useEffect(() => {
    if (startedRef.current) return;
    startedRef.current = true;
    void sendTurnRef.current(
      "Halo Gabriel, saya pengguna baru dan ingin memulai onboarding.",
      false,
    );
    return () => {
      abortRef.current?.abort();
      if (redirectTimerRef.current !== null) {
        window.clearTimeout(redirectTimerRef.current);
      }
      // Reset on cleanup so React StrictMode's remount starts the greeting.
      if (!completedRef.current) {
        startedRef.current = false;
      }
    };
  }, []);

  return (
    <div className="flex flex-col gap-4">
      <div
        role="log"
        aria-live="polite"
        aria-relevant="additions"
        className="flex max-h-80 flex-col gap-3 overflow-y-auto rounded-xl border border-line bg-canvas p-4"
      >
        {messages.length === 0 && !streamingText && streaming && !errorMsg && (
          <p className="text-sm text-muted">{t("onboarding.aiConnecting")}</p>
        )}

        {messages.map((msg, idx) =>
          msg.role === "user" ? (
            <div
              key={`${msg.role}-${idx}`}
              className="max-w-[85%] self-end whitespace-pre-wrap rounded-xl bg-primary px-3.5 py-2.5 text-sm leading-relaxed text-primary-fg"
            >
              {msg.content}
            </div>
          ) : (
            <div
              key={`${msg.role}-${idx}`}
              className="flex max-w-[90%] items-start gap-2.5 self-start"
            >
              <img
                src="/agent/gabriel.png"
                alt=""
                aria-hidden
                className="size-8 shrink-0 rounded-full border border-line bg-surface-2 object-cover object-top"
              />
              <div className="whitespace-pre-wrap rounded-xl border border-line bg-surface px-3.5 py-2.5 text-sm leading-relaxed text-fg">
                {msg.content}
              </div>
            </div>
          ),
        )}

        {streamingText && (
          <div className="flex max-w-[90%] items-start gap-2.5 self-start">
            <img
              src="/agent/gabriel.png"
              alt=""
              aria-hidden
              className="size-8 shrink-0 rounded-full border border-line bg-surface-2 object-cover object-top"
            />
            <div className="whitespace-pre-wrap rounded-xl border border-line bg-surface px-3.5 py-2.5 text-sm leading-relaxed text-fg">
              {streamingText}
            </div>
          </div>
        )}

        {messages.length > 0 && streaming && !streamingText && !errorMsg && (
          <div className="flex items-start gap-2.5 self-start">
            <img
              src="/agent/gabriel.png"
              alt=""
              aria-hidden
              className="size-8 shrink-0 rounded-full border border-line bg-surface-2 object-cover object-top"
            />
            <div className="flex items-center gap-2 rounded-xl border border-line bg-surface px-3.5 py-2.5 text-sm text-muted">
              <span className="inline-flex items-center gap-1" aria-hidden>
                <span className="size-1.5 animate-pulse rounded-full bg-muted motion-reduce:animate-none" />
                <span className="size-1.5 animate-pulse rounded-full bg-muted [animation-delay:150ms] motion-reduce:animate-none" />
                <span className="size-1.5 animate-pulse rounded-full bg-muted [animation-delay:300ms] motion-reduce:animate-none" />
              </span>
              <span>{t("onboarding.aiTyping")}</span>
            </div>
          </div>
        )}
      </div>

      {readyPath && (
        <div
          role="status"
          aria-live="polite"
          className="flex items-center justify-between gap-3 rounded-xl border border-line bg-success-bg p-4 text-sm font-medium text-success-fg"
        >
          <div className="flex items-center gap-2">
            <CheckCircle2 aria-hidden className="size-5 shrink-0" />
            <span>{t("onboarding.aiReadyRedirect")}</span>
          </div>
        </div>
      )}

      {question && !streaming && !readyPath && (
        <div className="flex flex-col gap-3 rounded-xl border border-primary/30 bg-primary/5 p-4">
          {question.question &&
            messages[messages.length - 1]?.role !== "assistant" && (
              <p className="text-sm font-medium text-fg">{question.question}</p>
            )}
          {(question.options.length > 0 || question.allowCustom) && (
            <div className="flex flex-wrap gap-2">
              {question.options.map((opt) => {
                const isSelected = selectedOptions.includes(opt.value);
                return (
                  <Button
                    key={`${opt.value}-${opt.label}`}
                    type="button"
                    variant={
                      question.multiSelect && isSelected ? "primary" : "outline"
                    }
                    title={opt.description}
                    aria-pressed={question.multiSelect ? isSelected : undefined}
                    disabled={completing}
                    onClick={() => {
                      if (question.multiSelect) {
                        setSelectedOptions((prev) =>
                          prev.includes(opt.value)
                            ? prev.filter((item) => item !== opt.value)
                            : [...prev, opt.value],
                        );
                      } else {
                        void sendTurn(opt.label);
                      }
                    }}
                  >
                    {question.multiSelect && isSelected ? (
                      <Check aria-hidden className="size-3.5 shrink-0" />
                    ) : null}
                    {opt.label}
                  </Button>
                );
              })}
              {question.allowCustom && question.options.length > 0 && (
                <Button
                  type="button"
                  variant={showCustom ? "primary" : "outline"}
                  aria-expanded={showCustom}
                  disabled={completing}
                  onClick={() => setShowCustom((prev) => !prev)}
                >
                  {t("onboarding.aiCustomOption")}
                </Button>
              )}
            </div>
          )}
          {question.multiSelect && question.options.length > 0 && (
            <div>
              <Button
                type="button"
                disabled={selectedOptions.length === 0 || completing}
                onClick={() => {
                  const labels = question.options
                    .filter((opt) => selectedOptions.includes(opt.value))
                    .map((opt) => opt.label);
                  void sendTurn(
                    (labels.length > 0 ? labels : selectedOptions).join(", "),
                  );
                }}
              >
                {t("agent.questionSubmitSelected")}
              </Button>
            </div>
          )}
          {question.allowCustom &&
            (showCustom || question.options.length === 0) && (
              <form
                className="flex flex-col gap-2"
                onSubmit={(e) => {
                  e.preventDefault();
                  if (customInput.trim()) {
                    void sendTurn(customInput);
                  }
                }}
              >
                <textarea
                  rows={3}
                  value={customInput}
                  onChange={(e) => setCustomInput(e.target.value)}
                  aria-label={
                    question.question ||
                    question.placeholder ||
                    t("onboarding.aiInputLabel")
                  }
                  placeholder={question.placeholder ?? "Ketik jawaban Anda…"}
                  className="w-full rounded-lg border border-line bg-canvas px-3 py-2 text-base text-fg placeholder:text-muted focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 sm:text-sm"
                />
                <div className="flex justify-end">
                  <Button
                    type="submit"
                    disabled={!customInput.trim() || completing}
                  >
                    {t("onboarding.next")}
                  </Button>
                </div>
              </form>
            )}
        </div>
      )}

      {!question && !streaming && !errorMsg && !readyPath && (
        <form
          className="flex gap-2"
          onSubmit={(e) => {
            e.preventDefault();
            if (customInput.trim()) {
              void sendTurn(customInput);
            }
          }}
        >
          <input
            type="text"
            value={customInput}
            onChange={(e) => setCustomInput(e.target.value)}
            aria-label={t("onboarding.aiInputLabel")}
            placeholder="Balas Gabriel…"
            className="h-11 flex-1 rounded-lg border border-line bg-canvas px-3 text-base text-fg placeholder:text-muted focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 sm:text-sm"
          />
          <Button type="submit" disabled={!customInput.trim() || completing}>
            {t("onboarding.next")}
          </Button>
        </form>
      )}

      {errorMsg && (
        <div className="flex flex-col gap-3 rounded-xl border border-danger-fg/25 bg-danger-bg p-4">
          <p className="text-sm font-medium text-danger-fg">{errorMsg}</p>
          <div className="flex flex-wrap gap-2">
            <Button
              type="button"
              variant="outline"
              disabled={streaming || completing}
              onClick={() => void sendTurn(lastMsg, false)}
            >
              {t("onboarding.retry")}
            </Button>
            <Button
              type="button"
              disabled={completing}
              onClick={() => void onFallbackSkip()}
            >
              {t("onboarding.aiFallbackSkip")}
            </Button>
          </div>
        </div>
      )}

      {!errorMsg && !readyPath && (
        <div className="flex flex-col-reverse gap-3 pt-1 sm:flex-row sm:items-center sm:justify-between">
          {onPrevious ? (
            <Button
              type="button"
              variant="ghost"
              disabled={completing}
              onClick={onPrevious}
              className="w-full sm:w-auto"
            >
              <ArrowLeft aria-hidden className="size-4" />
              {t("onboarding.previous")}
            </Button>
          ) : (
            <span />
          )}
          <button
            type="button"
            disabled={completing}
            onClick={() => void onFallbackSkip()}
            className="min-h-11 px-2 text-xs font-medium text-muted underline-offset-4 hover:text-fg hover:underline"
          >
            {t("onboarding.aiFallbackSkip")}
          </button>
        </div>
      )}
    </div>
  );
}
