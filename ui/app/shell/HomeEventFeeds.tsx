import { useQuery } from "@tanstack/react-query";
import {
  Calendar,
  Check,
  ChevronDown,
  ChevronRight,
  Loader2,
  RotateCcw,
} from "lucide-react";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";

import { useEvents } from "~/features/event/api/queries";
import type { EventResponse } from "~/features/event/api/types";
import {
  computeEventLifecycle,
  eventTypeLabel,
  formatEventRange,
  lifecycleMeta,
  rsvpStatusMeta,
  visibilityMeta,
} from "~/features/event/model";
import { useRespondLiturgiPetugasMemberFeed } from "~/features/liturgi/api/actions";
import {
  useActiveParoki,
  useLiturgiJadwalList,
} from "~/features/liturgi/api/queries";
import type {
  LiturgiJadwal,
  LiturgiPetugas,
} from "~/features/liturgi/api/types";
import {
  deriveAutoRsvpStatus,
  formatLiturgiRange,
  formatSubstituteLabel,
  getLiturgiBidangMeta,
  petugasStatusMeta,
} from "~/features/liturgi/model";
import { api, unwrapMeta } from "~/shared/api/client";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";

export { deriveAutoRsvpStatus };

/** Summarizes per-member attendance confirmation counts for an org duty row. */
export function summarizeMemberConfirmations(petugas: LiturgiPetugas): {
  confirmed: number;
  declined: number;
} {
  const list = petugas.memberConfirmations ?? [];
  let confirmed = 0;
  let declined = 0;
  for (const item of list) {
    if (item.status === "confirmed") confirmed += 1;
    else if (item.status === "declined") declined += 1;
  }
  return { confirmed, declined };
}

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
  return {
    pending: allPending.slice(0, maxVisible),
    settled: allSettled.slice(0, maxVisible),
  };
}

export interface UnifiedFeedItem {
  eventId: string;
  startAt?: string;
  endAt?: string;
  duties: MatchedDuty[];
  event?: EventResponse;
}

/** Merges and deduplicates event lists by id, preserving order. */
export function mergeFeedEvents(
  ...lists: ReadonlyArray<ReadonlyArray<EventResponse>>
): EventResponse[] {
  const seen = new Set<string>();
  const merged: EventResponse[] = [];
  for (const list of lists) {
    for (const ev of list) {
      if (ev.id) {
        if (seen.has(ev.id)) continue;
        seen.add(ev.id);
      }
      merged.push(ev);
    }
  }
  return merged;
}

/**
 * Merges active duties and upcoming events into one chronological feed,
 * deduplicating by `eventId` so an event with assigned duties renders as a single card.
 */
export function buildUnifiedFeedItems(
  activeDuties: MatchedDuty[],
  events: EventResponse[],
): UnifiedFeedItem[] {
  const byId = new Map<string, UnifiedFeedItem>();
  const unkeyed: UnifiedFeedItem[] = [];

  for (const duty of activeDuties) {
    const eventId = duty.jadwal.id ?? "";
    if (!eventId) {
      unkeyed.push({
        eventId: "",
        startAt: duty.jadwal.startAt,
        endAt: duty.jadwal.endAt,
        duties: [duty],
      });
      continue;
    }
    const existing = byId.get(eventId);
    if (existing) {
      existing.duties.push(duty);
    } else {
      byId.set(eventId, {
        eventId,
        startAt: duty.jadwal.startAt,
        endAt: duty.jadwal.endAt,
        duties: [duty],
      });
    }
  }

  for (const event of events) {
    const eventId = event.id ?? "";
    if (!eventId) {
      unkeyed.push({
        eventId: "",
        startAt: event.startAt,
        endAt: event.endAt,
        duties: [],
        event,
      });
      continue;
    }
    const existing = byId.get(eventId);
    if (existing) {
      existing.event = event;
      existing.startAt = existing.startAt ?? event.startAt;
      existing.endAt = existing.endAt ?? event.endAt;
    } else {
      byId.set(eventId, {
        eventId,
        startAt: event.startAt,
        endAt: event.endAt,
        duties: [],
        event,
      });
    }
  }

  const items = [...byId.values(), ...unkeyed];

  items.sort((a, b) => {
    const aMs = a.startAt ? Date.parse(a.startAt) : Number.NaN;
    const bMs = b.startAt ? Date.parse(b.startAt) : Number.NaN;
    const aValid = !Number.isNaN(aMs);
    const bValid = !Number.isNaN(bMs);
    if (aValid && bValid && aMs !== bMs) return aMs - bMs;
    if (aValid !== bValid) return aValid ? -1 : 1;
    const aHasDuty = a.duties.length > 0;
    const bHasDuty = b.duties.length > 0;
    if (aHasDuty !== bHasDuty) return aHasDuty ? -1 : 1;
    return 0;
  });

  return items;
}

export function HomeEventFeeds({
  meId,
  activeParokiId,
  needsParish,
}: HomeEventFeedsProps) {
  const { t } = useTranslation();
  const { data: activeParoki } = useActiveParoki();
  const respondMemberFeed = useRespondLiturgiPetugasMemberFeed();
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

  const orgEventsQuery = useEvents(
    {
      filter: {
        endFrom: nowIso,
        status: "scheduled",
        myOrgsOnly: true,
      },
      limit: HOME_EVENTS_LIMIT,
    },
    enabled,
  );

  const parokiEventsQuery = useEvents(
    {
      filter: {
        endFrom: nowIso,
        status: "scheduled",
        parokiWideOnly: true,
      },
      limit: HOME_EVENTS_LIMIT,
    },
    enabled,
  );

  const [showSettledDuties, setShowSettledDuties] = useState(false);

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
  const { pending: pendingDuties } = partitionDutiesForFeed(
    matchedDuties,
    MAX_VISIBLE_DUTIES,
  );
  const confirmedDuties = matchedDuties
    .filter((d) => d.petugas.status === "confirmed")
    .slice(0, MAX_VISIBLE_DUTIES);
  const allDeclinedDuties = matchedDuties.filter(
    (d) => d.petugas.status === "declined",
  );
  const totalDeclinedDuties = allDeclinedDuties.length;
  const settledDuties = allDeclinedDuties.slice(0, MAX_VISIBLE_DUTIES);

  const orgEventItems =
    orgEventsQuery.data?.pages.flatMap((page) => page.data ?? []) ?? [];
  const parokiEventItems =
    parokiEventsQuery.data?.pages.flatMap((page) => page.data ?? []) ?? [];
  const eventItems = mergeFeedEvents(orgEventItems, parokiEventItems);
  const unifiedItems = buildUnifiedFeedItems(
    [...pendingDuties, ...confirmedDuties],
    eventItems,
  );
  const horizonGroups = groupEventsByHorizon(unifiedItems, nowMs, timeZone);
  const horizonLabels: Record<EventHorizon, string> = {
    today: t("home.feeds.horizonToday"),
    thisWeek: t("home.feeds.horizonThisWeek"),
    upcoming: t("home.feeds.horizonUpcoming"),
  };
  const ongoingMeta = lifecycleMeta("ongoing");

  const resolveAssignedOrgName = (petugas: LiturgiPetugas) => {
    const assignedOrgId =
      (petugas.substituteOrgId && myOrgIds.has(petugas.substituteOrgId)
        ? petugas.substituteOrgId
        : undefined) ??
      (petugas.orgId && myOrgIds.has(petugas.orgId)
        ? petugas.orgId
        : undefined);
    return assignedOrgId ? myOrgNames.get(assignedOrgId) : undefined;
  };

  const handleMemberConfirmation = async (
    eventId: string,
    petugasId: string,
    nextStatus: "confirmed" | "declined",
    jadwal?: LiturgiJadwal,
  ) => {
    await respondMemberFeed.mutateAsync({
      eventId,
      petugasId,
      body: { status: nextStatus },
    });
    if (jadwal) {
      const autoRsvpStatus = deriveAutoRsvpStatus(jadwal, nextStatus);
      if (autoRsvpStatus) {
        await api
          .POST("/events/{id}/rsvp", {
            params: { path: { id: eventId } },
            body: { status: autoRsvpStatus },
          })
          .catch(() => undefined);
      }
    }
  };

  const renderDutyRow = (
    petugas: LiturgiPetugas,
    eventId: string,
    jadwal?: LiturgiJadwal,
  ) => {
    const petugasId = petugas.id ?? "";
    const bidang = getLiturgiBidangMeta(petugas.role);
    const statusMeta = petugasStatusMeta(petugas.status);
    const assignedOrgName = resolveAssignedOrgName(petugas);
    const substituteLabel = formatSubstituteLabel(petugas);
    const memberSummary = summarizeMemberConfirmations(petugas);
    const isSettled =
      petugas.status === "confirmed" || petugas.status === "declined";
    const metaParts = [
      `${bidang?.label ?? petugas.role}${petugas.slotLabel ? ` · ${petugas.slotLabel}` : ""}`,
      assignedOrgName
        ? t("home.feeds.assignedViaOrg", { org: assignedOrgName })
        : undefined,
      substituteLabel || undefined,
      petugas.orgId &&
      (memberSummary.confirmed > 0 || memberSummary.declined > 0)
        ? t("liturgi.petugasMemberSummary", memberSummary)
        : undefined,
    ].filter(Boolean);

    return (
      <div
        key={`${eventId}-${petugasId}`}
        className="flex flex-wrap items-center justify-between gap-2 border-t border-line pt-2.5"
      >
        <div className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
          <Badge tone={statusMeta.tone} className="px-2 py-0.5 text-xs">
            {statusMeta.label}
          </Badge>
          {petugas.myMemberConfirmation && (
            <Badge
              tone={
                petugas.myMemberConfirmation.status === "confirmed"
                  ? "success"
                  : "danger"
              }
              className="px-2 py-0.5 text-xs"
            >
              {petugas.myMemberConfirmation.status === "confirmed"
                ? t("liturgi.petugasMemberConfirmedBadge")
                : t("liturgi.petugasMemberDeclinedBadge")}
            </Badge>
          )}
          <span className="text-sm text-fg">{metaParts.join(" · ")}</span>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {petugas.canConfirmMember && eventId && petugasId ? (
            <>
              {petugas.myMemberConfirmation?.status !== "confirmed" && (
                <Button
                  type="button"
                  variant="primary"
                  disabled={respondMemberFeed.isPending}
                  onClick={() =>
                    void handleMemberConfirmation(
                      eventId,
                      petugasId,
                      "confirmed",
                      jadwal,
                    )
                  }
                  className="min-h-11 px-3.5 text-sm"
                >
                  <Check aria-hidden className="size-4" />
                  {t("liturgi.petugasMemberConfirmCta")}
                </Button>
              )}
              {petugas.myMemberConfirmation?.status !== "declined" && (
                <Button
                  type="button"
                  variant="outline"
                  disabled={respondMemberFeed.isPending}
                  onClick={() =>
                    void handleMemberConfirmation(
                      eventId,
                      petugasId,
                      "declined",
                      jadwal,
                    )
                  }
                  className="min-h-11 px-3.5 text-sm"
                >
                  {t("liturgi.petugasMemberDeclineCta")}
                </Button>
              )}
            </>
          ) : null}
          {petugas.canRespond && eventId && petugasId ? (
            <Link
              to={`/liturgi/${eventId}/petugas/${petugasId}/respond?returnTo=%2F`}
              className={`${buttonClass(isSettled ? "outline" : "primary")} min-h-11 px-3.5 text-sm`}
            >
              {isSettled
                ? t("home.feeds.changeDuty")
                : t("home.feeds.respondDuty")}
            </Link>
          ) : !petugas.canConfirmMember ? (
            <span className="text-xs text-muted">
              {t("home.feeds.dutyManagedHint")}
            </span>
          ) : null}
        </div>
      </div>
    );
  };

  const renderFeedCard = (item: UnifiedFeedItem) => {
    const { eventId, duties, event: ev } = item;
    const hasDuties = duties.length > 0;
    const primaryJadwal = duties[0]?.jadwal;
    const title = primaryJadwal?.title ?? ev?.title ?? "";
    const location = primaryJadwal?.location ?? ev?.location;
    const ongoing = isOngoing(item.startAt, item.endAt, nowMs);
    const hasPendingDuty = duties.some(
      (d) =>
        d.petugas.status !== "confirmed" && d.petugas.status !== "declined",
    );

    if (hasDuties) {
      const jenisLabel = ev?.jenis ? eventTypeLabel(ev.jenis) : "";
      const metaParts = [
        location,
        ev?.orgId
          ? ev.orgName || t("home.feeds.parishScope")
          : ev
            ? t("home.feeds.parishScope")
            : undefined,
        jenisLabel || undefined,
      ].filter(Boolean);

      return (
        <Card
          key={`feed-duty-${eventId}`}
          className={`flex flex-col gap-3 p-4 ${
            hasPendingDuty
              ? "border-primary/60 bg-primary/[0.06]"
              : "border-line bg-surface"
          }`}
        >
          <div className="flex flex-row items-start gap-3 sm:gap-4">
            {ev?.coverUrl ? (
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
                <p className="flex min-w-0 flex-1 flex-wrap items-center gap-x-1.5 gap-y-0.5 text-xs font-medium tabular-nums text-muted">
                  <span className="font-semibold text-primary">
                    {t("home.feeds.typeDuty")}
                  </span>
                  <span aria-hidden>·</span>
                  <span className="text-fg">
                    {formatLiturgiRange(item.startAt, item.endAt, timeZone)}
                  </span>
                </p>
                {ongoing ? (
                  <Badge
                    tone={ongoingMeta.tone}
                    className="px-2.5 py-0.5 text-xs"
                  >
                    {ongoingMeta.label}
                  </Badge>
                ) : null}
              </div>

              <div className="mt-1 flex flex-wrap items-baseline gap-x-3">
                <Link
                  to={`/liturgi/${eventId}`}
                  className="-my-2 inline-flex min-h-11 w-fit items-center rounded-sm text-base font-semibold leading-snug text-fg no-underline hover:text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
                >
                  {title}
                </Link>
                {ev ? (
                  <Link
                    to={`/event/${eventId}`}
                    className="-my-2 inline-flex min-h-11 items-center rounded-sm text-xs font-medium text-primary/85 no-underline hover:text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
                  >
                    {t("home.feeds.viewEventDetail")}
                  </Link>
                ) : null}
              </div>

              {metaParts.length > 0 ? (
                <p className="mt-1 text-sm text-muted">
                  {metaParts.join(" · ")}
                </p>
              ) : null}
            </div>
          </div>

          <div className="flex flex-col gap-2">
            {duties.map((d) => renderDutyRow(d.petugas, eventId, d.jadwal))}
          </div>
        </Card>
      );
    }

    if (!ev) return null;

    const myRsvpStatus = ev.myRsvp?.status;
    const jenisLabel = ev.jenis ? eventTypeLabel(ev.jenis) : "";
    const privateVis =
      ev.visibility === "private" ? visibilityMeta("private") : null;
    const eventMetaParts = [
      ev.location,
      ev.orgId
        ? ev.orgName || t("home.feeds.parishScope")
        : t("home.feeds.parishScope"),
      jenisLabel || undefined,
    ].filter(Boolean);

    return (
      <Card
        key={`feed-event-${eventId}`}
        className="flex flex-col gap-3 border-line bg-surface p-4"
      >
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
              <p className="flex min-w-0 flex-1 flex-wrap items-center gap-x-1.5 gap-y-0.5 text-xs font-medium tabular-nums text-muted">
                <span className="font-semibold text-accent">
                  {t("home.feeds.typeEvent")}
                </span>
                <span aria-hidden>·</span>
                <span className="text-fg">
                  {formatEventRange(ev.startAt, ev.endAt, timeZone)}
                </span>
              </p>
              {privateVis || ongoing ? (
                <div className="flex shrink-0 flex-wrap items-center gap-1.5">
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

            <div className="mt-1">
              <Link
                to={`/event/${eventId}`}
                className="-my-2 inline-flex min-h-11 w-fit items-center rounded-sm text-base font-semibold leading-snug text-fg no-underline hover:text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
              >
                {ev.title}
              </Link>
            </div>

            <p className="mt-1 text-sm text-muted">
              {eventMetaParts.join(" · ")}
            </p>
          </div>
        </div>

        {ev.rsvpEnabled && ev.rsvpOpen && ev.canRsvp && eventId ? (
          <div className="flex flex-wrap items-center justify-between gap-2 border-t border-line pt-2.5">
            <div className="flex flex-wrap items-center gap-2">
              {myRsvpStatus ? (
                <>
                  <span className="text-xs font-medium text-muted">
                    {t("home.feeds.myRsvpStatusLabel")}
                  </span>
                  <Badge
                    tone={rsvpStatusMeta(myRsvpStatus).tone}
                    className="px-2 py-0.5 text-xs"
                  >
                    {rsvpStatusMeta(myRsvpStatus).label}
                  </Badge>
                </>
              ) : (
                <span className="text-xs text-muted">
                  {t("event.rsvpUnresponded")}
                </span>
              )}
            </div>
            <Link
              to={`/event/${eventId}/rsvp?returnTo=%2F`}
              className={`${buttonClass(myRsvpStatus ? "outline" : "primary")} min-h-11 px-3.5 text-sm`}
            >
              {myRsvpStatus
                ? t("home.feeds.changeRsvp")
                : t("home.feeds.fillRsvp")}
            </Link>
          </div>
        ) : ev.rsvpEnabled && myRsvpStatus ? (
          <div className="flex flex-wrap items-center gap-2 border-t border-line pt-2.5">
            <span className="text-xs font-medium text-muted">
              {t("home.feeds.myRsvpStatusLabel")}
            </span>
            <Badge
              tone={rsvpStatusMeta(myRsvpStatus).tone}
              className="px-2 py-0.5 text-xs"
            >
              {rsvpStatusMeta(myRsvpStatus).label}
            </Badge>
          </div>
        ) : null}
      </Card>
    );
  };

  const renderDeclinedDutyCard = ({ jadwal, petugas }: MatchedDuty) => {
    const eventId = jadwal.id ?? "";
    const ongoing = isOngoing(jadwal.startAt, jadwal.endAt, nowMs);
    return (
      <Card
        key={`declined-${eventId}-${petugas.id ?? ""}`}
        className="flex flex-col gap-3 border-line bg-surface p-4"
      >
        <div className="flex flex-wrap items-start justify-between gap-2">
          <p className="flex min-w-0 flex-1 flex-wrap items-center gap-x-1.5 gap-y-0.5 text-xs font-medium tabular-nums text-muted">
            <span className="font-semibold text-primary">
              {t("home.feeds.typeDuty")}
            </span>
            <span aria-hidden>·</span>
            <span className="text-fg">
              {formatLiturgiRange(jadwal.startAt, jadwal.endAt, timeZone)}
            </span>
          </p>
          {ongoing ? (
            <Badge tone={ongoingMeta.tone} className="px-2.5 py-0.5 text-xs">
              {ongoingMeta.label}
            </Badge>
          ) : null}
        </div>
        <Link
          to={`/liturgi/${eventId}`}
          className="-my-2 inline-flex min-h-11 w-fit items-center rounded-sm text-base font-semibold leading-snug text-fg no-underline hover:text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
        >
          {jadwal.title}
        </Link>
        {renderDutyRow(petugas, eventId, jadwal)}
      </Card>
    );
  };

  const eventsLoading = orgEventsQuery.isLoading || parokiEventsQuery.isLoading;
  const eventsError = orgEventsQuery.isError || parokiEventsQuery.isError;
  const hasMoreEvents =
    orgEventsQuery.hasNextPage || parokiEventsQuery.hasNextPage;
  const fetchingMoreEvents =
    orgEventsQuery.isFetchingNextPage || parokiEventsQuery.isFetchingNextPage;

  const dutiesLoading =
    dutiesQuery.isLoading || (myOrgsQuery.isLoading && !myOrgsQuery.isError);
  const feedLoading =
    (dutiesLoading && jadwalItems.length === 0) ||
    (eventsLoading && eventItems.length === 0) ||
    (dutiesLoading && unifiedItems.length === 0 && settledDuties.length === 0);

  const failedParts = [
    dutiesQuery.isError ? t("home.feeds.dutiesError") : null,
    eventsError ? t("home.feeds.eventsError") : null,
    myOrgsQuery.isError ? t("home.feeds.orgDutiesError") : null,
  ].filter(Boolean);

  const handleRetryFailedQueries = () => {
    if (dutiesQuery.isError) void dutiesQuery.refetch();
    if (orgEventsQuery.isError) void orgEventsQuery.refetch();
    if (parokiEventsQuery.isError) void parokiEventsQuery.refetch();
    if (myOrgsQuery.isError) void myOrgsQuery.refetch();
  };

  const handleLoadMoreEvents = () => {
    if (orgEventsQuery.hasNextPage) void orgEventsQuery.fetchNextPage();
    if (parokiEventsQuery.hasNextPage) void parokiEventsQuery.fetchNextPage();
  };

  return (
    <div className="flex flex-col gap-8">
      <section
        aria-label={t("home.feeds.unifiedTitle")}
        className="flex flex-col gap-3"
      >
        <div className="flex flex-wrap items-center justify-between gap-x-3 gap-y-1">
          <h2 className="text-xs font-semibold uppercase tracking-wider text-muted">
            {t("home.feeds.unifiedTitle")}
          </h2>
          <div className="flex flex-wrap items-center gap-x-3 gap-y-0 text-xs font-semibold">
            {totalPendingDuties > 0 ? (
              <>
                <Link
                  to="/liturgi?assignedToMe=1"
                  className="inline-flex min-h-11 items-center rounded-sm text-primary no-underline hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
                >
                  {t("home.feeds.viewAllDuties", { count: totalPendingDuties })}
                </Link>
                <span aria-hidden className="hidden text-line sm:inline">
                  ·
                </span>
              </>
            ) : null}
            <Link
              to="/liturgi"
              className="inline-flex min-h-11 items-center rounded-sm text-primary no-underline hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
            >
              {t("home.feeds.viewSchedule")}
            </Link>
            <span aria-hidden className="hidden text-line sm:inline">
              ·
            </span>
            <Link
              to="/event"
              className="inline-flex min-h-11 items-center rounded-sm text-primary no-underline hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
            >
              {t("home.feeds.browseEvents")}
            </Link>
          </div>
        </div>

        {failedParts.length > 0 ? (
          <div
            role="alert"
            className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
          >
            <span>
              {t("home.feeds.partialLoadError", {
                parts: failedParts.join(", "),
              })}
            </span>
            <Button
              variant="outline"
              onClick={handleRetryFailedQueries}
              className="border-danger/30 bg-danger/10 text-danger-fg hover:bg-danger/20"
            >
              <RotateCcw aria-hidden className="size-3.5" />
              {t("home.retry")}
            </Button>
          </div>
        ) : null}

        {feedLoading ? (
          <div
            role="status"
            aria-busy="true"
            aria-label={t("home.feeds.loading")}
            className="flex flex-col gap-3"
          >
            {[1, 2].map((n) => (
              <div
                key={n}
                className="h-32 animate-pulse rounded-xl border border-line bg-surface motion-reduce:animate-none"
              />
            ))}
          </div>
        ) : unifiedItems.length === 0 &&
          settledDuties.length === 0 &&
          !dutiesQuery.isError &&
          !eventsError ? (
          <Card className="flex flex-col items-center gap-2 p-6 text-center text-sm text-muted">
            <Calendar aria-hidden className="size-6 text-muted/70" />
            <p>{t("home.feeds.unifiedEmpty")}</p>
          </Card>
        ) : (
          <div className="flex flex-col gap-6">
            {horizonGroups.map((group) => (
              <div key={group.horizon} className="flex flex-col gap-3">
                <h3 className="text-sm font-semibold text-fg">
                  {horizonLabels[group.horizon]}
                </h3>
                {group.items.map(renderFeedCard)}
              </div>
            ))}

            {totalPendingDuties > pendingDuties.length ? (
              <Link
                to="/liturgi?assignedToMe=1"
                className="inline-flex min-h-11 w-fit items-center rounded-sm text-xs font-semibold text-primary no-underline hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
              >
                {t("home.feeds.pendingDutiesOverflow", {
                  count: totalPendingDuties - pendingDuties.length,
                })}{" "}
                →
              </Link>
            ) : null}

            {totalPendingDuties === 0 &&
            (confirmedDuties.length > 0 || settledDuties.length > 0) ? (
              <p className="flex items-center gap-1.5 text-sm text-muted">
                <Check aria-hidden className="size-4 shrink-0 text-primary" />
                {t("home.feeds.allDutiesAnswered")}
              </p>
            ) : null}

            {settledDuties.length > 0 ? (
              <div className="flex flex-col gap-2">
                <button
                  type="button"
                  aria-expanded={showSettledDuties}
                  onClick={() => setShowSettledDuties((prev) => !prev)}
                  className="inline-flex min-h-11 w-fit items-center gap-1.5 rounded-md text-xs font-semibold text-muted hover:text-fg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
                >
                  {showSettledDuties ? (
                    <ChevronDown aria-hidden className="size-4" />
                  ) : (
                    <ChevronRight aria-hidden className="size-4" />
                  )}
                  {totalDeclinedDuties > settledDuties.length
                    ? t("home.feeds.settledDutiesToggleCapped", {
                        visible: settledDuties.length,
                        total: totalDeclinedDuties,
                      })
                    : t("home.feeds.settledDutiesToggle", {
                        count: settledDuties.length,
                      })}
                </button>
                {showSettledDuties ? (
                  <div className="flex flex-col gap-3">
                    {settledDuties.map(renderDeclinedDutyCard)}
                  </div>
                ) : null}
              </div>
            ) : null}

            {hasMoreEvents ? (
              <div className="flex justify-center pt-2">
                <Button
                  variant="outline"
                  disabled={fetchingMoreEvents}
                  onClick={handleLoadMoreEvents}
                >
                  {fetchingMoreEvents ? (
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
    </div>
  );
}
