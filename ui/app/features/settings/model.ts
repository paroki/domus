import {
  BookOpen,
  Bot,
  Building2,
  Church,
  Cpu,
  HardDrive,
  type LucideIcon,
  MapPin,
  MessageCircle,
  Send,
  Sliders,
} from "lucide-react";
import type {
  AgentProviderResponse,
  ProviderModelItem,
  SettingResponse,
} from "./api/types";

export const ROLE_SUPER_ADMIN = "user:super-admin";
export const ROLE_KEUSKUPAN_ADMIN = "tenant:keuskupan-admin";
export const ROLE_PAROKI_ADMIN = "tenant:paroki-admin";
export const ROLE_PAROKI_ADMIN_LEGACY = "ref:paroki-admin";

export interface SettingsHubItem {
  id: "gerejawi" | "sipil" | "paroki" | "lookups" | "system";
  path: string;
  title: string;
  description: string;
  plate: 1 | 2 | 3 | 4 | 5 | 6;
  icon: LucideIcon;
  roles: string[];
}

export const SETTINGS_HUBS: SettingsHubItem[] = [
  {
    id: "gerejawi",
    path: "/settings/gerejawi",
    title: "Struktur Gerejawi",
    description: "Kelola keuskupan, kevikepan, dan tenant paroki.",
    plate: 1,
    icon: Building2,
    roles: [ROLE_SUPER_ADMIN, ROLE_KEUSKUPAN_ADMIN],
  },
  {
    id: "sipil",
    path: "/settings/sipil",
    title: "Wilayah Sipil",
    description: "Data referensi kota/kabupaten, kecamatan, dan kelurahan.",
    plate: 2,
    icon: MapPin,
    roles: [ROLE_SUPER_ADMIN],
  },
  {
    id: "paroki",
    path: "/settings/paroki",
    title: "Administrasi Paroki",
    description: "Profil paroki aktif, wilayah/stasi, dan lingkungan.",
    plate: 3,
    icon: Church,
    roles: [ROLE_PAROKI_ADMIN, ROLE_PAROKI_ADMIN_LEGACY],
  },
  {
    id: "lookups",
    path: "/settings/lookups",
    title: "Kamus Referensi",
    description: "Daftar nilai referensi global maupun khusus paroki.",
    plate: 4,
    icon: BookOpen,
    roles: [
      ROLE_SUPER_ADMIN,
      ROLE_KEUSKUPAN_ADMIN,
      ROLE_PAROKI_ADMIN,
      ROLE_PAROKI_ADMIN_LEGACY,
    ],
  },
  {
    id: "system",
    path: "/settings/system",
    title: "Sistem & Integrasi",
    description: "Konfigurasi Telegram, WhatsApp, penyedia LLM, dan agen AI.",
    plate: 6,
    icon: Sliders,
    roles: [ROLE_SUPER_ADMIN],
  },
];

export function getVisibleSettingsHubs(
  roles: string[] = [],
): SettingsHubItem[] {
  return SETTINGS_HUBS.filter((hub) =>
    hub.roles.some((r) => roles.includes(r)),
  );
}

export interface SettingsLauncherItem {
  id: "telegram" | "whatsapp" | "aiProvider" | "aiAgent" | "s3";
  path: string;
  description: string;
  plate: 1 | 2 | 3 | 4 | 5 | 6;
  icon: LucideIcon;
}

export const SETTINGS_LAUNCHERS: SettingsLauncherItem[] = [
  {
    id: "telegram",
    path: "/settings/system/telegram",
    description: "Konfigurasi token bot dan integrasi kanal Telegram.",
    plate: 1,
    icon: Send,
  },
  {
    id: "whatsapp",
    path: "/settings/system/whatsapp",
    description: "Konfigurasi integrasi GOWA untuk kanal WhatsApp.",
    plate: 2,
    icon: MessageCircle,
  },
  {
    id: "aiProvider",
    path: "/settings/system/ai-provider",
    description: "Kelola penyedia LLM, API key, dan katalog model AI.",
    plate: 3,
    icon: Cpu,
  },
  {
    id: "aiAgent",
    path: "/settings/system/ai-agent",
    description: "Atur routing model dan persona untuk setiap agen AI.",
    plate: 4,
    icon: Bot,
  },
  {
    id: "s3",
    path: "/settings/system/s3",
    description:
      "Konfigurasi penyimpanan objek S3 untuk unggahan media Cantus.",
    plate: 5,
    icon: HardDrive,
  },
];

export const AGENT_MODEL_KEYS = [
  "agent.model.gabriel",
  "agent.model.mikael",
  "agent.model.rafael",
  "agent.model.yosef",
  "agent.model.gregorius",
  "agent.model.sesilia",
  "agent.model.memory_extractor",
  "agent.model.embedding",
] as const;

export const AGENT_PROMPT_KEYS = [
  "agent.prompt.gabriel",
  "agent.prompt.mikael",
  "agent.prompt.rafael",
  "agent.prompt.yosef",
  "agent.prompt.gregorius",
  "agent.prompt.sesilia",
  "agent.prompt.memory_extractor",
] as const;

export const CHANNEL_GROUP_NAMES = {
  telegram: "Telegram Bot",
  whatsapp: "GOWA (WhatsApp)",
  s3: "S3 Storage",
} as const;

export type LLMProviderType = "gemini" | "anthropic" | "openai" | "openrouter";

export interface LLMProviderDef {
  id: LLMProviderType;
  label: string;
  defaultBaseURL: string;
}

export const LLM_PROVIDERS: LLMProviderDef[] = [
  {
    id: "gemini",
    label: "Google AI Studio (Gemini)",
    defaultBaseURL: "https://generativelanguage.googleapis.com",
  },
  {
    id: "anthropic",
    label: "Anthropic Claude",
    defaultBaseURL: "https://api.anthropic.com",
  },
  {
    id: "openai",
    label: "OpenAI",
    defaultBaseURL: "https://api.openai.com/v1",
  },
  {
    id: "openrouter",
    label: "OpenRouter",
    defaultBaseURL: "https://openrouter.ai/api/v1",
  },
];

export function getProviderLabel(provider?: string): string {
  return LLM_PROVIDERS.find((p) => p.id === provider)?.label ?? provider ?? "";
}

export function isSuperAdmin(roles?: string[]): boolean {
  return Boolean(roles?.includes(ROLE_SUPER_ADMIN));
}

export interface SettingGroup {
  name: string;
  items: SettingResponse[];
  configured: boolean;
}

export function groupSettings(items: SettingResponse[]): SettingGroup[] {
  const groups = new Map<string, SettingResponse[]>();
  for (const item of items) {
    const name = item.group || "Umum";
    const list = groups.get(name);
    if (list) {
      list.push(item);
    } else {
      groups.set(name, [item]);
    }
  }
  return Array.from(groups.entries()).map(([name, groupItems]) => ({
    name,
    items: groupItems,
    configured: groupItems.some((item) => Boolean(item.configured)),
  }));
}

export function buildClearValues(
  items: SettingResponse[],
): Record<string, string> {
  const values: Record<string, string> = {};
  for (const item of items) {
    if (item.key) {
      values[item.key] = "";
    }
  }
  return values;
}

export function parseProviderModels(rawJson?: string): ProviderModelItem[] {
  if (!rawJson) return [];
  const trimmed = rawJson.trim();
  if (!trimmed) return [];
  try {
    const parsed: unknown = JSON.parse(trimmed);
    if (!Array.isArray(parsed)) return [];
    return parsed.filter(
      (item): item is ProviderModelItem =>
        Boolean(item) && typeof item === "object" && "id" in item,
    );
  } catch {
    return [];
  }
}

export function filterModelsByCapability(
  models: ProviderModelItem[],
  capability: "chat" | "embedding",
): ProviderModelItem[] {
  return models.filter((model) => {
    const caps = model.capabilities;
    if (!caps || caps.length === 0) {
      return capability === "chat";
    }
    return caps.includes(capability);
  });
}

export function findChannelGroup(
  items: SettingResponse[],
  groupName: string,
): SettingGroup | undefined {
  return groupSettings(items).find((group) => group.name === groupName);
}

export function indexSettingsByKey(
  items?: SettingResponse[],
): Record<string, SettingResponse> {
  const map: Record<string, SettingResponse> = {};
  for (const item of items ?? []) {
    if (item.key) {
      map[item.key] = item;
    }
  }
  return map;
}

export function buildSettingsDraft(
  items?: SettingResponse[],
): Record<string, string> {
  const next: Record<string, string> = {};
  for (const item of items ?? []) {
    if (item.key) {
      next[item.key] = item.value ?? "";
    }
  }
  return next;
}

export interface ProviderModelOption {
  value: string;
  label: string;
  providerId: string;
  modelId: string;
}

export function buildProviderModelOptions(
  providers: AgentProviderResponse[],
  capability: "chat" | "embedding",
): ProviderModelOption[] {
  const options: ProviderModelOption[] = [];
  for (const provider of providers) {
    if (!provider.id) continue;
    const models = filterModelsByCapability(
      (provider.models ?? []) as ProviderModelItem[],
      capability,
    );
    for (const model of models) {
      if (!model.id) continue;
      options.push({
        value: `${provider.id}:${model.id}`,
        label: `${provider.name ?? provider.provider ?? provider.id} — ${model.name || model.id}`,
        providerId: provider.id,
        modelId: model.id,
      });
    }
  }
  return options;
}

export function parseModelSelection(value?: string): {
  providerId: string;
  modelId: string;
} {
  if (!value) return { providerId: "", modelId: "" };
  const idx = value.indexOf(":");
  if (idx === -1) return { providerId: "", modelId: value };
  return {
    providerId: value.slice(0, idx),
    modelId: value.slice(idx + 1),
  };
}

export type { AgentProviderResponse };
