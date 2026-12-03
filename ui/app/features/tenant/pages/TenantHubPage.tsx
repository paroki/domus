import {
  Building2,
  ChevronRight,
  Church,
  Loader2,
  MapPin,
  Network,
  Plus,
  Search,
  Settings,
} from "lucide-react";
import { useState } from "react";
import { Link } from "react-router";
import { useMe } from "~/shared/api/session";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import {
  InductiveEmptyState,
  InductiveFilterBar,
  InductiveHubGrid,
  InductivePageHeader,
  InductiveStepCard,
} from "~/shared/ui/iui";
import { useCurrentTenant, useTenants } from "../api/queries";
import {
  canAccessTenantWorkspace,
  canManageTenantsDirectory,
  getRefEntitySettingsPath,
  TENANT_SCOPE_TYPES,
  TENANT_STATUSES,
  tenantScopeLabel,
  tenantStatusMeta,
} from "../model";

export function meta() {
  return [{ title: "Tenant & Teritorial — Domus" }];
}

export default function TenantHubPage() {
  const { data: me, isLoading: meLoading } = useMe();
  const canAccess = canAccessTenantWorkspace(me?.roles);
  const canManageDirectory = canManageTenantsDirectory(me?.roles);
  const hasActiveContext = Boolean(me?.activeParokiId || me?.activeKeuskupanId);

  const currentQuery = useCurrentTenant(canAccess && hasActiveContext);
  const currentTenant = currentQuery.data;

  const [q, setQ] = useState("");
  const [scopeType, setScopeType] = useState<"" | "keuskupan" | "paroki">("");
  const [status, setStatus] = useState<"" | "active" | "suspended">("");

  const tenantsQuery = useTenants(
    {
      q: q.trim() || undefined,
      filter: {
        scopeType: scopeType || undefined,
        status: status || undefined,
      },
      limit: 20,
    },
    canManageDirectory,
  );
  const tenantRows =
    tenantsQuery.data?.pages.flatMap((page) => page.data ?? []) ?? [];

  if (meLoading) {
    return (
      <div className="mx-auto flex w-full max-w-5xl items-center justify-center p-8 text-sm text-muted">
        <Loader2 aria-hidden className="mr-2 size-4 animate-spin" />
        Memuat ruang kerja tenant…
      </div>
    );
  }

  if (!canAccess) {
    return (
      <div className="mx-auto flex w-full max-w-5xl flex-col gap-6 p-4 sm:p-6">
        <InductivePageHeader
          breadcrumbs={[{ label: "Beranda", to: "/" }, { label: "Tenant" }]}
          title="Tenant & Teritorial"
          subtitle="Kelola workspace keuskupan, paroki, wilayah, dan lingkungan."
        />
        <InductiveEmptyState
          icon={Building2}
          title="Akses Dibatasi"
          description="Halaman ini hanya tersedia bagi Super Admin, Admin Keuskupan, atau Admin Paroki."
          action={
            <Link to="/" className={buttonClass("outline")}>
              Kembali ke Beranda
            </Link>
          }
        />
      </div>
    );
  }

  const isActiveParish =
    currentTenant?.scopeType === "paroki" || Boolean(me?.activeParokiId);

  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-6 p-4 sm:p-6">
      <InductivePageHeader
        breadcrumbs={[{ label: "Beranda", to: "/" }, { label: "Tenant" }]}
        title="Tenant & Teritorial"
        subtitle="Kelola workspace keuskupan/paroki aktif serta struktur wilayah dan lingkungan."
        action={
          canManageDirectory ? (
            <Link to="/tenant/new" className={buttonClass("primary")}>
              <Plus aria-hidden className="size-4" />
              Aktifkan Tenant Baru
            </Link>
          ) : undefined
        }
      />

      {hasActiveContext ? (
        <Card className="flex flex-col gap-4 p-4 sm:p-6">
          <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-start">
            <div className="flex items-start gap-3">
              <span className="flex size-11 shrink-0 items-center justify-center rounded-xl bg-primary/10 text-primary">
                {currentTenant?.scopeType === "keuskupan" ? (
                  <Building2 aria-hidden className="size-5" />
                ) : (
                  <Church aria-hidden className="size-5" />
                )}
              </span>
              <div>
                <div className="flex flex-wrap items-center gap-2">
                  <h2 className="text-base font-semibold text-fg">
                    {currentQuery.isLoading
                      ? "Memuat tenant aktif…"
                      : (currentTenant?.nama ?? "Tenant Aktif")}
                  </h2>
                  {currentTenant?.scopeType ? (
                    <Badge tone="neutral">
                      {tenantScopeLabel(currentTenant.scopeType)}
                    </Badge>
                  ) : null}
                  {currentTenant?.status ? (
                    <Badge tone={tenantStatusMeta(currentTenant.status).tone}>
                      {tenantStatusMeta(currentTenant.status).label}
                    </Badge>
                  ) : null}
                </div>
                <p className="mt-1 text-sm text-muted">
                  {currentTenant?.keuskupanNama
                    ? `${currentTenant.keuskupanNama} · `
                    : ""}
                  Zona waktu: {currentTenant?.timezone ?? "Asia/Makassar"}
                </p>
              </div>
            </div>

            <div className="flex flex-col gap-2 sm:flex-row">
              <Link to="/tenant/profile" className={buttonClass("primary")}>
                <Settings aria-hidden className="size-4" />
                Profil Operasional
              </Link>
              {currentTenant ? (
                <Link
                  to={getRefEntitySettingsPath(currentTenant)}
                  className={buttonClass("outline")}
                >
                  Data Gerejawi
                </Link>
              ) : null}
            </div>
          </div>
        </Card>
      ) : (
        <InductiveEmptyState
          icon={Building2}
          title="Belum Ada Tenant Aktif"
          description="Pilih keuskupan atau paroki melalui pemilih tenant di header untuk mengelola profil operasional dan teritorial."
        />
      )}

      {isActiveParish ? (
        <section aria-label="Teritorial Paroki" className="flex flex-col gap-3">
          <h2 className="text-xs font-semibold tracking-wider text-muted uppercase">
            Teritorial Paroki Aktif
          </h2>
          <InductiveHubGrid>
            <InductiveStepCard
              to="/tenant/wilayah"
              title="Wilayah & Stasi"
              description="Kelola daftar wilayah dan stasi serta koordinatornya di paroki aktif."
              icon={MapPin}
              plate={1}
            />
            <InductiveStepCard
              to="/tenant/lingkungan"
              title="Lingkungan"
              description="Kelola lingkungan per wilayah beserta data ketua dan pelindung."
              icon={Network}
              plate={2}
            />
          </InductiveHubGrid>
        </section>
      ) : null}

      {canManageDirectory ? (
        <section aria-label="Direktori Tenant" className="flex flex-col gap-4">
          <div className="flex items-center justify-between gap-2">
            <h2 className="text-base font-semibold text-fg">
              Direktori Tenant Terdaftar
            </h2>
          </div>

          <InductiveFilterBar>
            <div className="relative min-w-52 flex-1">
              <Search
                aria-hidden
                className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted"
              />
              <input
                type="search"
                value={q}
                onChange={(e) => setQ(e.target.value)}
                placeholder="Cari nama atau kode tenant…"
                aria-label="Cari tenant"
                className="min-h-11 w-full rounded-lg border border-line bg-canvas py-2 pr-3 pl-9 text-base sm:text-sm text-fg placeholder:text-muted focus:border-primary focus:outline-none"
              />
            </div>

            <select
              value={scopeType}
              onChange={(e) =>
                setScopeType(e.target.value as "" | "keuskupan" | "paroki")
              }
              aria-label="Filter cakupan tenant"
              className="min-h-11 rounded-lg border border-line bg-canvas px-3 py-2 text-base sm:text-sm text-fg focus:border-primary focus:outline-none"
            >
              <option value="">Semua Cakupan</option>
              {TENANT_SCOPE_TYPES.map((s) => (
                <option key={s} value={s}>
                  {tenantScopeLabel(s)}
                </option>
              ))}
            </select>

            <select
              value={status}
              onChange={(e) =>
                setStatus(e.target.value as "" | "active" | "suspended")
              }
              aria-label="Filter status tenant"
              className="min-h-11 rounded-lg border border-line bg-canvas px-3 py-2 text-base sm:text-sm text-fg focus:border-primary focus:outline-none"
            >
              <option value="">Semua Status</option>
              {TENANT_STATUSES.map((st) => (
                <option key={st} value={st}>
                  {tenantStatusMeta(st).label}
                </option>
              ))}
            </select>
          </InductiveFilterBar>

          {tenantsQuery.isLoading ? (
            <div className="flex items-center justify-center p-8 text-sm text-muted">
              <Loader2 aria-hidden className="mr-2 size-4 animate-spin" />
              Memuat daftar tenant…
            </div>
          ) : tenantRows.length === 0 ? (
            <InductiveEmptyState
              icon={Building2}
              title="Belum Ada Tenant"
              description="Belum ada workspace tenant yang sesuai filter. Aktifkan keuskupan atau paroki untuk memulai."
              action={
                <Link to="/tenant/new" className={buttonClass("primary")}>
                  <Plus aria-hidden className="size-4" />
                  Aktifkan Tenant Baru
                </Link>
              }
            />
          ) : (
            <div className="flex flex-col gap-2">
              {tenantRows.map((item) => {
                const st = tenantStatusMeta(item.status);
                return (
                  <Link
                    key={item.id}
                    to={`/tenant/${item.id}`}
                    className="flex min-h-14 items-center justify-between gap-3 rounded-xl border border-line bg-surface p-4 text-fg no-underline transition-colors hover:border-primary/40 hover:bg-surface-2/40"
                  >
                    <div className="min-w-0 flex-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="truncate text-sm font-semibold text-fg">
                          {item.nama || item.kode}
                        </span>
                        <Badge tone="neutral">
                          {tenantScopeLabel(item.scopeType)}
                        </Badge>
                        <Badge tone={st.tone}>{st.label}</Badge>
                      </div>
                      <p className="mt-0.5 truncate text-xs text-muted">
                        <span className="font-mono">{item.kode}</span>
                        {item.keuskupanNama ? ` · ${item.keuskupanNama}` : ""}
                        {item.timezone ? ` · ${item.timezone}` : ""}
                      </p>
                    </div>
                    <ChevronRight
                      aria-hidden
                      className="size-4 shrink-0 text-muted"
                    />
                  </Link>
                );
              })}

              {tenantsQuery.hasNextPage ? (
                <Button
                  variant="outline"
                  onClick={() => void tenantsQuery.fetchNextPage()}
                  disabled={tenantsQuery.isFetchingNextPage}
                  className="mt-2 w-full sm:w-auto sm:self-center"
                >
                  {tenantsQuery.isFetchingNextPage ? (
                    <Loader2 aria-hidden className="size-4 animate-spin" />
                  ) : null}
                  Muat Lebih Banyak
                </Button>
              ) : null}
            </div>
          )}
        </section>
      ) : null}
    </div>
  );
}
