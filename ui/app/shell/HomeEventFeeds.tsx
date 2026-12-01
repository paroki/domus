import { useQuery } from "@tanstack/react-query";
import { Calendar, Info, Loader2, MapPin, RotateCcw } from "lucide-react";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";

import { useUpsertEventRSVP } from "~/features/event/api/actions";
import { useEvents } from "~/features/event/api/queries";
import { computeEventLifecycle, type RSVPStatus } from "~/features/event/model";
import { useRespondLiturgiPetugasFeed } from "~/features/liturgi/api/actions";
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
  getLiturgiBidangMeta,
  petugasStatusMeta,
} from "~/features/liturgi/model";
import { api, unwrapMeta } from "~/shared/api/client";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";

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

export function HomeEventFeeds({
  meId,
  activeParokiId,
  needsParish,
}: HomeEventFeedsProps) {
  const { t } = useTranslation();
  const { data: activeParoki } = useActiveParoki();
  const timeZone = activeParoki?.timezone;
  const [feedEpoch, setFeedEpoch] = useState(0);
  const nowIso = useMemo(() => {
    void feedEpoch;
    return new Date().toISOString();
  }, [feedEpoch]);
  const nowMs = useMemo(() => Date.parse(nowIso), [nowIso]);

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
      limit: 20,
    },
    enabled,
  );

  const respondDuty = useRespondLiturgiPetugasFeed();
  const upsertRsvp = useUpsertEventRSVP();

  if (needsParish) {
    return (
      <Card className="flex items-start gap-3 border-line bg-surface p-5">
        <Info aria-hidden className="mt-0.5 size-5 shrink-0 text-primary" />
        <p className="text-sm text-muted">{t("home.feeds.needsParish")}</p>
      </Card>
    );
  }

  const isLoading = dutiesQuery.isLoading || eventsQuery.isLoading;
  const isError = dutiesQuery.isError || eventsQuery.isError;

  const myOrgIds = new Set(
    (myOrgsQuery.data?.data ?? [])
      .map((org) => org.id)
      .filter((id): id is string => Boolean(id)),
  );

  const jadwalItems =
    dutiesQuery.data?.pages.flatMap((page) => page.data ?? []) ?? [];

  const matchedDuties: Array<{
    jadwal: LiturgiJadwal;
    petugas: LiturgiPetugas;
  }> = [];
  for (const jadwal of jadwalItems) {
    for (const p of jadwal.petugas ?? []) {
      const matchesUser =
        Boolean(meId) && (p.userId === meId || p.substituteUserId === meId);
      const matchesOrg =
        (Boolean(p.orgId) && myOrgIds.has(p.orgId as string)) ||
        (Boolean(p.substituteOrgId) &&
          myOrgIds.has(p.substituteOrgId as string));
      if (matchesUser || matchesOrg) {
        matchedDuties.push({ jadwal, petugas: p });
      }
    }
  }

  const eventItems =
    eventsQuery.data?.pages.flatMap((page) => page.data ?? []) ?? [];

  const handleRetry = () => {
    setFeedEpoch((prev) => prev + 1);
    if (dutiesQuery.isError) void dutiesQuery.refetch();
    if (eventsQuery.isError) void eventsQuery.refetch();
  };

  if (isLoading) {
    return (
      <div
        role="status"
        aria-busy="true"
        aria-label={t("home.feeds.loading")}
        className="flex flex-col gap-6"
      >
        {[1, 2, 3].map((n) => (
          <div
            key={n}
            className="h-32 animate-pulse rounded-2xl border border-line bg-surface"
          />
        ))}
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-8">
      {isError ? (
        <div
          role="alert"
          className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
        >
          <span>{t("home.feeds.loadError")}</span>
          <button
            type="button"
            onClick={handleRetry}
            className="inline-flex min-h-11 items-center gap-1.5 rounded-xl border border-danger/30 bg-danger/10 px-3 text-xs font-semibold text-danger-fg hover:bg-danger/20"
          >
            <RotateCcw aria-hidden className="size-3.5" />
            {t("home.retry")}
          </button>
        </div>
      ) : null}

      {matchedDuties.length > 0 ? (
        <section
          aria-label={t("home.feeds.dutiesTitle")}
          className="flex flex-col gap-3"
        >
          <h2 className="text-xs font-semibold uppercase tracking-wider text-muted">
            {t("home.feeds.dutiesTitle")}
          </h2>
          <div className="flex flex-col gap-3">
            {matchedDuties.map(({ jadwal, petugas }) => {
              const eventId = jadwal.id ?? "";
              const petugasId = petugas.id ?? "";
              const bidang = getLiturgiBidangMeta(petugas.role);
              const statusMeta = petugasStatusMeta(petugas.status);
              const ongoing = isOngoing(jadwal.startAt, jadwal.endAt, nowMs);
              const pendingThis =
                respondDuty.isPending &&
                respondDuty.variables?.eventId === eventId &&
                respondDuty.variables?.petugasId === petugasId;

              return (
                <Card
                  key={`${eventId}-${petugasId}`}
                  className="flex flex-col gap-3 p-4"
                >
                  <div className="flex flex-wrap items-start justify-between gap-2">
                    <div className="min-w-0 flex-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <Badge tone="neutral">
                          {bidang?.label ?? petugas.role}
                          {petugas.slotLabel ? ` · ${petugas.slotLabel}` : ""}
                        </Badge>
                        <Badge tone={statusMeta.tone}>{statusMeta.label}</Badge>
                        {ongoing ? (
                          <Badge tone="success">
                            {t("home.feeds.ongoingBadge")}
                          </Badge>
                        ) : null}
                      </div>
                      <Link
                        to={`/liturgi/${eventId}`}
                        className="mt-2 block text-base font-semibold text-fg no-underline hover:text-primary"
                      >
                        {jadwal.title}
                      </Link>
                      <p className="mt-1 flex items-center gap-1.5 text-xs text-muted">
                        <Calendar aria-hidden className="size-3.5 shrink-0" />
                        <span>
                          {formatLiturgiRange(
                            jadwal.startAt,
                            jadwal.endAt,
                            timeZone,
                          )}
                        </span>
                      </p>
                    </div>
                  </div>

                  {petugas.canRespond && eventId && petugasId ? (
                    <div className="flex flex-wrap items-center gap-2 pt-1">
                      <Button
                        variant={
                          petugas.status === "confirmed" ? "primary" : "outline"
                        }
                        disabled={pendingThis}
                        onClick={() =>
                          respondDuty.mutate({
                            eventId,
                            petugasId,
                            body: { status: "confirmed" },
                          })
                        }
                      >
                        {t("home.feeds.confirmDuty")}
                      </Button>
                      <Button
                        variant={
                          petugas.status === "declined" ? "danger" : "outline"
                        }
                        disabled={pendingThis}
                        onClick={() =>
                          respondDuty.mutate({
                            eventId,
                            petugasId,
                            body: { status: "declined" },
                          })
                        }
                      >
                        {t("home.feeds.declineDuty")}
                      </Button>
                      <Link
                        to={`/liturgi/${eventId}/petugas/${petugasId}/respond`}
                        className={buttonClass("ghost")}
                      >
                        {t("home.feeds.proposeSubstitute")}
                      </Link>
                    </div>
                  ) : null}
                </Card>
              );
            })}
          </div>
        </section>
      ) : null}

      <section
        aria-label={t("home.feeds.upcomingTitle")}
        className="flex flex-col gap-3"
      >
        <h2 className="text-xs font-semibold uppercase tracking-wider text-muted">
          {t("home.feeds.upcomingTitle")}
        </h2>

        {eventItems.length === 0 ? (
          <Card className="p-6 text-center text-sm text-muted">
            {t("home.feeds.upcomingEmpty")}
          </Card>
        ) : (
          <div className="flex flex-col gap-3">
            {eventItems.map((ev) => {
              const eventId = ev.id ?? "";
              const ongoing = isOngoing(ev.startAt, ev.endAt, nowMs);
              const myRsvpStatus = ev.myRsvp?.status;
              const pendingRsvp =
                upsertRsvp.isPending &&
                upsertRsvp.variables?.eventId === eventId;

              const rsvpChoices: Array<{ status: RSVPStatus; label: string }> =
                [
                  { status: "going", label: t("home.feeds.rsvpGoing") },
                  { status: "maybe", label: t("home.feeds.rsvpMaybe") },
                  { status: "not_going", label: t("home.feeds.rsvpNotGoing") },
                ];

              return (
                <Card key={eventId} className="flex flex-col gap-3 p-4">
                  <div className="flex items-start gap-4">
                    {ev.coverUrl ? (
                      <img
                        src={ev.coverUrl}
                        alt={ev.title ?? ""}
                        className="size-20 shrink-0 rounded-xl border border-line object-cover"
                      />
                    ) : null}
                    <div className="min-w-0 flex-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <Badge tone="neutral">
                          {ev.orgId
                            ? ev.orgName || t("home.feeds.parishScope")
                            : t("home.feeds.parishScope")}
                        </Badge>
                        {ongoing ? (
                          <Badge tone="success">
                            {t("home.feeds.ongoingBadge")}
                          </Badge>
                        ) : null}
                      </div>

                      <Link
                        to={`/event/${eventId}`}
                        className="mt-2 block text-base font-semibold text-fg no-underline hover:text-primary"
                      >
                        {ev.title}
                      </Link>

                      <div className="mt-1 flex flex-col gap-1 text-xs text-muted">
                        <p className="flex items-center gap-1.5">
                          <Calendar aria-hidden className="size-3.5 shrink-0" />
                          <span>
                            {formatLiturgiRange(ev.startAt, ev.endAt, timeZone)}
                          </span>
                        </p>
                        {ev.location ? (
                          <p className="flex items-center gap-1.5">
                            <MapPin aria-hidden className="size-3.5 shrink-0" />
                            <span>{ev.location}</span>
                          </p>
                        ) : null}
                        {ev.rsvpEnabled && ev.rsvpSummary ? (
                          <p className="text-xs text-muted">
                            {t("home.feeds.rsvpSummary", {
                              going: ev.rsvpSummary.going ?? 0,
                              maybe: ev.rsvpSummary.maybe ?? 0,
                            })}
                          </p>
                        ) : null}
                      </div>
                    </div>
                  </div>

                  {ev.rsvpEnabled && ev.rsvpOpen && ev.canRsvp && eventId ? (
                    <div className="flex flex-wrap items-center gap-2 pt-1">
                      {rsvpChoices.map((choice) => {
                        const active = myRsvpStatus === choice.status;
                        return (
                          <Button
                            key={choice.status}
                            variant={active ? "primary" : "outline"}
                            disabled={pendingRsvp}
                            aria-pressed={active}
                            onClick={() =>
                              upsertRsvp.mutate({
                                eventId,
                                body: { status: choice.status },
                              })
                            }
                          >
                            {choice.label}
                          </Button>
                        );
                      })}
                    </div>
                  ) : null}
                </Card>
              );
            })}

            {eventsQuery.hasNextPage ? (
              <div className="flex justify-center pt-2">
                <Button
                  variant="outline"
                  disabled={eventsQuery.isFetchingNextPage}
                  onClick={() => void eventsQuery.fetchNextPage()}
                >
                  {eventsQuery.isFetchingNextPage ? (
                    <Loader2 aria-hidden className="size-4 animate-spin" />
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
