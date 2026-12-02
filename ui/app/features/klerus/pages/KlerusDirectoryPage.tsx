import { Plus, Search, UserCheck } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { useMe } from "~/shared/api/session";
import { Badge } from "~/shared/ui/Badge";
import { buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import {
  InductiveEmptyState,
  InductiveFilterBar,
  InductivePageHeader,
} from "~/shared/ui/iui";
import { resolveKlerusErrorMessage } from "../api/errors";
import { useKlerusSearch, useKongregasiLookups } from "../api/queries";
import {
  ALL_KLERUS_JABATAN_OPTIONS,
  activePenugasanList,
  canManageKlerusProfile,
  jabatanLabel,
  jenisLabel,
  KLERUS_JENIS_OPTIONS,
  KLERUS_STATUS_OPTIONS,
  KLERUS_TAHBISAN_OPTIONS,
  type KlerusJabatan,
  type KlerusJenis,
  type KlerusStatus,
  type KlerusTahbisan,
  statusLabel,
  statusTone,
  tahbisanLabel,
} from "../model";
import type { Route } from "./+types/KlerusDirectoryPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: "Klerus — Domus" }];
}

const inputCls =
  "min-h-11 w-full rounded-lg border border-line bg-canvas px-3 py-2 text-base text-fg focus:border-primary focus:outline-none sm:text-sm";

export default function KlerusDirectoryPage() {
  const { t } = useTranslation();
  const { data: me } = useMe();
  const activeParokiId = me?.activeParokiId || undefined;
  const canManage = canManageKlerusProfile(me?.roles);

  const [scope, setScope] = useState<"paroki" | "global">(
    activeParokiId ? "paroki" : "global",
  );
  useEffect(() => {
    setScope(activeParokiId ? "paroki" : "global");
  }, [activeParokiId]);

  const [q, setQ] = useState("");
  const [jabatan, setJabatan] = useState<KlerusJabatan | "">("");
  const [tahbisan, setTahbisan] = useState<KlerusTahbisan | "">("");
  const [jenis, setJenis] = useState<KlerusJenis | "">("");
  const [kongregasi, setKongregasi] = useState("");
  const [status, setStatus] = useState<KlerusStatus | "">("");

  const { data: kongregasiOptions = [] } = useKongregasiLookups();

  const searchBody = useMemo(
    () => ({
      q: q.trim() || undefined,
      limit: 20,
      filter: {
        ...(scope === "paroki" && activeParokiId
          ? { parokiId: activeParokiId }
          : {}),
        ...(jabatan ? { jabatan } : {}),
        ...(tahbisan ? { tahbisan } : {}),
        ...(jenis ? { jenis } : {}),
        ...(kongregasi ? { kongregasi } : {}),
        ...(status ? { status } : {}),
      },
    }),
    [q, scope, activeParokiId, jabatan, tahbisan, jenis, kongregasi, status],
  );

  const query = useKlerusSearch(searchBody);
  const items = useMemo(
    () => query.data?.pages.flatMap((p) => p.data ?? []) ?? [],
    [query.data],
  );

  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("header.homeLink"), to: "/" },
          { label: t("apps.klerus.name") },
        ]}
        title={t("klerus.title")}
        subtitle={t("klerus.subtitle")}
        action={
          canManage ? (
            <Link to="/klerus/new" className={buttonClass("primary")}>
              <Plus aria-hidden className="size-4" />
              <span>{t("klerus.addCta")}</span>
            </Link>
          ) : undefined
        }
      />

      {/* Smart Scope Chips */}
      <div
        role="group"
        aria-label="Lingkup direktori klerus"
        className="flex flex-wrap gap-2"
      >
        {activeParokiId ? (
          <button
            type="button"
            onClick={() => setScope("paroki")}
            className={`min-h-10 rounded-full border px-4 py-1.5 text-sm font-medium transition-colors ${
              scope === "paroki"
                ? "border-primary bg-primary text-on-primary"
                : "border-line bg-surface text-fg hover:border-primary/40"
            }`}
          >
            {t("klerus.scopeThisParish")}
          </button>
        ) : null}
        <button
          type="button"
          onClick={() => setScope("global")}
          className={`min-h-10 rounded-full border px-4 py-1.5 text-sm font-medium transition-colors ${
            scope === "global"
              ? "border-primary bg-primary text-on-primary"
              : "border-line bg-surface text-fg hover:border-primary/40"
          }`}
        >
          {t("klerus.scopeGlobal")}
        </button>
      </div>

      {/* Filters */}
      <InductiveFilterBar>
        <div className="min-w-0 flex-1 basis-full sm:basis-60">
          <label
            htmlFor="klerus-search"
            className="mb-1 block text-xs font-medium text-muted"
          >
            Cari
          </label>
          <div className="relative">
            <Search
              aria-hidden
              className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted"
            />
            <input
              id="klerus-search"
              type="search"
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder={t("klerus.searchPlaceholder")}
              className={`${inputCls} pl-9`}
            />
          </div>
        </div>

        <div className="min-w-0 flex-1 basis-[calc(50%-0.375rem)] sm:basis-40">
          <label
            htmlFor="klerus-filter-jabatan"
            className="mb-1 block text-xs font-medium text-muted"
          >
            Jabatan
          </label>
          <select
            id="klerus-filter-jabatan"
            value={jabatan}
            onChange={(e) => setJabatan(e.target.value as KlerusJabatan | "")}
            className={inputCls}
          >
            <option value="">Semua Jabatan</option>
            {ALL_KLERUS_JABATAN_OPTIONS.map((opt) => (
              <option key={opt.value} value={opt.value}>
                {opt.label}
              </option>
            ))}
          </select>
        </div>

        <div className="min-w-0 flex-1 basis-[calc(50%-0.375rem)] sm:basis-36">
          <label
            htmlFor="klerus-filter-tahbisan"
            className="mb-1 block text-xs font-medium text-muted"
          >
            Tahbisan
          </label>
          <select
            id="klerus-filter-tahbisan"
            value={tahbisan}
            onChange={(e) => setTahbisan(e.target.value as KlerusTahbisan | "")}
            className={inputCls}
          >
            <option value="">Semua</option>
            {KLERUS_TAHBISAN_OPTIONS.map((opt) => (
              <option key={opt.value} value={opt.value}>
                {opt.label}
              </option>
            ))}
          </select>
        </div>

        <div className="min-w-0 flex-1 basis-[calc(50%-0.375rem)] sm:basis-36">
          <label
            htmlFor="klerus-filter-jenis"
            className="mb-1 block text-xs font-medium text-muted"
          >
            Jenis
          </label>
          <select
            id="klerus-filter-jenis"
            value={jenis}
            onChange={(e) => setJenis(e.target.value as KlerusJenis | "")}
            className={inputCls}
          >
            <option value="">Semua</option>
            {KLERUS_JENIS_OPTIONS.map((opt) => (
              <option key={opt.value} value={opt.value}>
                {opt.label}
              </option>
            ))}
          </select>
        </div>

        <div className="min-w-0 flex-1 basis-[calc(50%-0.375rem)] sm:basis-40">
          <label
            htmlFor="klerus-filter-kongregasi"
            className="mb-1 block text-xs font-medium text-muted"
          >
            Kongregasi
          </label>
          <select
            id="klerus-filter-kongregasi"
            value={kongregasi}
            onChange={(e) => setKongregasi(e.target.value)}
            className={inputCls}
          >
            <option value="">Semua</option>
            {kongregasiOptions.map((opt) => (
              <option key={opt.id ?? opt.code} value={opt.code ?? ""}>
                {opt.code}
                {opt.label && opt.label !== opt.code ? ` — ${opt.label}` : ""}
              </option>
            ))}
          </select>
        </div>

        <div className="min-w-0 flex-1 basis-[calc(50%-0.375rem)] sm:basis-36">
          <label
            htmlFor="klerus-filter-status"
            className="mb-1 block text-xs font-medium text-muted"
          >
            Status
          </label>
          <select
            id="klerus-filter-status"
            value={status}
            onChange={(e) => setStatus(e.target.value as KlerusStatus | "")}
            className={inputCls}
          >
            <option value="">Semua</option>
            {KLERUS_STATUS_OPTIONS.map((opt) => (
              <option key={opt.value} value={opt.value}>
                {opt.label}
              </option>
            ))}
          </select>
        </div>
      </InductiveFilterBar>

      {query.isError ? (
        <Card className="border-danger/30 bg-danger-bg/40 p-4 text-sm text-danger-fg">
          {resolveKlerusErrorMessage(query.error)}
        </Card>
      ) : null}

      {query.isLoading ? (
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
          {[1, 2, 3, 4].map((n) => (
            <div
              key={n}
              className="h-28 animate-pulse rounded-xl border border-line bg-surface"
            />
          ))}
        </div>
      ) : items.length === 0 ? (
        <InductiveEmptyState
          icon={UserCheck}
          title={t("klerus.emptyTitle")}
          description={t("klerus.emptyDescription")}
          action={
            canManage ? (
              <Link to="/klerus/new" className={buttonClass("primary")}>
                <Plus aria-hidden className="size-4" />
                <span>{t("klerus.addCta")}</span>
              </Link>
            ) : undefined
          }
        />
      ) : (
        <div className="flex flex-col gap-4">
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            {items.map((item) => {
              const activeAssignments = activePenugasanList(item.penugasan);
              return (
                <Link
                  key={item.id}
                  to={`/klerus/${item.id}`}
                  className="group flex flex-col justify-between gap-3 rounded-xl border border-line bg-surface p-4 text-fg no-underline transition-colors hover:border-primary/50 hover:bg-surface-2/30"
                >
                  <div className="flex items-start justify-between gap-3">
                    <div className="min-w-0">
                      <h2 className="truncate text-base font-semibold text-fg group-hover:text-primary">
                        {item.namaTampilan || item.nama}
                      </h2>
                      <p className="mt-0.5 text-xs text-muted">
                        {tahbisanLabel(item.tahbisan)} ·{" "}
                        {jenisLabel(item.jenis)}
                        {item.kongregasi ? ` (${item.kongregasi})` : ""}
                      </p>
                    </div>
                    <Badge tone={statusTone(item.status)}>
                      {statusLabel(item.status)}
                    </Badge>
                  </div>

                  {activeAssignments.length > 0 ? (
                    <div className="flex flex-wrap gap-1.5">
                      {activeAssignments.slice(0, 3).map((p) => (
                        <span
                          key={p.id}
                          className="rounded-md border border-line bg-canvas px-2 py-0.5 text-xs font-medium text-fg"
                        >
                          {jabatanLabel(p.jabatan)}
                        </span>
                      ))}
                    </div>
                  ) : (
                    <p className="text-xs text-muted">
                      Belum ada penugasan aktif
                    </p>
                  )}
                </Link>
              );
            })}
          </div>

          {query.hasNextPage ? (
            <div className="flex justify-center">
              <button
                type="button"
                disabled={query.isFetchingNextPage}
                onClick={() => query.fetchNextPage()}
                className={buttonClass("outline")}
              >
                {query.isFetchingNextPage ? "Memuat…" : "Muat Lebih Banyak"}
              </button>
            </div>
          ) : null}
        </div>
      )}
    </div>
  );
}
