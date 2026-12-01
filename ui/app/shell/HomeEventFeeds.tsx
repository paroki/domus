import { useQuery } from "@tanstack/react-query";
import {
  Calendar,
  Check,
  ChevronDown,
  ChevronRight,
  HelpCircle,
  Loader2,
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
import type { EventResponse } from "~/features/event/api/types";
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

const RSVP_CHOICES: ReadonlyArray<{
  status: RSVPStatus;
  labelKey:
    | "home.feeds.rsvpGoing"
    | "home.feeds.rsvpMaybe"
    | "home.feeds.rsvpNotGoing";
  icon: typeof Check;
  activeClass: string;
}> = [
  {
    status: "going",
    labelKey: "home.feeds.rsvpGoing",
    icon: Check,
    activeClass:
      "border-success-fg bg-success-bg text-success-fg hover:bg-success-bg/85",
  },
  {
    status: "maybe",
    labelKey: "home.feeds.rsvpMaybe",
    icon: HelpCircle,
    activeClass:
      "border-warning-fg bg-warning-bg text-warning-fg hover:bg-warning-bg/85",
  },
  {
    status: "not_going",
    labelKey: "home.feeds.rsvpNotGoing",
    icon: X,
    activeClass:
      "border-danger-fg bg-danger-bg text-danger-fg hover:bg-danger-bg/85",
  },
];

function choiceButtonClass(active: boolean, activeClass: string): string {
  return `inline-flex min-h-11 items-center gap-1.5 rounded-lg border px-3.5 text-sm font-semibold transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary disabled:cursor-not-allowed disabled:opacity-50 ${
    active
      ? activeClass
      : "border-line bg-canvas/60 text-fg hover:border-primary/40 hover:bg-fg/5"
  }`;
}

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

export type UnifiedFeedItem =
  | { kind: "duty"; startAt?: string; endAt?: string; duty: MatchedDuty }
  | { kind: "event"; startAt?: string; endAt?: string; event: EventResponse };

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

/** Merges pending duties and upcoming events into a single chronological feed. */
export function buildUnifiedFeedItems(
  pendingDuties: MatchedDuty[],
  events: EventResponse[],
): UnifiedFeedItem[] {
  const items: UnifiedFeedItem[] = [
    ...pendingDuties.map(
      (duty): UnifiedFeedItem => ({
        kind: "duty",
        startAt: duty.jadwal.startAt,
        endAt: duty.jadwal.endAt,
        duty,
      }),
    ),
    ...events.map(
      (event): UnifiedFeedItem => ({
        kind: "event",
        startAt: event.startAt,
        endAt: event.endAt,
        event,
      }),
    ),
  ];

  items.sort((a, b) => {
    const aMs = a.startAt ? Date.parse(a.startAt) : Number.NaN;
    const bMs = b.startAt ? Date.parse(b.startAt) : Number.NaN;
    const aValid = !Number.isNaN(aMs);
    const bValid = !Number.isNaN(bMs);
    if (aValid && bValid && aMs !== bMs) return aMs - bMs;
    if (aValid !== bValid) return aValid ? -1 : 1;
    if (a.kind !== b.kind) return a.kind === "duty" ? -1 : 1;
    return 0;
  });

  return items;
}

/** Derives the automatic event RSVP status matching a duty confirmation or decline. */
export function deriveAutoRsvpStatus(
  jadwal: Pick<LiturgiJadwal, "rsvpEnabled" | "rsvpOpen" | "myRsvp">,
  dutyStatus: "confirmed" | "declined",
): RSVPStatus | null {
  if (!jadwal.rsvpEnabled || !jadwal.rsvpOpen) return null;
  const target: RSVPStatus = dutyStatus === "confirmed" ? "going" : "not_going";
  if (jadwal.myRsvp?.status === target) return null;
  return target;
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

  const respondDuty = useRespondLiturgiPetugasFeed();
  const upsertRsvp = useUpsertEventRSVP();
  const clearRsvp = useClearEventRSVP();
  const [dutyErrors, setDutyErrors] = useState<Record<string, string>>({});
  const [savedDutyKeys, setSavedDutyKeys] = useState<Set<string>>(
    () => new Set(),
  );
  const [autoRsvpWarnings, setAutoRsvpWarnings] = useState<
    Record<string, string>
  >({});
  const [dutyBanner, setDutyBanner] = useState<{
    key: string;
    eventId: string;
    message: string;
    warning?: string;
  } | null>(null);
  const [editingDutyKey, setEditingDutyKey] = useState<string | null>(null);
  const [showSettledDuties, setShowSettledDuties] = useState(false);
  const [rsvpErrors, setRsvpErrors] = useState<Record<string, string>>({});
  const [rsvpNotice, setRsvpNotice] = useState<Record<string, string>>({});
  const [lastClearedRsvp, setLastClearedRsvp] = useState<
    Record<string, { status: RSVPStatus; note?: string }>
  >({});
  const [rsvpNoteDrafts, setRsvpNoteDrafts] = useState<
    Record<string, { status: "maybe" | "not_going"; note: string }>
  >({});
  const [declineTarget, setDeclineTarget] = useState<{
    jadwal: LiturgiJadwal;
    petugasId: string;
  } | null>(null);
  const pendingConfirmRefs = useRef<Record<string, HTMLButtonElement | null>>(
    {},
  );
  const dutyEditRefs = useRef<Record<string, HTMLButtonElement | null>>({});
  const settledToggleRef = useRef<HTMLButtonElement | null>(null);
  const dutyBannerRef = useRef<HTMLDivElement | null>(null);
  const rsvpNoteInputRefs = useRef<Record<string, HTMLInputElement | null>>({});
  const rsvpNoteTriggerRefs = useRef<Record<string, HTMLButtonElement | null>>(
    {},
  );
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
      setAutoRsvpWarnings((prev) => {
        if (!(key in prev)) return prev;
        const { [key]: _, ...rest } = prev;
        return rest;
      });
    }, 8000);
  }

  function scheduleClearDutyBanner() {
    const timerKey = "dutyBanner";
    if (noticeTimersRef.current[timerKey]) {
      window.clearTimeout(noticeTimersRef.current[timerKey]);
    }
    noticeTimersRef.current[timerKey] = window.setTimeout(() => {
      setDutyBanner(null);
    }, 12_000);
  }

  function scheduleClearRsvpNotice(eventId: string, delayMs = 8000) {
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
    jadwal: LiturgiJadwal,
    petugasId: string,
    status: "confirmed" | "declined",
    hasOtherPending: boolean,
  ) {
    const eventId = jadwal.id ?? "";
    const key = `${eventId}-${petugasId}`;
    setDutyErrors((prev) => {
      if (!(key in prev)) return prev;
      const { [key]: _, ...rest } = prev;
      return rest;
    });
    try {
      await respondDuty.mutateAsync({
        eventId,
        petugasId,
        body: { status },
      });
      setAutoRsvpWarnings((prev) => {
        if (!(key in prev)) return prev;
        const { [key]: _, ...rest } = prev;
        return rest;
      });
      const autoRsvpStatus = deriveAutoRsvpStatus(jadwal, status);
      let autoRsvpWarning: string | undefined;
      if (autoRsvpStatus) {
        try {
          await upsertRsvp.mutateAsync({
            eventId,
            body: { status: autoRsvpStatus },
          });
        } catch {
          // ponytail: best-effort auto-RSVP; surface non-blocking hint while duty succeeds
          autoRsvpWarning = t("home.feeds.autoRsvpSyncFailed");
          setAutoRsvpWarnings((prev) => ({
            ...prev,
            [key]: autoRsvpWarning as string,
          }));
        }
      }
      const autoRsvpConfirmed =
        status === "confirmed" && Boolean(autoRsvpStatus) && !autoRsvpWarning;
      setSavedDutyKeys((prev) => new Set(prev).add(key));
      scheduleClearDutyNotice(key);
      setDutyBanner({
        key,
        eventId,
        message:
          status === "confirmed"
            ? autoRsvpConfirmed
              ? t("home.feeds.dutyConfirmedAutoRsvpNotice")
              : t("home.feeds.dutyConfirmedNotice")
            : t("home.feeds.dutyDeclinedNotice"),
        warning: autoRsvpWarning,
      });
      scheduleClearDutyBanner();
      setEditingDutyKey(null);
      setDeclineTarget(null);
      window.setTimeout(() => {
        if (status === "confirmed") {
          dutyEditRefs.current[key]?.focus();
          return;
        }
        if (hasOtherPending) {
          const nextPendingBtn = Object.entries(
            pendingConfirmRefs.current,
          ).find(([k, el]) => k !== key && el !== null)?.[1];
          if (nextPendingBtn) {
            nextPendingBtn.focus();
            return;
          }
        }
        if (!showSettledDuties) {
          settledToggleRef.current?.focus();
          return;
        }
        dutyEditRefs.current[key]?.focus();
      }, 0);
    } catch (err) {
      setDutyErrors((prev) => ({
        ...prev,
        [key]: resolveLiturgiError(err) || t("home.feeds.actionError"),
      }));
    }
  }

  function closeRsvpNoteDraft(eventId: string) {
    setRsvpNoteDrafts((prev) => {
      if (!(eventId in prev)) return prev;
      const { [eventId]: _, ...rest } = prev;
      return rest;
    });
    window.setTimeout(() => {
      rsvpNoteTriggerRefs.current[eventId]?.focus();
    }, 0);
  }

  async function handleRsvp(
    eventId: string,
    status: RSVPStatus,
    note?: string,
  ) {
    setRsvpErrors((prev) => {
      if (!(eventId in prev)) return prev;
      const { [eventId]: _, ...rest } = prev;
      return rest;
    });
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
      setRsvpNoteDrafts((prev) => {
        if (!(eventId in prev)) return prev;
        const { [eventId]: _, ...rest } = prev;
        return rest;
      });
      setRsvpNotice((prev) => ({
        ...prev,
        [eventId]: t("home.feeds.savedStatus"),
      }));
      scheduleClearRsvpNotice(eventId);
    } catch (err) {
      setRsvpErrors((prev) => ({
        ...prev,
        [eventId]: resolveEventError(err) || t("home.feeds.actionError"),
      }));
    }
  }

  async function handleClearRsvp(
    eventId: string,
    prevRsvp?: { status: RSVPStatus; note?: string },
  ) {
    setRsvpErrors((prev) => {
      if (!(eventId in prev)) return prev;
      const { [eventId]: _, ...rest } = prev;
      return rest;
    });
    try {
      await clearRsvp.mutateAsync({ eventId });
      setRsvpNoteDrafts((prev) => {
        if (!(eventId in prev)) return prev;
        const { [eventId]: _, ...rest } = prev;
        return rest;
      });
      if (prevRsvp) {
        setLastClearedRsvp((prev) => ({ ...prev, [eventId]: prevRsvp }));
      }
      setRsvpNotice((prev) => ({
        ...prev,
        [eventId]: t("home.feeds.clearedStatus"),
      }));
      scheduleClearRsvpNotice(eventId, prevRsvp ? 12_000 : 8000);
    } catch (err) {
      setRsvpErrors((prev) => ({
        ...prev,
        [eventId]: resolveEventError(err) || t("home.feeds.actionError"),
      }));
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
    const showAutoRsvpHint =
      !isSettled && Boolean(deriveAutoRsvpStatus(jadwal, "confirmed"));
    const dutyMetaParts = [
      `${bidang?.label ?? petugas.role}${petugas.slotLabel ? ` · ${petugas.slotLabel}` : ""}`,
      jadwal.location,
      assignedOrgName
        ? t("home.feeds.assignedViaOrg", { org: assignedOrgName })
        : undefined,
    ].filter(Boolean);

    return (
      <Card
        key={`duty-${dutyKey}`}
        className={`flex flex-col gap-3 p-4 ${
          !isSettled
            ? "border-primary/60 bg-primary/[0.06]"
            : "border-line bg-surface"
        }`}
      >
        <div className="min-w-0">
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
            <div className="flex shrink-0 flex-wrap items-center gap-1.5">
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

          <Link
            to={`/liturgi/${eventId}`}
            className="inline-flex min-h-11 w-fit items-center rounded-sm py-1 text-base font-semibold text-fg no-underline hover:text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
          >
            {jadwal.title}
          </Link>

          <p className="mt-1 text-sm text-muted">{dutyMetaParts.join(" · ")}</p>
        </div>

        {petugas.canRespond && eventId && petugasId ? (
          <div className="flex flex-col gap-2 border-t border-line pt-3">
            {showActions ? (
              <>
                <div
                  role="group"
                  aria-label={t("home.feeds.dutyActionsLabel", {
                    title: jadwal.title ?? "",
                  })}
                  className="flex flex-wrap items-center gap-2"
                >
                  <Button
                    ref={(el) => {
                      pendingConfirmRefs.current[dutyKey] = isSettled
                        ? null
                        : el;
                    }}
                    variant={isSettled ? "outline" : "primary"}
                    aria-pressed={
                      editingDutyKey === dutyKey
                        ? petugas.status === "confirmed"
                        : undefined
                    }
                    className={
                      editingDutyKey === dutyKey &&
                      petugas.status === "confirmed"
                        ? "border-primary bg-primary/10 text-primary hover:bg-primary/15"
                        : undefined
                    }
                    disabled={pendingThis}
                    onClick={() => {
                      if (petugas.status === "confirmed") {
                        setEditingDutyKey(null);
                        return;
                      }
                      void handleDutyRespond(
                        jadwal,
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
                    aria-pressed={
                      editingDutyKey === dutyKey
                        ? petugas.status === "declined"
                        : undefined
                    }
                    className={
                      editingDutyKey === dutyKey &&
                      petugas.status === "declined"
                        ? "border-danger-fg bg-danger-bg text-danger-fg hover:bg-danger-bg/85"
                        : "border-line text-fg hover:border-primary/40 hover:bg-fg/5"
                    }
                    onClick={() => {
                      if (petugas.status === "declined") {
                        setEditingDutyKey(null);
                        return;
                      }
                      setDutyErrors((prev) => {
                        if (!(dutyKey in prev)) return prev;
                        const { [dutyKey]: _, ...rest } = prev;
                        return rest;
                      });
                      setDeclineTarget({
                        jadwal,
                        petugasId,
                      });
                    }}
                  >
                    {t("home.feeds.declineDuty")}
                  </Button>
                  {isSettled ? (
                    <Link
                      to={`/liturgi/${eventId}/petugas/${petugasId}/respond`}
                      className={buttonClass("ghost")}
                    >
                      {t("home.feeds.proposeSubstitute")}
                    </Link>
                  ) : null}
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
                {showAutoRsvpHint ? (
                  <p className="text-xs text-muted">
                    {t("home.feeds.autoRsvpHint")}
                  </p>
                ) : null}
              </>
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
            {savedDutyKeys.has(dutyKey) ? (
              <span className="text-xs font-medium text-primary">
                {t("home.feeds.savedStatus")}
              </span>
            ) : null}
            {autoRsvpWarnings[dutyKey] ? (
              <p className="flex flex-wrap items-center gap-x-2 text-xs font-medium text-warning-fg">
                <span>{autoRsvpWarnings[dutyKey]}</span>
                <Link
                  to={`/event/${eventId}`}
                  className="inline-flex min-h-11 items-center rounded-sm underline hover:opacity-80 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
                >
                  {t("home.feeds.openEventPage")}
                </Link>
              </p>
            ) : null}
            {dutyErrors[dutyKey] &&
            (declineTarget?.jadwal.id !== eventId ||
              declineTarget?.petugasId !== petugasId) ? (
              <p role="alert" className="text-xs font-medium text-danger-fg">
                {dutyErrors[dutyKey]}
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

  const renderEventCard = (ev: EventResponse) => {
    const eventId = ev.id ?? "";
    const ongoing = isOngoing(ev.startAt, ev.endAt, nowMs);
    const myRsvpStatus = ev.myRsvp?.status;
    const pendingRsvp =
      (upsertRsvp.isPending && upsertRsvp.variables?.eventId === eventId) ||
      (clearRsvp.isPending && clearRsvp.variables?.eventId === eventId);

    const jenisLabel = ev.jenis ? eventTypeLabel(ev.jenis) : "";
    const privateVis =
      ev.visibility === "private" ? visibilityMeta("private") : null;
    const noticeText = rsvpNotice[eventId] ?? "";
    const noteDraft = rsvpNoteDrafts[eventId];
    const eventMetaParts = [
      ev.location,
      ev.orgId
        ? ev.orgName || t("home.feeds.parishScope")
        : t("home.feeds.parishScope"),
      jenisLabel || undefined,
    ].filter(Boolean);

    return (
      <Card
        key={`event-${eventId}`}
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

            <Link
              to={`/event/${eventId}`}
              className="inline-flex min-h-11 w-fit items-center rounded-sm py-1 text-base font-semibold text-fg no-underline hover:text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
            >
              {ev.title}
            </Link>

            <p className="mt-1 text-sm text-muted">
              {eventMetaParts.join(" · ")}
            </p>
          </div>
        </div>

        {ev.rsvpEnabled && ev.rsvpOpen && ev.canRsvp && eventId ? (
          <div className="flex flex-col gap-2 border-t border-line pt-2.5">
            <div
              role="group"
              aria-label={t("home.feeds.rsvpGroupLabel", {
                title: ev.title ?? "",
              })}
              className="flex flex-wrap items-center gap-2"
            >
              {RSVP_CHOICES.map((choice) => {
                const Icon = choice.icon;
                const active = myRsvpStatus === choice.status;
                const spinningThis =
                  pendingRsvp &&
                  upsertRsvp.isPending &&
                  upsertRsvp.variables?.body?.status === choice.status;
                return (
                  <button
                    key={choice.status}
                    type="button"
                    disabled={pendingRsvp}
                    aria-pressed={active}
                    className={choiceButtonClass(active, choice.activeClass)}
                    onClick={() => {
                      if (active) {
                        void handleClearRsvp(eventId, {
                          status: choice.status,
                          note: ev.myRsvp?.note,
                        });
                        return;
                      }
                      if (choice.status === "going") {
                        setRsvpNoteDrafts((prev) => {
                          if (!(eventId in prev)) return prev;
                          const { [eventId]: _, ...rest } = prev;
                          return rest;
                        });
                      }
                      void handleRsvp(
                        eventId,
                        choice.status,
                        choice.status === "going" ? undefined : ev.myRsvp?.note,
                      );
                    }}
                  >
                    {spinningThis ? (
                      <Loader2
                        aria-hidden
                        className="size-3.5 shrink-0 animate-spin motion-reduce:animate-none"
                      />
                    ) : (
                      <Icon aria-hidden className="size-3.5 shrink-0" />
                    )}
                    {t(choice.labelKey)}
                  </button>
                );
              })}
            </div>

            {myRsvpStatus || noticeText || lastClearedRsvp[eventId] ? (
              <div className="flex flex-wrap items-center gap-2">
                {(myRsvpStatus === "maybe" || myRsvpStatus === "not_going") &&
                !noteDraft ? (
                  <button
                    ref={(el) => {
                      rsvpNoteTriggerRefs.current[eventId] = el;
                    }}
                    type="button"
                    onClick={() => {
                      setRsvpNoteDrafts((prev) => ({
                        ...prev,
                        [eventId]: {
                          status: myRsvpStatus,
                          note: ev.myRsvp?.note ?? "",
                        },
                      }));
                      window.setTimeout(
                        () => rsvpNoteInputRefs.current[eventId]?.focus(),
                        0,
                      );
                    }}
                    className="inline-flex min-h-11 items-center rounded-md px-2.5 text-xs font-medium text-primary transition-colors hover:bg-primary/10 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
                  >
                    {ev.myRsvp?.note
                      ? t("home.feeds.editRsvpNote")
                      : t("home.feeds.addRsvpNote")}
                  </button>
                ) : null}

                {myRsvpStatus ? (
                  <button
                    type="button"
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
                    className="inline-flex min-h-11 items-center gap-1 rounded-md px-2.5 text-xs font-medium text-muted transition-colors hover:bg-fg/5 hover:text-fg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary disabled:cursor-not-allowed disabled:opacity-50"
                  >
                    {clearRsvp.isPending &&
                    clearRsvp.variables?.eventId === eventId ? (
                      <Loader2
                        aria-hidden
                        className="size-3 shrink-0 animate-spin motion-reduce:animate-none"
                      />
                    ) : (
                      <RotateCcw aria-hidden className="size-3 shrink-0" />
                    )}
                    {t("home.feeds.clearRsvp")}
                  </button>
                ) : null}

                <span
                  role="status"
                  aria-live="polite"
                  className={
                    noticeText ? "text-xs font-medium text-primary" : "sr-only"
                  }
                >
                  {noticeText}
                </span>

                {lastClearedRsvp[eventId] ? (
                  <button
                    type="button"
                    disabled={pendingRsvp}
                    onClick={() => {
                      const prev = lastClearedRsvp[eventId];
                      if (prev) {
                        void handleRsvp(eventId, prev.status, prev.note);
                      }
                    }}
                    className="inline-flex min-h-11 items-center rounded-md px-2.5 text-xs font-semibold text-primary underline hover:opacity-80 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
                  >
                    {t("home.feeds.undoClearRsvp")}
                  </button>
                ) : null}
              </div>
            ) : null}

            {noteDraft ? (
              <form
                className="flex flex-col gap-2 pt-1 sm:flex-row sm:items-center"
                onSubmit={(e) => {
                  e.preventDefault();
                  void handleRsvp(eventId, noteDraft.status, noteDraft.note);
                }}
              >
                <input
                  ref={(el) => {
                    rsvpNoteInputRefs.current[eventId] = el;
                  }}
                  type="text"
                  value={noteDraft.note}
                  onChange={(e) =>
                    setRsvpNoteDrafts((prev) => {
                      const current = prev[eventId];
                      if (!current) return prev;
                      return {
                        ...prev,
                        [eventId]: { ...current, note: e.target.value },
                      };
                    })
                  }
                  onKeyDown={(e) => {
                    if (e.key === "Escape") {
                      closeRsvpNoteDraft(eventId);
                    }
                  }}
                  aria-label={t("home.feeds.rsvpNoteLabel")}
                  placeholder={t("home.feeds.rsvpNotePlaceholder")}
                  maxLength={200}
                  disabled={pendingRsvp}
                  className="h-11 flex-1 rounded-md border border-line bg-canvas px-3 text-base text-fg placeholder:text-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary sm:text-sm"
                />
                <div className="flex items-center gap-2">
                  <Button
                    type="submit"
                    variant="primary"
                    disabled={pendingRsvp}
                    className="min-h-11 px-4"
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
                    disabled={pendingRsvp}
                    onClick={() => closeRsvpNoteDraft(eventId)}
                    className="min-h-11 px-3"
                  >
                    {t("home.feeds.cancelEdit")}
                  </Button>
                </div>
              </form>
            ) : ev.myRsvp?.note &&
              (myRsvpStatus === "maybe" || myRsvpStatus === "not_going") ? (
              <p className="text-xs text-muted">
                {t("home.feeds.rsvpNotePrefix")} {ev.myRsvp.note}
              </p>
            ) : null}

            {rsvpErrors[eventId] ? (
              <p role="alert" className="text-xs font-medium text-danger-fg">
                {rsvpErrors[eventId]}
              </p>
            ) : null}
          </div>
        ) : ev.rsvpEnabled && myRsvpStatus ? (
          <div className="flex flex-col gap-1 border-t border-line pt-2.5">
            <div className="flex flex-wrap items-center gap-2">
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
            {ev.myRsvp?.note ? (
              <p className="text-xs text-muted">
                {t("home.feeds.rsvpNotePrefix")} {ev.myRsvp.note}
              </p>
            ) : null}
          </div>
        ) : null}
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
    (dutiesLoading && eventsLoading) ||
    ((dutiesLoading || eventsLoading) &&
      unifiedItems.length === 0 &&
      settledDuties.length === 0);

  const failedParts = [
    myOrgsQuery.isError ? t("home.feeds.orgDutiesError") : null,
    dutiesQuery.isError ? t("home.feeds.dutiesError") : null,
    eventsError ? t("home.feeds.eventsError") : null,
  ].filter((p): p is string => Boolean(p));

  const handleRetryFailedQueries = () => {
    if (myOrgsQuery.isError) void myOrgsQuery.refetch();
    if (dutiesQuery.isError) void dutiesQuery.refetch();
    if (orgEventsQuery.isError) void orgEventsQuery.refetch();
    if (parokiEventsQuery.isError) void parokiEventsQuery.refetch();
  };

  const handleLoadMoreEvents = () => {
    if (orgEventsQuery.hasNextPage) void orgEventsQuery.fetchNextPage();
    if (parokiEventsQuery.hasNextPage) void parokiEventsQuery.fetchNextPage();
  };

  return (
    <div className="flex flex-col gap-6">
      <section
        aria-label={t("home.feeds.unifiedTitle")}
        className="flex flex-col gap-3"
      >
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h2 className="text-base font-semibold text-fg">
            {t("home.feeds.unifiedTitle")}
          </h2>
          <div className="flex items-center gap-3 text-xs font-medium">
            <Link
              to="/liturgi?assignedToMe=1"
              className="inline-flex min-h-11 items-center rounded-sm text-primary no-underline hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
            >
              {t("home.feeds.viewSchedule")}
            </Link>
            <span aria-hidden className="text-line">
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

        <div
          ref={dutyBannerRef}
          role="status"
          aria-live="polite"
          className={
            dutyBanner
              ? "flex flex-wrap items-center justify-between gap-2 rounded-xl border border-primary/30 bg-primary/8 px-4 py-2.5 text-xs font-medium text-primary"
              : "sr-only"
          }
        >
          {dutyBanner ? (
            <>
              <div className="flex flex-col gap-1">
                <span>{dutyBanner.message}</span>
                {dutyBanner.warning ? (
                  <span className="text-warning-fg">
                    {dutyBanner.warning}{" "}
                    {dutyBanner.eventId ? (
                      <Link
                        to={`/event/${dutyBanner.eventId}`}
                        className="inline-flex min-h-11 items-center rounded-sm underline hover:opacity-80 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
                      >
                        {t("home.feeds.openEventPage")}
                      </Link>
                    ) : null}
                  </span>
                ) : null}
              </div>
              <button
                type="button"
                onClick={() => {
                  const targetKey = dutyBanner.key;
                  setShowSettledDuties(true);
                  setEditingDutyKey(targetKey);
                  window.setTimeout(() => {
                    dutyEditRefs.current[targetKey]?.focus();
                  }, 0);
                }}
                className="inline-flex min-h-11 shrink-0 items-center rounded-md px-2 text-xs font-semibold text-primary underline hover:opacity-80 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
              >
                {t("home.feeds.changeResponse")}
              </button>
            </>
          ) : null}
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
          <div className="flex flex-col gap-5">
            {horizonGroups.map((group) => (
              <div key={group.horizon} className="flex flex-col gap-3">
                <h3 className="text-sm font-semibold text-fg">
                  {horizonLabels[group.horizon]}
                </h3>
                {group.items.map((item) =>
                  item.kind === "duty"
                    ? renderDutyCard(item.duty)
                    : renderEventCard(item.event),
                )}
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
                  ref={settledToggleRef}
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
                    {settledDuties.map(renderDutyCard)}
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

      <ConfirmDialog
        open={Boolean(declineTarget)}
        title={t("home.feeds.declineConfirmTitle")}
        description={t("home.feeds.declineConfirmDesc", {
          title: declineTarget?.jadwal.title ?? "",
        })}
        confirmLabel={t("home.feeds.declineConfirmBtn")}
        confirmVariant="danger"
        pending={respondDuty.isPending}
        onCancel={() => {
          if (declineTarget) {
            const targetKey = `${declineTarget.jadwal.id ?? ""}-${declineTarget.petugasId}`;
            setDutyErrors((prev) => {
              if (!(targetKey in prev)) return prev;
              const { [targetKey]: _, ...rest } = prev;
              return rest;
            });
          }
          setDeclineTarget(null);
        }}
        onConfirm={() => {
          if (declineTarget) {
            const targetKey = `${declineTarget.jadwal.id ?? ""}-${declineTarget.petugasId}`;
            const hasOtherPending = pendingDuties.some(
              (d) => `${d.jadwal.id ?? ""}-${d.petugas.id ?? ""}` !== targetKey,
            );
            void handleDutyRespond(
              declineTarget.jadwal,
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
              to={`/liturgi/${declineTarget.jadwal.id ?? ""}/petugas/${declineTarget.petugasId}/respond`}
              className={`${buttonClass("outline")} w-full sm:w-fit`}
              onClick={() => setDeclineTarget(null)}
            >
              {t("home.feeds.proposeSubstitute")} →
            </Link>
            {dutyErrors[
              `${declineTarget.jadwal.id ?? ""}-${declineTarget.petugasId}`
            ] ? (
              <p role="alert" className="text-xs font-medium text-danger-fg">
                {
                  dutyErrors[
                    `${declineTarget.jadwal.id ?? ""}-${declineTarget.petugasId}`
                  ]
                }
              </p>
            ) : null}
          </div>
        ) : null}
      </ConfirmDialog>
    </div>
  );
}
