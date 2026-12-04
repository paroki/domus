import { Calendar, Loader2, RotateCcw } from "lucide-react";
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
} from "~/features/event/model";
import { useActiveParoki } from "~/features/liturgi/api/queries";
import { deriveAutoRsvpStatus } from "~/features/liturgi/model";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";

export { deriveAutoRsvpStatus };

const HOME_EVENTS_LIMIT = 6;
const DAY_MS = 86_400_000;

interface HomeEventFeedsProps {
  activeParokiId?: string;
  needsParish: boolean;
}

export function isOngoing(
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

/** Merges and deduplicates event lists by id, preserving chronological order. */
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
  merged.sort((a, b) => {
    const aMs = a.startAt ? Date.parse(a.startAt) : Number.NaN;
    const bMs = b.startAt ? Date.parse(b.startAt) : Number.NaN;
    const aValid = !Number.isNaN(aMs);
    const bValid = !Number.isNaN(bMs);
    if (aValid && bValid && aMs !== bMs) return aMs - bMs;
    if (aValid !== bValid) return aValid ? -1 : 1;
    return 0;
  });
  return merged;
}

export function HomeEventFeeds({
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

  if (needsParish) {
    return (
      <Card className="px-4 py-4 text-sm text-muted">
        {t("home.feeds.needsParishFeedHint")}
      </Card>
    );
  }

  const orgEventItems =
    orgEventsQuery.data?.pages.flatMap((page) => page.data ?? []) ?? [];
  const parokiEventItems =
    parokiEventsQuery.data?.pages.flatMap((page) => page.data ?? []) ?? [];
  const eventItems = mergeFeedEvents(orgEventItems, parokiEventItems);
  const horizonGroups = groupEventsByHorizon(eventItems, nowMs, timeZone);

  const horizonLabels: Record<EventHorizon, string> = {
    today: t("home.feeds.horizonToday"),
    thisWeek: t("home.feeds.horizonThisWeek"),
    upcoming: t("home.feeds.horizonUpcoming"),
  };
  const ongoingMeta = lifecycleMeta("ongoing");

  const renderEventCard = (ev: EventResponse) => {
    const eventId = ev.id ?? "";
    const ongoing = isOngoing(ev.startAt, ev.endAt, nowMs);
    const myRsvpStatus = ev.myRsvp?.status;
    const jenisLabel = ev.jenis ? eventTypeLabel(ev.jenis) : "";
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
              <p className="text-xs font-medium tabular-nums text-fg">
                {formatEventRange(ev.startAt, ev.endAt, timeZone)}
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
          <div
            className={`flex flex-wrap items-center gap-2 border-t border-line pt-2.5 ${
              myRsvpStatus ? "justify-between" : "justify-end"
            }`}
          >
            {myRsvpStatus ? (
              <Badge
                tone={rsvpStatusMeta(myRsvpStatus).tone}
                variant="solid"
                className="px-2.5 py-0.5 text-xs"
              >
                {rsvpStatusMeta(myRsvpStatus).label}
              </Badge>
            ) : null}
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
            <Badge
              tone={rsvpStatusMeta(myRsvpStatus).tone}
              variant="solid"
              className="px-2.5 py-0.5 text-xs"
            >
              {rsvpStatusMeta(myRsvpStatus).label}
            </Badge>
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

  const handleRetry = () => {
    if (orgEventsQuery.isError) void orgEventsQuery.refetch();
    if (parokiEventsQuery.isError) void parokiEventsQuery.refetch();
  };

  const handleLoadMoreEvents = () => {
    if (orgEventsQuery.hasNextPage) void orgEventsQuery.fetchNextPage();
    if (parokiEventsQuery.hasNextPage) void parokiEventsQuery.fetchNextPage();
  };

  return (
    <section
      aria-label={t("home.feeds.unifiedTitle")}
      className="flex flex-col gap-6"
    >
      {eventsError ? (
        <div
          role="alert"
          className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
        >
          <span>{t("home.feeds.eventsLoadError")}</span>
          <Button
            variant="outline"
            onClick={handleRetry}
            className="border-danger/30 bg-danger/10 text-danger-fg hover:bg-danger/20"
          >
            <RotateCcw aria-hidden className="size-3.5" />
            {t("home.retry")}
          </Button>
        </div>
      ) : null}

      {eventsLoading && eventItems.length === 0 ? (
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
      ) : eventItems.length === 0 && !eventsError ? (
        <Card className="flex flex-col items-center gap-3 p-6 text-center">
          <Calendar aria-hidden className="size-6 text-muted/70" />
          <p className="text-sm text-muted">{t("home.feeds.unifiedEmpty")}</p>
          <Link
            to="/event"
            className={`${buttonClass("outline")} min-h-11 px-4 text-sm`}
          >
            {t("home.feeds.browseEvents")}
          </Link>
        </Card>
      ) : (
        <div className="flex flex-col gap-6">
          {horizonGroups.map((group) => (
            <div key={group.horizon} className="flex flex-col gap-3">
              <h2 className="text-sm font-semibold text-fg">
                {horizonLabels[group.horizon]}
              </h2>
              {group.items.map(renderEventCard)}
            </div>
          ))}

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
  );
}
