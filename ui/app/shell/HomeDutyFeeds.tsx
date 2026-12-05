import { useQuery } from "@tanstack/react-query";
import {
  Check,
  ChevronDown,
  ChevronRight,
  ClipboardCheck,
  RotateCcw,
} from "lucide-react";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";

import { lifecycleMeta } from "~/features/event/model";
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

import {
  type EventHorizon,
  groupEventsByHorizon,
  isOngoing,
} from "./HomeEventFeeds";

const MAX_VISIBLE_DECLINED = 6;

export interface MatchedDuty {
  jadwal: LiturgiJadwal;
  petugas: LiturgiPetugas;
}

export interface DutyScheduleGroup {
  eventId: string;
  jadwal: LiturgiJadwal;
  startAt?: string;
  endAt?: string;
  duties: LiturgiPetugas[];
}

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

/** Returns true when the current user's action on a duty row is already settled. */
export function isDutySettled(petugas: LiturgiPetugas): boolean {
  if (petugas.canRespond) {
    return petugas.status === "confirmed" || petugas.status === "declined";
  }
  if (petugas.canConfirmMember) {
    return (
      petugas.myMemberConfirmation?.status === "confirmed" ||
      petugas.myMemberConfirmation?.status === "declined" ||
      petugas.status === "confirmed" ||
      petugas.status === "declined"
    );
  }
  return petugas.status === "confirmed" || petugas.status === "declined";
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

  matched.sort((a, b) => {
    const aPending = !isDutySettled(a.petugas);
    const bPending = !isDutySettled(b.petugas);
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
  const allPending = matched.filter(({ petugas }) => !isDutySettled(petugas));
  const allSettled = matched.filter(({ petugas }) => isDutySettled(petugas));
  return {
    pending: allPending.slice(0, maxVisible),
    settled: allSettled.slice(0, maxVisible),
  };
}

/** Groups duty rows by liturgical schedule id, sorted chronologically. */
export function groupDutiesByJadwal(items: MatchedDuty[]): DutyScheduleGroup[] {
  const byId = new Map<string, DutyScheduleGroup>();
  const unkeyed: DutyScheduleGroup[] = [];

  for (const { jadwal, petugas } of items) {
    const eventId = jadwal.id ?? "";
    if (!eventId) {
      unkeyed.push({
        eventId: "",
        jadwal,
        startAt: jadwal.startAt,
        endAt: jadwal.endAt,
        duties: [petugas],
      });
      continue;
    }
    const existing = byId.get(eventId);
    if (existing) {
      existing.duties.push(petugas);
    } else {
      byId.set(eventId, {
        eventId,
        jadwal,
        startAt: jadwal.startAt,
        endAt: jadwal.endAt,
        duties: [petugas],
      });
    }
  }

  const groups = [...byId.values(), ...unkeyed];
  groups.sort((a, b) => {
    const aMs = a.startAt ? Date.parse(a.startAt) : Number.NaN;
    const bMs = b.startAt ? Date.parse(b.startAt) : Number.NaN;
    const aValid = !Number.isNaN(aMs);
    const bValid = !Number.isNaN(bMs);
    if (aValid && bValid && aMs !== bMs) return aMs - bMs;
    if (aValid !== bValid) return aValid ? -1 : 1;
    return 0;
  });
  return groups;
}

/** Shared hook for querying upcoming liturgical duties assigned to the user or their orgs. */
export function useMyLiturgiDuties({
  meId,
  activeParokiId,
  enabled,
}: {
  meId?: string;
  activeParokiId?: string;
  enabled: boolean;
}) {
  const [nowMs, setNowMs] = useState(() => Date.now());
  const [queryEndFrom] = useState(() =>
    new Date(Math.floor(Date.now() / 60_000) * 60_000).toISOString(),
  );

  useEffect(() => {
    const id = window.setInterval(() => setNowMs(Date.now()), 60_000);
    return () => window.clearInterval(id);
  }, []);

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
        endFrom: queryEndFrom,
        status: "scheduled",
      },
      limit: 50,
    },
    enabled,
  );

  const myOrgIds = new Set(
    (myOrgsQuery.data?.data ?? [])
      .map((org) => org.id)
      .filter((id): id is string => Boolean(id)),
  );
  const jadwalItems =
    dutiesQuery.data?.pages.flatMap((page) => page.data ?? []) ?? [];
  const matchedDuties = matchDutiesForFeed(jadwalItems, meId, myOrgIds);
  const pendingCount = matchedDuties.filter(
    ({ petugas }) => !isDutySettled(petugas),
  ).length;

  return {
    nowMs,
    myOrgsQuery,
    dutiesQuery,
    jadwalItems,
    matchedDuties,
    pendingCount,
  };
}

interface HomeDutyFeedsProps {
  meId?: string;
  activeParokiId?: string;
  needsParish: boolean;
}

export function HomeDutyFeeds({
  meId,
  activeParokiId,
  needsParish,
}: HomeDutyFeedsProps) {
  const { t } = useTranslation();
  const { data: activeParoki } = useActiveParoki();
  const timeZone = activeParoki?.timezone;
  const [showDeclinedDuties, setShowDeclinedDuties] = useState(false);

  const enabled = Boolean(activeParokiId) && !needsParish;
  const { nowMs, myOrgsQuery, dutiesQuery, jadwalItems, matchedDuties } =
    useMyLiturgiDuties({ meId, activeParokiId, enabled });

  if (needsParish) {
    return (
      <Card className="px-4 py-4 text-sm text-muted">
        {t("home.duties.needsParishHint")}
      </Card>
    );
  }

  const pendingDuties = matchedDuties.filter(
    ({ petugas }) => !isDutySettled(petugas),
  );
  const confirmedDuties = matchedDuties.filter(
    ({ petugas }) => isDutySettled(petugas) && petugas.status !== "declined",
  );
  const declinedDuties = matchedDuties.filter(
    ({ petugas }) =>
      petugas.status === "declined" ||
      petugas.myMemberConfirmation?.status === "declined",
  );

  const pendingGroups = groupDutiesByJadwal(pendingDuties);
  const confirmedGroups = groupDutiesByJadwal(confirmedDuties);
  const confirmedHorizons = groupEventsByHorizon(
    confirmedGroups,
    nowMs,
    timeZone,
  );
  const visibleDeclined = declinedDuties.slice(0, MAX_VISIBLE_DECLINED);

  const horizonLabels: Record<EventHorizon, string> = {
    today: t("home.feeds.horizonToday"),
    thisWeek: t("home.feeds.horizonThisWeek"),
    upcoming: t("home.feeds.horizonUpcoming"),
  };
  const ongoingMeta = lifecycleMeta("ongoing");

  const dutiesLoading =
    dutiesQuery.isLoading || (myOrgsQuery.isLoading && !myOrgsQuery.isError);
  const initialLoading = dutiesLoading && jadwalItems.length === 0;

  const failedParts = [
    dutiesQuery.isError ? t("home.feeds.dutiesError") : null,
    myOrgsQuery.isError ? t("home.feeds.orgDutiesError") : null,
  ].filter(Boolean);

  const handleRetry = () => {
    if (dutiesQuery.isError) void dutiesQuery.refetch();
    if (myOrgsQuery.isError) void myOrgsQuery.refetch();
  };

  const returnTo = encodeURIComponent("/?tab=duties");

  const renderDutyRow = (petugas: LiturgiPetugas, eventId: string) => {
    const petugasId = petugas.id ?? "";
    const bidang = getLiturgiBidangMeta(petugas.role);
    const statusMeta = petugasStatusMeta(petugas.status);
    const dutyLabel = `${bidang?.label ?? petugas.role}${petugas.slotLabel ? ` · ${petugas.slotLabel}` : ""}`;
    const substituteLabel = formatSubstituteLabel(petugas);
    const memberSummary = summarizeMemberConfirmations(petugas);
    const settled = isDutySettled(petugas);
    const orgName = petugas.name?.trim();
    const capacityLabel = petugas.orgId
      ? petugas.canRespond
        ? orgName
          ? t("home.duties.capacityOrgLeadNamed", { org: orgName })
          : t("home.duties.capacityOrgLead")
        : orgName
          ? t("home.duties.capacityOrgMemberNamed", { org: orgName })
          : t("home.duties.capacityOrgMember")
      : t("home.duties.capacityPersonal");
    const metaParts = [
      capacityLabel,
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
        <div className="flex min-w-0 flex-1 flex-col gap-1.5">
          <div className="flex min-w-0 flex-wrap items-center gap-2">
            <Badge
              tone={statusMeta.tone}
              variant="soft"
              className="px-2 py-0.5 text-xs"
            >
              {statusMeta.label}
            </Badge>
            <Badge tone="info" variant="soft" className="px-2 py-0.5 text-xs">
              {dutyLabel}
            </Badge>
            {petugas.myMemberConfirmation &&
              !(
                petugas.status === "confirmed" &&
                petugas.myMemberConfirmation.status === "confirmed"
              ) && (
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
          </div>
          {metaParts.length > 0 && (
            <p className="text-sm text-muted">{metaParts.join(" · ")}</p>
          )}
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {(petugas.canRespond || petugas.canConfirmMember) &&
          eventId &&
          petugasId ? (
            <Link
              to={`/liturgi/${eventId}/petugas/${petugasId}/respond?returnTo=${returnTo}`}
              className={`${buttonClass(settled ? "outline" : "primary")} min-h-11 px-3.5 text-sm`}
            >
              {settled
                ? t("home.feeds.changeDuty")
                : t("home.feeds.respondDuty")}
            </Link>
          ) : (
            <span className="text-xs text-muted">
              {t("home.feeds.dutyManagedHint")}
            </span>
          )}
        </div>
      </div>
    );
  };

  const renderGroupCard = (
    group: DutyScheduleGroup,
    highlightPending: boolean,
  ) => {
    const { eventId, jadwal, duties } = group;
    const ongoing = isOngoing(jadwal.startAt, jadwal.endAt, nowMs);
    const metaParts = [jadwal.location].filter(Boolean);

    return (
      <Card
        key={`duty-group-${highlightPending ? "pending" : "settled"}-${eventId}`}
        className={`flex flex-col gap-3 p-4 ${
          highlightPending
            ? "border-primary/45 bg-primary/[0.04]"
            : "border-line bg-surface"
        }`}
      >
        <div className="min-w-0">
          <div className="flex flex-wrap items-start justify-between gap-2">
            <p className="text-xs font-medium tabular-nums text-fg">
              {formatLiturgiRange(jadwal.startAt, jadwal.endAt, timeZone)}
            </p>
            {ongoing ? (
              <Badge tone={ongoingMeta.tone} className="px-2.5 py-0.5 text-xs">
                {ongoingMeta.label}
              </Badge>
            ) : null}
          </div>

          <div className="mt-1 flex flex-wrap items-baseline gap-x-3">
            <Link
              to={`/event/${eventId}?tab=petugas`}
              className="-my-2 inline-flex min-h-11 w-fit items-center rounded-sm text-base font-semibold leading-snug text-fg no-underline hover:text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
            >
              {jadwal.title}
            </Link>
          </div>

          {metaParts.length > 0 ? (
            <p className="mt-1 text-sm text-muted">{metaParts.join(" · ")}</p>
          ) : null}
        </div>

        <div className="flex flex-col gap-2">
          {duties.map((p) => renderDutyRow(p, eventId))}
        </div>
      </Card>
    );
  };

  return (
    <section
      aria-label={t("home.duties.sectionLabel")}
      className="flex flex-col gap-6"
    >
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
            onClick={handleRetry}
            className="border-danger/30 bg-danger/10 text-danger-fg hover:bg-danger/20"
          >
            <RotateCcw aria-hidden className="size-3.5" />
            {t("home.retry")}
          </Button>
        </div>
      ) : null}

      {initialLoading ? (
        <div
          role="status"
          aria-busy="true"
          aria-label={t("home.duties.loading")}
          className="flex flex-col gap-3"
        >
          {[1, 2].map((n) => (
            <div
              key={n}
              className="h-32 animate-pulse rounded-xl border border-line bg-surface motion-reduce:animate-none"
            />
          ))}
        </div>
      ) : matchedDuties.length === 0 && !dutiesQuery.isError ? (
        <Card className="flex flex-col items-center gap-3 p-6 text-center">
          <ClipboardCheck aria-hidden className="size-6 text-muted/70" />
          <p className="text-sm text-muted">{t("home.duties.empty")}</p>
          <Link
            to="/liturgi"
            className={`${buttonClass("outline")} min-h-11 px-4 text-sm`}
          >
            {t("home.duties.browseSchedule")}
          </Link>
        </Card>
      ) : (
        <div className="flex flex-col gap-6">
          {pendingGroups.length > 0 ? (
            <div className="flex flex-col gap-3">
              <div className="flex items-center justify-between gap-2">
                <h2 className="text-lg font-semibold text-fg">
                  {t("home.duties.pendingHeading")}
                </h2>
                <span className="rounded-full bg-primary/10 px-2.5 py-0.5 text-xs font-semibold tabular-nums text-primary">
                  {pendingDuties.length}
                </span>
              </div>
              {pendingGroups.map((group) => renderGroupCard(group, true))}
            </div>
          ) : confirmedDuties.length > 0 || declinedDuties.length > 0 ? (
            <p className="flex items-center gap-1.5 text-sm text-muted">
              <Check aria-hidden className="size-4 shrink-0 text-primary" />
              {t("home.feeds.allDutiesAnswered")}
            </p>
          ) : null}

          {confirmedHorizons.length > 0 ? (
            <div className="flex flex-col gap-5">
              <h2 className="text-lg font-semibold text-fg">
                {t("home.duties.confirmedHeading")}
              </h2>
              {confirmedHorizons.map((horizonGroup) => (
                <div key={horizonGroup.horizon} className="flex flex-col gap-3">
                  <h3 className="text-xs font-semibold uppercase tracking-wider text-muted">
                    {horizonLabels[horizonGroup.horizon]}
                  </h3>
                  {horizonGroup.items.map((group) =>
                    renderGroupCard(group, false),
                  )}
                </div>
              ))}
            </div>
          ) : null}

          {visibleDeclined.length > 0 ? (
            <div className="flex flex-col gap-2">
              <button
                type="button"
                aria-expanded={showDeclinedDuties}
                onClick={() => setShowDeclinedDuties((prev) => !prev)}
                className="inline-flex min-h-11 w-fit items-center gap-1.5 rounded-md text-xs font-semibold text-muted hover:text-fg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
              >
                {showDeclinedDuties ? (
                  <ChevronDown aria-hidden className="size-4" />
                ) : (
                  <ChevronRight aria-hidden className="size-4" />
                )}
                {declinedDuties.length > visibleDeclined.length
                  ? t("home.duties.declinedToggleCapped", {
                      visible: visibleDeclined.length,
                      total: declinedDuties.length,
                    })
                  : t("home.duties.declinedToggle", {
                      count: visibleDeclined.length,
                    })}
              </button>
              {showDeclinedDuties ? (
                <div className="flex flex-col gap-3">
                  {groupDutiesByJadwal(visibleDeclined).map((group) =>
                    renderGroupCard(group, false),
                  )}
                </div>
              ) : null}
            </div>
          ) : null}

          <div className="pt-1">
            <Link
              to="/liturgi?assignedToMe=1"
              className="inline-flex min-h-11 w-fit items-center rounded-sm text-xs font-semibold text-primary no-underline hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
            >
              {t("home.duties.viewAllSchedule")} →
            </Link>
          </div>
        </div>
      )}
    </section>
  );
}
