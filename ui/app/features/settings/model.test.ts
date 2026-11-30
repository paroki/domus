import assert from "node:assert/strict";
import test from "node:test";
import {
  AGENT_MODEL_KEYS,
  AGENT_PROMPT_KEYS,
  buildClearValues,
  buildProviderModelOptions,
  buildSettingsDraft,
  CHANNEL_GROUP_NAMES,
  filterModelsByCapability,
  findChannelGroup,
  getVisibleSettingsHubs,
  groupSettings,
  indexSettingsByKey,
  isSuperAdmin,
  parseModelSelection,
  parseProviderModels,
  SETTINGS_HUBS,
  SETTINGS_LAUNCHERS,
} from "./model";

test("isSuperAdmin checks user:super-admin role", () => {
  assert.equal(isSuperAdmin(["user:super-admin"]), true);
  assert.equal(isSuperAdmin(["user:user", "ref:paroki-admin"]), false);
  assert.equal(isSuperAdmin(undefined), false);
});

test("getVisibleSettingsHubs filters 5 IUI hubs by role", () => {
  assert.equal(SETTINGS_HUBS.length, 5);
  assert.deepEqual(
    getVisibleSettingsHubs(["user:super-admin"]).map((h) => h.id),
    ["gerejawi", "sipil", "lookups", "system"],
  );
  assert.deepEqual(
    getVisibleSettingsHubs(["tenant:keuskupan-admin"]).map((h) => h.id),
    ["gerejawi", "lookups"],
  );
  assert.deepEqual(
    getVisibleSettingsHubs(["tenant:paroki-admin"]).map((h) => h.id),
    ["paroki", "lookups"],
  );
  assert.deepEqual(
    getVisibleSettingsHubs(["ref:paroki-admin"]).map((h) => h.id),
    ["paroki", "lookups"],
  );
  assert.deepEqual(getVisibleSettingsHubs(["user:user"]), []);
});

test("groupSettings and findChannelGroup group channel settings", () => {
  const items = [
    {
      key: "user.telegram.bot_token",
      group: "Telegram Bot",
      label: "Bot Token",
      secret: true,
      value: "••••••••",
      configured: true,
    },
    {
      key: "user.gowa.base_url",
      group: "GOWA (WhatsApp)",
      label: "Base URL",
      secret: false,
      value: "",
      configured: false,
    },
  ];

  const groups = groupSettings(items);
  assert.equal(groups.length, 2);
  assert.equal(groups[0]?.name, "Telegram Bot");
  assert.equal(groups[0]?.configured, true);
  assert.equal(groups[1]?.name, "GOWA (WhatsApp)");
  assert.equal(groups[1]?.configured, false);
  assert.equal(
    findChannelGroup(items, CHANNEL_GROUP_NAMES.telegram)?.name,
    "Telegram Bot",
  );
});

test("buildClearValues maps every item key to empty string", () => {
  assert.deepEqual(
    buildClearValues([
      {
        key: "user.telegram.bot_token",
        group: "Telegram Bot",
        label: "Bot Token",
        secret: true,
        value: "••••••••",
        configured: true,
      },
    ]),
    { "user.telegram.bot_token": "" },
  );
});

test("parseProviderModels and filterModelsByCapability handle valid and malformed JSON", () => {
  assert.deepEqual(parseProviderModels(undefined), []);
  assert.deepEqual(parseProviderModels("{invalid"), []);
  assert.deepEqual(parseProviderModels('{"not":"array"}'), []);

  const parsed = parseProviderModels(
    JSON.stringify([
      {
        id: "gemini-2.5-flash",
        name: "Gemini 2.5 Flash",
        capabilities: ["chat"],
      },
      {
        id: "text-embedding-004",
        name: "Embedding 004",
        capabilities: ["embedding"],
      },
      { id: "legacy-chat", name: "Legacy Chat" },
    ]),
  );
  assert.equal(parsed.length, 3);

  const chatModels = filterModelsByCapability(parsed, "chat");
  assert.deepEqual(
    chatModels.map((m) => m.id),
    ["gemini-2.5-flash", "legacy-chat"],
  );

  const embModels = filterModelsByCapability(parsed, "embedding");
  assert.deepEqual(
    embModels.map((m) => m.id),
    ["text-embedding-004"],
  );
});

test("SETTINGS_LAUNCHERS, indexSettingsByKey, and buildSettingsDraft work", () => {
  assert.deepEqual(
    SETTINGS_LAUNCHERS.map((item) => item.id),
    ["telegram", "whatsapp", "aiProvider", "aiAgent", "s3"],
  );
  const descriptions = SETTINGS_LAUNCHERS.map((item) => item.description);
  assert.ok(descriptions.every((d) => d.trim().length > 0));
  assert.equal(new Set(descriptions).size, SETTINGS_LAUNCHERS.length);
  const items = [
    { key: "user.telegram.bot_token", value: "tok", configured: true },
  ];
  assert.equal(
    indexSettingsByKey(items)["user.telegram.bot_token"]?.value,
    "tok",
  );
  assert.deepEqual(buildSettingsDraft(items), {
    "user.telegram.bot_token": "tok",
  });
});

test("buildProviderModelOptions and parseModelSelection work", () => {
  const providers = [
    {
      id: "prov-1",
      name: "Gemini",
      provider: "gemini",
      models: [
        {
          id: "gemini-2.5-flash",
          name: "Gemini 2.5 Flash",
          capabilities: ["chat"],
        },
        {
          id: "gemini-embedding-001",
          name: "Gemini Embedding 001",
          capabilities: ["embedding"],
        },
      ],
    },
  ];
  assert.deepEqual(
    buildProviderModelOptions(providers, "chat").map((o) => o.value),
    ["prov-1:gemini-2.5-flash"],
  );
  assert.deepEqual(
    buildProviderModelOptions(providers, "embedding").map((o) => o.value),
    ["prov-1:gemini-embedding-001"],
  );
  assert.deepEqual(parseModelSelection("prov-1:gemini-2.5-flash"), {
    providerId: "prov-1",
    modelId: "gemini-2.5-flash",
  });
  assert.deepEqual(parseModelSelection(""), { providerId: "", modelId: "" });
});

test("AGENT_MODEL_KEYS and AGENT_PROMPT_KEYS include yosef, gregorius, and sesilia", () => {
  assert.deepEqual(AGENT_MODEL_KEYS, [
    "agent.model.gabriel",
    "agent.model.mikael",
    "agent.model.rafael",
    "agent.model.yosef",
    "agent.model.gregorius",
    "agent.model.sesilia",
    "agent.model.memory_extractor",
    "agent.model.embedding",
  ]);
  assert.deepEqual(AGENT_PROMPT_KEYS, [
    "agent.prompt.gabriel",
    "agent.prompt.mikael",
    "agent.prompt.rafael",
    "agent.prompt.yosef",
    "agent.prompt.gregorius",
    "agent.prompt.sesilia",
    "agent.prompt.memory_extractor",
  ]);
});

test("SETTINGS_LAUNCHERS and CHANNEL_GROUP_NAMES include s3", () => {
  const s3Launcher = SETTINGS_LAUNCHERS.find((l) => l.id === "s3");
  assert.ok(s3Launcher);
  assert.equal(s3Launcher.path, "/settings/system/s3");
  assert.equal(s3Launcher.plate, 5);
  assert.equal(CHANNEL_GROUP_NAMES.s3, "S3 Storage");
});
