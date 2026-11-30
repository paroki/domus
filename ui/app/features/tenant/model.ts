import type { TenantResponse } from "./api/types";

export const ROLE_SUPER_ADMIN = "user:super-admin";
export const ROLE_KEUSKUPAN_ADMIN = "tenant:keuskupan-admin";
export const ROLE_PAROKI_ADMIN = "tenant:paroki-admin";
export const ROLE_PAROKI_ADMIN_LEGACY = "ref:paroki-admin";

export const TENANT_SCOPE_TYPES = ["keuskupan", "paroki"] as const;
export type TenantScopeType = (typeof TENANT_SCOPE_TYPES)[number];

export const TENANT_STATUSES = ["active", "suspended"] as const;
export type TenantStatus = (typeof TENANT_STATUSES)[number];

export const WILAYAH_JENIS = ["wilayah", "stasi"] as const;
export type WilayahJenis = (typeof WILAYAH_JENIS)[number];

export function isSuperAdmin(roles?: readonly string[]): boolean {
  return Boolean(roles?.includes(ROLE_SUPER_ADMIN));
}

export function isKeuskupanAdmin(roles?: readonly string[]): boolean {
  return Boolean(roles?.includes(ROLE_KEUSKUPAN_ADMIN));
}

export function isParokiAdmin(roles?: readonly string[]): boolean {
  return Boolean(
    roles?.includes(ROLE_PAROKI_ADMIN) ||
      roles?.includes(ROLE_PAROKI_ADMIN_LEGACY),
  );
}

export function canAccessTenantWorkspace(roles?: readonly string[]): boolean {
  return isSuperAdmin(roles) || isKeuskupanAdmin(roles) || isParokiAdmin(roles);
}

export function canManageTenantsDirectory(roles?: readonly string[]): boolean {
  return isSuperAdmin(roles) || isKeuskupanAdmin(roles);
}

export function tenantScopeLabel(scopeType?: string): string {
  return scopeType === "keuskupan" ? "Keuskupan" : "Paroki";
}

export function tenantStatusMeta(status?: string): {
  label: string;
  tone: "success" | "warning" | "neutral";
} {
  if (status === "active") {
    return { label: "Aktif", tone: "success" };
  }
  if (status === "suspended") {
    return { label: "Ditangguhkan", tone: "warning" };
  }
  return { label: status ?? "Tidak diketahui", tone: "neutral" };
}

export function wilayahJenisLabel(jenis?: string): string {
  return jenis === "stasi" ? "Stasi" : "Wilayah";
}

export function slugifyCode(value: string): string {
  return value
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 64);
}

export function formatTenantSettingsJson(
  settings?: Record<string, unknown>,
): string {
  if (!settings || Object.keys(settings).length === 0) {
    return "{}";
  }
  return JSON.stringify(settings, null, 2);
}

export function parseTenantSettingsJson(
  raw: string,
): { ok: true; value: Record<string, unknown> } | { ok: false; error: string } {
  const trimmed = raw.trim();
  if (!trimmed) {
    return { ok: true, value: {} };
  }
  try {
    const parsed: unknown = JSON.parse(trimmed);
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) {
      return {
        ok: false,
        error: "Pengaturan JSON harus berupa objek JSON yang valid.",
      };
    }
    return { ok: true, value: parsed as Record<string, unknown> };
  } catch {
    return {
      ok: false,
      error: "Format JSON pengaturan tidak valid.",
    };
  }
}

export function getRefEntitySettingsPath(
  tenant?: Pick<TenantResponse, "scopeType" | "keuskupanId" | "parokiId">,
): string {
  if (!tenant) return "/settings/gerejawi";
  if (tenant.scopeType === "keuskupan") {
    return "/settings/gerejawi/keuskupan";
  }
  if (tenant.scopeType === "paroki") {
    return "/settings/gerejawi/paroki";
  }
  return "/settings/gerejawi";
}
