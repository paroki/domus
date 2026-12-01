import { useQuery } from "@tanstack/react-query";
import {
  Calendar,
  Check,
  ChevronDown,
  ChevronRight,
  HelpCircle,
  Loader2,
  MapPin,
  RotateCcw,
  X,
} from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";

import {
  useClearEventRSVP,
  useUpsertEventRSVP,
} from "~/features/event/api/actions";
import { resolveEventError } from "~/features/event/api/errors";
import { useEvents } from "~/features/event/api/queries";
import {
  computeEventLifecycle,
  eventTypeLabel,
  formatEventRange,
  lifecycleMeta,
  type RSVPStatus,
  rsvpStatusMeta,
  visibilityMeta,
} from "~/features/event/model";
import { useRespondLiturgiPetugasFeed } from "~/features/liturgi/api/actions";
import { resolveLiturgiError } from "~/features/liturgi/api/errors";
import {
  useActiveParoki,
  useLiturgiJadwalList,
} from "~/features/liturgi/api/queries";
import type {
  LiturgiJadwal,
  LiturgiPetugas,
} from "~/features/liturgi/api/types";
import {
  formatLiturgiRange,
  formatSubstituteLabel,
  getLiturgiBidangMeta,
  petugasStatusMeta,
} from "~/features/liturgi/model";
import { api, unwrapMeta } from "~/shared/api/client";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";

const MAX_VISIBLE_DUTIES = 4;
const HOME_EVENTS_LIMIT = 6;
const DAY_MS = 86_400_000;

interface HomeEventFeedsProps {
  meId?: string;
  activeParokiId?: string;
  needsParish: boolean;
}

function isOngoing(
  startAt?: string,
  endAt?: string,
  nowMs = Date.now(),
): boolean {
  return (
    computeEventLifecycle({ status: "scheduled", startAt, endAt }, nowMs) ===
    "ongoing"
  );
}

function localDayKey(ms: number, timeZone?: string): string {
  try {
    return new Intl.DateTimeFormat("en-CA", {
      timeZone: timeZone || undefined,
      year: "numeric",
      month: "2-digit",
      day: "2-digit",
    }).format(new Date(ms));
  } catch {
    return new Date(ms).toISOString().slice(0, 10);
  }
}

export type EventHorizon = "today" | "thisWeek" | "upcoming";

/** Groups upcoming events into Hari Ini, Minggu Ini, and Mendatang buckets. */
export function groupEventsByHorizon<
  T extends { startAt?: string; endAt?: string },
>(
  items: T[],
  nowMs: number,
  timeZone?: string,
): Array<{ horizon: EventHorizon; items: T[] }> {
  const todayKey = localDayKey(nowMs, timeZone);
  const weekCutoffMs = nowMs + 7 * DAY_MS;

  const buckets: Record<EventHorizon, T[]> = {
    today: [],
    thisWeek: [],
    upcoming: [],
  };

  for (const item of items) {
    const startMs = item.startAt ? Date.parse(item.startAt) : Number.NaN;
    if (Number.isNaN(startMs)) {
      buckets.upcoming.push(item);
      continue;
    }
    const itemDay = localDayKey(startMs, timeZone);
    if (itemDay === todayKey || isOngoing(item.startAt, item.endAt, nowMs)) {
      buckets.today.push(item);
    } else if (startMs <= weekCutoffMs) {
      buckets.thisWeek.push(item);
    } else {
      buckets.upcoming.push(item);
    }
  }

  return (["today", "thisWeek", "upcoming"] as const)
    .filter((h) => buckets[h].length > 0)
    .map((horizon) => ({ horizon, items: buckets[horizon] }));
}

export interface MatchedDuty {
  jadwal: LiturgiJadwal;
  petugas: LiturgiPetugas;
}

/** Filters liturgical duties assigned to the user or their orgs, pending responses first. */
export function matchDutiesForFeed(
  jadwalItems: LiturgiJadwal[],
  meId: string | undefined,
  myOrgIds: ReadonlySet<string>,
): MatchedDuty[] {
  const matched: MatchedDuty[] = [];
  for (const jadwal of jadwalItems) {
    for (const p of jadwal.petugas ?? []) {
      const matchesUser =
        Boolean(meId) && (p.userId === meId || p.substituteUserId === meId);
      const matchesOrg =
        (Boolean(p.orgId) && myOrgIds.has(p.orgId as string)) ||
        (Boolean(p.substituteOrgId) &&
          myOrgIds.has(p.substituteOrgId as string));
      if (matchesUser || matchesOrg) {
        matched.push({ jadwal, petugas: p });
      }
    }
  }

  // Prioritize unresponded duties first, then keep schedule order.
  matched.sort((a, b) => {
    const aPending =
      a.petugas.status !== "confirmed" && a.petugas.status !== "declined";
    const bPending =
      b.petugas.status !== "confirmed" && b.petugas.status !== "declined";
    if (aPending !== bPending) return aPending ? -1 : 1;
    return 0;
  });

  return matched;
}

/** Partitions matched duties into pending and settled buckets before applying the feed cap. */
export function partitionDutiesForFeed(
  matched: MatchedDuty[],
  maxVisible: number,
): { pending: MatchedDuty[]; settled: MatchedDuty[] } {
  const allPending = matched.filter(
    ({ petugas }) =>
      petugas.status !== "confirmed" && petugas.status !== "declined",
  );
  const allSettled = matched.filter(
    ({ petugas }) =>
      petugas.status === "confirmed" || petugas.status === "declined",
  );
  const pending = allPending.slice(0, maxVisible);
  const settled = allSettled.slice(0, maxVisible);
  return { pending, settled };
}

export function HomeEventFeeds({
  meId,
  activeParokiId,
  needsParish,
}: HomeEventFeedsProps) {
  const { t } = useTranslation();
  const { data: activeParoki } = useActiveParoki();
  const timeZone = activeParoki?.timezone;
  const [nowMs, setNowMs] = useState(() => Date.now());
  const nowIso = new Date(Math.floor(nowMs / 60_000) * 60_000).toISOString();

  useEffect(() => {
    const id = window.setInterval(() => setNowMs(Date.now()), 60_000);
    return () => window.clearInterval(id);
  }, []);

  const enabled = Boolean(activeParokiId) && !needsParish;

  const myOrgsQuery = useQuery({
    queryKey: ["shell", "myOrgs", activeParokiId ?? ""],
    enabled,
    queryFn: () =>
      unwrapMeta(
        api.POST("/orgs/search", {
          body: { filter: { myOrgsOnly: true }, limit: 100 },
        }),
      ),
  });

  const dutiesQuery = useLiturgiJadwalList(
    {
      filter: {
        assignedToMe: true,
        endFrom: nowIso,
        status: "scheduled",
      },
      limit: 50,
    },
    enabled,
  );

  const eventsQuery = useEvents(
    {
      filter: {
        endFrom: nowIso,
        status: "scheduled",
      },
      limit: HOME_EVENTS_LIMIT,
    },
    enabled,
  );

  const respondDuty = useRespondLiturgiPetugasFeed();
  const upsertRsvp = useUpsertEventRSVP();
  const clearRsvp = useClearEventRSVP();
  const [dutyError, setDutyError] = useState<{
    key: string;
    message: string;
  } | null>(null);
  const [savedDutyKeys, setSavedDutyKeys] = useState<Set<string>>(
    () => new Set(),
  );
  const [editingDutyKey, setEditingDutyKey] = useState<string | null>(null);
  const [showSettledDuties, setShowSettledDuties] = useState(false);
  const [rsvpError, setRsvpError] = useState<{
    eventId: string;
    message: string;
  } | null>(null);
  const [rsvpNotice, setRsvpNotice] = useState<Record<string, string>>({});
  const [lastClearedRsvp, setLastClearedRsvp] = useState<
    Record<string, { status: RSVPStatus; note?: string }>
  >({});
  const [rsvpNoteDraft, setRsvpNoteDraft] = useState<{
    eventId: string;
    status: "maybe" | "not_going";
    note: string;
  } | null>(null);
  const [declineTarget, setDeclineTarget] = useState<{
    eventId: string;
    petugasId: string;
    title: string;
  } | null>(null);
  const pendingConfirmRefs = useRef<Record<string, HTMLButtonElement | null>>(
    {},
  );
  const dutyEditRefs = useRef<Record<string, HTMLButtonElement | null>>({});
  const settledToggleRef = useRef<HTMLButtonElement | null>(null);
  const rsvpNoteInputRef = useRef<HTMLInputElement | null>(null);
  const noticeTimersRef = useRef<Record<string, number>>({});

  useEffect(() => {
    const timers = noticeTimersRef.current;
    return () => {
      for (const id of Object.values(timers)) {
        window.clearTimeout(id);
      }
    };
  }, []);

  function scheduleClearDutyNotice(key: string) {
    const timerKey = `duty:${key}`;
    if (noticeTimersRef.current[timerKey]) {
      window.clearTimeout(noticeTimersRef.current[timerKey]);
    }
    noticeTimersRef.current[timerKey] = window.setTimeout(() => {
      setSavedDutyKeys((prev) => {
        if (!prev.has(key)) return prev;
        const next = new Set(prev);
        next.delete(key);
        return next;
      });
    }, 4000);
  }

  function scheduleClearRsvpNotice(eventId: string, delayMs = 4000) {
    const timerKey = `rsvp:${eventId}`;
    if (noticeTimersRef.current[timerKey]) {
      window.clearTimeout(noticeTimersRef.current[timerKey]);
    }
    noticeTimersRef.current[timerKey] = window.setTimeout(() => {
      setRsvpNotice((prev) => {
        if (!(eventId in prev)) return prev;
        const { [eventId]: _, ...rest } = prev;
        return rest;
      });
      setLastClearedRsvp((prev) => {
        if (!(eventId in prev)) return prev;
        const { [eventId]: _, ...rest } = prev;
        return rest;
      });
    }, delayMs);
  }

  async function handleDutyRespond(
    eventId: string,
    petugasId: string,
    status: "confirmed" | "declined",
    hasOtherPending: boolean,
  ) {
    const key = `${eventId}-${petugasId}`;
    setDutyError(null);
    try {
      await respondDuty.mutateAsync({
        eventId,
        petugasId,
        body: { status },
      });
      setSavedDutyKeys((prev) => new Set(prev).add(key));
      scheduleClearDutyNotice(key);
      setEditingDutyKey(null);
      setDeclineTarget(null);
      window.setTimeout(() => {
        if (hasOtherPending) {
          const nextPendingBtn = Object.entries(
            pendingConfirmRefs.current,
          ).find(([k, el]) => k !== key && el !== null)?.[1];
          if (nextPendingBtn) {
            nextPendingBtn.focus();
            return;
          }
          if (!showSettledDuties) {
            settledToggleRef.current?.focus();
            return;
          }
        }
        dutyEditRefs.current[key]?.focus();
      }, 0);
    } catch (err) {
      setDutyError({
        key,
        message: resolveLiturgiError(err) || t("home.feeds.actionError"),
      });
    }
  }

  async function handleRsvp(
    eventId: string,
    status: RSVPStatus,
    note?: string,
  ) {
    setRsvpError(null);
    setLastClearedRsvp((prev) => {
      if (!(eventId in prev)) return prev;
      const { [eventId]: _, ...rest } = prev;
      return rest;
    });
    try {
      await upsertRsvp.mutateAsync({
        eventId,
        body: { status, note: note?.trim() || undefined },
      });
      setRsvpNotice((prev) => ({
        ...prev,
        [eventId]: t("home.feeds.savedStatus"),
      }));
      scheduleClearRsvpNotice(eventId);
    } catch (err) {
      setRsvpError({
        eventId,
        message: resolveEventError(err) || t("home.feeds.actionError"),
      });
    }
  }

  async function handleClearRsvp(
    eventId: string,
    prevRsvp?: { status: RSVPStatus; note?: string },
  ) {
    setRsvpError(null);
    try {
      await clearRsvp.mutateAsync({ eventId });
      setRsvpNoteDraft((prev) => (prev?.eventId === eventId ? null : prev));
      if (prevRsvp) {
        setLastClearedRsvp((prev) => ({ ...prev, [eventId]: prevRsvp }));
      }
      setRsvpNotice((prev) => ({
        ...prev,
        [eventId]: t("home.feeds.clearedStatus"),
      }));
      scheduleClearRsvpNotice(eventId, prevRsvp ? 6000 : 4000);
    } catch (err) {
      setRsvpError({
        eventId,
        message: resolveEventError(err) || t("home.feeds.actionError"),
      });
    }
  }

  if (needsParish) {
    return (
      <Card className="px-4 py-4 text-sm text-muted">
        {t("home.feeds.needsParishFeedHint")}
      </Card>
    );
  }

  const myOrgNames = new Map<string, string>();
  for (const org of myOrgsQuery.data?.data ?? []) {
    if (org.id && org.name) {
      myOrgNames.set(org.id, org.name);
    }
  }
  const myOrgIds = new Set(myOrgNames.keys());

  const jadwalItems =
    dutiesQuery.data?.pages.flatMap((page) => page.data ?? []) ?? [];

  const matchedDuties = matchDutiesForFeed(jadwalItems, meId, myOrgIds);
  const totalPendingDuties = matchedDuties.filter(
    (d) => d.petugas.status !== "confirmed" && d.petugas.status !== "declined",
  ).length;
  const totalSettledDuties = matchedDuties.length - totalPendingDuties;
  const { pending: pendingDuties, settled: settledDuties } =
    partitionDutiesForFeed(matchedDuties, MAX_VISIBLE_DUTIES);
  const visibleDutiesCount = pendingDuties.length + settledDuties.length;

  const eventItems =
    eventsQuery.data?.pages.flatMap((page) => page.data ?? []) ?? [];
  const horizonGroups = groupEventsByHorizon(eventItems, nowMs, timeZone);
  const horizonLabels: Record<EventHorizon, string> = {
    today: t("home.feeds.horizonToday"),
    thisWeek: t("home.feeds.horizonThisWeek"),
    upcoming: t("home.feeds.horizonUpcoming"),
  };
  const ongoingMeta = lifecycleMeta("ongoing");

  const renderDutyCard = ({ jadwal, petugas }: MatchedDuty) => {
    const eventId = jadwal.id ?? "";
    const petugasId = petugas.id ?? "";
    const bidang = getLiturgiBidangMeta(petugas.role);
    const statusMeta = petugasStatusMeta(petugas.status);
    const ongoing = isOngoing(jadwal.startAt, jadwal.endAt, nowMs);
    const pendingThis =
      respondDuty.isPending &&
      respondDuty.variables?.eventId === eventId &&
      respondDuty.variables?.petugasId === petugasId;

    const dutyKey = `${eventId}-${petugasId}`;
    const isSettled =
      petugas.status === "confirmed" || petugas.status === "declined";
    const showActions = !isSettled || editingDutyKey === dutyKey;

    const assignedOrgId =
      (petugas.substituteOrgId && myOrgIds.has(petugas.substituteOrgId)
        ? petugas.substituteOrgId
        : undefined) ??
      (petugas.orgId && myOrgIds.has(petugas.orgId)
        ? petugas.orgId
        : undefined);
    const assignedOrgName = assignedOrgId
      ? myOrgNames.get(assignedOrgId)
      : undefined;

    const substituteLabel = formatSubstituteLabel(petugas);
    const hasOtherPending = pendingDuties.some(
      (d) => `${d.jadwal.id ?? ""}-${d.petugas.id ?? ""}` !== dutyKey,
    );

    return (
      <Card
        key={dutyKey}
        className={`flex flex-col gap-3 p-4 ${
          !isSettled ? "border-primary/40 bg-primary/[0.03]" : ""
        }`}
      >
        <div className="min-w-0">
          <div className="flex flex-wrap items-start justify-between gap-2">
            <Link
              to={`/liturgi/${eventId}`}
              className="min-w-0 flex-1 text-base font-semibold text-fg no-underline hover:text-primary hover:underline"
            >
              {jadwal.title}
            </Link>
            <div className="flex flex-wrap items-center gap-1.5">
              <Badge tone={statusMeta.tone} className="px-2.5 py-0.5 text-xs">
                {statusMeta.label}
              </Badge>
              {ongoing ? (
                <Badge
                  tone={ongoingMeta.tone}
                  className="px-2.5 py-0.5 text-xs"
                >
                  {ongoingMeta.label}
                </Badge>
              ) : null}
            </div>
          </div>

          <p className="mt-1 text-sm font-semibold text-primary">
            {bidang?.label ?? petugas.role}
            {petugas.slotLabel ? ` · ${petugas.slotLabel}` : ""}
          </p>

          <p className="mt-1.5 flex items-center gap-1.5 text-sm font-medium tabular-nums text-fg">
            <Calendar aria-hidden className="size-4 shrink-0 text-primary" />
            <span>
              {formatLiturgiRange(jadwal.startAt, jadwal.endAt, timeZone)}
            </span>
          </p>

          {jadwal.location || assignedOrgName ? (
            <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted">
              {jadwal.location ? (
                <p className="flex items-center gap-1.5">
                  <MapPin
                    aria-hidden
                    className="size-3.5 shrink-0 text-muted"
                  />
                  <span>{jadwal.location}</span>
                </p>
              ) : null}
              {assignedOrgName ? <span>{assignedOrgName}</span> : null}
            </div>
          ) : null}
        </div>

        {petugas.canRespond && eventId && petugasId ? (
          <div className="flex flex-col gap-2 border-t border-line pt-3">
            {showActions ? (
              <div
                role="group"
                aria-label={t("home.feeds.dutyActionsLabel", {
                  title: jadwal.title ?? "",
                })}
                className="flex flex-wrap items-center gap-2"
              >
                <Button
                  ref={(el) => {
                    pendingConfirmRefs.current[dutyKey] = isSettled ? null : el;
                  }}
                  variant={isSettled ? "outline" : "primary"}
                  disabled={pendingThis}
                  onClick={() => {
                    if (petugas.status === "confirmed") {
                      setEditingDutyKey(null);
                      return;
                    }
                    void handleDutyRespond(
                      eventId,
                      petugasId,
                      "confirmed",
                      hasOtherPending,
                    );
                  }}
                >
                  {pendingThis &&
                  respondDuty.variables?.body?.status === "confirmed" ? (
                    <Loader2
                      aria-hidden
                      className="size-4 animate-spin motion-reduce:animate-none"
                    />
                  ) : null}
                  {t("home.feeds.confirmDuty")}
                </Button>
                <Button
                  variant="outline"
                  disabled={pendingThis}
                  className="border-line text-fg hover:border-primary/40 hover:bg-fg/5"
                  onClick={() => {
                    if (petugas.status === "declined") {
                      setEditingDutyKey(null);
                      return;
                    }
                    setDutyError(null);
                    setDeclineTarget({
                      eventId,
                      petugasId,
                      title: jadwal.title ?? "",
                    });
                  }}
                >
                  {t("home.feeds.declineDuty")}
                </Button>
                <Link
                  to={`/liturgi/${eventId}/petugas/${petugasId}/respond`}
                  className={buttonClass("ghost")}
                >
                  {t("home.feeds.proposeSubstitute")}
                </Link>
                {editingDutyKey === dutyKey ? (
                  <Button
                    variant="ghost"
                    disabled={pendingThis}
                    onClick={() => setEditingDutyKey(null)}
                  >
                    {t("home.feeds.cancelEdit")}
                  </Button>
                ) : null}
              </div>
            ) : (
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex flex-col gap-0.5">
                  <span
                    className={
                      petugas.status === "confirmed"
                        ? "inline-flex items-center gap-1.5 text-sm font-medium text-primary"
                        : "inline-flex items-center gap-1.5 text-sm font-medium text-danger-fg"
                    }
                  >
                    {petugas.status === "confirmed" ? (
                      <Check aria-hidden className="size-4 shrink-0" />
                    ) : (
                      <X aria-hidden className="size-4 shrink-0" />
                    )}
                    {petugas.status === "confirmed"
                      ? t("home.feeds.dutyConfirmedText")
                      : t("home.feeds.dutyDeclinedText")}
                  </span>
                  {substituteLabel ? (
                    <span className="text-xs text-muted">
                      {substituteLabel}
                    </span>
                  ) : null}
                </div>
                <div className="flex flex-wrap items-center gap-2">
                  <Button
                    ref={(el) => {
                      dutyEditRefs.current[dutyKey] = el;
                    }}
                    variant="outline"
                    className="border-line text-fg hover:border-primary/40 hover:bg-fg/5"
                    onClick={() => {
                      setSavedDutyKeys((prev) => {
                        const next = new Set(prev);
                        next.delete(dutyKey);
                        return next;
                      });
                      setEditingDutyKey(dutyKey);
                    }}
                  >
                    {t("home.feeds.changeResponse")}
                  </Button>
                  <Link
                    to={`/liturgi/${eventId}/petugas/${petugasId}/respond`}
                    className={buttonClass("ghost")}
                  >
                    {t("home.feeds.proposeSubstitute")}
                  </Link>
                </div>
              </div>
            )}
            <span
              role="status"
              aria-live="polite"
              className={
                savedDutyKeys.has(dutyKey)
                  ? "text-xs font-medium text-primary"
                  : "sr-only"
              }
            >
              {savedDutyKeys.has(dutyKey) ? t("home.feeds.savedStatus") : ""}
            </span>
            {dutyError?.key === dutyKey &&
            (declineTarget?.eventId !== eventId ||
              declineTarget?.petugasId !== petugasId) ? (
              <p role="alert" className="text-xs font-medium text-danger-fg">
                {dutyError.message}
              </p>
            ) : null}
          </div>
        ) : eventId && petugasId ? (
          <p className="border-t border-line pt-2.5 text-xs text-muted">
            {t("home.feeds.dutyManagedHint")}
          </p>
        ) : null}
      </Card>
    );
  };

  return (
    <div className="flex flex-col gap-8">
      {myOrgsQuery.isError ? (
        <div
          role="alert"
          className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-warning-fg/30 bg-warning-bg px-4 py-3 text-sm text-warning-fg"
        >
          <span>{t("home.feeds.orgDutiesError")}</span>
          <Button variant="outline" onClick={() => void myOrgsQuery.refetch()}>
            <RotateCcw aria-hidden className="size-3.5" />
            {t("home.retry")}
          </Button>
        </div>
      ) : null}

      {dutiesQuery.isLoading ||
      (myOrgsQuery.isLoading && !myOrgsQuery.isError) ? (
        <section
          aria-label={t("home.feeds.dutiesTitle")}
          className="flex flex-col gap-3"
        >
          <h2 className="text-base font-semibold text-fg">
            {t("home.feeds.dutiesTitle")}
          </h2>
          <div
            role="status"
            aria-busy="true"
            aria-label={t("home.feeds.loading")}
            className="flex flex-col gap-3"
          >
            {[1, 2].map((n) => (
              <div
                key={n}
                className="h-28 animate-pulse rounded-xl border border-line bg-surface motion-reduce:animate-none"
              />
            ))}
          </div>
        </section>
      ) : dutiesQuery.isError ? (
        <section
          aria-label={t("home.feeds.dutiesTitle")}
          className="flex flex-col gap-3"
        >
          <h2 className="text-base font-semibold text-fg">
            {t("home.feeds.dutiesTitle")}
          </h2>
          <div
            role="alert"
            className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
          >
            <span>{t("home.feeds.dutiesError")}</span>
            <Button
              variant="outline"
              onClick={() => void dutiesQuery.refetch()}
              className="border-danger/30 bg-danger/10 text-danger-fg hover:bg-danger/20"
            >
              <RotateCcw aria-hidden className="size-3.5" />
              {t("home.retry")}
            </Button>
          </div>
        </section>
      ) : visibleDutiesCount === 0 ? (
        <section
          aria-label={t("home.feeds.dutiesTitle")}
          className="flex flex-col gap-3"
        >
          <div className="flex items-center justify-between gap-2">
            <h2 className="text-base font-semibold text-fg">
              {t("home.feeds.dutiesTitle")}
            </h2>
            <Link
              to="/liturgi?assignedToMe=1"
              className="inline-flex min-h-11 items-center text-xs font-medium text-primary no-underline hover:underline"
            >
              {t("home.feeds.viewSchedule")}
            </Link>
          </div>
          <Card className="px-4 py-3 text-sm text-muted">
            {t("home.feeds.dutiesEmpty")}
          </Card>
        </section>
      ) : (
        <section
          aria-label={t("home.feeds.dutiesTitle")}
          className="flex flex-col gap-3"
        >
          <div className="flex items-center justify-between gap-2">
            <h2 className="text-base font-semibold text-fg">
              {t("home.feeds.dutiesTitle")}
            </h2>
            <Link
              to="/liturgi?assignedToMe=1"
              className="inline-flex min-h-11 items-center text-xs font-medium text-primary no-underline hover:underline"
            >
              {totalPendingDuties > MAX_VISIBLE_DUTIES
                ? t("home.feeds.viewAllDuties", { count: totalPendingDuties })
                : t("home.feeds.viewSchedule")}
            </Link>
          </div>

          {pendingDuties.length > 0 ? (
            <div className="flex flex-col gap-3">
              {pendingDuties.map(renderDutyCard)}
            </div>
          ) : null}

          {settledDuties.length > 0 ? (
            <div className="flex flex-col gap-2">
              <button
                ref={settledToggleRef}
                type="button"
                aria-expanded={showSettledDuties}
                onClick={() => setShowSettledDuties((prev) => !prev)}
                className="inline-flex min-h-11 w-fit items-center gap-1.5 text-xs font-semibold text-muted hover:text-fg"
              >
                {showSettledDuties ? (
                  <ChevronDown aria-hidden className="size-4" />
                ) : (
                  <ChevronRight aria-hidden className="size-4" />
                )}
                {totalSettledDuties > settledDuties.length
                  ? t("home.feeds.settledDutiesToggleCapped", {
                      visible: settledDuties.length,
                      total: totalSettledDuties,
                    })
                  : t("home.feeds.settledDutiesToggle", {
                      count: settledDuties.length,
                    })}
              </button>
              {showSettledDuties ? (
                <div className="flex flex-col gap-3">
                  {settledDuties.map(renderDutyCard)}
                </div>
              ) : null}
            </div>
          ) : null}
        </section>
      )}

      <section
        aria-label={t("home.feeds.upcomingTitle")}
        className="flex flex-col gap-3"
      >
        <div className="flex items-center justify-between gap-2">
          <h2 className="text-base font-semibold text-fg">
            {t("home.feeds.upcomingTitle")}
          </h2>
          {eventItems.length > 0 ? (
            <Link
              to="/event"
              className="inline-flex min-h-11 items-center text-xs font-medium text-primary no-underline hover:underline"
            >
              {t("home.feeds.browseEvents")}
            </Link>
          ) : null}
        </div>

        {eventsQuery.isLoading ? (
          <div
            role="status"
            aria-busy="true"
            aria-label={t("home.feeds.loading")}
            className="flex flex-col gap-3"
          >
            {[1, 2].map((n) => (
              <div
                key={n}
                className="h-28 animate-pulse rounded-xl border border-line bg-surface motion-reduce:animate-none"
              />
            ))}
          </div>
        ) : eventsQuery.isError ? (
          <div
            role="alert"
            className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
          >
            <span>{t("home.feeds.eventsError")}</span>
            <Button
              variant="outline"
              onClick={() => void eventsQuery.refetch()}
              className="border-danger/30 bg-danger/10 text-danger-fg hover:bg-danger/20"
            >
              <RotateCcw aria-hidden className="size-3.5" />
              {t("home.retry")}
            </Button>
          </div>
        ) : eventItems.length === 0 ? (
          <Card className="flex flex-col items-center gap-3 p-6 text-center text-sm text-muted">
            <Calendar aria-hidden className="size-6 text-muted/70" />
            <p>{t("home.feeds.upcomingEmpty")}</p>
            <Link to="/event" className={buttonClass("outline")}>
              {t("home.feeds.browseEvents")}
            </Link>
          </Card>
        ) : (
          <div className="flex flex-col gap-5">
            {horizonGroups.map((group) => (
              <div key={group.horizon} className="flex flex-col gap-3">
                <h3 className="text-xs font-semibold uppercase tracking-wider text-muted">
                  {horizonLabels[group.horizon]}
                </h3>
                {group.items.map((ev) => {
                  const eventId = ev.id ?? "";
                  const ongoing = isOngoing(ev.startAt, ev.endAt, nowMs);
                  const myRsvpStatus = ev.myRsvp?.status;
                  const pendingRsvp =
                    (upsertRsvp.isPending &&
                      upsertRsvp.variables?.eventId === eventId) ||
                    (clearRsvp.isPending &&
                      clearRsvp.variables?.eventId === eventId);

                  const rsvpChoices: Array<{
                    status: RSVPStatus;
                    label: string;
                    icon: typeof Check;
                    activeClass: string;
                  }> = [
                    {
                      status: "going",
                      label: t("home.feeds.rsvpGoing"),
                      icon: Check,
                      activeClass:
                        "border-success-fg/40 bg-success-bg text-success-fg hover:bg-success-bg/80",
                    },
                    {
                      status: "maybe",
                      label: t("home.feeds.rsvpMaybe"),
                      icon: HelpCircle,
                      activeClass:
                        "border-warning-fg/40 bg-warning-bg text-warning-fg hover:bg-warning-bg/80",
                    },
                    {
                      status: "not_going",
                      label: t("home.feeds.rsvpNotGoing"),
                      icon: X,
                      activeClass:
                        "border-danger-fg/40 bg-danger-bg text-danger-fg hover:bg-danger-bg/80",
                    },
                  ];

                  const summaryParts: string[] = [];
                  if ((ev.rsvpSummary?.going ?? 0) > 0) {
                    summaryParts.push(
                      t("home.feeds.rsvpSummaryGoing", {
                        count: ev.rsvpSummary?.going ?? 0,
                      }),
                    );
                  }
                  if ((ev.rsvpSummary?.maybe ?? 0) > 0) {
                    summaryParts.push(
                      t("home.feeds.rsvpSummaryMaybe", {
                        count: ev.rsvpSummary?.maybe ?? 0,
                      }),
                    );
                  }
                  if ((ev.rsvpSummary?.notGoing ?? 0) > 0) {
                    summaryParts.push(
                      t("home.feeds.rsvpSummaryNotGoing", {
                        count: ev.rsvpSummary?.notGoing ?? 0,
                      }),
                    );
                  }
                  const jenisLabel = ev.jenis ? eventTypeLabel(ev.jenis) : "";
                  const privateVis =
                    ev.visibility === "private"
                      ? visibilityMeta("private")
                      : null;
                  const noticeText = rsvpNotice[eventId] ?? "";

                  return (
                    <Card key={eventId} className="flex flex-col gap-3 p-4">
                      <div className="flex flex-row items-start gap-3 sm:gap-4">
                        {ev.coverUrl ? (
                          <div className="block h-20 w-24 shrink-0 overflow-hidden rounded-lg border border-line bg-canvas sm:h-20 sm:w-28">
                            <img
                              src={ev.coverUrl}
                              alt=""
                              loading="lazy"
                              decoding="async"
                              className="h-full w-full object-cover"
                            />
                          </div>
                        ) : null}
                        <div className="min-w-0 flex-1">
                          <div className="flex flex-wrap items-start justify-between gap-2">
                            <Link
                              to={`/event/${eventId}`}
                              className="min-w-0 flex-1 text-base font-semibold text-fg no-underline hover:text-primary hover:underline"
                            >
                              {ev.title}
                            </Link>
                            {privateVis || ongoing ? (
                              <div className="flex flex-wrap items-center gap-1.5">
                                {privateVis ? (
                                  <Badge
                                    tone={privateVis.tone}
                                    className="px-2.5 py-0.5 text-xs"
                                  >
                                    {privateVis.label}
                                  </Badge>
                                ) : null}
                                {ongoing ? (
                                  <Badge
                                    tone={ongoingMeta.tone}
                                    className="px-2.5 py-0.5 text-xs"
                                  >
                                    {ongoingMeta.label}
                                  </Badge>
                                ) : null}
                              </div>
                            ) : null}
                          </div>

                          <p className="mt-1.5 flex items-center gap-1.5 text-sm font-medium tabular-nums text-fg">
                            <Calendar
                              aria-hidden
                              className="size-4 shrink-0 text-primary"
                            />
                            <span>
                              {formatEventRange(ev.startAt, ev.endAt, timeZone)}
                            </span>
                          </p>

                          <div className="mt-1 flex flex-col gap-1 text-xs text-muted">
                            {ev.location ? (
                              <p className="flex items-center gap-1.5">
                                <MapPin
                                  aria-hidden
                                  className="size-3.5 shrink-0 text-muted"
                                />
                                <span>{ev.location}</span>
                              </p>
                            ) : null}
                            <p>
                              {ev.orgId
                                ? ev.orgName || t("home.feeds.parishScope")
                                : t("home.feeds.parishScope")}
                              {jenisLabel ? ` · ${jenisLabel}` : ""}
                            </p>
                            {ev.rsvpEnabled && summaryParts.length > 0 ? (
                              <p className="tabular-nums">
                                {summaryParts.join(" · ")}
                              </p>
                            ) : null}
                          </div>
                        </div>
                      </div>

                      {ev.rsvpEnabled &&
                      ev.rsvpOpen &&
                      ev.canRsvp &&
                      eventId ? (
                        <div className="flex flex-col gap-2 border-t border-line pt-3">
                          <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
                            <span className="text-xs font-medium text-muted">
                              {t("home.feeds.rsvpPrompt")}
                            </span>
                            <div
                              role="group"
                              aria-label={t("home.feeds.rsvpGroupLabel", {
                                title: ev.title ?? "",
                              })}
                              className="flex flex-wrap items-center gap-2"
                            >
                              {rsvpChoices.map((choice) => {
                                const Icon = choice.icon;
                                const active = myRsvpStatus === choice.status;
                                const spinningThis =
                                  pendingRsvp &&
                                  upsertRsvp.isPending &&
                                  upsertRsvp.variables?.body?.status ===
                                    choice.status;
                                return (
                                  <Button
                                    key={choice.status}
                                    variant="outline"
                                    size="sm"
                                    disabled={pendingRsvp}
                                    aria-pressed={active}
                                    className={
                                      active
                                        ? choice.activeClass
                                        : "border-line text-fg hover:border-primary/40 hover:bg-fg/5"
                                    }
                                    onClick={() => {
                                      if (choice.status === "going") {
                                        setRsvpNoteDraft((prev) =>
                                          prev?.eventId === eventId
                                            ? null
                                            : prev,
                                        );
                                      }
                                      if (!active) {
                                        void handleRsvp(
                                          eventId,
                                          choice.status,
                                          choice.status === "going"
                                            ? undefined
                                            : ev.myRsvp?.note,
                                        );
                                      }
                                    }}
                                  >
                                    {spinningThis ? (
                                      <Loader2
                                        aria-hidden
                                        className="size-3.5 shrink-0 animate-spin motion-reduce:animate-none"
                                      />
                                    ) : (
                                      <Icon
                                        aria-hidden
                                        className="size-3.5 shrink-0"
                                      />
                                    )}
                                    {choice.label}
                                  </Button>
                                );
                              })}
                              {myRsvpStatus ? (
                                <Button
                                  variant="ghost"
                                  size="sm"
                                  disabled={pendingRsvp}
                                  onClick={() => {
                                    const prevRsvp:
                                      | { status: RSVPStatus; note?: string }
                                      | undefined =
                                      myRsvpStatus === "going" ||
                                      myRsvpStatus === "maybe" ||
                                      myRsvpStatus === "not_going"
                                        ? {
                                            status: myRsvpStatus,
                                            note: ev.myRsvp?.note,
                                          }
                                        : undefined;
                                    void handleClearRsvp(eventId, prevRsvp);
                                  }}
                                >
                                  {clearRsvp.isPending &&
                                  clearRsvp.variables?.eventId === eventId ? (
                                    <Loader2
                                      aria-hidden
                                      className="size-3.5 shrink-0 animate-spin motion-reduce:animate-none"
                                    />
                                  ) : (
                                    <RotateCcw
                                      aria-hidden
                                      className="size-3.5 shrink-0"
                                    />
                                  )}
                                  {t("home.feeds.clearRsvp")}
                                </Button>
                              ) : null}
                              <span
                                role="status"
                                aria-live="polite"
                                className={
                                  noticeText
                                    ? "inline-flex items-center gap-1.5 text-xs font-medium text-primary"
                                    : "sr-only"
                                }
                              >
                                {noticeText}
                                {lastClearedRsvp[eventId] ? (
                                  <button
                                    type="button"
                                    disabled={pendingRsvp}
                                    onClick={() => {
                                      const prev = lastClearedRsvp[eventId];
                                      if (prev) {
                                        void handleRsvp(
                                          eventId,
                                          prev.status,
                                          prev.note,
                                        );
                                      }
                                    }}
                                    className="inline-flex min-h-11 items-center px-1.5 font-semibold underline hover:opacity-80"
                                  >
                                    {t("home.feeds.undoClearRsvp")}
                                  </button>
                                ) : null}
                              </span>
                            </div>
                          </div>
                          {rsvpNoteDraft?.eventId === eventId ? (
                            <form
                              className="flex flex-col gap-2 sm:flex-row sm:items-center"
                              onSubmit={(e) => {
                                e.preventDefault();
                                void handleRsvp(
                                  eventId,
                                  rsvpNoteDraft.status,
                                  rsvpNoteDraft.note,
                                );
                              }}
                            >
                              <input
                                ref={rsvpNoteInputRef}
                                type="text"
                                value={rsvpNoteDraft.note}
                                onChange={(e) =>
                                  setRsvpNoteDraft((prev) =>
                                    prev && prev.eventId === eventId
                                      ? { ...prev, note: e.target.value }
                                      : prev,
                                  )
                                }
                                onKeyDown={(e) => {
                                  if (e.key === "Escape") {
                                    setRsvpNoteDraft(null);
                                  }
                                }}
                                aria-label={t("home.feeds.rsvpNoteLabel")}
                                placeholder={t(
                                  "home.feeds.rsvpNotePlaceholder",
                                )}
                                disabled={pendingRsvp}
                                className="min-h-11 flex-1 rounded-lg border border-line bg-canvas px-3 text-base text-fg placeholder:text-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary sm:text-sm"
                              />
                              <div className="flex items-center gap-2">
                                <Button
                                  type="submit"
                                  variant="primary"
                                  size="sm"
                                  disabled={pendingRsvp}
                                >
                                  {pendingRsvp && upsertRsvp.isPending ? (
                                    <Loader2
                                      aria-hidden
                                      className="size-3.5 shrink-0 animate-spin motion-reduce:animate-none"
                                    />
                                  ) : null}
                                  {t("home.feeds.saveRsvpNote")}
                                </Button>
                                <Button
                                  type="button"
                                  variant="ghost"
                                  size="sm"
                                  disabled={pendingRsvp}
                                  onClick={() => setRsvpNoteDraft(null)}
                                >
                                  {t("home.feeds.cancelEdit")}
                                </Button>
                              </div>
                            </form>
                          ) : myRsvpStatus === "maybe" ||
                            myRsvpStatus === "not_going" ? (
                            <div className="flex flex-wrap items-center gap-2 text-xs text-muted">
                              {ev.myRsvp?.note ? (
                                <span>
                                  {t("home.feeds.rsvpNotePrefix")}{" "}
                                  {ev.myRsvp.note}
                                </span>
                              ) : null}
                              <button
                                type="button"
                                onClick={() => {
                                  setRsvpNoteDraft({
                                    eventId,
                                    status: myRsvpStatus,
                                    note: ev.myRsvp?.note ?? "",
                                  });
                                  window.setTimeout(
                                    () => rsvpNoteInputRef.current?.focus(),
                                    0,
                                  );
                                }}
                                className="inline-flex min-h-11 items-center px-1.5 font-medium text-primary hover:underline"
                              >
                                {ev.myRsvp?.note
                                  ? t("home.feeds.editRsvpNote")
                                  : t("home.feeds.addRsvpNote")}
                              </button>
                            </div>
                          ) : null}
                          {rsvpError?.eventId === eventId ? (
                            <p
                              role="alert"
                              className="text-xs font-medium text-danger-fg"
                            >
                              {rsvpError.message}
                            </p>
                          ) : null}
                        </div>
                      ) : ev.rsvpEnabled && myRsvpStatus ? (
                        <div className="flex flex-col gap-1.5 border-t border-line pt-3">
                          <div className="flex flex-wrap items-center gap-2">
                            <span className="text-xs font-medium text-muted">
                              {t("home.feeds.myRsvpStatusLabel")}
                            </span>
                            <Badge
                              tone={rsvpStatusMeta(myRsvpStatus).tone}
                              className="px-2.5 py-0.5 text-xs"
                            >
                              {rsvpStatusMeta(myRsvpStatus).label}
                            </Badge>
                          </div>
                          {ev.myRsvp?.note ? (
                            <p className="text-xs text-muted">
                              {t("home.feeds.rsvpNotePrefix")} {ev.myRsvp.note}
                            </p>
                          ) : null}
                        </div>
                      ) : null}
                    </Card>
                  );
                })}
              </div>
            ))}

            {eventsQuery.hasNextPage ? (
              <div className="flex justify-center pt-2">
                <Button
                  variant="outline"
                  disabled={eventsQuery.isFetchingNextPage}
                  onClick={() => void eventsQuery.fetchNextPage()}
                >
                  {eventsQuery.isFetchingNextPage ? (
                    <Loader2
                      aria-hidden
                      className="size-4 animate-spin motion-reduce:animate-none"
                    />
                  ) : null}
                  {t("home.feeds.loadMore")}
                </Button>
              </div>
            ) : null}
          </div>
        )}
      </section>

      <ConfirmDialog
        open={Boolean(declineTarget)}
        title={t("home.feeds.declineConfirmTitle")}
        description={t("home.feeds.declineConfirmDesc", {
          title: declineTarget?.title ?? "",
        })}
        confirmLabel={t("home.feeds.declineConfirmBtn")}
        confirmVariant="primary"
        pending={respondDuty.isPending}
        onCancel={() => {
          setDutyError(null);
          setDeclineTarget(null);
        }}
        onConfirm={() => {
          if (declineTarget) {
            const targetKey = `${declineTarget.eventId}-${declineTarget.petugasId}`;
            const hasOtherPending = pendingDuties.some(
              (d) => `${d.jadwal.id ?? ""}-${d.petugas.id ?? ""}` !== targetKey,
            );
            void handleDutyRespond(
              declineTarget.eventId,
              declineTarget.petugasId,
              "declined",
              hasOtherPending,
            );
          }
        }}
      >
        {declineTarget ? (
          <div className="mt-3 flex flex-col gap-2">
            <Link
              to={`/liturgi/${declineTarget.eventId}/petugas/${declineTarget.petugasId}/respond`}
              className={`${buttonClass("outline")} w-full sm:w-fit`}
              onClick={() => setDeclineTarget(null)}
            >
              {t("home.feeds.proposeSubstitute")} →
            </Link>
            {dutyError?.key ===
            `${declineTarget.eventId}-${declineTarget.petugasId}` ? (
              <p role="alert" className="text-xs font-medium text-danger-fg">
                {dutyError.message}
              </p>
            ) : null}
          </div>
        ) : null}
      </ConfirmDialog>
    </div>
  );
}
