import {
  CalendarDays,
  ChevronDown,
  Church,
  MapPin,
  Plus,
  Search,
  Settings2,
  SlidersHorizontal,
  Users,
} from "lucide-react";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useLocation, useSearchParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import {
  InductiveEmptyState,
  InductiveFilterBar,
  InductivePageHeader,
} from "~/shared/ui/iui";
import { resolveLiturgiError } from "../api/errors";
import { useActiveParoki, useLiturgiJadwalList } from "../api/queries";
import type { LiturgiJadwal } from "../api/types";
import {
  canManageLiturgiGlobal,
  DEFAULT_PAROKI_TIMEZONE,
  formatLiturgiRange,
  fromLocalDatetimeInputValue,
  getLiturgiBidangMeta,
  groupPetugasByRole,
  isUserAssignedToSchedule,
  LITURGI_BIDANG,
  type LiturgiRoleSlug,
  petugasStatusMeta,
  scheduleStatusMeta,
} from "../model";
import type { Route } from "./+types/LiturgiJadwalPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("liturgi.title")} · Domus` }];
}

export default function LiturgiJadwalPage() {
  const { t } = useTranslation();
  const locationRouter = useLocation();
  const { data: me } = useMe();
  const { data: activeParoki } = useActiveParoki();
  const [searchParams, setSearchParams] = useSearchParams();
  const navFeedback = (
    locationRouter.state as {
      feedback?: { tone: "success" | "error"; message: string };
    } | null
  )?.feedback;

  const qParam = searchParams.get("q") ?? "";
  const fromParam = searchParams.get("from") ?? "";
  const toParam = searchParams.get("to") ?? "";
  const assignedToMe = searchParams.get("assignedToMe") === "true";
  const hasDeclined = searchParams.get("hasDeclined") === "true";
  const roleParam = (searchParams.get("role") ?? "") as LiturgiRoleSlug | "";

  const [qInput, setQInput] = useState(qParam);
  useEffect(() => {
    setQInput(qParam);
  }, [qParam]);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      const trimmed = qInput.trim();
      if (trimmed === qParam) return;
      setSearchParams(
        (prev) => {
          const next = new URLSearchParams(prev);
          if (trimmed) next.set("q", trimmed);
          else next.delete("q");
          return next;
        },
        { replace: true },
      );
    }, 250);
    return () => window.clearTimeout(timer);
  }, [qInput, qParam, setSearchParams]);

  const activeParokiId = me?.activeParokiId ?? "";
  const parokiTimezone = activeParoki?.timezone || DEFAULT_PAROKI_TIMEZONE;
  const canManage = canManageLiturgiGlobal(me?.roles);

  const fromIso = fromParam
    ? fromLocalDatetimeInputValue(`${fromParam}T00:00:00`, parokiTimezone)
    : undefined;
  const toIso = toParam
    ? fromLocalDatetimeInputValue(`${toParam}T23:59:59`, parokiTimezone)
    : undefined;

  const hasFilter =
    Boolean(fromIso) ||
    Boolean(toIso) ||
    assignedToMe ||
    hasDeclined ||
    Boolean(roleParam);
  const advancedFilterCount =
    (fromParam ? 1 : 0) + (toParam ? 1 : 0) + (roleParam ? 1 : 0);
  const [advancedFiltersOpen, setAdvancedFiltersOpen] = useState(
    advancedFilterCount > 0,
  );

  const schedulesQuery = useLiturgiJadwalList(
    {
      q: qParam || undefined,
      filter: hasFilter
        ? {
            from: fromIso,
            to: toIso,
            assignedToMe: assignedToMe || undefined,
            hasDeclined: hasDeclined || undefined,
            role: roleParam || undefined,
          }
        : undefined,
    },
    Boolean(activeParokiId),
  );

  const schedules: LiturgiJadwal[] =
    schedulesQuery.data?.pages.flatMap((p) => p.data ?? []) ?? [];

  function updateParam(key: string, value?: string) {
    setSearchParams(
      (prev) => {
        const next = new URLSearchParams(prev);
        if (value) next.set(key, value);
        else next.delete(key);
        return next;
      },
      { replace: true },
    );
  }

  function resetFilters() {
    setQInput("");
    setSearchParams(new URLSearchParams(), { replace: true });
  }

  if (me && !activeParokiId) {
    return (
      <div className="mx-auto max-w-5xl px-4 py-8">
        <InductiveEmptyState
          icon={Church}
          title={t("liturgi.noParishTitle")}
          description={t("liturgi.noParishDescription")}
        />
      </div>
    );
  }

  return (
    <div className="mx-auto flex w-full max-w-7xl flex-col gap-6 px-4 py-8 sm:px-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("liturgi.breadcrumbHome"), to: "/" },
          { label: t("liturgi.breadcrumbLiturgi") },
        ]}
        title={t("liturgi.title")}
        subtitle={t("liturgi.subtitle")}
        action={
          <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row">
            <Link
              to="/liturgi/bidang"
              className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
            >
              {t("liturgi.ministriesCta")}
            </Link>
            {canManage && (
              <Link
                to="/event/new?jenis=misa"
                className={`${buttonClass("primary")} h-11 w-full sm:w-auto`}
              >
                <Plus aria-hidden className="size-4" />
                {t("liturgi.createScheduleCta").replace(/^\+\s*/, "")}
              </Link>
            )}
          </div>
        }
      />

      <InductiveFilterBar className="flex-col items-stretch gap-3">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
          <div className="relative flex-1">
            <Search
              aria-hidden
              className="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-muted"
            />
            <input
              type="search"
              value={qInput}
              onChange={(e) => setQInput(e.target.value)}
              placeholder={t("liturgi.searchPlaceholder")}
              aria-label={t("liturgi.searchPlaceholder")}
              className="h-11 w-full rounded-lg border border-line bg-canvas pr-3.5 pl-10 text-base text-fg placeholder:text-muted sm:text-sm"
            />
          </div>

          <Button
            type="button"
            variant={advancedFiltersOpen ? "primary" : "outline"}
            aria-expanded={advancedFiltersOpen}
            onClick={() => setAdvancedFiltersOpen((prev) => !prev)}
            className="h-11 w-full shrink-0 sm:w-auto"
          >
            <SlidersHorizontal aria-hidden className="size-4" />
            {t("liturgi.filterAdvancedToggle")}
            {advancedFilterCount > 0 && (
              <Badge tone="neutral">
                {t("liturgi.filterCountActive", { count: advancedFilterCount })}
              </Badge>
            )}
            <ChevronDown
              aria-hidden
              className={`size-4 transition-transform ${
                advancedFiltersOpen ? "rotate-180" : ""
              }`}
            />
          </Button>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            aria-pressed={!hasFilter && !qParam}
            onClick={resetFilters}
            className={`min-h-11 rounded-full px-4 text-xs font-semibold transition-colors ${
              !hasFilter && !qParam
                ? "bg-primary text-on-primary"
                : "border border-line bg-surface text-muted hover:text-fg"
            }`}
          >
            {t("liturgi.filterAll")}
          </button>

          <button
            type="button"
            aria-pressed={assignedToMe}
            onClick={() =>
              updateParam("assignedToMe", assignedToMe ? undefined : "true")
            }
            className={`min-h-11 rounded-full px-4 text-xs font-semibold transition-colors ${
              assignedToMe
                ? "bg-primary text-on-primary"
                : "border border-line bg-surface text-muted hover:text-fg"
            }`}
          >
            {t("liturgi.filterAssignedToMe")}
          </button>

          <button
            type="button"
            aria-pressed={hasDeclined}
            onClick={() =>
              updateParam("hasDeclined", hasDeclined ? undefined : "true")
            }
            className={`min-h-11 rounded-full px-4 text-xs font-semibold transition-colors ${
              hasDeclined
                ? "bg-danger text-on-danger"
                : "border border-line bg-surface text-muted hover:text-fg"
            }`}
          >
            {t("liturgi.filterHasDeclined")}
          </button>
        </div>

        {advancedFiltersOpen && (
          <div className="space-y-3 border-t border-line pt-3">
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <label className="flex flex-col gap-1 text-xs font-medium text-muted">
                {t("liturgi.filterFromLabel")}
                <input
                  type="date"
                  value={fromParam}
                  onChange={(e) => updateParam("from", e.target.value)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
                />
              </label>

              <label className="flex flex-col gap-1 text-xs font-medium text-muted">
                {t("liturgi.filterToLabel")}
                <input
                  type="date"
                  value={toParam}
                  onChange={(e) => updateParam("to", e.target.value)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
                />
              </label>
            </div>

            <div className="flex flex-wrap items-center gap-2">
              {LITURGI_BIDANG.map((m) => {
                const active = roleParam === m.slug;
                return (
                  <button
                    key={m.slug}
                    type="button"
                    aria-pressed={active}
                    onClick={() =>
                      updateParam("role", active ? undefined : m.slug)
                    }
                    className={`min-h-11 rounded-full px-4 text-xs font-semibold transition-colors ${
                      active
                        ? "bg-primary text-on-primary"
                        : "border border-line bg-surface text-muted hover:text-fg"
                    }`}
                  >
                    {m.label}
                  </button>
                );
              })}
            </div>
          </div>
        )}
      </InductiveFilterBar>

      {navFeedback?.message && (
        <Card
          role={navFeedback.tone === "error" ? "alert" : "status"}
          className={`px-4 py-3 text-sm ${
            navFeedback.tone === "error"
              ? "border-danger/30 bg-danger-bg text-danger-fg"
              : "border-primary/30 bg-primary/10 text-fg"
          }`}
        >
          {navFeedback.message}
        </Card>
      )}

      {schedulesQuery.isLoading ? (
        <Card role="status" className="p-6 text-sm text-muted">
          {t("auth.loading")}
        </Card>
      ) : schedulesQuery.isError ? (
        <Card
          role="alert"
          className="flex flex-col items-start gap-3 border-danger/30 bg-danger-bg p-5 text-sm text-danger-fg sm:flex-row sm:items-center sm:justify-between"
        >
          <div>
            <p className="font-semibold">{t("liturgi.loadErrorTitle")}</p>
            <p className="mt-0.5">
              {resolveLiturgiError(schedulesQuery.error)}
            </p>
          </div>
          <Button
            variant="outline"
            onClick={() => schedulesQuery.refetch()}
            className="h-11 shrink-0 bg-surface text-fg"
          >
            {t("liturgi.retryCta")}
          </Button>
        </Card>
      ) : schedules.length === 0 ? (
        <InductiveEmptyState
          icon={Church}
          title={t("liturgi.emptyTitle")}
          description={t("liturgi.emptyDescription")}
          action={
            hasFilter || qParam ? (
              <Button variant="outline" onClick={resetFilters}>
                {t("liturgi.filterReset")}
              </Button>
            ) : canManage ? (
              <Link
                to="/event/new?jenis=misa"
                className={`${buttonClass("primary")} h-11 w-full sm:w-auto`}
              >
                <Plus aria-hidden className="size-4" />
                {t("liturgi.createScheduleCta").replace(/^\+\s*/, "")}
              </Link>
            ) : undefined
          }
        />
      ) : (
        <>
          {/* Mobile & Tablet Card Stack (< xl) */}
          <div className="space-y-3 xl:hidden">
            {schedules.map((s) => {
              const grouped = groupPetugasByRole(s.petugas);
              const myDuty = isUserAssignedToSchedule(s.petugas, me?.id);
              const mySlots = (s.petugas ?? []).filter(
                (p) => p.userId && p.userId === me?.id,
              );
              const filledMinistries = LITURGI_BIDANG.filter(
                (m) => grouped[m.slug].length > 0,
              ).length;
              const hasDeclinedSlot = (s.petugas ?? []).some(
                (p) => p.status === "declined",
              );
              const isCancelled = s.status === "cancelled";
              const canManageRow = (s.manageableRoles?.length ?? 0) > 0;
              return (
                <div
                  key={s.id}
                  className="rounded-xl border border-line bg-surface p-4 text-fg transition-colors hover:border-primary/50"
                >
                  <Link
                    to={`/event/${s.id}?tab=petugas`}
                    className="block text-fg no-underline"
                  >
                    <div className="flex flex-wrap items-start justify-between gap-2">
                      <div className="min-w-0 flex-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <h2 className="text-base font-bold text-fg">
                            {s.title}
                          </h2>
                          {isCancelled && (
                            <Badge tone="danger">
                              {scheduleStatusMeta(s.status).label}
                            </Badge>
                          )}
                        </div>
                        <p className="mt-1 flex items-center gap-1.5 text-xs text-muted">
                          <CalendarDays
                            aria-hidden
                            className="size-3.5 shrink-0"
                          />
                          {formatLiturgiRange(
                            s.startAt,
                            s.endAt,
                            parokiTimezone,
                          )}
                        </p>
                        {s.location && (
                          <p className="mt-0.5 flex items-center gap-1.5 text-xs text-muted">
                            <MapPin aria-hidden className="size-3.5 shrink-0" />
                            {s.location}
                          </p>
                        )}
                      </div>
                      <div className="flex flex-wrap items-center gap-1.5">
                        {myDuty &&
                          (mySlots.length > 0 ? (
                            mySlots.map((slot) => {
                              const st = petugasStatusMeta(slot.status);
                              const roleLabel =
                                slot.slotLabel ||
                                getLiturgiBidangMeta(slot.role)?.shortLabel ||
                                slot.role;
                              return (
                                <Badge key={slot.id} tone={st.tone}>
                                  {roleLabel} · {st.label}
                                </Badge>
                              );
                            })
                          ) : (
                            <Badge tone="success">
                              {t("liturgi.yourDutyBadge")}
                            </Badge>
                          ))}
                        {s.rsvpEnabled && s.rsvpSummary && (
                          <Badge tone="neutral">
                            <Users aria-hidden className="mr-1 inline size-3" />
                            {s.rsvpSummary.going ?? 0}
                          </Badge>
                        )}
                      </div>
                    </div>

                    <div className="mt-3 flex flex-wrap items-center justify-between gap-2 border-t border-line pt-2.5 text-xs">
                      <span className="text-muted">
                        {t("liturgi.mobileReadinessSummary", {
                          filled: filledMinistries,
                          total: LITURGI_BIDANG.length,
                        })}
                      </span>
                      {hasDeclinedSlot && (
                        <Badge tone="danger">
                          {t("liturgi.mobileDeclinedAlert")}
                        </Badge>
                      )}
                    </div>
                  </Link>
                  {canManageRow && (
                    <div className="mt-3 border-t border-line/70 pt-3">
                      <Link
                        to={`/liturgi/${s.id}/petugas`}
                        className={`${buttonClass("outline", "sm")} w-full`}
                      >
                        <Settings2 aria-hidden className="size-4" />
                        {t("liturgi.petugasManageCta")}
                      </Link>
                    </div>
                  )}
                </div>
              );
            })}
          </div>

          {/* Desktop 7-Column Matrix (xl+) */}
          <div className="hidden overflow-x-auto rounded-xl border border-line bg-surface xl:block">
            <table className="w-full border-collapse text-left text-sm">
              <thead>
                <tr className="border-b border-line bg-surface-2/60 text-xs font-semibold text-muted">
                  <th className="sticky left-0 z-10 min-w-56 border-r border-line bg-surface-2 px-4 py-3">
                    {t("liturgi.matrixScheduleCol")}
                  </th>
                  {LITURGI_BIDANG.map((m) => (
                    <th key={m.slug} className="min-w-40 px-3 py-3">
                      {m.label}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody className="divide-y divide-line">
                {schedules.map((s) => {
                  const grouped = groupPetugasByRole(s.petugas);
                  const myDuty = isUserAssignedToSchedule(s.petugas, me?.id);
                  const manageable = new Set(s.manageableRoles ?? []);
                  return (
                    <tr key={s.id} className="align-top hover:bg-surface-2/25">
                      <td className="sticky left-0 z-10 border-r border-line bg-surface px-4 py-3">
                        <Link
                          to={`/event/${s.id}?tab=petugas`}
                          className="font-semibold text-fg no-underline hover:text-primary"
                        >
                          {s.title}
                        </Link>
                        <p className="mt-1 text-xs text-muted">
                          {formatLiturgiRange(
                            s.startAt,
                            s.endAt,
                            parokiTimezone,
                          )}
                        </p>
                        {s.location && (
                          <p className="mt-0.5 text-xs text-muted">
                            {s.location}
                          </p>
                        )}
                        <div className="mt-2 flex flex-wrap gap-1">
                          {s.status === "cancelled" && (
                            <Badge tone="danger">
                              {scheduleStatusMeta(s.status).label}
                            </Badge>
                          )}
                          {myDuty && (
                            <Badge tone="success">
                              {t("liturgi.yourDutyBadge")}
                            </Badge>
                          )}
                          {s.rsvpEnabled && s.rsvpSummary && (
                            <Badge tone="neutral">
                              {t("liturgi.matrixRsvpGoing", {
                                count: s.rsvpSummary.going ?? 0,
                              })}
                            </Badge>
                          )}
                        </div>
                        {manageable.size > 0 && (
                          <div className="mt-2.5">
                            <Link
                              to={`/liturgi/${s.id}/petugas`}
                              className={`${buttonClass("outline", "sm")} w-fit`}
                            >
                              <Settings2 aria-hidden className="size-3.5" />
                              {t("liturgi.petugasManageCta")}
                            </Link>
                          </div>
                        )}
                      </td>

                      {LITURGI_BIDANG.map((m) => {
                        const slots = grouped[m.slug];
                        const canManageRole = manageable.has(m.slug);
                        return (
                          <td key={m.slug} className="px-3 py-3">
                            {slots.length === 0 ? (
                              canManageRole ? (
                                <Link
                                  to={`/liturgi/${s.id}/petugas/new?role=${m.slug}`}
                                  className="inline-flex min-h-9 items-center gap-1 rounded-lg border border-dashed border-line px-2.5 py-1 text-xs font-medium text-muted no-underline transition-colors hover:border-primary/50 hover:text-primary"
                                >
                                  <Plus aria-hidden className="size-3.5" />
                                  {t("liturgi.petugasAddShort")}
                                </Link>
                              ) : (
                                <span className="text-xs text-muted">—</span>
                              )
                            ) : (
                              <div className="flex flex-col gap-1.5">
                                {slots.map((slot) => {
                                  const st = petugasStatusMeta(slot.status);
                                  return (
                                    <Link
                                      key={slot.id}
                                      to={`/event/${s.id}?tab=petugas`}
                                      className="block rounded-lg border border-line bg-canvas p-2 text-xs no-underline transition-colors hover:border-primary/40"
                                    >
                                      {slot.slotLabel && (
                                        <span className="block text-xs font-medium text-muted">
                                          {slot.slotLabel}
                                        </span>
                                      )}
                                      <span className="block font-semibold text-fg">
                                        {slot.name || "—"}
                                      </span>
                                      <div className="mt-1 flex flex-wrap items-center gap-1">
                                        <Badge tone={st.tone}>{st.label}</Badge>
                                        {slot.substituteName && (
                                          <Badge tone="warning">
                                            Pengganti: {slot.substituteName}
                                          </Badge>
                                        )}
                                      </div>
                                    </Link>
                                  );
                                })}
                              </div>
                            )}
                          </td>
                        );
                      })}
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>

          {schedulesQuery.hasNextPage && (
            <div className="flex justify-center">
              <Button
                variant="outline"
                disabled={schedulesQuery.isFetchingNextPage}
                onClick={() => schedulesQuery.fetchNextPage()}
              >
                {t("liturgi.loadMore")}
              </Button>
            </div>
          )}
        </>
      )}
    </div>
  );
}
