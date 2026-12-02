import {
  ArrowDown,
  ArrowRight,
  ArrowUpRight,
  Check,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  Copy,
  FileText,
  Image as ImageIcon,
  Loader2,
  RotateCcw,
  Sparkles,
  XCircle,
} from "lucide-react";
import { memo, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import type {
  ChatAttachmentMeta,
  MessageResponse,
  NavigationPayload,
  QuestionPayload,
} from "../api/types";
import {
  buildTimelineEntries,
  extractAttachmentsMeta,
  extractNavigationMeta,
  formatAgentLabel,
  formatFileSize,
  formatToolJSON,
  isSubAgentName,
  isToolErrorContent,
  safeUrlTransform,
  type TimelineSubAgentGroup,
} from "../model";
import { SafeMarkdown } from "./SafeMarkdown";

export interface LiveToolCall {
  toolCallId: string;
  agent: string;
  toolName: string;
  status: "running" | "done" | "error";
  args?: string;
  output?: string;
}

export interface LiveTransfer {
  from: string;
  to: string;
}

interface ChatTimelineProps {
  messages: MessageResponse[];
  loading?: boolean;
  pendingUserMessage?: string | null;
  pendingUserAttachments?: ChatAttachmentMeta[];
  streaming: boolean;
  streamingAgent: string;
  streamingText: string;
  liveTransfers: LiveTransfer[];
  liveTools: LiveToolCall[];
  liveQuestion?: QuestionPayload | null;
  liveNavigation?: NavigationPayload | null;
  verbose?: boolean;
  onRetry?: (message: string) => void;
  onSelectPrompt?: (prompt: string) => void;
  onSendMessage?: (message: string) => void;
}

function formatMessageTime(iso?: string, locale?: string): string {
  if (!iso) return "";
  try {
    const date = new Date(iso);
    if (Number.isNaN(date.getTime())) return "";
    return new Intl.DateTimeFormat(locale || undefined, {
      hour: "2-digit",
      minute: "2-digit",
    }).format(date);
  } catch {
    return "";
  }
}

const AGENT_AVATARS: Record<string, string> = {
  gabriel: "/agent/gabriel.png",
  mikael: "/agent/mikael.png",
  rafael: "/agent/rafael.png",
  yosef: "/agent/yosef.png",
  gregorius: "/agent/gregorius.png",
  sesilia: "/agent/sesilia.png",
};

const SPECIALIST_AGENTS = [
  {
    id: "mikael",
    nameKey: "agent.teamMikaelName",
    roleKey: "agent.teamMikaelRole",
  },
  {
    id: "rafael",
    nameKey: "agent.teamRafaelName",
    roleKey: "agent.teamRafaelRole",
  },
  {
    id: "yosef",
    nameKey: "agent.teamYosefName",
    roleKey: "agent.teamYosefRole",
  },
  {
    id: "gregorius",
    nameKey: "agent.teamGregoriusName",
    roleKey: "agent.teamGregoriusRole",
  },
  {
    id: "sesilia",
    nameKey: "agent.teamSesiliaName",
    roleKey: "agent.teamSesiliaRole",
  },
] as const;

const AVATAR_SIZE_CLASSES = {
  sm: "size-8",
  md: "size-9",
  lg: "size-20 shadow-xs",
} as const;

export function AgentAvatar({
  agent,
  size = "md",
}: {
  agent: string;
  size?: keyof typeof AVATAR_SIZE_CLASSES;
}) {
  const src = AGENT_AVATARS[agent.toLowerCase()] ?? AGENT_AVATARS.gabriel;
  return (
    <img
      src={src}
      alt=""
      aria-hidden
      className={`${AVATAR_SIZE_CLASSES[size]} shrink-0 rounded-full border border-line bg-surface-2 object-cover object-top`}
    />
  );
}

function NavigationCard({ nav }: { nav: NavigationPayload }) {
  return (
    <Link
      to={nav.path}
      className="group/nav flex min-h-11 w-full max-w-md items-center justify-between gap-3 rounded-xl border border-primary/25 bg-primary/5 px-3.5 py-2.5 text-left transition-colors hover:border-primary/45 hover:bg-primary/10"
    >
      <div className="min-w-0 flex-1">
        <p className="truncate text-sm font-medium text-primary">{nav.label}</p>
        {nav.description ? (
          <p className="mt-0.5 line-clamp-2 text-xs text-muted">
            {nav.description}
          </p>
        ) : null}
      </div>
      <ArrowUpRight
        aria-hidden
        className="size-4 shrink-0 text-primary transition-transform group-hover/nav:translate-x-0.5 group-hover/nav:-translate-y-0.5"
      />
    </Link>
  );
}

function QuestionChips({
  payload,
  onSendMessage,
}: {
  payload: QuestionPayload;
  onSendMessage: (message: string) => void;
}) {
  const { t } = useTranslation();
  const [selected, setSelected] = useState<string[]>([]);

  useEffect(() => {
    setSelected([]);
  }, [payload]);

  function toggleValue(val: string) {
    setSelected((prev) =>
      prev.includes(val) ? prev.filter((item) => item !== val) : [...prev, val],
    );
  }

  return (
    <div className="flex w-full max-w-xl flex-col gap-2 pt-1">
      <div className="flex flex-wrap gap-2">
        {payload.options.map((opt) => {
          const isSelected = selected.includes(opt.value);
          return (
            <button
              key={`${opt.value}-${opt.label}`}
              type="button"
              title={opt.description}
              onClick={() => {
                if (payload.multiSelect === true) {
                  toggleValue(opt.value);
                } else {
                  onSendMessage(opt.label);
                }
              }}
              aria-pressed={
                payload.multiSelect === true ? isSelected : undefined
              }
              className={`inline-flex min-h-11 items-center gap-1.5 rounded-xl border px-3.5 py-2 text-left text-xs font-medium transition-colors ${
                isSelected
                  ? "border-primary bg-primary text-on-primary shadow-2xs"
                  : "border-line bg-surface text-fg hover:border-primary/40 hover:bg-primary/5"
              }`}
            >
              {payload.multiSelect === true && isSelected ? (
                <Check aria-hidden className="size-3.5 shrink-0" />
              ) : null}
              <span>{opt.label}</span>
            </button>
          );
        })}
      </div>

      {payload.multiSelect === true ? (
        <div>
          <button
            type="button"
            disabled={selected.length === 0}
            onClick={() => {
              if (selected.length > 0) {
                const labels = payload.options
                  .filter((opt) => selected.includes(opt.value))
                  .map((opt) => opt.label);
                onSendMessage(
                  (labels.length > 0 ? labels : selected).join(", "),
                );
              }
            }}
            className="inline-flex min-h-11 items-center gap-1.5 rounded-xl bg-primary px-4 py-2 text-xs font-medium text-on-primary shadow-2xs transition-opacity hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-45"
          >
            {t("agent.questionSubmitSelected")}
          </button>
        </div>
      ) : null}
    </div>
  );
}

function CopyMessageButton({ content }: { content: string }) {
  const { t } = useTranslation();
  const [copied, setCopied] = useState(false);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    return () => {
      if (timerRef.current) clearTimeout(timerRef.current);
    };
  }, []);

  function handleCopy() {
    if (!content || typeof navigator === "undefined" || !navigator.clipboard) {
      return;
    }
    void navigator.clipboard.writeText(content).then(() => {
      setCopied(true);
      if (timerRef.current) clearTimeout(timerRef.current);
      timerRef.current = setTimeout(() => setCopied(false), 2000);
    });
  }

  return (
    <button
      type="button"
      onClick={handleCopy}
      aria-label={copied ? t("agent.copiedMessage") : t("agent.copyMessage")}
      className="pointer-events-auto inline-flex min-h-11 items-center gap-1 rounded-lg px-2.5 py-1 text-xs font-medium text-muted opacity-100 transition-opacity hover:bg-fg/8 hover:text-fg focus:pointer-events-auto focus:opacity-100 sm:pointer-events-none sm:min-h-9 sm:opacity-0 sm:group-hover/msg:pointer-events-auto sm:group-hover/msg:opacity-100"
    >
      {copied ? (
        <>
          <Check aria-hidden className="size-3 text-success-fg" />
          {t("agent.copiedMessage")}
        </>
      ) : (
        <>
          <Copy aria-hidden className="size-3" />
          {t("agent.copyMessage")}
        </>
      )}
    </button>
  );
}

function CollapsibleToolItem({
  name,
  agentName,
  status,
  args,
  output,
  verbose,
}: {
  name: string;
  agentName?: string;
  status: "running" | "done" | "error";
  args?: string;
  output?: string;
  verbose: boolean;
}) {
  const { t } = useTranslation();
  const hasDetails = Boolean(args || output);
  const isError = status === "error";
  const [open, setOpen] = useState(false);

  useEffect(() => {
    if (isError || verbose) {
      setOpen(true);
    } else {
      setOpen(false);
    }
  }, [isError, verbose]);

  const pillClass = `inline-flex min-h-11 items-center gap-1.5 rounded-full border px-3 py-1 text-xs transition-colors sm:min-h-9 ${
    isError
      ? "border-danger/30 bg-danger-bg text-danger-fg"
      : "border-line bg-surface text-muted"
  } ${hasDetails ? "cursor-pointer hover:border-fg/30 hover:text-fg" : ""}`;

  const icon =
    status === "running" ? (
      <Loader2
        aria-hidden
        className="size-3.5 animate-spin motion-reduce:animate-none"
      />
    ) : isError ? (
      <XCircle aria-hidden className="size-3.5 text-danger-fg" />
    ) : (
      <CheckCircle2 aria-hidden className="size-3.5 text-success-fg" />
    );

  return (
    <div className="flex flex-col items-start gap-1.5">
      {hasDetails ? (
        <button
          type="button"
          aria-expanded={open}
          onClick={() => setOpen((prev) => !prev)}
          className={pillClass}
        >
          {icon}
          <span className="font-mono text-[11px]">{name}</span>
          {verbose && agentName ? (
            <span className="opacity-60">({formatAgentLabel(agentName)})</span>
          ) : null}
          {open ? (
            <ChevronDown aria-hidden className="size-3 opacity-70" />
          ) : (
            <ChevronRight aria-hidden className="size-3 opacity-70" />
          )}
        </button>
      ) : (
        <span className={pillClass}>
          {icon}
          <span className="font-mono text-[11px]">{name}</span>
          {verbose && agentName ? (
            <span className="opacity-60">({formatAgentLabel(agentName)})</span>
          ) : null}
        </span>
      )}

      {open && hasDetails ? (
        <div className="flex w-full max-w-[90%] flex-col gap-1">
          {args ? (
            <pre className="max-h-60 overflow-auto rounded-xl border border-line bg-canvas px-3 py-2 font-mono text-xs whitespace-pre-wrap break-words text-muted">
              {`${t("agent.toolArgsLabel")}: ${formatToolJSON(args)}`}
            </pre>
          ) : null}
          {output ? (
            <pre
              className={`max-h-60 overflow-auto rounded-xl border px-3 py-2 font-mono text-xs whitespace-pre-wrap break-words ${
                isError
                  ? "border-danger/30 bg-danger-bg/60 text-danger-fg"
                  : "border-line bg-surface text-muted"
              }`}
            >
              {output}
            </pre>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}

function UserAttachments({
  attachments,
}: {
  attachments: ChatAttachmentMeta[];
}) {
  if (attachments.length === 0) return null;
  return (
    <div className="flex flex-wrap justify-end gap-2">
      {attachments.map((att) => {
        const isImage = att.mimeType.startsWith("image/");
        const safeView = att.viewUrl ? safeUrlTransform(att.viewUrl) : "";
        const content = (
          <>
            {isImage ? (
              <ImageIcon aria-hidden className="size-3.5 shrink-0" />
            ) : (
              <FileText aria-hidden className="size-3.5 shrink-0" />
            )}
            <span className="max-w-44 truncate font-medium">
              {att.filename}
            </span>
            <span className="shrink-0 text-[11px] opacity-80 tabular-nums">
              {formatFileSize(att.sizeBytes)}
            </span>
          </>
        );
        return safeView ? (
          <a
            key={att.s3Key}
            href={safeView}
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex min-h-11 max-w-full items-center gap-1.5 rounded-xl border border-line bg-surface px-2.5 py-2 text-xs text-fg no-underline transition-colors hover:border-primary/40 hover:bg-primary/5 sm:min-h-9 sm:py-1.5"
          >
            {content}
          </a>
        ) : (
          <span
            key={att.s3Key}
            className="inline-flex max-w-full items-center gap-1.5 rounded-xl border border-line bg-surface px-2.5 py-1.5 text-xs text-fg"
          >
            {content}
          </span>
        );
      })}
    </div>
  );
}

interface MessageRowProps {
  msg: MessageResponse;
  locale: string;
  isLastUserMessage: boolean;
  questionMeta: QuestionPayload | null;
  verbose: boolean;
  streaming: boolean;
  onRetry?: (message: string) => void;
  onSendMessage?: (message: string) => void;
}

const MessageRow = memo(function MessageRow({
  msg,
  locale,
  isLastUserMessage,
  questionMeta,
  verbose,
  streaming,
  onRetry,
  onSendMessage,
}: MessageRowProps) {
  const { t } = useTranslation();
  const timeLabel = formatMessageTime(msg.createdAt, locale);

  if (msg.role === "user") {
    const userAttachments = extractAttachmentsMeta(msg.meta);
    return (
      <div className="group/msg flex flex-col items-end gap-1.5">
        <UserAttachments attachments={userAttachments} />
        {msg.content ? (
          <div className="max-w-[85%] rounded-2xl rounded-br-sm bg-primary px-4 py-2.5 text-sm leading-relaxed whitespace-pre-wrap text-on-primary">
            {msg.content}
          </div>
        ) : null}
        <div className="flex items-center gap-2 px-1">
          {timeLabel ? (
            <span className="text-[11px] text-muted/80">{timeLabel}</span>
          ) : null}
          {isLastUserMessage && !streaming && onRetry ? (
            <button
              type="button"
              onClick={() => onRetry(msg.content)}
              className="inline-flex min-h-11 items-center gap-1 rounded-lg px-2.5 py-1 text-xs font-medium text-muted opacity-100 transition-opacity hover:bg-fg/8 hover:text-fg focus:opacity-100 sm:min-h-9 sm:opacity-0 sm:group-hover/msg:opacity-100"
            >
              <RotateCcw aria-hidden className="size-3" />
              {t("agent.retry")}
            </button>
          ) : null}
        </div>
      </div>
    );
  }

  if (msg.role === "tool") {
    const isError = isToolErrorContent(msg.content);
    return (
      <div className="pl-11">
        <CollapsibleToolItem
          name={msg.toolName || "tool"}
          agentName={msg.agentName}
          status={isError ? "error" : "done"}
          output={msg.content || undefined}
          verbose={verbose}
        />
      </div>
    );
  }

  const agent = msg.agentName || "gabriel";
  const navMeta = extractNavigationMeta(msg.meta);

  return (
    <div className="flex flex-col gap-2">
      {msg.toolCalls && msg.toolCalls.length > 0 ? (
        <div className="flex flex-col gap-1.5 pl-11">
          {msg.toolCalls.map((tc) => (
            <CollapsibleToolItem
              key={tc.id}
              name={tc.name}
              agentName={msg.agentName}
              status="done"
              args={tc.arguments}
              verbose={verbose}
            />
          ))}
        </div>
      ) : null}

      {msg.content || navMeta || questionMeta ? (
        <div className="group/msg flex items-start gap-2.5">
          <AgentAvatar agent={agent} />
          <div className="flex min-w-0 flex-1 flex-col items-start gap-1.5">
            <div className="flex items-center gap-2 px-0.5">
              <span className="text-xs font-semibold text-fg">
                {formatAgentLabel(agent)}
              </span>
              {timeLabel ? (
                <span className="text-[11px] text-muted/80">{timeLabel}</span>
              ) : null}
            </div>
            {msg.content ? (
              <div className="max-w-full rounded-2xl rounded-tl-sm border border-line bg-surface px-4 py-3">
                <SafeMarkdown content={msg.content} />
              </div>
            ) : questionMeta?.question ? (
              <div className="max-w-full rounded-2xl rounded-tl-sm border border-line bg-surface px-4 py-3">
                <SafeMarkdown content={questionMeta.question} />
              </div>
            ) : null}
            {navMeta ? <NavigationCard nav={navMeta} /> : null}
            {questionMeta && onSendMessage ? (
              <QuestionChips
                payload={questionMeta}
                onSendMessage={onSendMessage}
              />
            ) : null}
            {msg.content ? <CopyMessageButton content={msg.content} /> : null}
          </div>
        </div>
      ) : null}
    </div>
  );
});

const SubAgentGroupCard = memo(function SubAgentGroupCard({
  group,
  locale,
  verbose,
  onSendMessage,
}: {
  group: TimelineSubAgentGroup;
  locale: string;
  verbose: boolean;
  onSendMessage?: (message: string) => void;
}) {
  const { t } = useTranslation();
  const forceOpen = group.hasError || verbose || Boolean(group.questionMeta);
  const [open, setOpen] = useState(forceOpen);

  useEffect(() => {
    setOpen(forceOpen);
  }, [forceOpen]);

  const activityCount = group.toolCount + group.messageCount;
  const lastMsg = group.messages[group.messages.length - 1];
  const timeLabel = formatMessageTime(lastMsg?.createdAt, locale);

  return (
    <div className="flex items-start gap-2.5">
      <AgentAvatar agent={group.agent} />
      <div className="flex min-w-0 flex-1 flex-col items-start">
        <div
          className={`w-full overflow-hidden rounded-2xl rounded-tl-sm border transition-colors ${
            group.hasError
              ? "border-danger/30 bg-danger-bg/35"
              : "border-line bg-surface-2"
          }`}
        >
          <button
            type="button"
            aria-expanded={open}
            onClick={() => setOpen((prev) => !prev)}
            className="flex min-h-11 w-full items-center justify-between gap-2.5 px-3.5 py-2 text-left transition-colors hover:bg-fg/4 sm:min-h-9"
          >
            <div className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-0.5">
              <span className="text-xs font-semibold text-fg">
                {formatAgentLabel(group.agent)}
              </span>
              {timeLabel ? (
                <span className="text-[11px] text-muted/80">{timeLabel}</span>
              ) : null}
              {activityCount > 0 ? (
                <span className="text-xs text-muted tabular-nums">
                  {t("agent.subagentActivityCount", { count: activityCount })}
                </span>
              ) : null}
              {group.hasError ? (
                <XCircle aria-hidden className="size-3.5 text-danger-fg" />
              ) : (
                <CheckCircle2
                  aria-hidden
                  className="size-3.5 text-success-fg"
                />
              )}
            </div>
            {open ? (
              <ChevronDown
                aria-hidden
                className="size-3.5 shrink-0 text-muted"
              />
            ) : (
              <ChevronRight
                aria-hidden
                className="size-3.5 shrink-0 text-muted"
              />
            )}
          </button>

          {open ? (
            <div className="flex flex-col gap-2.5 border-t border-line/70 px-3.5 py-2.5">
              {group.messages.map((m, idx) => {
                if (m.role === "tool") {
                  const isError = isToolErrorContent(m.content);
                  return (
                    <CollapsibleToolItem
                      key={m.id}
                      name={m.toolName || "tool"}
                      agentName={m.agentName}
                      status={isError ? "error" : "done"}
                      output={m.content || undefined}
                      verbose={verbose}
                    />
                  );
                }

                const navMeta = extractNavigationMeta(m.meta);
                const isLastInGroup = idx === group.messages.length - 1;
                const qMeta = isLastInGroup ? group.questionMeta : null;

                return (
                  <div key={m.id} className="flex flex-col items-start gap-2">
                    {m.toolCalls && m.toolCalls.length > 0 ? (
                      <div className="flex flex-col gap-1.5">
                        {m.toolCalls.map((tc) => (
                          <CollapsibleToolItem
                            key={tc.id}
                            name={tc.name}
                            agentName={m.agentName}
                            status="done"
                            args={tc.arguments}
                            verbose={verbose}
                          />
                        ))}
                      </div>
                    ) : null}

                    {m.content || navMeta || qMeta ? (
                      <div className="group/msg flex w-full flex-col items-start gap-1.5">
                        {m.content ? (
                          <SafeMarkdown content={m.content} />
                        ) : qMeta?.question ? (
                          <SafeMarkdown content={qMeta.question} />
                        ) : null}
                        {navMeta ? <NavigationCard nav={navMeta} /> : null}
                        {qMeta && onSendMessage ? (
                          <QuestionChips
                            payload={qMeta}
                            onSendMessage={onSendMessage}
                          />
                        ) : null}
                        {m.content ? (
                          <CopyMessageButton content={m.content} />
                        ) : null}
                      </div>
                    ) : null}
                  </div>
                );
              })}
            </div>
          ) : null}
        </div>
      </div>
    </div>
  );
});

export function ChatTimeline({
  messages,
  loading = false,
  pendingUserMessage,
  pendingUserAttachments,
  streaming,
  streamingAgent,
  streamingText,
  liveTransfers,
  liveTools,
  liveQuestion,
  liveNavigation,
  verbose = false,
  onRetry,
  onSelectPrompt,
  onSendMessage,
}: ChatTimelineProps) {
  const { t, i18n } = useTranslation();
  const scrollContainerRef = useRef<HTMLDivElement>(null);
  const bottomRef = useRef<HTMLDivElement>(null);
  const isNearBottomRef = useRef(true);
  const [showScrollBtn, setShowScrollBtn] = useState(false);

  function handleScroll() {
    const el = scrollContainerRef.current;
    if (!el) return;
    const distance = el.scrollHeight - el.scrollTop - el.clientHeight;
    const near = distance < 96;
    isNearBottomRef.current = near;
    setShowScrollBtn(!near);
  }

  function scrollToBottom(behavior: ScrollBehavior = "smooth") {
    isNearBottomRef.current = true;
    setShowScrollBtn(false);
    const reduced =
      typeof window !== "undefined" &&
      window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    bottomRef.current?.scrollIntoView({
      behavior: reduced ? "auto" : behavior,
    });
  }

  useEffect(() => {
    if (pendingUserMessage) {
      isNearBottomRef.current = true;
      setShowScrollBtn(false);
    }
  }, [pendingUserMessage]);

  useEffect(() => {
    if (!isNearBottomRef.current) return;
    const raf = requestAnimationFrame(() => {
      const reduced =
        typeof window !== "undefined" &&
        window.matchMedia("(prefers-reduced-motion: reduce)").matches;
      bottomRef.current?.scrollIntoView({
        behavior: streaming || reduced ? "auto" : "smooth",
      });
    });
    return () => cancelAnimationFrame(raf);
  }, [
    messages.length,
    pendingUserMessage,
    streamingText,
    liveTools.length,
    streaming,
  ]);

  const hasContent =
    messages.length > 0 ||
    pendingUserMessage != null ||
    Boolean(pendingUserAttachments?.length) ||
    streaming;

  if (loading && !hasContent) {
    return (
      <div className="flex-1 overflow-y-auto px-4 py-6 sm:px-6">
        <div className="mx-auto flex max-w-3xl animate-pulse flex-col gap-5 motion-reduce:animate-none">
          <div className="flex justify-end">
            <div className="h-10 w-52 rounded-2xl rounded-br-sm bg-fg/10" />
          </div>
          <div className="flex items-start gap-2.5">
            <div className="size-9 shrink-0 rounded-full bg-fg/10" />
            <div className="flex flex-1 flex-col gap-2">
              <div className="h-3 w-20 rounded bg-fg/10" />
              <div className="h-24 w-4/5 rounded-2xl rounded-tl-sm bg-fg/8" />
            </div>
          </div>
          <div className="flex justify-end">
            <div className="h-10 w-64 rounded-2xl rounded-br-sm bg-fg/10" />
          </div>
        </div>
      </div>
    );
  }

  if (!hasContent) {
    const starterPrompts = [
      t("agent.starterPrompt1"),
      t("agent.starterPrompt2"),
      t("agent.starterPrompt3"),
    ];
    return (
      <div className="flex flex-1 overflow-y-auto px-4 py-6 sm:px-6">
        <div className="m-auto flex w-full max-w-2xl flex-col items-center gap-5 text-center">
          <AgentAvatar agent="gabriel" size="lg" />
          <div className="space-y-1.5">
            <h2 className="text-lg font-semibold text-fg">
              {t("agent.emptyChatTitle")}
            </h2>
            <p className="mx-auto max-w-lg text-sm text-muted">
              {t("agent.emptyChatDescription")}
            </p>
          </div>
          <ul className="grid w-full grid-cols-2 gap-2 sm:grid-cols-5">
            {SPECIALIST_AGENTS.map((member) => (
              <li
                key={member.id}
                className="flex flex-col items-center rounded-xl border border-line bg-surface px-2 py-2.5 text-center"
              >
                <AgentAvatar agent={member.id} size="lg" />
                <p className="mt-2 text-xs font-semibold text-fg">
                  {t(member.nameKey)}
                </p>
                <p className="mt-0.5 text-[11px] leading-tight text-muted">
                  {t(member.roleKey)}
                </p>
              </li>
            ))}
          </ul>
          {onSelectPrompt ? (
            <div className="grid w-full grid-cols-1 gap-2.5 sm:grid-cols-3">
              {starterPrompts.map((prompt) => (
                <button
                  key={prompt}
                  type="button"
                  onClick={() => onSelectPrompt(prompt)}
                  className="group flex flex-col items-start gap-2 rounded-2xl border border-line bg-surface p-3.5 text-left text-xs font-medium text-fg transition-all hover:-translate-y-0.5 hover:border-primary/40 hover:bg-primary/5 motion-reduce:transition-none motion-reduce:hover:translate-y-0"
                >
                  <Sparkles
                    aria-hidden
                    className="size-4 text-primary transition-transform group-hover:scale-110 motion-reduce:transition-none motion-reduce:group-hover:scale-100"
                  />
                  <span className="leading-snug">{prompt}</span>
                </button>
              ))}
            </div>
          ) : null}
        </div>
      </div>
    );
  }

  const timelineEntries = buildTimelineEntries(messages, {
    streaming,
    liveQuestion,
  });
  const runningSubAgentTool = liveTools.find(
    (tl) =>
      tl.status === "running" &&
      (isSubAgentName(tl.toolName) || isSubAgentName(tl.agent)),
  );
  const activeSubAgent =
    streamingAgent.toLowerCase() !== "gabriel"
      ? streamingAgent
      : runningSubAgentTool
        ? isSubAgentName(runningSubAgentTool.agent)
          ? runningSubAgentTool.agent
          : runningSubAgentTool.toolName
        : null;
  const isStreamingSubAgent = Boolean(streaming && activeSubAgent);

  return (
    <div className="relative flex min-h-0 flex-1 flex-col">
      <div
        ref={scrollContainerRef}
        onScroll={handleScroll}
        className="flex-1 overflow-y-auto px-4 py-6 sm:px-6"
      >
        <div
          role="log"
          aria-live={streaming ? "off" : "polite"}
          aria-busy={streaming}
          className="mx-auto flex max-w-3xl flex-col gap-5"
        >
          {timelineEntries.map((entry) =>
            entry.kind === "subagent_group" ? (
              <SubAgentGroupCard
                key={entry.id}
                group={entry}
                locale={i18n.language}
                verbose={verbose}
                onSendMessage={onSendMessage}
              />
            ) : (
              <MessageRow
                key={entry.msg.id}
                msg={entry.msg}
                locale={i18n.language}
                isLastUserMessage={entry.isLastUserMessage}
                questionMeta={entry.questionMeta}
                verbose={verbose}
                streaming={streaming}
                onRetry={onRetry}
                onSendMessage={onSendMessage}
              />
            ),
          )}

          {pendingUserMessage != null ||
          (pendingUserAttachments && pendingUserAttachments.length > 0) ? (
            <div className="flex flex-col items-end gap-1.5">
              {pendingUserAttachments && pendingUserAttachments.length > 0 ? (
                <UserAttachments attachments={pendingUserAttachments} />
              ) : null}
              {pendingUserMessage ? (
                <div className="max-w-[85%] rounded-2xl rounded-br-sm bg-primary px-4 py-2.5 text-sm leading-relaxed whitespace-pre-wrap text-on-primary">
                  {pendingUserMessage}
                </div>
              ) : null}
            </div>
          ) : null}

          {streaming ? (
            isStreamingSubAgent && activeSubAgent ? (
              <div className="flex flex-col gap-2">
                {liveTransfers.map((tr, idx) => (
                  <div
                    key={`${tr.from}-${tr.to}-${idx}`}
                    className="flex items-center gap-1.5 pl-11 text-xs text-muted"
                  >
                    <span className="inline-flex items-center gap-1 rounded-full border border-line bg-canvas px-2.5 py-0.5 font-medium">
                      {formatAgentLabel(tr.from)}
                      <ArrowRight aria-hidden className="size-3" />
                      {formatAgentLabel(tr.to)}
                    </span>
                  </div>
                ))}
                <div className="flex items-start gap-2.5">
                  <AgentAvatar agent={activeSubAgent} />
                  <div className="flex min-w-0 flex-1 flex-col items-start gap-1.5">
                    <div className="flex items-center gap-2 px-0.5">
                      <span className="text-xs font-semibold text-fg">
                        {formatAgentLabel(activeSubAgent)}
                      </span>
                      <span
                        role="status"
                        aria-live="polite"
                        className="inline-flex items-center gap-1 text-[11px] text-primary"
                      >
                        <span
                          aria-hidden
                          className="size-1.5 animate-pulse rounded-full bg-primary motion-reduce:animate-none"
                        />
                        {t("agent.subagentThinkingShort")}
                      </span>
                    </div>

                    <div className="flex w-full flex-col gap-2.5 rounded-2xl rounded-tl-sm border border-line bg-surface-2 px-3.5 py-2.5">
                      {verbose ? (
                        <>
                          {liveTools.length > 0 ? (
                            <div className="flex flex-col gap-1.5">
                              {liveTools.map((tl) => (
                                <CollapsibleToolItem
                                  key={tl.toolCallId}
                                  name={tl.toolName}
                                  agentName={tl.agent}
                                  status={tl.status}
                                  args={tl.args}
                                  output={tl.output}
                                  verbose={verbose}
                                />
                              ))}
                            </div>
                          ) : null}

                          {streamingText ? (
                            <div className="relative">
                              <SafeMarkdown content={streamingText} />
                              <span
                                aria-hidden
                                className="ml-1 inline-block h-3.5 w-1.5 animate-pulse rounded-xs bg-primary align-middle motion-reduce:animate-none"
                              />
                            </div>
                          ) : (
                            <div className="flex items-center gap-1 py-1">
                              <span className="size-1.5 animate-pulse rounded-full bg-muted [animation-delay:-0.3s] motion-reduce:animate-none" />
                              <span className="size-1.5 animate-pulse rounded-full bg-muted [animation-delay:-0.15s] motion-reduce:animate-none" />
                              <span className="size-1.5 animate-pulse rounded-full bg-muted motion-reduce:animate-none" />
                            </div>
                          )}
                        </>
                      ) : (
                        <div className="flex items-center gap-1 py-1">
                          <span className="size-1.5 animate-pulse rounded-full bg-muted [animation-delay:-0.3s] motion-reduce:animate-none" />
                          <span className="size-1.5 animate-pulse rounded-full bg-muted [animation-delay:-0.15s] motion-reduce:animate-none" />
                          <span className="size-1.5 animate-pulse rounded-full bg-muted motion-reduce:animate-none" />
                        </div>
                      )}

                      {liveNavigation ? (
                        <NavigationCard nav={liveNavigation} />
                      ) : null}
                    </div>
                  </div>
                </div>
              </div>
            ) : (
              <div className="flex flex-col gap-2">
                {liveTransfers.map((tr, idx) => (
                  <div
                    key={`${tr.from}-${tr.to}-${idx}`}
                    className="flex items-center gap-1.5 pl-11 text-xs text-muted"
                  >
                    <span className="inline-flex items-center gap-1 rounded-full border border-line bg-canvas px-2.5 py-0.5 font-medium">
                      {formatAgentLabel(tr.from)}
                      <ArrowRight aria-hidden className="size-3" />
                      {formatAgentLabel(tr.to)}
                    </span>
                  </div>
                ))}

                {liveTools.length > 0 ? (
                  <div className="flex flex-col gap-1.5 pl-11">
                    {liveTools.map((tl) => (
                      <CollapsibleToolItem
                        key={tl.toolCallId}
                        name={tl.toolName}
                        agentName={tl.agent}
                        status={tl.status}
                        args={tl.args}
                        output={tl.output}
                        verbose={verbose}
                      />
                    ))}
                  </div>
                ) : null}

                <div className="flex items-start gap-2.5">
                  <AgentAvatar agent={streamingAgent} />
                  <div className="flex min-w-0 flex-1 flex-col items-start gap-1">
                    <div className="flex items-center gap-2 px-0.5">
                      <span className="text-xs font-semibold text-fg">
                        {formatAgentLabel(streamingAgent)}
                      </span>
                      <span
                        role="status"
                        aria-live="polite"
                        className="inline-flex items-center gap-1 text-[11px] text-primary"
                      >
                        <span
                          aria-hidden
                          className="size-1.5 animate-pulse rounded-full bg-primary motion-reduce:animate-none"
                        />
                        {t("agent.typingLabel")}
                      </span>
                    </div>
                    <div className="max-w-full rounded-2xl rounded-tl-sm border border-line bg-surface px-4 py-3">
                      {streamingText ? (
                        <div className="relative">
                          <SafeMarkdown content={streamingText} />
                          <span
                            aria-hidden
                            className="ml-1 inline-block h-3.5 w-1.5 animate-pulse rounded-xs bg-primary align-middle motion-reduce:animate-none"
                          />
                        </div>
                      ) : (
                        <div className="flex items-center gap-1 py-1">
                          <span className="size-1.5 animate-pulse rounded-full bg-muted [animation-delay:-0.3s] motion-reduce:animate-none" />
                          <span className="size-1.5 animate-pulse rounded-full bg-muted [animation-delay:-0.15s] motion-reduce:animate-none" />
                          <span className="size-1.5 animate-pulse rounded-full bg-muted motion-reduce:animate-none" />
                        </div>
                      )}
                    </div>
                    {liveNavigation ? (
                      <NavigationCard nav={liveNavigation} />
                    ) : null}
                  </div>
                </div>
              </div>
            )
          ) : null}

          <div ref={bottomRef} />
        </div>
      </div>

      {showScrollBtn ? (
        <div className="pointer-events-none absolute right-0 bottom-3 left-0 flex justify-center">
          <button
            type="button"
            onClick={() => scrollToBottom("smooth")}
            className="pointer-events-auto inline-flex min-h-11 items-center gap-1.5 rounded-full border border-line bg-surface/95 px-3.5 py-2 text-xs font-medium text-fg shadow-md backdrop-blur-xs transition-transform hover:scale-105 hover:bg-surface motion-reduce:transition-none motion-reduce:hover:scale-100"
          >
            <ArrowDown aria-hidden className="size-3.5 text-primary" />
            {t("agent.scrollToBottom")}
          </button>
        </div>
      ) : null}
    </div>
  );
}
