import type {
  ChatAttachmentMeta,
  MessageResponse,
  NavigationPayload,
  QuestionOption,
  QuestionPayload,
} from "./api/types";

export type MemoryCategory = "preference" | "fact" | "context";

export const MEMORY_CATEGORIES: MemoryCategory[] = [
  "preference",
  "fact",
  "context",
];

export const MAX_MEMORY_CHARS = 2000;
export const MAX_CHAT_MESSAGE_CHARS = 16000;
export const MAX_AGENT_FILE_BYTES = 20 * 1024 * 1024;
export const MAX_CHAT_ATTACHMENTS = 5;
export const AGENT_ACCEPTED_EXTENSIONS =
  ".pdf,.jpg,.jpeg,.png,.webp,.txt,.md,.csv";

export function formatFileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

export function isSuperAdmin(roles?: string[]): boolean {
  return Boolean(roles?.includes("user:super-admin"));
}

const SUBAGENT_NAMES = new Set([
  "mikael",
  "rafael",
  "yosef",
  "gregorius",
  "sesilia",
]);

export function isSubAgentName(name?: string): boolean {
  return Boolean(name && SUBAGENT_NAMES.has(name.toLowerCase()));
}

export function formatAgentLabel(agentName?: string): string {
  switch ((agentName ?? "").toLowerCase()) {
    case "mikael":
      return "Mikael";
    case "rafael":
      return "Rafael";
    case "yosef":
      return "Yosef";
    case "gregorius":
      return "Gregorius";
    case "sesilia":
      return "Sesilia";
    default:
      return "Gabriel";
  }
}

export function safeUrlTransform(url: string): string {
  const trimmed = url.trim();
  if (!trimmed) return "";
  if (
    trimmed.startsWith("/") &&
    !trimmed.startsWith("//") &&
    !trimmed.includes("://")
  ) {
    return trimmed;
  }
  try {
    const parsed = new URL(trimmed);
    const proto = parsed.protocol.toLowerCase();
    if (proto === "http:" || proto === "https:" || proto === "mailto:") {
      return trimmed;
    }
    return "";
  } catch {
    return "";
  }
}

export function getDockSessionKey(parokiId: string): string {
  return `domus:agent:dockSession:${parokiId}`;
}

export function buildPageContext(pathname: string, hash: string) {
  return {
    path: pathname + hash,
    title: typeof document !== "undefined" ? document.title : undefined,
  };
}

export function getContextualPromptKeys(
  pathname: string,
): [string, string, string] {
  if (pathname.startsWith("/event") || pathname.startsWith("/liturgi")) {
    return [
      "agent.starterPromptEvent1",
      "agent.starterPromptEvent2",
      "agent.starterPrompt3",
    ];
  }
  if (pathname.startsWith("/umat") || pathname.startsWith("/keluarga")) {
    return [
      "agent.starterPromptUmat1",
      "agent.starterPromptUmat2",
      "agent.starterPrompt3",
    ];
  }
  if (pathname.startsWith("/org")) {
    return [
      "agent.starterPromptOrg1",
      "agent.starterPromptOrg2",
      "agent.starterPrompt3",
    ];
  }
  return [
    "agent.starterPrompt1",
    "agent.starterPrompt2",
    "agent.starterPrompt3",
  ];
}

export function performAgentNavigate(
  targetPath: string,
  currentPathname: string,
  navigate: (to: string) => void,
) {
  const hashIdx = targetPath.indexOf("#");
  const targetPathname =
    hashIdx >= 0 ? targetPath.slice(0, hashIdx) : targetPath;
  const targetHash = hashIdx >= 0 ? targetPath.slice(hashIdx) : "";
  if (
    typeof window !== "undefined" &&
    targetPathname === currentPathname &&
    targetHash
  ) {
    window.history.replaceState(null, "", targetPath);
    const el = document.getElementById(targetHash.slice(1));
    el?.scrollIntoView({ behavior: "smooth" });
    return;
  }
  navigate(targetPath);
}

export function extractQuestionMeta(
  meta?: Record<string, unknown>,
): QuestionPayload | null {
  if (!meta || typeof meta !== "object") return null;
  const raw = meta.question;
  if (!raw || typeof raw !== "object") return null;
  const obj = raw as Record<string, unknown>;
  if (typeof obj.question !== "string" || !obj.question.trim()) return null;
  if (!Array.isArray(obj.options)) return null;
  const options: QuestionOption[] = [];
  for (const item of obj.options) {
    if (!item || typeof item !== "object") continue;
    const opt = item as Record<string, unknown>;
    if (typeof opt.label === "string" && typeof opt.value === "string") {
      options.push({
        label: opt.label,
        value: opt.value,
        ...(typeof opt.description === "string" && opt.description.trim()
          ? { description: opt.description }
          : {}),
      });
    }
  }
  if (options.length === 0) return null;
  return {
    question: obj.question,
    options,
    ...(typeof obj.multiSelect === "boolean"
      ? { multiSelect: obj.multiSelect }
      : {}),
    ...(typeof obj.allowCustom === "boolean"
      ? { allowCustom: obj.allowCustom }
      : {}),
  };
}

export function extractNavigationMeta(
  meta?: Record<string, unknown>,
): NavigationPayload | null {
  if (!meta || typeof meta !== "object") return null;
  const raw = meta.navigation;
  if (!raw || typeof raw !== "object") return null;
  const obj = raw as Record<string, unknown>;
  if (typeof obj.path !== "string" || typeof obj.label !== "string") {
    return null;
  }
  const path = obj.path.trim();
  const label = obj.label.trim();
  if (
    !path ||
    !label ||
    !path.startsWith("/") ||
    path.startsWith("//") ||
    path.includes("://")
  ) {
    return null;
  }
  return {
    path,
    label,
    ...(typeof obj.description === "string" && obj.description.trim()
      ? { description: obj.description }
      : {}),
    ...(typeof obj.autoRedirect === "boolean"
      ? { autoRedirect: obj.autoRedirect }
      : {}),
  };
}

export function validateMemoryContent(raw: string): string | null {
  const trimmed = raw.trim();
  if (!trimmed) {
    return "Konten memori wajib diisi.";
  }
  if (Array.from(trimmed).length > MAX_MEMORY_CHARS) {
    return "Konten memori maksimal 2000 karakter.";
  }
  return null;
}

export function extractAttachmentsMeta(
  meta?: Record<string, unknown>,
): ChatAttachmentMeta[] {
  if (!meta || typeof meta !== "object") return [];
  const raw = meta.attachments;
  if (!Array.isArray(raw)) return [];
  const out: ChatAttachmentMeta[] = [];
  for (const item of raw) {
    if (!item || typeof item !== "object") continue;
    const obj = item as Record<string, unknown>;
    if (
      typeof obj.filename !== "string" ||
      typeof obj.mimeType !== "string" ||
      typeof obj.sizeBytes !== "number" ||
      typeof obj.s3Key !== "string"
    ) {
      continue;
    }
    out.push({
      filename: obj.filename,
      mimeType: obj.mimeType,
      sizeBytes: obj.sizeBytes,
      s3Key: obj.s3Key,
      ...(typeof obj.viewUrl === "string" && obj.viewUrl
        ? { viewUrl: obj.viewUrl }
        : {}),
      ...(typeof obj.downloadUrl === "string" && obj.downloadUrl
        ? { downloadUrl: obj.downloadUrl }
        : {}),
    });
  }
  return out;
}

export function validateChatMessage(
  raw: string,
  hasAttachments = false,
): string | null {
  const trimmed = raw.trim();
  if (!trimmed && !hasAttachments) {
    return "Pesan wajib diisi.";
  }
  if (Array.from(trimmed).length > MAX_CHAT_MESSAGE_CHARS) {
    return "Pesan maksimal 16000 karakter.";
  }
  return null;
}

export function isToolErrorContent(content: string): boolean {
  return (
    (content.startsWith("Tool ") && content.includes(" error: ")) ||
    content.startsWith("Error: ")
  );
}

export function formatToolJSON(raw?: string): string {
  if (!raw) return "";
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return raw;
  }
}

export type SSEFrame =
  | {
      event: "session";
      data: { sessionId: string; title: string; isNew: boolean };
    }
  | { event: "agent_transfer"; data: { from: string; to: string } }
  | {
      event: "tool_start";
      data: {
        agent: string;
        toolCallId: string;
        toolName: string;
        args?: string;
      };
    }
  | {
      event: "tool_end";
      data: {
        agent: string;
        toolCallId: string;
        toolName: string;
        isError: boolean;
        output?: string;
      };
    }
  | { event: "token"; data: { agent: string; delta: string } }
  | { event: "question"; data: QuestionPayload }
  | { event: "navigate"; data: NavigationPayload }
  | {
      event: "done";
      data: { sessionId: string; messageId: string; agent: string };
    }
  | { event: "error"; data: { code: string; message: string } };

export interface SSEParser {
  push(chunk: string): SSEFrame[];
  flush(): SSEFrame[];
}

export function createSSEParser(): SSEParser {
  let buffer = "";
  let currentEvent = "";
  let dataLines: string[] = [];

  function dispatchFrame(out: SSEFrame[]) {
    if (!currentEvent && dataLines.length === 0) return;
    const rawData = dataLines.join("\n");
    const ev = currentEvent;
    currentEvent = "";
    dataLines = [];
    if (!ev || !rawData) return;
    try {
      const parsed: unknown = JSON.parse(rawData);
      if (parsed && typeof parsed === "object") {
        out.push({ event: ev, data: parsed } as SSEFrame);
      }
    } catch {
      // ignore malformed JSON frames
    }
  }

  function processLine(line: string, out: SSEFrame[]) {
    if (line === "") {
      dispatchFrame(out);
      return;
    }
    if (line.startsWith(":")) {
      return;
    }
    if (line.startsWith("event:")) {
      currentEvent = line.slice(6).trim();
      return;
    }
    if (line.startsWith("data:")) {
      const rest = line.slice(5);
      dataLines.push(rest.startsWith(" ") ? rest.slice(1) : rest);
    }
  }

  return {
    push(chunk: string): SSEFrame[] {
      const out: SSEFrame[] = [];
      buffer += chunk;
      let idx = buffer.indexOf("\n");
      while (idx !== -1) {
        const line = buffer.slice(0, idx).replace(/\r$/, "");
        buffer = buffer.slice(idx + 1);
        processLine(line, out);
        idx = buffer.indexOf("\n");
      }
      return out;
    },
    flush(): SSEFrame[] {
      const out: SSEFrame[] = [];
      if (buffer.length > 0) {
        processLine(buffer.replace(/\r$/, ""), out);
        buffer = "";
      }
      dispatchFrame(out);
      return out;
    },
  };
}

export interface TimelineMessageEntry {
  kind: "message";
  msg: MessageResponse;
  isLastUserMessage: boolean;
  questionMeta: QuestionPayload | null;
}

export interface TimelineSubAgentGroup {
  kind: "subagent_group";
  id: string;
  agent: string;
  fromAgent: string;
  messages: MessageResponse[];
  toolCount: number;
  messageCount: number;
  hasError: boolean;
  questionMeta: QuestionPayload | null;
}

export type TimelineEntry = TimelineMessageEntry | TimelineSubAgentGroup;

/**
 * Groups consecutive sub-agent messages and tool steps into collapsible blocks
 * while keeping user turns and Gabriel's responses as top-level timeline rows.
 */
export function buildTimelineEntries(
  messages: MessageResponse[],
  options: { streaming: boolean; liveQuestion?: QuestionPayload | null },
): TimelineEntry[] {
  let lastUserIdx = -1;
  for (let i = messages.length - 1; i >= 0; i--) {
    if (messages[i]?.role === "user") {
      lastUserIdx = i;
      break;
    }
  }

  const entries: TimelineEntry[] = [];
  let prevAssistantAgent = "gabriel";
  // Keyed by lowercase agent name so parallel sub-agent calls in one turn merge instead of ping-ponging.
  const activeGroups = new Map<string, TimelineSubAgentGroup>();

  function flushGroups() {
    for (const group of activeGroups.values()) {
      entries.push(group);
    }
    activeGroups.clear();
  }

  for (let idx = 0; idx < messages.length; idx++) {
    const msg = messages[idx];
    if (!msg) continue;
    const isLastMessage = idx === messages.length - 1;

    if (msg.role === "user") {
      flushGroups();
      prevAssistantAgent = "gabriel";
      entries.push({
        kind: "message",
        msg,
        isLastUserMessage: idx === lastUserIdx,
        questionMeta: null,
      });
      continue;
    }

    if (msg.role === "tool") {
      const toolAgent = isSubAgentName(msg.agentName)
        ? msg.agentName
        : isSubAgentName(msg.toolName)
          ? (msg.toolName as string)
          : msg.agentName || prevAssistantAgent || "gabriel";
      const toolAgentKey = toolAgent.toLowerCase();
      const isError = isToolErrorContent(msg.content);

      if (toolAgentKey !== "gabriel") {
        const existing = activeGroups.get(toolAgentKey);
        if (existing) {
          existing.messages.push(msg);
          existing.toolCount += 1;
          if (isError) existing.hasError = true;
        } else {
          activeGroups.set(toolAgentKey, {
            kind: "subagent_group",
            id: msg.id,
            agent: toolAgent,
            fromAgent: prevAssistantAgent,
            messages: [msg],
            toolCount: 1,
            messageCount: 0,
            hasError: isError,
            questionMeta: null,
          });
        }
      } else {
        flushGroups();
        entries.push({
          kind: "message",
          msg,
          isLastUserMessage: false,
          questionMeta: null,
        });
      }
      continue;
    }

    const agent = msg.agentName || "gabriel";
    const agentKey = agent.toLowerCase();
    const questionMeta =
      isLastMessage && !options.streaming
        ? (extractQuestionMeta(msg.meta) ?? options.liveQuestion ?? null)
        : null;
    const toolCalls = msg.toolCalls ?? [];
    const hasVisibleContent = Boolean(
      msg.content || extractNavigationMeta(msg.meta) || questionMeta,
    );

    if (agentKey !== "gabriel") {
      const existing = activeGroups.get(agentKey);
      if (existing) {
        existing.messages.push(msg);
        existing.toolCount += toolCalls.length;
        if (hasVisibleContent) existing.messageCount += 1;
        if (questionMeta) existing.questionMeta = questionMeta;
      } else {
        activeGroups.set(agentKey, {
          kind: "subagent_group",
          id: msg.id,
          agent,
          fromAgent: prevAssistantAgent,
          messages: [msg],
          toolCount: toolCalls.length,
          messageCount: hasVisibleContent ? 1 : 0,
          hasError: false,
          questionMeta,
        });
      }
    } else {
      const regularToolCalls = toolCalls.filter(
        (tc) => !isSubAgentName(tc.name),
      );
      const subAgentToolCalls = toolCalls.filter((tc) =>
        isSubAgentName(tc.name),
      );

      if (hasVisibleContent || regularToolCalls.length > 0) {
        flushGroups();
        entries.push({
          kind: "message",
          msg:
            subAgentToolCalls.length > 0
              ? { ...msg, toolCalls: regularToolCalls }
              : msg,
          isLastUserMessage: false,
          questionMeta,
        });
      }

      for (const tc of subAgentToolCalls) {
        const subKey = tc.name.toLowerCase();
        const syntheticMsg: MessageResponse = {
          ...msg,
          id: `${msg.id}:${tc.id}`,
          agentName: tc.name,
          content: "",
          toolCalls: [tc],
          meta: undefined,
        };
        const existing = activeGroups.get(subKey);
        if (existing) {
          existing.messages.push(syntheticMsg);
          existing.toolCount += 1;
        } else {
          activeGroups.set(subKey, {
            kind: "subagent_group",
            id: syntheticMsg.id,
            agent: tc.name,
            fromAgent: "gabriel",
            messages: [syntheticMsg],
            toolCount: 1,
            messageCount: 0,
            hasError: false,
            questionMeta: null,
          });
        }
      }
    }

    prevAssistantAgent = agent;
  }

  flushGroups();
  return entries;
}

export type GabrielTurnItem =
  | {
      kind: "tool";
      id: string;
      name: string;
      agentName?: string;
      args?: string;
      output?: string;
      isError: boolean;
      createdAt?: string;
    }
  | {
      kind: "message";
      msg: MessageResponse;
      questionMeta: QuestionPayload | null;
    };

export type RenderEntry =
  | {
      kind: "user";
      msg: MessageResponse;
      isLastUserMessage: boolean;
    }
  | {
      kind: "subagent_group";
      group: TimelineSubAgentGroup;
    }
  | {
      kind: "gabriel_turn";
      id: string;
      items: GabrielTurnItem[];
    };

/**
 * Groups consecutive Gabriel assistant/tool rows into a single turn with paired
 * tool calls and outputs so tool pills never render orphaned before Gabriel's header.
 */
export function groupRenderEntries(entries: TimelineEntry[]): RenderEntry[] {
  const out: RenderEntry[] = [];
  let currentTurn: {
    kind: "gabriel_turn";
    id: string;
    items: GabrielTurnItem[];
  } | null = null;

  function flushTurn() {
    if (currentTurn && currentTurn.items.length > 0) {
      out.push(currentTurn);
    }
    currentTurn = null;
  }

  for (const entry of entries) {
    if (entry.kind === "subagent_group") {
      flushTurn();
      out.push({ kind: "subagent_group", group: entry });
      continue;
    }

    if (entry.msg.role === "user") {
      flushTurn();
      out.push({
        kind: "user",
        msg: entry.msg,
        isLastUserMessage: entry.isLastUserMessage,
      });
      continue;
    }

    const msg = entry.msg;
    if (!currentTurn) {
      currentTurn = { kind: "gabriel_turn", id: msg.id, items: [] };
    }

    if (msg.role === "tool") {
      const toolName = msg.toolName || "tool";
      const isError = isToolErrorContent(msg.content);
      const pending = currentTurn.items.find(
        (item): item is Extract<GabrielTurnItem, { kind: "tool" }> =>
          item.kind === "tool" &&
          item.output === undefined &&
          item.name === toolName,
      );
      if (pending) {
        pending.output = msg.content || undefined;
        pending.isError = isError;
      } else {
        currentTurn.items.push({
          kind: "tool",
          id: msg.id,
          name: toolName,
          agentName: msg.agentName,
          output: msg.content || undefined,
          isError,
          createdAt: msg.createdAt,
        });
      }
      continue;
    }

    for (const tc of msg.toolCalls ?? []) {
      currentTurn.items.push({
        kind: "tool",
        id: `${msg.id}:${tc.id}`,
        name: tc.name,
        agentName: msg.agentName,
        args: tc.arguments,
        isError: false,
        createdAt: msg.createdAt,
      });
    }

    if (msg.content || extractNavigationMeta(msg.meta) || entry.questionMeta) {
      currentTurn.items.push({
        kind: "message",
        msg,
        questionMeta: entry.questionMeta,
      });
    }
  }

  flushTurn();
  return out;
}
