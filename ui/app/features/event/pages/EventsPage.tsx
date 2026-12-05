import {
  CalendarDays,
  Check,
  Loader2,
  MapPin,
  Plus,
  RotateCcw,
  Search,
  SlidersHorizontal,
} from "lucide-react";
import { useEffect, useId, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useSearchParams } from "react-router";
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
import { useClearEventRSVP, useUpsertEventRSVP } from "../api/actions";
import { resolveEventError } from "../api/errors";
import {
  useActiveParoki,
  useEventOrgs,
  useEvents,
  useEventTypeLookups,
} from "../api/queries";
import {
  computeEventLifecycle,
  DEFAULT_PAROKI_TIMEZONE,
  type EventScope,
  type EventStatus,
  eventTypeLabel,
  formatEventRange,
  formatRecurrenceBadge,
  lifecycleMeta,
  mergeEventTypeOptions,
  type RSVPStatus,
  scopeMeta,
} from "../model";
import type { Route } from "./+types/EventsPage";

const PAROKI_OPTION = "__PAROKI__";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("event.title")} · Domus` }];
}

export default function EventsPage() {
  const { t } = useTranslation();
  const { data: me } = useMe();
  const hasParish = Boolean(me?.activeParokiId);
  const [searchParams, setSearchParams] = useSearchParams();
  const [filtersOpen, setFiltersOpen] = useState(false);
  const [rsvpNotice, setRsvpNotice] = useState<Record<string, string>>({});
  const [actionError, setActionError] = useState<{
    eventId: string;
    message: string;
  } | null>(null);
  const noticeTimersRef = useRef<Record<string, number>>({});

  useEffect(() => {
    const timers = noticeTimersRef.current;
    return () => {
      for (const id of Object.values(timers)) {
        window.clearTimeout(id);
      }
    };
  }, []);

  function scheduleClearRsvpNotice(eventId: string) {
    if (noticeTimersRef.current[eventId]) {
      window.clearTimeout(noticeTimersRef.current[eventId]);
    }
    noticeTimersRef.current[eventId] = window.setTimeout(() => {
      setRsvpNotice((prev) => {
        if (!(eventId in prev)) return prev;
        const { [eventId]: _, ...rest } = prev;
        return rest;
      });
    }, 4000);
  }

  const orgSelectId = useId();
  const jenisSelectId = useId();
  const scopeSelectId = useId();
  const statusSelectId = useId();

  const myOrgsOnly = searchParams.get("scope") === "mine";
  const orgFilter = searchParams.get("org") ?? "";
  const jenisFilter = searchParams.get("jenis") ?? "";
  const eventScopeFilter = searchParams.get("eventScope") ?? "";
  const statusFilter = searchParams.get("status") ?? "";
  const q = searchParams.get("q") ?? "";

  const activeSelectCount = [
    orgFilter,
    jenisFilter,
    eventScopeFilter,
    statusFilter,
  ].filter(Boolean).length;
  const hasAnyFilter = Boolean(myOrgsOnly || activeSelectCount || q.trim());

  function updateParam(key: string, value: string) {
    const next = new URLSearchParams(searchParams);
    if (value) {
      next.set(key, value);
    } else {
      next.delete(key);
    }
    setSearchParams(next, { replace: true });
  }

  function resetFilters() {
    setSearchParams(new URLSearchParams(), { replace: true });
  }

  const activeParokiQuery = useActiveParoki(hasParish);
  const activeParoki = activeParokiQuery.data;
  const parokiTimezone = activeParoki?.timezone || DEFAULT_PAROKI_TIMEZONE;
  const isParokiAdmin = Boolean(
    me?.roles?.includes("tenant:paroki-admin") ||
      me?.roles?.includes("user:super-admin"),
  );

  const orgsQuery = useEventOrgs(hasParish);
  const orgs = orgsQuery.data ?? [];
  const adminOrgs = orgs.filter((o) => o.myRole === "admin");
  const canCreateEvent = isParokiAdmin || adminOrgs.length > 0;

  const typeLookupsQuery = useEventTypeLookups(hasParish);
  const typeLookups = typeLookupsQuery.data ?? [];
  const eventTypeOptions = mergeEventTypeOptions(typeLookups);

  const eventsQuery = useEvents(
    {
      q: q.trim() || undefined,
      filter: {
        orgId: orgFilter && orgFilter !== PAROKI_OPTION ? orgFilter : undefined,
        parokiWideOnly: orgFilter === PAROKI_OPTION ? true : undefined,
        jenis: jenisFilter || undefined,
        scope: (eventScopeFilter as EventScope) || undefined,
        status: (statusFilter as EventStatus) || undefined,
        myOrgsOnly: myOrgsOnly || undefined,
      },
    },
    hasParish,
  );

  const upsertRSVP = useUpsertEventRSVP();
  const clearRSVP = useClearEventRSVP();
  const items = eventsQuery.data?.pages.flatMap((p) => p.data ?? []) ?? [];

  async function handleQuickRSVP(eventId: string, status: RSVPStatus) {
    setActionError(null);
    try {
      await upsertRSVP.mutateAsync({ eventId, body: { status } });
      setRsvpNotice((prev) => ({
        ...prev,
        [eventId]: t("event.rsvpSaved"),
      }));
      scheduleClearRsvpNotice(eventId);
    } catch (err) {
      setActionError({ eventId, message: resolveEventError(err) });
    }
  }

  async function handleClearRSVP(eventId: string) {
    setActionError(null);
    try {
      await clearRSVP.mutateAsync({ eventId });
      setRsvpNotice((prev) => ({
        ...prev,
        [eventId]: t("home.feeds.clearedStatus"),
      }));
      scheduleClearRsvpNotice(eventId);
    } catch (err) {
      setActionError({ eventId, message: resolveEventError(err) });
    }
  }

  if (!hasParish) {
    return (
      <div className="mx-auto max-w-4xl px-4 py-6 sm:px-6 sm:py-8">
        <InductiveEmptyState
          icon={CalendarDays}
          title={t("event.noParishTitle")}
          description={t("event.noParishDescription")}
        />
      </div>
    );
  }

  return (
    <div className="mx-auto flex w-full min-w-0 max-w-5xl flex-col gap-6 px-4 py-6 sm:px-6 sm:py-8">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("event.breadcrumbHome"), to: "/" },
          { label: t("event.title") },
        ]}
        title={t("event.title")}
        subtitle={t("event.subtitle")}
        action={
          canCreateEvent ? (
            <Link
              to="/event/new"
              className={`${buttonClass("primary")} w-full sm:w-auto`}
            >
              <Plus aria-hidden className="size-4" />
              {t("event.createEvent")}
            </Link>
          ) : undefined
        }
      />

      <InductiveFilterBar className="flex-col items-stretch gap-3">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex flex-wrap items-center gap-2">
            <Button
              type="button"
              variant={!myOrgsOnly ? "primary" : "outline"}
              onClick={() => updateParam("scope", "")}
            >
              {t("event.allEvents")}
            </Button>
            <Button
              type="button"
              variant={myOrgsOnly ? "primary" : "outline"}
              onClick={() => updateParam("scope", "mine")}
            >
              {t("event.myOrgsOnly")}
            </Button>
          </div>

          <div className="flex flex-1 flex-wrap items-center gap-2 sm:justify-end">
            <div className="relative min-w-0 flex-1 sm:max-w-xs">
              <Search
                aria-hidden
                className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted"
              />
              <input
                type="search"
                aria-label={t("event.searchPlaceholder")}
                value={q}
                onChange={(e) => updateParam("q", e.target.value)}
                placeholder={t("event.searchPlaceholder")}
                className="h-11 w-full rounded-lg border border-line bg-canvas pr-3 pl-9 text-base text-fg placeholder:text-muted focus:border-primary/60 focus:outline-none sm:text-sm"
              />
            </div>

            <Button
              type="button"
              variant={
                filtersOpen || activeSelectCount > 0 ? "primary" : "outline"
              }
              aria-expanded={filtersOpen}
              onClick={() => setFiltersOpen((v) => !v)}
            >
              <SlidersHorizontal aria-hidden className="size-4" />
              <span>
                {t("event.filterToggle")}
                {activeSelectCount > 0 ? ` (${activeSelectCount})` : ""}
              </span>
            </Button>

            {hasAnyFilter ? (
              <Button
                type="button"
                variant="ghost"
                onClick={resetFilters}
                className="shrink-0"
              >
                <RotateCcw aria-hidden className="size-4" />
                <span>{t("event.resetFilters")}</span>
              </Button>
            ) : null}
          </div>
        </div>

        <div
          className={`${filtersOpen ? "grid" : "hidden"} grid-cols-1 gap-3 border-t border-line pt-3 sm:grid-cols-2 lg:grid-cols-4`}
        >
          <div className="flex flex-col gap-1">
            <label
              htmlFor={orgSelectId}
              className="text-xs font-medium text-muted"
            >
              {t("event.orgLabel")}
            </label>
            <select
              id={orgSelectId}
              value={orgFilter}
              onChange={(e) => updateParam("org", e.target.value)}
              className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
            >
              <option value="">{t("event.allOrgs")}</option>
              <option value={PAROKI_OPTION}>
                {t("event.parishWideOption")}
              </option>
              {orgs.map((o) => (
                <option key={o.id} value={o.id}>
                  {o.name}
                </option>
              ))}
            </select>
          </div>

          <div className="flex flex-col gap-1">
            <label
              htmlFor={jenisSelectId}
              className="text-xs font-medium text-muted"
            >
              {t("event.typeLabel")}
            </label>
            <select
              id={jenisSelectId}
              value={jenisFilter}
              onChange={(e) => updateParam("jenis", e.target.value)}
              className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
            >
              <option value="">{t("event.allTypes")}</option>
              {eventTypeOptions.map((opt) => (
                <option key={opt.code} value={opt.code}>
                  {opt.label}
                </option>
              ))}
            </select>
          </div>

          <div className="flex flex-col gap-1">
            <label
              htmlFor={scopeSelectId}
              className="text-xs font-medium text-muted"
            >
              {t("event.eventScopeLabel")}
            </label>
            <select
              id={scopeSelectId}
              value={eventScopeFilter}
              onChange={(e) => updateParam("eventScope", e.target.value)}
              className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
            >
              <option value="">{t("event.allEventScope")}</option>
              <option value="organisasi">
                {t("event.eventScopeOrganisasi")}
              </option>
              <option value="paroki">{t("event.eventScopeParoki")}</option>
              <option value="terbuka">{t("event.eventScopeTerbuka")}</option>
            </select>
          </div>

          <div className="flex flex-col gap-1">
            <label
              htmlFor={statusSelectId}
              className="text-xs font-medium text-muted"
            >
              {t("event.statusLabel")}
            </label>
            <select
              id={statusSelectId}
              value={statusFilter}
              onChange={(e) => updateParam("status", e.target.value)}
              className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
            >
              <option value="">{t("event.allStatus")}</option>
              <option value="scheduled">{t("event.statusScheduled")}</option>
              <option value="cancelled">{t("event.statusCancelled")}</option>
            </select>
          </div>
        </div>
      </InductiveFilterBar>

      {eventsQuery.isError && (
        <div
          role="alert"
          className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-danger-fg/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
        >
          <span>{resolveEventError(eventsQuery.error)}</span>
          <Button
            type="button"
            variant="outline"
            onClick={() => void eventsQuery.refetch()}
            className="border-danger/30 bg-danger/10 text-danger-fg hover:bg-danger/20"
          >
            <RotateCcw aria-hidden className="size-4" />
            {t("event.retry")}
          </Button>
        </div>
      )}

      {eventsQuery.isLoading ? (
        <div
          role="status"
          aria-busy="true"
          aria-label={t("event.loading")}
          className="space-y-4"
        >
          {[1, 2, 3].map((n) => (
            <div
              key={n}
              className="h-36 animate-pulse rounded-2xl border border-line bg-surface motion-reduce:animate-none"
            />
          ))}
        </div>
      ) : items.length === 0 ? (
        <InductiveEmptyState
          icon={CalendarDays}
          title={t("event.emptyTitle")}
          description={
            hasAnyFilter ? t("event.emptyFiltered") : t("event.emptyDefault")
          }
          action={
            hasAnyFilter ? (
              <Button type="button" variant="outline" onClick={resetFilters}>
                <RotateCcw aria-hidden className="size-4" />
                {t("event.resetFilters")}
              </Button>
            ) : canCreateEvent ? (
              <Link
                to="/event/new"
                className={`${buttonClass("primary")} w-full sm:w-auto`}
              >
                <Plus aria-hidden className="size-4" />
                {t("event.createEvent")}
              </Link>
            ) : undefined
          }
        />
      ) : (
        <div className="space-y-4">
          {items.map((ev) => {
            const lifecycle = computeEventLifecycle(ev);
            const lcMeta = lifecycleMeta(lifecycle);
            const scMeta = scopeMeta(ev.scope ?? "paroki");
            const recurrenceBadge = formatRecurrenceBadge(ev);
            const showLifecycleBadge =
              lifecycle === "ongoing" || lifecycle === "cancelled";
            const metaLine = [
              ev.jenis ? eventTypeLabel(ev.jenis, typeLookups) : null,
              scMeta.label,
              recurrenceBadge,
            ]
              .filter(Boolean)
              .join(" · ");
            const pendingThis =
              (upsertRSVP.isPending &&
                upsertRSVP.variables?.eventId === ev.id) ||
              (clearRSVP.isPending && clearRSVP.variables?.eventId === ev.id);
            const noticeText = ev.id ? (rsvpNotice[ev.id] ?? "") : "";
            const rsvpChoices: Array<{
              status: RSVPStatus;
              label: string;
              activeClass: string;
            }> = [
              {
                status: "going",
                label: t("event.rsvpGoing"),
                activeClass:
                  "border-success-fg/40 bg-success-bg text-success-fg hover:bg-success-bg/80",
              },
              {
                status: "maybe",
                label: t("event.rsvpMaybe"),
                activeClass:
                  "border-warning-fg/40 bg-warning-bg text-warning-fg hover:bg-warning-bg/80",
              },
              {
                status: "not_going",
                label: t("event.rsvpNotGoing"),
                activeClass:
                  "border-danger-fg/40 bg-danger-bg text-danger-fg hover:bg-danger-bg/80",
              },
            ];

            return (
              <Card key={ev.id} className="space-y-3 p-4 sm:p-6">
                <div className="flex flex-wrap items-start justify-between gap-3">
                  {ev.coverUrl && (
                    <div className="block h-20 w-28 shrink-0 overflow-hidden rounded-lg border border-line bg-canvas">
                      <img
                        src={ev.coverUrl}
                        alt=""
                        loading="lazy"
                        decoding="async"
                        className="h-full w-full object-cover"
                      />
                    </div>
                  )}
                  <div className="min-w-0 flex-1 space-y-1.5">
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge tone="neutral">
                        {ev.orgId
                          ? ev.orgName || t("event.parishBadge")
                          : (activeParoki?.nama ?? t("event.parishBadge"))}
                      </Badge>
                      {showLifecycleBadge && (
                        <Badge tone={lcMeta.tone}>{lcMeta.label}</Badge>
                      )}
                    </div>
                    <h2 className="text-lg font-semibold text-fg">
                      <Link
                        to={`/event/${ev.id}`}
                        className="hover:text-primary hover:underline"
                      >
                        {ev.title}
                      </Link>
                    </h2>
                    <p className="text-sm tabular-nums text-muted">
                      {formatEventRange(ev.startAt, ev.endAt, parokiTimezone)}
                    </p>
                    {ev.location && (
                      <p className="flex items-center gap-1.5 text-sm text-muted">
                        <MapPin aria-hidden className="size-3.5 shrink-0" />
                        <span className="truncate">{ev.location}</span>
                      </p>
                    )}
                    {metaLine && (
                      <p className="text-xs text-muted">{metaLine}</p>
                    )}
                  </div>
                </div>

                {ev.description && (
                  <p className="line-clamp-2 text-sm text-muted">
                    {ev.description}
                  </p>
                )}

                {ev.rsvpSummary && (
                  <p className="text-xs tabular-nums text-muted">
                    {t("event.rsvpSummaryFull", {
                      going: ev.rsvpSummary.going ?? 0,
                      maybe: ev.rsvpSummary.maybe ?? 0,
                      notGoing: ev.rsvpSummary.notGoing ?? 0,
                    })}
                  </p>
                )}

                {Boolean(ev.canRsvp) && ev.rsvpOpen && (
                  <div className="flex flex-col gap-2 border-t border-line pt-3">
                    <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
                      <span className="text-xs font-medium text-muted">
                        {t("event.rsvpPrompt")}
                      </span>
                      <div
                        role="group"
                        aria-label={t("home.feeds.rsvpGroupLabel", {
                          title: ev.title ?? "",
                        })}
                        className="flex flex-wrap items-center gap-2"
                      >
                        {rsvpChoices.map((opt) => {
                          const active = ev.myRsvp?.status === opt.status;
                          const spinningThis =
                            pendingThis &&
                            ((upsertRSVP.isPending &&
                              upsertRSVP.variables?.body?.status ===
                                opt.status) ||
                              (clearRSVP.isPending && active));
                          return (
                            <Button
                              key={opt.status}
                              type="button"
                              variant="outline"
                              aria-pressed={active}
                              disabled={pendingThis}
                              className={
                                active
                                  ? opt.activeClass
                                  : "border-line text-fg hover:border-primary/40 hover:bg-fg/5"
                              }
                              onClick={() => {
                                if (!ev.id) return;
                                if (active) {
                                  void handleClearRSVP(ev.id);
                                } else {
                                  void handleQuickRSVP(ev.id, opt.status);
                                }
                              }}
                            >
                              {spinningThis ? (
                                <Loader2
                                  aria-hidden
                                  className="size-4 animate-spin motion-reduce:animate-none"
                                />
                              ) : active ? (
                                <Check aria-hidden className="size-3.5" />
                              ) : null}
                              {opt.label}
                            </Button>
                          );
                        })}
                        <span
                          role="status"
                          aria-live="polite"
                          className={
                            noticeText
                              ? "text-xs font-medium text-primary"
                              : "sr-only"
                          }
                        >
                          {noticeText}
                        </span>
                      </div>
                    </div>
                    {actionError && actionError.eventId === ev.id ? (
                      <p
                        role="alert"
                        className="text-xs font-medium text-danger-fg"
                      >
                        {actionError.message}
                      </p>
                    ) : null}
                  </div>
                )}
              </Card>
            );
          })}

          {eventsQuery.hasNextPage && (
            <div className="flex justify-center">
              <Button
                type="button"
                variant="outline"
                disabled={eventsQuery.isFetchingNextPage}
                onClick={() => eventsQuery.fetchNextPage()}
                className="w-full sm:w-auto"
              >
                {eventsQuery.isFetchingNextPage
                  ? t("event.loadingMore")
                  : t("event.loadMore")}
              </Button>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
