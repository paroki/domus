import { useQueryClient } from "@tanstack/react-query";
import {
  Brain,
  Menu,
  PanelLeftClose,
  PanelLeftOpen,
  Plus,
  RotateCcw,
  Search,
  Terminal,
  X,
} from "lucide-react";
import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useLocation, useNavigate } from "react-router";
import { ApiError } from "~/shared/api/client";
import { resolveErrorMessage } from "~/shared/api/errors";
import { useMe } from "~/shared/api/session";
import { AGENT_ERRORS } from "../api/errors";
import { agentKeys } from "../api/keys";
import {
  agentSessionQueryOptions,
  useAgentMemories,
  useAgentSession,
} from "../api/queries";
import { streamAgentChat } from "../api/stream";
import type {
  ChatAttachmentMeta,
  NavigationPayload,
  QuestionPayload,
  UploadAgentFileResponse,
} from "../api/types";
import { buildPageContext, isSuperAdmin, performAgentNavigate } from "../model";
import { ChatComposer } from "./ChatComposer";
import {
  ChatTimeline,
  type LiveToolCall,
  type LiveTransfer,
} from "./ChatTimeline";
import { SessionSidebar } from "./SessionSidebar";

interface AgentWorkspaceProps {
  initialSessionId?: string;
}

export function AgentWorkspace({ initialSessionId }: AgentWorkspaceProps) {
  const { t } = useTranslation();
  const location = useLocation();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const { data: me } = useMe();

  const [sessionId, setSessionId] = useState<string | undefined>(
    initialSessionId,
  );
  const [mobileSidebarOpen, setMobileSidebarOpen] = useState(false);
  const [desktopSidebarCollapsed, setDesktopSidebarCollapsed] = useState(() => {
    if (typeof window === "undefined") return false;
    return (
      window.localStorage.getItem("domus:agent:sidebar-collapsed") === "true"
    );
  });
  const [verbose, setVerbose] = useState(() => {
    if (typeof window === "undefined") return false;
    return window.localStorage.getItem("domus:agent:verbose") === "true";
  });
  const [memoryDrawerOpen, setMemoryDrawerOpen] = useState(false);
  const [memoryQuery, setMemoryQuery] = useState("");
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [lastFailedMsg, setLastFailedMsg] = useState<string | null>(null);
  const [lastFailedAttachments, setLastFailedAttachments] = useState<
    UploadAgentFileResponse[] | undefined
  >(undefined);
  const [draftRestore, setDraftRestore] = useState<{
    key: number;
    text: string;
    attachments?: UploadAgentFileResponse[];
  } | null>(null);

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
  const activeStreamSessionRef = useRef<string | undefined>(initialSessionId);

  useEffect(() => {
    setSessionId(initialSessionId);
    activeStreamSessionRef.current = initialSessionId;
  }, [initialSessionId]);

  const hasParish = Boolean(me?.activeParokiId);
  const canManageProviders = isSuperAdmin(me?.roles);
  const {
    data: sessionDetail,
    isLoading: isLoadingSession,
    isError: isSessionError,
    error: sessionError,
    refetch: refetchSession,
  } = useAgentSession(sessionId, hasParish && Boolean(sessionId) && !streaming);
  const { data: drawerMemories = [], isLoading: isLoadingMemories } =
    useAgentMemories(memoryQuery, undefined, hasParish && memoryDrawerOpen);

  function resetStreamUI() {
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

  async function handleSend(
    message: string,
    opts?: { attachments?: UploadAgentFileResponse[]; retry?: boolean },
  ) {
    const atts = opts?.attachments;
    const isRetry = opts?.retry ?? false;
    setErrorMsg(null);
    setLastFailedMsg(null);
    setLastFailedAttachments(undefined);
    setDraftRestore(null);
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
              if (
                typeof window !== "undefined" &&
                window.location.pathname !== `/agent/sessions/${sid}`
              ) {
                window.history.replaceState(null, "", `/agent/sessions/${sid}`);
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
              setStreamingText((prev) => prev + frame.data.delta);
              break;
            }
            case "question": {
              setLiveQuestion(frame.data);
              break;
            }
            case "navigate": {
              setLiveNavigation(frame.data);
              if (frame.data.autoRedirect === true) {
                void qc.invalidateQueries();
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
              setLastFailedAttachments(atts);
              if (!isRetry) {
                setDraftRestore({
                  key: Date.now(),
                  text: message,
                  attachments: atts,
                });
              }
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
        // User clicked Hentikan; exit streaming cleanly without error banner
      } else if (err instanceof ApiError || err instanceof Error) {
        setErrorMsg(err.message);
        setLastFailedMsg(message);
        setLastFailedAttachments(atts);
        if (!isRetry) {
          setDraftRestore({
            key: Date.now(),
            text: message,
            attachments: atts,
          });
        }
      } else {
        setErrorMsg(t("agent.genericError"));
        setLastFailedMsg(message);
        setLastFailedAttachments(atts);
        if (!isRetry) {
          setDraftRestore({
            key: Date.now(),
            text: message,
            attachments: atts,
          });
        }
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

  const handleSendRef = useRef(handleSend);
  handleSendRef.current = handleSend;

  const handleRetryMessage = useCallback((msg: string) => {
    void handleSendRef.current(msg, { retry: true });
  }, []);

  const handleSendPlain = useCallback((msg: string) => {
    void handleSendRef.current(msg);
  }, []);

  const handleComposerSend = useCallback(
    (msg: string, atts?: UploadAgentFileResponse[]) => {
      void handleSendRef.current(msg, { attachments: atts });
    },
    [],
  );

  const handleStop = useCallback(() => {
    abortRef.current?.abort();
  }, []);

  useEffect(() => {
    function onKeyDown(e: KeyboardEvent) {
      if (e.key !== "Escape") return;
      if (memoryDrawerOpen) {
        setMemoryDrawerOpen(false);
        return;
      }
      if (streaming) {
        handleStop();
      }
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [memoryDrawerOpen, streaming, handleStop]);

  function handleSelectNewSession() {
    setSessionId(undefined);
    activeStreamSessionRef.current = undefined;
    setErrorMsg(null);
    setLastFailedMsg(null);
    setLastFailedAttachments(undefined);
    setDraftRestore(null);
    navigate("/agent");
  }

  if (me && !hasParish) {
    return (
      <div className="flex flex-1 flex-col items-center justify-center gap-2 px-6 text-center">
        <h1 className="text-xl font-bold text-fg">
          {t("agent.noParishTitle")}
        </h1>
        <p className="max-w-md text-sm text-muted">
          {t("agent.noParishDescription")}
        </p>
      </div>
    );
  }

  return (
    <div className="flex min-h-0 flex-1 overflow-hidden">
      <SessionSidebar
        activeSession={sessionDetail}
        activeSessionId={sessionId}
        canManageProviders={canManageProviders}
        desktopCollapsed={desktopSidebarCollapsed}
        mobileOpen={mobileSidebarOpen}
        onCloseMobile={() => setMobileSidebarOpen(false)}
        onSelectNew={handleSelectNewSession}
      />

      <div className="flex min-w-0 flex-1 flex-col bg-canvas">
        <div className="flex items-center justify-between gap-2 border-b border-line bg-surface px-4 py-2 sm:px-6">
          <div className="flex min-w-0 items-center gap-2">
            <button
              type="button"
              aria-label={t("agent.sessionsTitle")}
              title={t("agent.sessionsTitle")}
              onClick={() => setMobileSidebarOpen(true)}
              className="inline-flex min-h-11 items-center gap-1.5 rounded-lg px-2 py-1.5 text-muted hover:bg-fg/8 hover:text-fg sm:min-h-9 lg:hidden"
            >
              <Menu aria-hidden className="size-4" />
              <span className="hidden text-xs font-medium sm:inline">
                {t("agent.sessionsShort")}
              </span>
            </button>
            <button
              type="button"
              aria-label={t("agent.toggleSidebar")}
              aria-pressed={!desktopSidebarCollapsed}
              title={t("agent.toggleSidebar")}
              onClick={() => {
                setDesktopSidebarCollapsed((prev) => {
                  const next = !prev;
                  if (typeof window !== "undefined") {
                    window.localStorage.setItem(
                      "domus:agent:sidebar-collapsed",
                      String(next),
                    );
                  }
                  return next;
                });
              }}
              className="hidden min-h-9 min-w-9 items-center justify-center rounded-lg text-muted hover:bg-fg/8 hover:text-fg lg:inline-flex"
            >
              {desktopSidebarCollapsed ? (
                <PanelLeftOpen aria-hidden className="size-4" />
              ) : (
                <PanelLeftClose aria-hidden className="size-4" />
              )}
            </button>
            <h1 className="truncate text-sm font-semibold text-fg">
              {sessionDetail?.title || t("agent.title")}
            </h1>
          </div>

          <div className="flex items-center gap-2">
            {canManageProviders &&
            (sessionDetail?.modelId || sessionDetail?.effectiveModelId) ? (
              <span
                title={t("agent.modelOverrideLabel")}
                className="hidden max-w-44 truncate rounded-full border border-line bg-canvas px-2.5 py-1 text-xs font-medium text-muted md:inline-flex"
              >
                {sessionDetail.modelId || sessionDetail.effectiveModelId}
              </span>
            ) : null}
            <button
              type="button"
              aria-pressed={verbose}
              title={t("agent.verboseModeHint")}
              onClick={() => {
                setVerbose((prev) => {
                  const next = !prev;
                  if (typeof window !== "undefined") {
                    window.localStorage.setItem(
                      "domus:agent:verbose",
                      String(next),
                    );
                  }
                  return next;
                });
              }}
              className={`inline-flex min-h-11 items-center gap-1.5 rounded-lg border px-2.5 py-1.5 text-xs font-medium transition-colors sm:min-h-9 sm:px-3 ${
                verbose
                  ? "border-primary/40 bg-primary/10 text-primary"
                  : "border-line bg-canvas text-muted hover:bg-fg/6 hover:text-fg"
              }`}
            >
              <Terminal aria-hidden className="size-3.5" />
              <span className="hidden sm:inline">{t("agent.verboseMode")}</span>
            </button>

            <button
              type="button"
              aria-expanded={memoryDrawerOpen}
              title={t("agent.memoryButtonHint")}
              onClick={() => setMemoryDrawerOpen(true)}
              className="inline-flex min-h-11 items-center gap-1.5 rounded-lg border border-line bg-canvas px-2.5 py-1.5 text-xs font-medium text-fg hover:bg-fg/6 sm:min-h-9 sm:px-3"
            >
              <Brain aria-hidden className="size-3.5 text-primary" />
              {t("agent.memoryButton")}
            </button>
          </div>
        </div>

        {errorMsg ? (
          <div
            role="alert"
            className="mx-4 mt-2.5 flex items-center justify-between gap-2 rounded-xl border border-danger/30 bg-danger-bg px-4 py-2 text-xs text-danger-fg sm:mx-6"
          >
            <span className="min-w-0 flex-1">{errorMsg}</span>
            {lastFailedMsg !== null && !streaming ? (
              <button
                type="button"
                onClick={() =>
                  void handleSend(lastFailedMsg, {
                    attachments: lastFailedAttachments,
                    retry: true,
                  })
                }
                className="inline-flex min-h-11 shrink-0 items-center gap-1 rounded-lg border border-danger/30 bg-surface px-3 py-1.5 font-medium text-danger-fg hover:bg-danger/10 sm:min-h-9"
              >
                <RotateCcw aria-hidden className="size-3" />
                {t("agent.retry")}
              </button>
            ) : null}
            <button
              type="button"
              aria-label={t("agent.dismissError")}
              onClick={() => setErrorMsg(null)}
              className="inline-flex size-11 shrink-0 items-center justify-center rounded-lg text-danger-fg hover:bg-danger/10 sm:size-8"
            >
              <X aria-hidden className="size-3.5" />
            </button>
          </div>
        ) : null}

        {sessionId && isSessionError && !streaming ? (
          <div className="flex flex-1 flex-col items-center justify-center gap-3 px-6 text-center">
            <h2 className="text-base font-bold text-fg">
              {t("agent.sessionLoadErrorTitle")}
            </h2>
            <p className="max-w-md text-xs text-muted">
              {sessionError instanceof Error && sessionError.message
                ? sessionError.message
                : t("agent.sessionLoadErrorDescription")}
            </p>
            <div className="flex flex-wrap items-center justify-center gap-2">
              <button
                type="button"
                onClick={() => void refetchSession()}
                className="inline-flex min-h-11 items-center gap-1.5 rounded-lg border border-line bg-surface px-4 py-2 text-xs font-medium text-fg hover:bg-fg/6 sm:min-h-9"
              >
                <RotateCcw aria-hidden className="size-3.5" />
                {t("agent.retry")}
              </button>
              <button
                type="button"
                onClick={handleSelectNewSession}
                className="inline-flex min-h-11 items-center gap-1.5 rounded-lg bg-primary px-4 py-2 text-xs font-semibold text-on-primary hover:opacity-90 sm:min-h-9"
              >
                <Plus aria-hidden className="size-3.5" />
                {t("agent.newSession")}
              </button>
            </div>
          </div>
        ) : (
          <>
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
              verbose={verbose}
              onRetry={!streaming && !errorMsg ? handleRetryMessage : undefined}
              onSelectPrompt={!streaming ? handleSendPlain : undefined}
              onSendMessage={!streaming ? handleSendPlain : undefined}
            />

            <ChatComposer
              streaming={streaming}
              disabled={!hasParish}
              focusKey={sessionId ?? "new"}
              draftRestore={draftRestore}
              onSend={handleComposerSend}
              onStop={handleStop}
            />
          </>
        )}
      </div>

      {memoryDrawerOpen ? (
        <div className="fixed inset-0 z-50 flex justify-end">
          <button
            type="button"
            aria-label={t("agent.closeMemoryDrawer")}
            onClick={() => setMemoryDrawerOpen(false)}
            className="fixed inset-0 bg-fg/35"
          />
          <aside
            role="dialog"
            aria-modal="true"
            aria-label={t("agent.memoryDrawerTitle")}
            className="relative z-10 flex h-full w-full max-w-md flex-col border-l border-line bg-surface shadow-xl"
          >
            <div className="flex items-center justify-between gap-2 border-b border-line px-4 py-3">
              <div className="flex items-center gap-2">
                <Brain aria-hidden className="size-4 text-primary" />
                <h2 className="text-sm font-bold text-fg">
                  {t("agent.memoryDrawerTitle")}
                </h2>
              </div>
              <button
                type="button"
                aria-label={t("agent.closeMemoryDrawer")}
                onClick={() => setMemoryDrawerOpen(false)}
                className="inline-flex size-9 items-center justify-center rounded-lg text-muted hover:bg-fg/8 hover:text-fg"
              >
                <X aria-hidden className="size-4" />
              </button>
            </div>

            <div className="border-b border-line p-3">
              <div className="relative">
                <Search
                  aria-hidden
                  className="pointer-events-none absolute top-1/2 left-3 size-3.5 -translate-y-1/2 text-muted"
                />
                <input
                  type="search"
                  value={memoryQuery}
                  onChange={(e) => setMemoryQuery(e.target.value)}
                  placeholder={t("agent.memorySearchPlaceholder")}
                  className="h-11 w-full rounded-lg border border-line bg-canvas pr-3 pl-8 text-base text-fg placeholder:text-muted focus:border-primary focus:outline-none focus-visible:ring-2 focus-visible:ring-primary sm:h-10 sm:text-sm"
                />
              </div>
            </div>

            <div className="flex-1 overflow-y-auto p-3">
              {isLoadingMemories ? (
                <p className="py-6 text-center text-xs text-muted">
                  {t("agent.typingLabel")}
                </p>
              ) : drawerMemories.length === 0 ? (
                <p className="py-6 text-center text-xs text-muted">
                  {t("agent.memoryEmpty")}
                </p>
              ) : (
                <ul className="flex flex-col gap-2">
                  {drawerMemories.map((mem) => (
                    <li
                      key={mem.id}
                      className="rounded-xl border border-line bg-canvas p-3 text-xs text-fg"
                    >
                      <span className="mb-1 inline-block rounded-full border border-line bg-surface px-2 py-0.5 text-xs font-medium text-muted">
                        {mem.category === "preference"
                          ? t("agent.categoryPreference")
                          : mem.category === "context"
                            ? t("agent.categoryContext")
                            : t("agent.categoryFact")}
                      </span>
                      <p className="leading-relaxed whitespace-pre-wrap">
                        {mem.content}
                      </p>
                    </li>
                  ))}
                </ul>
              )}
            </div>

            <div className="flex items-center justify-between gap-2 border-t border-line p-3">
              <Link
                to="/agent/memories"
                onClick={() => setMemoryDrawerOpen(false)}
                className="inline-flex min-h-11 items-center rounded-lg border border-line bg-canvas px-3 py-1.5 text-xs font-medium text-fg no-underline hover:bg-fg/6 sm:min-h-9"
              >
                {t("agent.memoryDrawerManageFull")}
              </Link>
              <Link
                to="/agent/memories/new"
                onClick={() => setMemoryDrawerOpen(false)}
                className="inline-flex min-h-9 items-center gap-1 rounded-lg bg-primary px-3 py-1.5 text-xs font-semibold text-on-primary no-underline hover:opacity-90"
              >
                <Plus aria-hidden className="size-3.5" />
                {t("agent.memoryAdd")}
              </Link>
            </div>
          </aside>
        </div>
      ) : null}
    </div>
  );
}
