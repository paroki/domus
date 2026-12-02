import { useQueryClient } from "@tanstack/react-query";
import { Brain, Menu, RotateCcw, Terminal } from "lucide-react";
import { useEffect, useRef, useState } from "react";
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
  const [verbose, setVerbose] = useState(() => {
    if (typeof window === "undefined") return false;
    return window.localStorage.getItem("domus:agent:verbose") === "true";
  });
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
  const activeStreamSessionRef = useRef<string | undefined>(initialSessionId);

  useEffect(() => {
    setSessionId(initialSessionId);
    activeStreamSessionRef.current = initialSessionId;
  }, [initialSessionId]);

  const hasParish = Boolean(me?.activeParokiId);
  const canManageProviders = isSuperAdmin(me?.roles);
  const { data: sessionDetail, isLoading: isLoadingSession } = useAgentSession(
    sessionId,
    hasParish && Boolean(sessionId) && !streaming,
  );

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
      } else {
        setErrorMsg("Terjadi kesalahan saat menghubungi asisten AI.");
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

  function handleStop() {
    abortRef.current?.abort();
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
        mobileOpen={mobileSidebarOpen}
        onCloseMobile={() => setMobileSidebarOpen(false)}
        onSelectNew={() => {
          setSessionId(undefined);
          activeStreamSessionRef.current = undefined;
          setErrorMsg(null);
          setLastFailedMsg(null);
          navigate("/agent");
        }}
      />

      <div className="flex min-w-0 flex-1 flex-col bg-canvas">
        <div className="flex items-center justify-between gap-2 border-b border-line bg-surface px-4 py-2.5 sm:px-6">
          <div className="flex min-w-0 items-center gap-2">
            <button
              type="button"
              aria-label={t("agent.sessionsTitle")}
              onClick={() => setMobileSidebarOpen(true)}
              className="inline-flex min-h-11 min-w-11 items-center justify-center rounded-lg p-1.5 text-muted hover:bg-fg/8 hover:text-fg lg:hidden"
            >
              <Menu aria-hidden className="size-4" />
            </button>
            <h1 className="truncate text-sm font-semibold text-fg">
              {sessionDetail?.title || t("agent.title")}
            </h1>
          </div>

          <div className="flex items-center gap-2">
            {sessionDetail?.modelId || sessionDetail?.effectiveModelId ? (
              <span className="hidden max-w-44 truncate rounded-full border border-line bg-canvas px-2.5 py-1 text-[11px] font-medium text-muted md:inline-flex">
                {sessionDetail.modelId || sessionDetail.effectiveModelId}
              </span>
            ) : null}
            <button
              type="button"
              aria-pressed={verbose}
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
              className={`inline-flex min-h-11 items-center gap-1.5 rounded-lg border px-2.5 py-1.5 text-xs font-medium transition-colors sm:px-3 ${
                verbose
                  ? "border-primary/40 bg-primary/10 text-primary"
                  : "border-line bg-bg text-muted hover:bg-fg/6 hover:text-fg"
              }`}
            >
              <Terminal aria-hidden className="size-3.5" />
              <span className="hidden sm:inline">{t("agent.verboseMode")}</span>
            </button>

            <Link
              to="/agent/memories"
              className="inline-flex min-h-11 items-center gap-1.5 rounded-lg border border-line bg-bg px-2.5 py-1.5 text-xs font-medium text-fg no-underline hover:bg-fg/6 sm:px-3"
            >
              <Brain aria-hidden className="size-3.5 text-primary" />
              {t("agent.memoryButton")}
            </Link>
          </div>
        </div>

        {errorMsg ? (
          <div
            role="alert"
            className="mx-4 mt-3 flex items-center justify-between gap-3 rounded-xl border border-red-500/30 bg-red-500/10 px-4 py-2.5 text-xs text-red-700 dark:text-red-300 sm:mx-6"
          >
            <span className="min-w-0 flex-1">{errorMsg}</span>
            {lastFailedMsg !== null && !streaming ? (
              <button
                type="button"
                onClick={() => void handleSend(lastFailedMsg, { retry: true })}
                className="inline-flex shrink-0 items-center gap-1 rounded-lg border border-red-500/30 bg-red-500/15 px-2.5 py-1 font-medium text-red-700 hover:bg-red-500/25 dark:text-red-200"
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
          verbose={verbose}
          onRetry={
            !streaming && !errorMsg
              ? (msg) => void handleSend(msg, { retry: true })
              : undefined
          }
          onSelectPrompt={
            !streaming ? (prompt) => void handleSend(prompt) : undefined
          }
          onSendMessage={!streaming ? (msg) => void handleSend(msg) : undefined}
        />

        <ChatComposer
          streaming={streaming}
          disabled={!hasParish}
          focusKey={sessionId ?? "new"}
          onSend={(msg, atts) => void handleSend(msg, { attachments: atts })}
          onStop={handleStop}
        />
      </div>
    </div>
  );
}
