import assert from "node:assert/strict";
import test from "node:test";
import type { MessageResponse } from "./api/types";
import {
  buildTimelineEntries,
  createSSEParser,
  extractNavigationMeta,
  extractQuestionMeta,
  formatAgentLabel,
  formatToolJSON,
  getDockSessionKey,
  groupRenderEntries,
  isSuperAdmin,
  isToolErrorContent,
  safeUrlTransform,
  validateChatMessage,
  validateMemoryContent,
} from "./model";

test("safeUrlTransform allows http/https/mailto and internal paths, blocks dangerous schemes", () => {
  assert.equal(
    safeUrlTransform("https://domus.paroki.org"),
    "https://domus.paroki.org",
  );
  assert.equal(
    safeUrlTransform("http://localhost:3000/a"),
    "http://localhost:3000/a",
  );
  assert.equal(
    safeUrlTransform("mailto:sekretariat@paroki.org"),
    "mailto:sekretariat@paroki.org",
  );
  assert.equal(safeUrlTransform("/org/123"), "/org/123");
  assert.equal(safeUrlTransform("/org/123#invites"), "/org/123#invites");
  assert.equal(safeUrlTransform("//evil.com"), "");
  assert.equal(safeUrlTransform("javascript:alert(1)"), "");
  assert.equal(safeUrlTransform("JAVASCRIPT:alert(1)"), "");
  assert.equal(
    safeUrlTransform("data:text/html,<script>alert(1)</script>"),
    "",
  );
  assert.equal(safeUrlTransform("vbscript:msgbox(1)"), "");
});

test("createSSEParser handles split chunks, keepalive pings, and typed frames", () => {
  const parser = createSSEParser();
  const frames = [
    ...parser.push(": ping\n\nevent: ses"),
    ...parser.push(
      'sion\ndata: {"sessionId":"s1","title":"Halo","isNew":true}\n\n',
    ),
    ...parser.push(
      'event: agent_transfer\ndata: {"from":"gabriel","to":"mikael"}\n\n',
    ),
    ...parser.push(
      'event: tool_start\ndata: {"agent":"mikael","toolCallId":"c1","toolName":"event_list"}\n\n',
    ),
    ...parser.push(
      'event: tool_end\ndata: {"agent":"mikael","toolCallId":"c1","toolName":"event_list","isError":false}\n\n',
    ),
    ...parser.push(
      'event: token\ndata: {"agent":"gabriel","delta":"Halo "}\n\n',
    ),
    ...parser.push(
      'event: question\ndata: {"question":"Pilih jenis acara?","options":[{"label":"Misa","value":"Misa"},{"label":"Rapat","value":"Rapat"}],"multiSelect":false}\n\n',
    ),
    ...parser.push(
      'event: navigate\ndata: {"path":"/org/123","label":"Buka Organisasi","autoRedirect":true}\n\n',
    ),
    ...parser.push(
      'event: done\ndata: {"sessionId":"s1","messageId":"m1","agent":"gabriel"}\n\n',
    ),
    ...parser.flush(),
  ];

  assert.equal(frames.length, 8);
  assert.equal(frames[0]?.event, "session");
  assert.equal(frames[1]?.event, "agent_transfer");
  assert.equal(frames[2]?.event, "tool_start");
  assert.equal(frames[3]?.event, "tool_end");
  assert.equal(frames[4]?.event, "token");
  assert.equal(frames[5]?.event, "question");
  assert.equal(frames[6]?.event, "navigate");
  assert.equal(frames[7]?.event, "done");
});

test("validators and helpers enforce rune limits and roles", () => {
  assert.equal(validateMemoryContent("   ") !== null, true);
  assert.equal(validateMemoryContent("a".repeat(2000)), null);
  assert.equal(validateMemoryContent("a".repeat(2001)) !== null, true);

  assert.equal(validateChatMessage("a".repeat(16000)), null);
  assert.equal(validateChatMessage("a".repeat(16001)) !== null, true);

  assert.equal(formatAgentLabel("gabriel"), "Gabriel");
  assert.equal(formatAgentLabel("mikael"), "Mikael");
  assert.equal(formatAgentLabel("rafael"), "Rafael");
  assert.equal(formatAgentLabel("yosef"), "Yosef");
  assert.equal(formatAgentLabel("gregorius"), "Gregorius");
  assert.equal(formatAgentLabel("sesilia"), "Sesilia");
  assert.equal(formatAgentLabel("unknown"), "Gabriel");
  assert.equal(getDockSessionKey("p-123"), "domus:agent:dockSession:p-123");
  assert.equal(isSuperAdmin(["user:super-admin"]), true);
  assert.equal(isSuperAdmin(["user:user"]), false);

  assert.equal(
    isToolErrorContent(
      "Tool event_list error: Invalid 'from' timestamp; expected RFC3339.",
    ),
    true,
  );
  assert.equal(isToolErrorContent("Error: connection refused"), true);
  assert.equal(isToolErrorContent('{"items":[]}'), false);

  assert.equal(formatToolJSON('{"a":1}'), '{\n  "a": 1\n}');
  assert.equal(formatToolJSON("raw-text"), "raw-text");
  assert.equal(formatToolJSON(""), "");
});

test("extractQuestionMeta and extractNavigationMeta parse and validate payloads", () => {
  assert.equal(extractQuestionMeta(undefined), null);
  assert.equal(extractQuestionMeta({}), null);
  assert.equal(
    extractQuestionMeta({ question: { question: "Pilih?", options: [] } }),
    null,
  );
  assert.deepEqual(
    extractQuestionMeta({
      question: {
        question: "Pilih bidang?",
        options: [
          { label: "Lektor", value: "lektor", description: "Pembaca Sabda" },
          { label: "Mazmur", value: "Mazmur" },
        ],
        multiSelect: true,
      },
    }),
    {
      question: "Pilih bidang?",
      options: [
        { label: "Lektor", value: "lektor", description: "Pembaca Sabda" },
        { label: "Mazmur", value: "Mazmur" },
      ],
      multiSelect: true,
    },
  );

  assert.equal(extractNavigationMeta(undefined), null);
  assert.equal(
    extractNavigationMeta({ navigation: { path: "//evil.com", label: "Go" } }),
    null,
  );
  assert.equal(
    extractNavigationMeta({
      navigation: { path: "javascript:alert(1)", label: "Go" },
    }),
    null,
  );
  assert.deepEqual(
    extractNavigationMeta({
      navigation: {
        path: "/org/123#invites",
        label: "Buka Undangan",
        description: "Kelola undangan anggota",
        autoRedirect: false,
      },
    }),
    {
      path: "/org/123#invites",
      label: "Buka Undangan",
      description: "Kelola undangan anggota",
      autoRedirect: false,
    },
  );
});

function makeMsg(
  overrides: Partial<MessageResponse> & {
    id: string;
    role: MessageResponse["role"];
  },
): MessageResponse {
  return {
    sessionId: "s1",
    parokiId: "p1",
    userId: "u1",
    agentName: "gabriel",
    content: "",
    createdAt: "2026-01-01T00:00:00Z",
    updatedAt: "2026-01-01T00:00:00Z",
    ...overrides,
  };
}

test("buildTimelineEntries groups consecutive sub-agent steps and separates Gabriel", () => {
  const messages: MessageResponse[] = [
    makeMsg({ id: "1", role: "user", content: "Cek jadwal" }),
    makeMsg({
      id: "2",
      role: "assistant",
      agentName: "mikael",
      toolCalls: [{ id: "tc1", name: "event_list" }],
    }),
    makeMsg({
      id: "3",
      role: "tool",
      agentName: "mikael",
      toolName: "event_list",
      content: '{"ok":true}',
    }),
    makeMsg({
      id: "4",
      role: "assistant",
      agentName: "mikael",
      content: "Ditemukan 2 jadwal.",
    }),
    makeMsg({
      id: "5",
      role: "tool",
      agentName: "rafael",
      toolName: "org_list",
      content: "Error: timeout",
    }),
    makeMsg({
      id: "6",
      role: "assistant",
      agentName: "gabriel",
      content: "Ini ringkasan jadwalnya.",
    }),
  ];

  const entries = buildTimelineEntries(messages, { streaming: false });
  assert.equal(entries.length, 4);

  assert.equal(entries[0]?.kind, "message");
  if (entries[0]?.kind === "message") {
    assert.equal(entries[0].isLastUserMessage, true);
  }

  assert.equal(entries[1]?.kind, "subagent_group");
  if (entries[1]?.kind === "subagent_group") {
    assert.equal(entries[1].agent, "mikael");
    assert.equal(entries[1].fromAgent, "gabriel");
    assert.equal(entries[1].messages.length, 3);
    assert.equal(entries[1].toolCount, 2);
    assert.equal(entries[1].messageCount, 1);
    assert.equal(entries[1].hasError, false);
  }

  assert.equal(entries[2]?.kind, "subagent_group");
  if (entries[2]?.kind === "subagent_group") {
    assert.equal(entries[2].agent, "rafael");
    assert.equal(entries[2].fromAgent, "mikael");
    assert.equal(entries[2].hasError, true);
  }

  assert.equal(entries[3]?.kind, "message");
  if (entries[3]?.kind === "message") {
    assert.equal(entries[3].msg.agentName, "gabriel");
  }
});

test("buildTimelineEntries groups Gabriel sub-agent tool call and tool result into subagent_group", () => {
  const messages: MessageResponse[] = [
    makeMsg({ id: "u1", role: "user", content: "Tampilkan daftar organisasi" }),
    makeMsg({
      id: "a1",
      role: "assistant",
      agentName: "gabriel",
      toolCalls: [
        {
          id: "call_raf",
          name: "rafael",
          arguments: '{"request":"Tampilkan daftar organisasi"}',
        },
      ],
    }),
    makeMsg({
      id: "t1",
      role: "tool",
      agentName: "gabriel",
      toolName: "rafael",
      content: "Saat ini belum ada organisasi.",
    }),
    makeMsg({
      id: "a2",
      role: "assistant",
      agentName: "gabriel",
      content: "Belum ada organisasi terdaftar.",
    }),
  ];

  const entries = buildTimelineEntries(messages, { streaming: false });
  assert.equal(entries.length, 3);
  assert.equal(entries[0]?.kind, "message");
  assert.equal(entries[1]?.kind, "subagent_group");
  if (entries[1]?.kind === "subagent_group") {
    assert.equal(entries[1].agent, "rafael");
    assert.equal(entries[1].messages.length, 2);
    assert.equal(entries[1].toolCount, 2);
  }
  assert.equal(entries[2]?.kind, "message");
});

test("groupRenderEntries pairs Gabriel tool calls/results into one turn before reply", () => {
  const messages: MessageResponse[] = [
    makeMsg({ id: "u1", role: "user", content: "jalankan onboarding" }),
    makeMsg({
      id: "a1",
      role: "assistant",
      agentName: "gabriel",
      toolCalls: [
        { id: "tc1", name: "skill", arguments: '{"name":"onboarding"}' },
      ],
    }),
    makeMsg({
      id: "t1",
      role: "tool",
      agentName: "gabriel",
      toolName: "skill",
      content: "loaded",
    }),
    makeMsg({
      id: "a2",
      role: "assistant",
      agentName: "gabriel",
      toolCalls: [
        { id: "tc2", name: "agent_ask_user", arguments: '{"q":"Panggilan?"}' },
      ],
    }),
    makeMsg({
      id: "t2",
      role: "tool",
      agentName: "gabriel",
      toolName: "agent_ask_user",
      content: "Pak Bos",
    }),
    makeMsg({
      id: "a3",
      role: "assistant",
      agentName: "gabriel",
      content: "Selamat datang di Domus!",
    }),
  ];

  const grouped = groupRenderEntries(
    buildTimelineEntries(messages, { streaming: false }),
  );
  assert.equal(grouped.length, 2);
  assert.equal(grouped[0]?.kind, "user");
  assert.equal(grouped[1]?.kind, "gabriel_turn");
  if (grouped[1]?.kind === "gabriel_turn") {
    assert.equal(grouped[1].items.length, 3);
    assert.equal(grouped[1].items[0]?.kind, "tool");
    assert.equal(grouped[1].items[1]?.kind, "tool");
    assert.equal(grouped[1].items[2]?.kind, "message");
    if (grouped[1].items[0]?.kind === "tool") {
      assert.equal(grouped[1].items[0].name, "skill");
      assert.equal(grouped[1].items[0].args, '{"name":"onboarding"}');
      assert.equal(grouped[1].items[0].output, "loaded");
    }
  }
});

test("buildTimelineEntries merges interleaved parallel sub-agent calls into one group per agent", () => {
  const messages: MessageResponse[] = [
    makeMsg({ id: "u1", role: "user", content: "create event" }),
    makeMsg({
      id: "a1",
      role: "assistant",
      agentName: "gabriel",
      toolCalls: [
        { id: "c_raf", name: "rafael", arguments: '{"request":"Cari org"}' },
        { id: "c_mik", name: "mikael", arguments: '{"request":"Cek event"}' },
      ],
    }),
    makeMsg({
      id: "a2",
      role: "assistant",
      agentName: "rafael",
      toolCalls: [{ id: "tc_org", name: "org_list" }],
    }),
    makeMsg({
      id: "a3",
      role: "assistant",
      agentName: "mikael",
      toolCalls: [{ id: "tc_evt", name: "event_list" }],
    }),
    makeMsg({
      id: "t1",
      role: "tool",
      agentName: "rafael",
      toolName: "org_list",
      content: '{"organizations":[]}',
    }),
    makeMsg({
      id: "t2",
      role: "tool",
      agentName: "mikael",
      toolName: "event_list",
      content: '{"events":[]}',
    }),
    makeMsg({
      id: "t3",
      role: "tool",
      agentName: "gabriel",
      toolName: "rafael",
      content: "Org ditemukan.",
    }),
    makeMsg({
      id: "t4",
      role: "tool",
      agentName: "gabriel",
      toolName: "mikael",
      content: "Belum ada event.",
    }),
    makeMsg({
      id: "a4",
      role: "assistant",
      agentName: "gabriel",
      content: "Kapan tanggal mulainya?",
    }),
  ];

  const entries = buildTimelineEntries(messages, { streaming: false });
  assert.equal(entries.length, 4);
  assert.equal(entries[0]?.kind, "message");
  assert.equal(entries[1]?.kind, "subagent_group");
  assert.equal(entries[2]?.kind, "subagent_group");
  assert.equal(entries[3]?.kind, "message");

  if (entries[1]?.kind === "subagent_group") {
    assert.equal(entries[1].agent, "rafael");
    assert.equal(entries[1].fromAgent, "gabriel");
    assert.equal(entries[1].toolCount, 4);
  }
  if (entries[2]?.kind === "subagent_group") {
    assert.equal(entries[2].agent, "mikael");
    assert.equal(entries[2].fromAgent, "gabriel");
    assert.equal(entries[2].toolCount, 4);
  }
});
