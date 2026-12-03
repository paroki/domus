import { ArrowLeft, Church, Music, Pencil, Users } from "lucide-react";
import {
  type KeyboardEvent as ReactKeyboardEvent,
  useEffect,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { Link, useLocation, useParams, useSearchParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import { InductiveEmptyState, InductivePageHeader } from "~/shared/ui/iui";
import {
  useApproveLiturgiPengganti,
  useDeleteLiturgiLagu,
  useDeleteLiturgiPetugas,
  useRespondLiturgiPetugas,
  useRespondLiturgiPetugasMember,
  useSyncLiturgiAutoRsvp,
} from "../api/actions";
import { resolveLiturgiError } from "../api/errors";
import {
  useActiveParoki,
  useLiturgiJadwal,
  useLiturgiSongPartLookups,
} from "../api/queries";
import type { LiturgiLagu, LiturgiPetugas } from "../api/types";
import { LiturgiLaguTab } from "../components/LiturgiLaguTab";
import { LiturgiPetugasTab } from "../components/LiturgiPetugasTab";
import {
  DEFAULT_PAROKI_TIMEZONE,
  deriveAutoRsvpStatus,
  formatLiturgiRange,
  groupPetugasByRole,
  type LiturgiDetailTab,
  parseLiturgiDetailTab,
  scheduleStatusMeta,
} from "../model";
import type { Route } from "./+types/LiturgiDetailPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("liturgi.detailTitle")} · Domus` }];
}

type ConfirmTarget =
  | { type: "delete-petugas"; petugas: LiturgiPetugas }
  | { type: "delete-lagu"; lagu: LiturgiLagu }
  | null;

export default function LiturgiDetailPage() {
  const { t } = useTranslation();
  const locationRouter = useLocation();
  const [searchParams, setSearchParams] = useSearchParams();
  const { eventId = "" } = useParams();
  const { data: me } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const tabRefs = useRef<
    Partial<Record<LiturgiDetailTab, HTMLButtonElement | null>>
  >({});
  const activeTab = parseLiturgiDetailTab(searchParams.get("tab"));

  function selectTab(tab: LiturgiDetailTab) {
    setSearchParams(
      (prev) => {
        const next = new URLSearchParams(prev);
        if (tab === "petugas") {
          next.delete("tab");
        } else {
          next.set("tab", tab);
        }
        return next;
      },
      { replace: true, state: locationRouter.state },
    );
  }

  const activeParokiQuery = useActiveParoki();
  const parokiTimezone =
    activeParokiQuery.data?.timezone || DEFAULT_PAROKI_TIMEZONE;

  const scheduleQuery = useLiturgiJadwal(eventId, hasParish);
  const schedule = scheduleQuery.data;
  const songPartLookupsQuery = useLiturgiSongPartLookups(hasParish);
  const songPartLookups = songPartLookupsQuery.data ?? [];

  const respondPetugas = useRespondLiturgiPetugas(eventId);
  const respondPetugasMember = useRespondLiturgiPetugasMember(eventId);
  const syncAutoRsvp = useSyncLiturgiAutoRsvp(eventId);
  const approveSubstitute = useApproveLiturgiPengganti(eventId);
  const deletePetugas = useDeleteLiturgiPetugas(eventId);
  const deleteLagu = useDeleteLiturgiLagu(eventId);

  const [actionFeedback, setActionFeedback] = useState<{
    tone: "success" | "error";
    message: string;
  } | null>(null);
  const [confirmTarget, setConfirmTarget] = useState<ConfirmTarget>(null);

  useEffect(() => {
    const state = locationRouter.state as {
      feedback?: { tone: "success" | "error"; message: string };
    } | null;
    if (state?.feedback?.message) {
      setActionFeedback(state.feedback);
    }
  }, [locationRouter.state]);

  if (!hasParish) {
    return (
      <div className="mx-auto max-w-4xl px-4 py-8">
        <InductiveEmptyState
          icon={Church}
          title={t("liturgi.noParishTitle")}
          description={t("liturgi.noParishDescription")}
        />
      </div>
    );
  }

  if (scheduleQuery.isLoading) {
    return (
      <div className="mx-auto max-w-5xl px-4 py-8">
        <Card role="status" className="p-6">
          <p className="text-sm text-muted">{t("liturgi.loadingDetail")}</p>
        </Card>
      </div>
    );
  }

  if (scheduleQuery.isError || !schedule) {
    return (
      <div className="mx-auto max-w-5xl space-y-4 px-4 py-8">
        <Link to="/liturgi" className={buttonClass("outline")}>
          <ArrowLeft aria-hidden className="size-4" />
          {t("liturgi.backToSchedules")}
        </Link>
        <Card className="border-danger/30 bg-danger-bg p-4 text-sm text-danger-fg">
          {resolveLiturgiError(scheduleQuery.error)}
        </Card>
      </div>
    );
  }

  const statusMeta = scheduleStatusMeta(schedule.status);
  const groupedPetugas = groupPetugasByRole(schedule.petugas);
  const manageableRoles = new Set(schedule.manageableRoles ?? []);
  const sortedLagu = [...(schedule.lagu ?? [])].sort(
    (a, b) => (a.urutan ?? 0) - (b.urutan ?? 0),
  );
  const myRsvpStatus = schedule.myRsvp?.status as
    | "going"
    | "maybe"
    | "not_going"
    | undefined;

  async function handleReadyPetugas(petugasId: string) {
    setActionFeedback(null);
    try {
      await respondPetugas.mutateAsync({
        petugasId,
        body: { status: "confirmed" },
      });
      setActionFeedback({
        tone: "success",
        message: t("liturgi.statusReadySuccess"),
      });
    } catch (err) {
      setActionFeedback({
        tone: "error",
        message: resolveLiturgiError(err),
      });
    }
  }

  async function handleMemberConfirmation(
    petugasId: string,
    nextStatus: "confirmed" | "declined",
  ) {
    setActionFeedback(null);
    try {
      await respondPetugasMember.mutateAsync({
        petugasId,
        body: { status: nextStatus },
      });
      const baseMsg =
        nextStatus === "confirmed"
          ? t("liturgi.statusMemberConfirmed")
          : t("liturgi.statusMemberDeclined");
      if (schedule) {
        const autoRsvpStatus = deriveAutoRsvpStatus(schedule, nextStatus);
        if (autoRsvpStatus) {
          try {
            await syncAutoRsvp.mutateAsync({ status: autoRsvpStatus });
            const rsvpLabel =
              autoRsvpStatus === "going"
                ? t("liturgi.rsvpGoing")
                : t("liturgi.rsvpNotGoing");
            setActionFeedback({
              tone: "success",
              message: `${baseMsg} ${t("liturgi.statusAutoRsvpSynced", { status: rsvpLabel })}`,
            });
            return;
          } catch {
            setActionFeedback({
              tone: "error",
              message: t("liturgi.statusAutoRsvpFailed"),
            });
            return;
          }
        }
      }
      setActionFeedback({ tone: "success", message: baseMsg });
    } catch (err) {
      setActionFeedback({
        tone: "error",
        message: resolveLiturgiError(err),
      });
    }
  }

  async function handleApproveSubstitute(petugasId: string) {
    setActionFeedback(null);
    try {
      await approveSubstitute.mutateAsync({
        petugasId,
        body: { markConfirmed: false },
      });
      setActionFeedback({
        tone: "success",
        message: t("liturgi.statusSubstituteApproved"),
      });
    } catch (err) {
      setActionFeedback({
        tone: "error",
        message: resolveLiturgiError(err),
      });
    }
  }

  async function handleConfirmDialog() {
    if (!confirmTarget) return;
    setActionFeedback(null);
    try {
      if (confirmTarget.type === "delete-petugas") {
        if (confirmTarget.petugas.id) {
          await deletePetugas.mutateAsync(confirmTarget.petugas.id);
        }
        setActionFeedback({
          tone: "success",
          message: t("liturgi.statusPetugasDeleted"),
        });
      } else if (confirmTarget.type === "delete-lagu") {
        if (confirmTarget.lagu.id) {
          await deleteLagu.mutateAsync(confirmTarget.lagu.id);
        }
        setActionFeedback({
          tone: "success",
          message: t("liturgi.statusLaguDeleted"),
        });
      }
      setConfirmTarget(null);
    } catch (err) {
      setActionFeedback({
        tone: "error",
        message: resolveLiturgiError(err),
      });
      setConfirmTarget(null);
    }
  }

  const confirmPending = deletePetugas.isPending || deleteLagu.isPending;

  const tabs: Array<{
    id: LiturgiDetailTab;
    label: string;
    icon: typeof Users;
    count?: number;
  }> = [
    {
      id: "petugas",
      label: t("liturgi.tabPetugas"),
      icon: Users,
      count: (schedule.petugas ?? []).length,
    },
    {
      id: "lagu",
      label: t("liturgi.tabLagu"),
      icon: Music,
      count: sortedLagu.length,
    },
  ];

  function handleTabKeyDown(
    e: ReactKeyboardEvent<HTMLButtonElement>,
    index: number,
  ) {
    let nextIndex: number | null = null;
    if (e.key === "ArrowRight") nextIndex = (index + 1) % tabs.length;
    else if (e.key === "ArrowLeft")
      nextIndex = (index - 1 + tabs.length) % tabs.length;
    else if (e.key === "Home") nextIndex = 0;
    else if (e.key === "End") nextIndex = tabs.length - 1;
    if (nextIndex === null) return;
    e.preventDefault();
    const nextTab = tabs[nextIndex];
    if (!nextTab) return;
    selectTab(nextTab.id);
    tabRefs.current[nextTab.id]?.focus();
  }

  const headerSubtitle = [
    schedule.status !== "cancelled" ? statusMeta.label : null,
    formatLiturgiRange(schedule.startAt, schedule.endAt, parokiTimezone),
    schedule.location,
  ]
    .filter(Boolean)
    .join(" · ");

  const myRsvpLabel =
    myRsvpStatus === "going"
      ? t("liturgi.rsvpGoing")
      : myRsvpStatus === "maybe"
        ? t("liturgi.rsvpMaybe")
        : myRsvpStatus === "not_going"
          ? t("liturgi.rsvpNotGoing")
          : null;

  const myRsvpTone =
    myRsvpStatus === "going"
      ? "success"
      : myRsvpStatus === "not_going"
        ? "danger"
        : "warning";

  const canInteractRsvp = Boolean(
    schedule.rsvpEnabled && schedule.canRsvp && schedule.rsvpOpen,
  );

  const headerMeta =
    schedule.status === "cancelled" || schedule.rsvpEnabled ? (
      <div className="flex flex-wrap items-center gap-2 text-xs text-muted">
        {schedule.status === "cancelled" && (
          <Badge tone="danger">{statusMeta.label}</Badge>
        )}
        {schedule.rsvpEnabled && (
          <span className="tabular-nums">
            {`${schedule.rsvpSummary?.going ?? 0} ${t("liturgi.rsvpGoing")} · ${schedule.rsvpSummary?.maybe ?? 0} ${t("liturgi.rsvpMaybe")} · ${schedule.rsvpSummary?.notGoing ?? 0} ${t("liturgi.rsvpNotGoing")}`}
          </span>
        )}
        {schedule.rsvpEnabled && !canInteractRsvp && (
          <>
            {myRsvpStatus && myRsvpLabel && (
              <Badge tone={myRsvpTone}>{myRsvpLabel}</Badge>
            )}
            <span>· {t("liturgi.rsvpClosedShort")}</span>
          </>
        )}
      </div>
    ) : undefined;

  const rsvpAction = canInteractRsvp ? (
    <Link
      to={`/event/${schedule.id}/rsvp`}
      className={`${buttonClass(myRsvpStatus ? "outline" : "primary")} h-11 w-full shrink-0 sm:w-auto`}
      aria-label={
        myRsvpLabel
          ? `${myRsvpLabel} — ${t("liturgi.rsvpEditCta")}`
          : t("liturgi.rsvpConfirmCta")
      }
    >
      {myRsvpStatus && myRsvpLabel ? (
        <>
          <Badge tone={myRsvpTone}>{myRsvpLabel}</Badge>
          <Pencil aria-hidden className="size-3.5 text-muted" />
          <span>{t("liturgi.rsvpEditCta")}</span>
        </>
      ) : (
        t("liturgi.rsvpConfirmCta")
      )}
    </Link>
  ) : null;

  const headerAction =
    rsvpAction || schedule.canManageSchedule ? (
      <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
        {rsvpAction}
        {schedule.canManageSchedule && (
          <Link
            to={`/liturgi/${schedule.id}/edit`}
            className={`${buttonClass("outline")} h-11 w-full shrink-0 sm:w-auto`}
          >
            <Pencil aria-hidden className="size-4" />
            {t("liturgi.scheduleEditCta")}
          </Link>
        )}
      </div>
    ) : undefined;

  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-6 px-4 py-8 sm:px-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("liturgi.breadcrumbHome"), to: "/" },
          { label: t("liturgi.breadcrumbLiturgi"), to: "/liturgi" },
          { label: schedule.title ?? t("liturgi.detailTitle") },
        ]}
        title={schedule.title ?? t("liturgi.detailTitle")}
        subtitle={headerSubtitle}
        meta={headerMeta}
        action={headerAction}
      />

      {schedule.description && (
        <p className="whitespace-pre-line text-sm text-muted">
          {schedule.description}
        </p>
      )}

      {actionFeedback && (
        <Card
          role={actionFeedback.tone === "error" ? "alert" : "status"}
          className={`px-4 py-3 text-sm ${
            actionFeedback.tone === "error"
              ? "border-danger/30 bg-danger-bg text-danger-fg"
              : "border-primary/30 bg-primary/10 text-fg"
          }`}
        >
          {actionFeedback.message}
        </Card>
      )}

      <div className="relative">
        <div
          role="tablist"
          aria-label={t("liturgi.detailTabsLabel")}
          className="flex gap-1 overflow-x-auto overflow-y-hidden border-b border-line pr-6 [scrollbar-width:none] sm:pr-0 [&::-webkit-scrollbar]:hidden"
        >
          {tabs.map((tab, index) => {
            const Icon = tab.icon;
            const selected = activeTab === tab.id;
            return (
              <button
                key={tab.id}
                ref={(el) => {
                  tabRefs.current[tab.id] = el;
                }}
                type="button"
                role="tab"
                id={`liturgi-tab-${tab.id}`}
                tabIndex={selected ? 0 : -1}
                aria-selected={selected}
                aria-controls={`liturgi-tabpanel-${tab.id}`}
                onClick={() => selectTab(tab.id)}
                onKeyDown={(e) => handleTabKeyDown(e, index)}
                className={`inline-flex min-h-11 shrink-0 items-center gap-2 border-b-2 px-3 py-2.5 text-sm font-semibold transition-colors focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-primary sm:px-4 ${
                  selected
                    ? "border-primary text-primary"
                    : "border-transparent text-muted hover:border-line hover:text-fg"
                }`}
              >
                <Icon aria-hidden className="size-4" />
                <span>{tab.label}</span>
                {tab.count !== undefined && (
                  <span
                    className={`rounded-full px-2 py-0.5 text-xs font-semibold tabular-nums ${
                      selected
                        ? "bg-primary/15 text-primary"
                        : "bg-surface-2 text-muted"
                    }`}
                  >
                    {tab.count}
                  </span>
                )}
              </button>
            );
          })}
        </div>
        <div
          aria-hidden
          className="pointer-events-none absolute inset-y-0 right-0 w-8 bg-gradient-to-l from-canvas to-transparent sm:hidden"
        />
      </div>

      <div
        role="tabpanel"
        id={`liturgi-tabpanel-${activeTab}`}
        aria-labelledby={`liturgi-tab-${activeTab}`}
        className="flex flex-col gap-6"
      >
        {/* Tab 1: Petugas Liturgi */}
        {activeTab === "petugas" && (
          <LiturgiPetugasTab
            scheduleId={schedule.id ?? eventId}
            parokiTimezone={parokiTimezone}
            groupedPetugas={groupedPetugas}
            manageableRoles={manageableRoles}
            isRespondingPetugas={respondPetugas.isPending}
            isRespondingMember={respondPetugasMember.isPending}
            isApprovingSubstitute={approveSubstitute.isPending}
            onReadyPetugas={handleReadyPetugas}
            onMemberConfirmation={handleMemberConfirmation}
            onApproveSubstitute={handleApproveSubstitute}
            onRequestDelete={(petugas) =>
              setConfirmTarget({ type: "delete-petugas", petugas })
            }
          />
        )}

        {/* Tab 2: Daftar Lagu Perayaan */}
        {activeTab === "lagu" && (
          <LiturgiLaguTab
            scheduleId={schedule.id ?? eventId}
            sortedLagu={sortedLagu}
            songPartLookups={songPartLookups}
            canManageLagu={Boolean(schedule.canManageLagu)}
            onRequestDelete={(lagu) =>
              setConfirmTarget({ type: "delete-lagu", lagu })
            }
          />
        )}
      </div>

      <ConfirmDialog
        open={confirmTarget !== null}
        title={
          confirmTarget?.type === "delete-petugas"
            ? t("liturgi.petugasDeleteTitle")
            : t("liturgi.laguDeleteTitle")
        }
        description={
          confirmTarget?.type === "delete-petugas"
            ? t("liturgi.petugasDeleteDescription", {
                name: confirmTarget.petugas.name ?? "",
              })
            : confirmTarget?.type === "delete-lagu"
              ? t("liturgi.laguDeleteDescription", {
                  title: confirmTarget.lagu.judul ?? "",
                })
              : ""
        }
        confirmLabel={
          confirmTarget?.type === "delete-lagu"
            ? t("liturgi.laguDeleteCta")
            : t("liturgi.petugasDeleteCta")
        }
        confirmVariant="danger"
        pending={confirmPending}
        onConfirm={handleConfirmDialog}
        onCancel={() => setConfirmTarget(null)}
      />
    </div>
  );
}
