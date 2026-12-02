import { useQueryClient } from "@tanstack/react-query";
import {
  ArrowUpRight,
  ChevronDown,
  Maximize2,
  Minimize2,
  Plus,
  RotateCcw,
} from "lucide-react";
import { useCallback, useEffect, useId, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useLocation, useNavigate } from "react-router";
import { ApiError } from "~/shared/api/client";
import { resolveErrorMessage } from "~/shared/api/errors";
import { useMe } from "~/shared/api/session";
import { AGENT_ERRORS } from "../api/errors";
import { agentKeys } from "../api/keys";
import { agentSessionQueryOptions, useAgentSession } from "../api/queries";
import { streamAgentChat } from "../api/stream";
import type {
  ChatAttachmentMeta,
  NavigationPayload,
  QuestionPayload,
  UploadAgentFileResponse,
} from "../api/types";
import {
  buildPageContext,
  getDockSessionKey,
  performAgentNavigate,
} from "../model";
import { ChatComposer } from "./ChatComposer";
import {
  AgentAvatar,
  ChatTimeline,
  type LiveToolCall,
  type LiveTransfer,
} from "./ChatTimeline";

function readStoredDockSession(parokiId: string): string | undefined {
  if (typeof window === "undefined" || !parokiId) return undefined;
  return window.localStorage.getItem(getDockSessionKey(parokiId)) || undefined;
}

export function AgentBottomDock() {
  const { t } = useTranslation();
  const location = useLocation();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const { data: me } = useMe();
  const parokiId = me?.activeParokiId ?? "";

  const [expanded, setExpanded] = useState(false);
  const [fullscreen, setFullscreen] = useState(false);
  const panelId = useId();
  const [sessionId, setSessionId] = useState<string | undefined>(() =>
    readStoredDockSession(parokiId),
  );
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [lastFailedMsg, setLastFailedMsg] = useState<string | null>(null);

  const [streaming, setStreaming] = useState(false);
  const [pendingUserMsg, setPendingUserMsg] = useState<string | null>(null);
  const [pendingUserAttachments, setPendingUserAttachments] = useState<
    ChatAttachmentMeta[]
  >([]);
  const [streamingAgent, setStreamingAgent] = useState("gabriel");
  const [streamingText, setStreamingText] = useState("");
  const [liveTransfers, setLiveTransfers] = useState<LiveTransfer[]>([]);
  const [liveTools, setLiveTools] = useState<LiveToolCall[]>([]);
  const [liveQuestion, setLiveQuestion] = useState<QuestionPayload | null>(
    null,
  );
  const [liveNavigation, setLiveNavigation] =
    useState<NavigationPayload | null>(null);

  const abortRef = useRef<AbortController | null>(null);
  const activeStreamSessionRef = useRef<string | undefined>(sessionId);
  const expandBtnRef = useRef<HTMLButtonElement>(null);
  const panelRef = useRef<HTMLDivElement>(null);
  const pendingTokenRef = useRef("");
  const rafTokenRef = useRef<number | null>(null);
  const [isMobile, setIsMobile] = useState(() =>
    typeof window !== "undefined"
      ? window.matchMedia("(max-width: 639px)").matches
      : false,
  );
  const isModalOverlay = expanded && (fullscreen || isMobile);

  useEffect(() => {
    if (typeof window === "undefined") return;
    const mql = window.matchMedia("(max-width: 639px)");
    const onChange = (e: MediaQueryListEvent) => setIsMobile(e.matches);
    setIsMobile(mql.matches);
    mql.addEventListener("change", onChange);
    return () => mql.removeEventListener("change", onChange);
  }, []);

  useEffect(() => {
    return () => {
      abortRef.current?.abort();
      if (rafTokenRef.current !== null) {
        cancelAnimationFrame(rafTokenRef.current);
      }
    };
  }, []);

  useEffect(() => {
    if (!expanded) return;
    function onKeyDown(e: KeyboardEvent) {
      if (e.key === "Escape") {
        if (fullscreen) {
          setFullscreen(false);
          return;
        }
        setExpanded(false);
        requestAnimationFrame(() => expandBtnRef.current?.focus());
        return;
      }
      if (e.key !== "Tab" || !isModalOverlay || !panelRef.current) return;
      const focusables = Array.from(
        panelRef.current.querySelectorAll<HTMLElement>(
          'button:not(:disabled), [href], input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex]:not([tabindex="-1"])',
        ),
      );
      if (focusables.length === 0) return;
      const first = focusables[0];
      const last = focusables[focusables.length - 1];
      if (e.shiftKey && document.activeElement === first) {
        e.preventDefault();
        last.focus();
      } else if (!e.shiftKey && document.activeElement === last) {
        e.preventDefault();
        first.focus();
      }
    }
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [expanded, fullscreen, isModalOverlay]);

  useEffect(() => {
    const stored = readStoredDockSession(parokiId);
    setSessionId(stored);
    activeStreamSessionRef.current = stored;
    setErrorMsg(null);
    setLastFailedMsg(null);
  }, [parokiId]);

  const hasParish = Boolean(parokiId);
  const { data: sessionDetail, isLoading: isLoadingSession } = useAgentSession(
    sessionId,
    hasParish && expanded && Boolean(sessionId) && !streaming,
  );

  const handleStop = useCallback(() => {
    abortRef.current?.abort();
  }, []);

  const handleSendRef = useRef<
    | ((
        message: string,
        opts?: { attachments?: UploadAgentFileResponse[]; retry?: boolean },
      ) => Promise<void>)
    | null
  >(null);
  const handleComposerSend = useCallback(
    (msg: string, atts?: UploadAgentFileResponse[]) => {
      void handleSendRef.current?.(msg, { attachments: atts });
    },
    [],
  );

  if (!hasParish) {
    return null;
  }

  function resetStreamUI() {
    if (rafTokenRef.current !== null) {
      cancelAnimationFrame(rafTokenRef.current);
      rafTokenRef.current = null;
    }
    pendingTokenRef.current = "";
    setStreaming(false);
    setPendingUserMsg(null);
    setPendingUserAttachments([]);
    setStreamingAgent("gabriel");
    setStreamingText("");
    setLiveTransfers([]);
    setLiveTools([]);
    setLiveNavigation(null);
    abortRef.current = null;
  }

  function handleNewSession() {
    abortRef.current?.abort();
    if (typeof window !== "undefined" && parokiId) {
      window.localStorage.removeItem(getDockSessionKey(parokiId));
    }
    setSessionId(undefined);
    activeStreamSessionRef.current = undefined;
    setErrorMsg(null);
    setLastFailedMsg(null);
    setLiveQuestion(null);
    resetStreamUI();
  }

  async function handleSend(
    message: string,
    opts?: { attachments?: UploadAgentFileResponse[]; retry?: boolean },
  ) {
    const atts = opts?.attachments;
    const isRetry = opts?.retry ?? false;
    setErrorMsg(null);
    setLastFailedMsg(null);
    setPendingUserMsg(message);
    setPendingUserAttachments(atts ?? []);
    setStreaming(true);
    setStreamingAgent("gabriel");
    setStreamingText("");
    setLiveTransfers([]);
    setLiveTools([]);
    setLiveQuestion(null);
    setLiveNavigation(null);

    const controller = new AbortController();
    abortRef.current = controller;

    try {
      await streamAgentChat({
        body: {
          sessionId,
          message,
          ...(atts && atts.length > 0
            ? {
                attachments: atts.map((a) => ({
                  filename: a.filename,
                  mimeType: a.mimeType,
                  sizeBytes: a.sizeBytes,
                  s3Key: a.s3Key,
                })),
              }
            : {}),
          ...(isRetry && sessionId ? { retry: true } : {}),
          pageContext: buildPageContext(location.pathname, location.hash),
        },
        signal: controller.signal,
        onFrame: (frame) => {
          switch (frame.event) {
            case "session": {
              const sid = frame.data.sessionId;
              activeStreamSessionRef.current = sid;
              setSessionId(sid);
              if (typeof window !== "undefined" && parokiId) {
                window.localStorage.setItem(getDockSessionKey(parokiId), sid);
              }
              void qc.invalidateQueries({ queryKey: ["agent", "sessions"] });
              break;
            }
            case "agent_transfer": {
              setLiveTransfers((prev) => [...prev, frame.data]);
              setStreamingAgent(frame.data.to);
              break;
            }
            case "tool_start": {
              setLiveTools((prev) => [
                ...prev,
                {
                  toolCallId: frame.data.toolCallId,
                  agent: frame.data.agent,
                  toolName: frame.data.toolName,
                  status: "running",
                  args: frame.data.args,
                },
              ]);
              break;
            }
            case "tool_end": {
              setLiveTools((prev) =>
                prev.map((tl) =>
                  tl.toolCallId === frame.data.toolCallId
                    ? {
                        ...tl,
                        status: frame.data.isError ? "error" : "done",
                        output: frame.data.output,
                      }
                    : tl,
                ),
              );
              break;
            }
            case "token": {
              setStreamingAgent(frame.data.agent || "gabriel");
              pendingTokenRef.current += frame.data.delta;
              if (rafTokenRef.current === null) {
                rafTokenRef.current = requestAnimationFrame(() => {
                  rafTokenRef.current = null;
                  const chunk = pendingTokenRef.current;
                  if (chunk) {
                    pendingTokenRef.current = "";
                    setStreamingText((prev) => prev + chunk);
                  }
                });
              }
              break;
            }
            case "question": {
              setLiveQuestion(frame.data);
              break;
            }
            case "navigate": {
              setLiveNavigation(frame.data);
              if (frame.data.autoRedirect === true) {
                void qc.invalidateQueries({
                  predicate: (query) =>
                    query.queryKey[0] !== "auth" && query.queryKey[0] !== "me",
                });
                performAgentNavigate(
                  frame.data.path,
                  location.pathname,
                  navigate,
                );
              }
              break;
            }
            case "error": {
              setErrorMsg(
                resolveErrorMessage(
                  frame.data.code,
                  frame.data.message,
                  AGENT_ERRORS,
                ),
              );
              setLastFailedMsg(message);
              break;
            }
            case "done": {
              break;
            }
          }
        },
      });
    } catch (err) {
      if (err instanceof DOMException && err.name === "AbortError") {
        // User stopped stream
      } else if (err instanceof ApiError || err instanceof Error) {
        setErrorMsg(err.message);
        setLastFailedMsg(message);
      } else {
        setErrorMsg(t("agent.genericError"));
        setLastFailedMsg(message);
      }
    } finally {
      const targetSid = activeStreamSessionRef.current ?? sessionId;
      if (targetSid) {
        await qc.cancelQueries({ queryKey: agentKeys.session(targetSid) });
        await qc
          .fetchQuery({
            ...agentSessionQueryOptions(targetSid),
            staleTime: 0,
          })
          .catch(() => {
            void qc.invalidateQueries({
              queryKey: agentKeys.session(targetSid),
            });
          });
      }
      resetStreamUI();
      void qc.invalidateQueries({ queryKey: ["agent", "sessions"] });
    }
  }

  handleSendRef.current = handleSend;

  if (!expanded) {
    return (
      <div className="pointer-events-none fixed bottom-[max(0.75rem,env(safe-area-inset-bottom))] left-[max(0.75rem,env(safe-area-inset-left))] z-40 sm:bottom-5 sm:left-5">
        <button
          ref={expandBtnRef}
          type="button"
          aria-expanded={false}
          aria-controls={panelId}
          title={t("agent.dockQuickPlaceholder")}
          onClick={() => setExpanded(true)}
          className="pointer-events-auto inline-flex min-h-11 items-center gap-2 rounded-full border border-line bg-surface/95 py-1.5 pr-3.5 pl-1.5 text-sm font-medium text-fg shadow-lg backdrop-blur-md transition-all duration-200 ease-out hover:border-primary/40 hover:shadow-xl active:scale-[0.98] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary motion-reduce:transition-none"
        >
          <span className="relative flex shrink-0 items-center justify-center">
            <AgentAvatar
              agent={streaming ? streamingAgent : "gabriel"}
              size="sm"
            />
            {streaming ? (
              <span
                aria-hidden
                className="absolute -top-0.5 -right-0.5 size-2.5 rounded-full border-2 border-surface bg-primary motion-safe:animate-pulse"
              />
            ) : errorMsg ? (
              <span
                aria-hidden
                className="absolute -top-0.5 -right-0.5 size-2.5 rounded-full border-2 border-surface bg-danger"
              />
            ) : null}
          </span>
          <span className="max-w-44 truncate">
            {streaming ? t("agent.typingLabel") : t("agent.title")}
          </span>
          <span className="sr-only">
            {` — ${t("agent.dockQuickPlaceholder")}`}
            {!streaming && errorMsg ? ` (${t("agent.dockErrorBadge")})` : ""}
          </span>
        </button>
      </div>
    );
  }

  return (
    <>
      {fullscreen ? (
        <div
          aria-hidden
          onClick={() => setFullscreen(false)}
          className="fixed inset-0 z-40 hidden bg-fg/20 backdrop-blur-[2px] transition-opacity duration-200 sm:block motion-reduce:transition-none"
        />
      ) : null}
      <div
        className={
          fullscreen
            ? "pointer-events-none fixed inset-0 z-50 sm:inset-4"
            : "pointer-events-none fixed inset-0 z-50 sm:inset-auto sm:bottom-5 sm:left-5"
        }
      >
        <div
          ref={panelRef}
          id={panelId}
          role="dialog"
          aria-modal={isModalOverlay}
          aria-label={t("agent.title")}
          className={
            fullscreen
              ? "pointer-events-auto flex h-full w-full flex-col overflow-hidden bg-canvas pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)] shadow-2xl transition-all duration-200 ease-out sm:rounded-2xl sm:border sm:border-line sm:pt-0 sm:pb-0 motion-reduce:transition-none"
              : "pointer-events-auto flex h-full w-full flex-col overflow-hidden bg-canvas pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)] shadow-2xl transition-all duration-200 ease-out sm:h-[min(680px,calc(100dvh-2.5rem))] sm:w-[min(440px,calc(100vw-2.5rem))] sm:rounded-2xl sm:border sm:border-line sm:pt-0 sm:pb-0 motion-reduce:transition-none"
          }
        >
          <header className="flex items-center justify-between gap-2 border-b border-line bg-surface px-3 py-2 sm:px-4">
            <div className="flex min-w-0 items-center gap-2.5">
              <AgentAvatar agent={streaming ? streamingAgent : "gabriel"} />
              <div className="flex min-w-0 items-center gap-2">
                <h2 className="truncate text-sm font-semibold text-fg">
                  {sessionDetail?.title || t("agent.title")}
                </h2>
              </div>
            </div>

            <div className="flex shrink-0 items-center gap-1">
              <button
                type="button"
                onClick={handleNewSession}
                aria-label={t("agent.newSession")}
                title={t("agent.newSession")}
                className="inline-flex min-h-11 min-w-11 items-center justify-center rounded-xl border border-line bg-canvas text-fg transition-colors hover:bg-fg/6 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
              >
                <Plus aria-hidden className="size-4" />
              </button>
              <button
                type="button"
                onClick={() => setFullscreen((prev) => !prev)}
                aria-label={
                  fullscreen
                    ? t("agent.dockRestore")
                    : t("agent.dockFullscreen")
                }
                title={
                  fullscreen
                    ? t("agent.dockRestore")
                    : t("agent.dockFullscreen")
                }
                className="hidden min-h-11 min-w-11 items-center justify-center rounded-xl border border-line bg-canvas text-fg transition-colors hover:bg-fg/6 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary sm:inline-flex"
              >
                {fullscreen ? (
                  <Minimize2 aria-hidden className="size-4" />
                ) : (
                  <Maximize2 aria-hidden className="size-4" />
                )}
              </button>
              <Link
                to={sessionId ? `/agent/sessions/${sessionId}` : "/agent"}
                onClick={() => {
                  setExpanded(false);
                  setFullscreen(false);
                }}
                aria-label={t("agent.dockOpenFull")}
                title={t("agent.dockOpenFull")}
                className={
                  fullscreen
                    ? "inline-flex min-h-11 items-center gap-1.5 rounded-xl border border-line bg-canvas px-3 text-xs font-medium text-fg transition-colors hover:bg-fg/6 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                    : "inline-flex min-h-11 min-w-11 items-center justify-center rounded-xl border border-line bg-canvas text-fg transition-colors hover:bg-fg/6 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                }
              >
                <ArrowUpRight aria-hidden className="size-4 text-primary" />
                {fullscreen ? (
                  <span className="hidden sm:inline">
                    {t("agent.dockOpenFull")}
                  </span>
                ) : null}
              </Link>
              <button
                type="button"
                onClick={() => {
                  setExpanded(false);
                  setFullscreen(false);
                }}
                aria-label={t("agent.dockMinimize")}
                title={t("agent.dockMinimize")}
                className="inline-flex min-h-11 min-w-11 items-center justify-center rounded-xl border border-line bg-canvas text-muted transition-colors hover:bg-fg/6 hover:text-fg focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
              >
                <ChevronDown aria-hidden className="size-4" />
              </button>
            </div>
          </header>

          {errorMsg ? (
            <div
              role="alert"
              className="mx-3 mt-2 flex items-center justify-between gap-2 rounded-xl border border-danger/30 bg-danger-bg px-3 py-2 text-xs text-danger-fg"
            >
              <span className="min-w-0 flex-1">{errorMsg}</span>
              {lastFailedMsg !== null && !streaming ? (
                <button
                  type="button"
                  onClick={() =>
                    void handleSend(lastFailedMsg, { retry: true })
                  }
                  className="inline-flex min-h-11 shrink-0 items-center gap-1 rounded-lg border border-danger/30 bg-danger/10 px-2.5 py-1 font-medium text-danger-fg hover:bg-danger/20 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                >
                  <RotateCcw aria-hidden className="size-3" />
                  {t("agent.retry")}
                </button>
              ) : null}
            </div>
          ) : null}

          <ChatTimeline
            messages={sessionDetail?.messages ?? []}
            loading={Boolean(sessionId) && isLoadingSession}
            pendingUserMessage={pendingUserMsg}
            pendingUserAttachments={pendingUserAttachments}
            streaming={streaming}
            streamingAgent={streamingAgent}
            streamingText={streamingText}
            liveTransfers={liveTransfers}
            liveTools={liveTools}
            liveQuestion={liveQuestion}
            liveNavigation={liveNavigation}
            onRetry={
              !streaming && !errorMsg
                ? (msg) => void handleSend(msg, { retry: true })
                : undefined
            }
            onSelectPrompt={
              !streaming ? (prompt) => void handleSend(prompt) : undefined
            }
            onSendMessage={
              !streaming ? (msg) => void handleSend(msg) : undefined
            }
          />

          <ChatComposer
            streaming={streaming}
            disabled={!hasParish}
            compact={!fullscreen}
            focusKey={expanded ? (sessionId ?? "dock-new") : "dock-closed"}
            onSend={handleComposerSend}
            onStop={handleStop}
          />
        </div>
      </div>
    </>
  );
}
