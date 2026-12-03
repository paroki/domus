import {
  ArrowLeft,
  CalendarDays,
  ExternalLink,
  MapPin,
  Music,
  Pencil,
  Trash2,
  Users,
} from "lucide-react";
import {
  type FormEvent,
  type KeyboardEvent as ReactKeyboardEvent,
  useEffect,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import {
  Link,
  useLocation,
  useNavigate,
  useParams,
  useSearchParams,
} from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import { InductiveDangerZone, InductivePageHeader } from "~/shared/ui/iui";
import {
  useApproveLiturgiPengganti,
  useDeleteLiturgiJadwal,
  useDeleteLiturgiLagu,
  useDeleteLiturgiPetugas,
  useDeleteLiturgiRSVP,
  useRespondLiturgiPetugas,
  useRespondLiturgiPetugasMember,
  useSyncLiturgiAutoRsvp,
  useUpdateLiturgiJadwal,
  useUpsertLiturgiRSVP,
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
  formatParokiTimezoneShort,
  formatRespondedAt,
  fromLocalDatetimeInputValue,
  groupPetugasByRole,
  type LiturgiDetailTab,
  parseLiturgiDetailTab,
  scheduleStatusMeta,
  toLocalDatetimeInputValue,
} from "../model";
import type { Route } from "./+types/LiturgiDetailPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("liturgi.detailTitle")} · Domus` }];
}

type RsvpChoice = "going" | "maybe" | "not_going";

type ConfirmTarget =
  | { type: "cancel-toggle"; nextStatus: "cancelled" | "scheduled" }
  | { type: "delete-schedule" }
  | { type: "delete-petugas"; petugas: LiturgiPetugas }
  | { type: "delete-lagu"; lagu: LiturgiLagu }
  | null;

export default function LiturgiDetailPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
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
        if (tab === "ringkasan") {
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
  const tzShort = formatParokiTimezoneShort(parokiTimezone);

  const scheduleQuery = useLiturgiJadwal(eventId, hasParish);
  const schedule = scheduleQuery.data;
  const songPartLookupsQuery = useLiturgiSongPartLookups(hasParish);
  const songPartLookups = songPartLookupsQuery.data ?? [];

  const updateSchedule = useUpdateLiturgiJadwal(eventId);
  const deleteSchedule = useDeleteLiturgiJadwal();
  const upsertRSVP = useUpsertLiturgiRSVP(eventId);
  const deleteRSVP = useDeleteLiturgiRSVP(eventId);
  const respondPetugas = useRespondLiturgiPetugas(eventId);
  const respondPetugasMember = useRespondLiturgiPetugasMember(eventId);
  const syncAutoRsvp = useSyncLiturgiAutoRsvp(eventId);
  const approveSubstitute = useApproveLiturgiPengganti(eventId);
  const deletePetugas = useDeleteLiturgiPetugas(eventId);
  const deleteLagu = useDeleteLiturgiLagu(eventId);

  const [editingInfo, setEditingInfo] = useState(false);
  const [title, setTitle] = useState("");
  const [location, setLocation] = useState("");
  const [startAt, setStartAt] = useState("");
  const [endAt, setEndAt] = useState("");
  const [description, setDescription] = useState("");
  const [rsvpEnabled, setRsvpEnabled] = useState(true);
  const [rsvpDeadline, setRsvpDeadline] = useState("");
  const [clearRsvpDeadline, setClearRsvpDeadline] = useState(false);

  const [rsvpNote, setRsvpNote] = useState("");
  const [actionError, setActionError] = useState<string | null>(null);
  const [confirmTarget, setConfirmTarget] = useState<ConfirmTarget>(null);

  useEffect(() => {
    if (!schedule) return;
    setTitle(schedule.title ?? "");
    setLocation(schedule.location ?? "");
    setStartAt(toLocalDatetimeInputValue(schedule.startAt, parokiTimezone));
    setEndAt(toLocalDatetimeInputValue(schedule.endAt, parokiTimezone));
    setDescription(schedule.description ?? "");
    setRsvpEnabled(schedule.rsvpEnabled ?? true);
    setRsvpDeadline(
      toLocalDatetimeInputValue(schedule.rsvpDeadline, parokiTimezone),
    );
    setClearRsvpDeadline(false);
    setRsvpNote(schedule.myRsvp?.note ?? "");
  }, [schedule, parokiTimezone]);

  if (!hasParish) {
    return (
      <div className="mx-auto max-w-4xl px-4 py-8">
        <Card className="p-6">
          <h1 className="text-xl font-bold text-fg">
            {t("liturgi.noParishTitle")}
          </h1>
          <p className="mt-2 text-sm text-muted">
            {t("liturgi.noParishDescription")}
          </p>
        </Card>
      </div>
    );
  }

  if (scheduleQuery.isLoading) {
    return (
      <div className="mx-auto max-w-5xl px-4 py-8">
        <Card className="p-6">
          <p className="text-sm text-muted">Memuat detail perayaan Misa…</p>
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
  const myRsvpStatus = schedule.myRsvp?.status as RsvpChoice | undefined;

  async function handleSaveInfo(e: FormEvent) {
    e.preventDefault();
    setActionError(null);

    const trimmedTitle = title.trim();
    if (!trimmedTitle) {
      setActionError(t("liturgi.validationTitleRequired"));
      return;
    }
    if (!startAt || !endAt) {
      setActionError(t("liturgi.validationStartEndRequired"));
      return;
    }
    const startIso = fromLocalDatetimeInputValue(startAt, parokiTimezone);
    const endIso = fromLocalDatetimeInputValue(endAt, parokiTimezone);
    if (!startIso || !endIso || new Date(endIso) <= new Date(startIso)) {
      setActionError(t("liturgi.validationEndAfterStart"));
      return;
    }

    try {
      await updateSchedule.mutateAsync({
        title: trimmedTitle,
        location: location.trim(),
        startAt: startIso,
        endAt: endIso,
        description: description.trim(),
        rsvpEnabled,
        clearRsvpDeadline: clearRsvpDeadline || undefined,
        rsvpDeadline:
          rsvpEnabled && !clearRsvpDeadline && rsvpDeadline
            ? fromLocalDatetimeInputValue(rsvpDeadline, parokiTimezone)
            : undefined,
      });
      setEditingInfo(false);
    } catch (err) {
      setActionError(resolveLiturgiError(err));
    }
  }

  async function handleSubmitRsvp(status: RsvpChoice) {
    setActionError(null);
    try {
      await upsertRSVP.mutateAsync({
        status,
        note: rsvpNote.trim() || undefined,
      });
    } catch (err) {
      setActionError(resolveLiturgiError(err));
    }
  }

  async function handleDeleteRsvp() {
    setActionError(null);
    try {
      await deleteRSVP.mutateAsync();
      setRsvpNote("");
    } catch (err) {
      setActionError(resolveLiturgiError(err));
    }
  }

  async function handleReadyPetugas(petugasId: string) {
    setActionError(null);
    try {
      await respondPetugas.mutateAsync({
        petugasId,
        body: { status: "confirmed" },
      });
    } catch (err) {
      setActionError(resolveLiturgiError(err));
    }
  }

  async function handleMemberConfirmation(
    petugasId: string,
    nextStatus: "confirmed" | "declined",
  ) {
    setActionError(null);
    try {
      await respondPetugasMember.mutateAsync({
        petugasId,
        body: { status: nextStatus },
      });
      if (schedule) {
        const autoRsvpStatus = deriveAutoRsvpStatus(schedule, nextStatus);
        if (autoRsvpStatus) {
          await syncAutoRsvp
            .mutateAsync({ status: autoRsvpStatus })
            .catch(() => undefined);
        }
      }
    } catch (err) {
      setActionError(resolveLiturgiError(err));
    }
  }

  async function handleApproveSubstitute(petugasId: string) {
    setActionError(null);
    try {
      await approveSubstitute.mutateAsync({
        petugasId,
        body: { markConfirmed: false },
      });
    } catch (err) {
      setActionError(resolveLiturgiError(err));
    }
  }

  async function handleConfirmDialog() {
    if (!confirmTarget) return;
    setActionError(null);
    try {
      if (confirmTarget.type === "cancel-toggle") {
        await updateSchedule.mutateAsync({ status: confirmTarget.nextStatus });
      } else if (confirmTarget.type === "delete-schedule") {
        await deleteSchedule.mutateAsync(eventId);
        navigate("/liturgi", { replace: true });
        return;
      } else if (confirmTarget.type === "delete-petugas") {
        if (confirmTarget.petugas.id) {
          await deletePetugas.mutateAsync(confirmTarget.petugas.id);
        }
      } else if (confirmTarget.type === "delete-lagu") {
        if (confirmTarget.lagu.id) {
          await deleteLagu.mutateAsync(confirmTarget.lagu.id);
        }
      }
      setConfirmTarget(null);
    } catch (err) {
      setActionError(resolveLiturgiError(err));
      setConfirmTarget(null);
    }
  }

  const confirmPending =
    updateSchedule.isPending ||
    deleteSchedule.isPending ||
    deletePetugas.isPending ||
    deleteLagu.isPending;

  const tabs: Array<{
    id: LiturgiDetailTab;
    label: string;
    icon: typeof CalendarDays;
    count?: number;
  }> = [
    {
      id: "ringkasan",
      label: t("liturgi.tabRingkasan"),
      icon: CalendarDays,
    },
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

  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-6 px-4 py-8 sm:px-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("liturgi.breadcrumbHome"), to: "/" },
          { label: t("liturgi.breadcrumbLiturgi"), to: "/liturgi" },
          { label: schedule.title ?? t("liturgi.detailTitle") },
        ]}
        title={schedule.title ?? t("liturgi.detailTitle")}
        subtitle={`${statusMeta.label} · ${formatLiturgiRange(schedule.startAt, schedule.endAt, parokiTimezone)}`}
        action={
          <Link
            to={`/event/${schedule.id}`}
            className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
          >
            <ExternalLink aria-hidden className="size-4" />
            {t("liturgi.viewInEventCalendar")}
          </Link>
        }
      />

      {actionError && (
        <Card
          role="alert"
          className="border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
        >
          {actionError}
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
        {activeTab === "ringkasan" && (
          <>
            {/* Card 1: Informasi & Waktu Perayaan Misa */}
            <Card className="space-y-4 p-4 sm:p-6">
              <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                <div className="flex flex-wrap items-center gap-2">
                  <h2 className="text-base font-semibold text-fg">
                    {t("liturgi.scheduleInfoTitle")}
                  </h2>
                  <Badge tone={statusMeta.tone}>{statusMeta.label}</Badge>
                </div>
                {schedule.canManageSchedule && !editingInfo && (
                  <Button
                    variant="outline"
                    onClick={() => setEditingInfo(true)}
                    className="h-11 w-full sm:w-auto"
                  >
                    <Pencil aria-hidden className="size-4" />
                    {t("liturgi.scheduleEditCta")}
                  </Button>
                )}
              </div>

              {!editingInfo ? (
                <div className="space-y-3 text-sm text-fg">
                  <div className="flex flex-col gap-2 sm:flex-row sm:flex-wrap sm:gap-x-6">
                    <span className="inline-flex items-center gap-1.5 text-muted">
                      <CalendarDays aria-hidden className="size-4 shrink-0" />
                      {formatLiturgiRange(
                        schedule.startAt,
                        schedule.endAt,
                        parokiTimezone,
                      )}
                    </span>
                    <span className="inline-flex items-center gap-1.5 text-muted">
                      <MapPin aria-hidden className="size-4 shrink-0" />
                      {schedule.location || t("liturgi.scheduleLocationEmpty")}
                    </span>
                  </div>
                  {schedule.description && (
                    <p className="whitespace-pre-line text-sm text-fg">
                      {schedule.description}
                    </p>
                  )}
                  <div className="flex flex-wrap items-center gap-2 pt-1 text-xs text-muted">
                    <Badge tone={schedule.rsvpEnabled ? "success" : "neutral"}>
                      {schedule.rsvpEnabled
                        ? t("liturgi.scheduleRsvpEnabledLabel")
                        : t("liturgi.scheduleRsvpDisabledLabel")}
                    </Badge>
                    {schedule.rsvpEnabled && schedule.rsvpDeadline && (
                      <span>
                        {t("liturgi.scheduleRsvpDeadlineLabel")}:{" "}
                        {formatRespondedAt(
                          schedule.rsvpDeadline,
                          parokiTimezone,
                        )}
                      </span>
                    )}
                  </div>
                </div>
              ) : (
                <form onSubmit={handleSaveInfo} className="space-y-4">
                  <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                    {t("liturgi.fieldTitle")}
                    <input
                      type="text"
                      required
                      value={title}
                      onChange={(e) => setTitle(e.target.value)}
                      className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                    />
                  </label>

                  <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                    {t("liturgi.fieldLocation")}
                    <input
                      type="text"
                      value={location}
                      onChange={(e) => setLocation(e.target.value)}
                      className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                    />
                  </label>

                  <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                      {`${t("liturgi.fieldStartAt")} (${tzShort})`}
                      <input
                        type="datetime-local"
                        required
                        value={startAt}
                        onChange={(e) => setStartAt(e.target.value)}
                        className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                      />
                    </label>

                    <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                      {`${t("liturgi.fieldEndAt")} (${tzShort})`}
                      <input
                        type="datetime-local"
                        required
                        value={endAt}
                        onChange={(e) => setEndAt(e.target.value)}
                        className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                      />
                    </label>
                  </div>

                  <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                    {t("liturgi.fieldDescription")}
                    <textarea
                      rows={3}
                      value={description}
                      onChange={(e) => setDescription(e.target.value)}
                      className="w-full rounded-lg border border-line bg-canvas px-3.5 py-2.5 text-base text-fg sm:text-sm"
                    />
                  </label>

                  <label className="flex min-h-11 items-center gap-2.5 text-sm font-medium text-fg">
                    <input
                      type="checkbox"
                      checked={rsvpEnabled}
                      onChange={(e) => setRsvpEnabled(e.target.checked)}
                      className="size-4 rounded border-line"
                    />
                    {t("liturgi.fieldRsvpEnabled")}
                  </label>

                  {rsvpEnabled && (
                    <div className="space-y-2">
                      <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                        {`${t("liturgi.fieldRsvpDeadline")} (${tzShort})`}
                        <input
                          type="datetime-local"
                          disabled={clearRsvpDeadline}
                          value={clearRsvpDeadline ? "" : rsvpDeadline}
                          onChange={(e) => setRsvpDeadline(e.target.value)}
                          className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg disabled:opacity-50 sm:text-sm"
                        />
                      </label>
                      {schedule.rsvpDeadline && (
                        <label className="flex min-h-11 items-center gap-2 text-xs text-muted">
                          <input
                            type="checkbox"
                            checked={clearRsvpDeadline}
                            onChange={(e) =>
                              setClearRsvpDeadline(e.target.checked)
                            }
                            className="size-4 rounded border-line"
                          />
                          {t("liturgi.scheduleClearRsvpDeadline")}
                        </label>
                      )}
                    </div>
                  )}

                  <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() => setEditingInfo(false)}
                      className="h-11 w-full sm:w-auto"
                    >
                      {t("liturgi.ministriesCancel")}
                    </Button>
                    <Button
                      type="submit"
                      disabled={updateSchedule.isPending}
                      className="h-11 w-full sm:w-auto"
                    >
                      {updateSchedule.isPending
                        ? t("liturgi.scheduleSaving")
                        : t("liturgi.scheduleSaveCta")}
                    </Button>
                  </div>
                </form>
              )}
            </Card>

            {/* Card 2: RSVP Kehadiran Umat */}
            <Card className="space-y-4 p-4 sm:p-6">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <h2 className="text-base font-semibold text-fg">
                  {t("liturgi.rsvpCardTitle")}
                </h2>
                {myRsvpStatus && (
                  <Badge
                    tone={
                      myRsvpStatus === "going"
                        ? "success"
                        : myRsvpStatus === "not_going"
                          ? "danger"
                          : "warning"
                    }
                  >
                    {t("liturgi.rsvpMyStatus")}:{" "}
                    {myRsvpStatus === "going"
                      ? t("liturgi.rsvpGoing")
                      : myRsvpStatus === "maybe"
                        ? t("liturgi.rsvpMaybe")
                        : t("liturgi.rsvpNotGoing")}
                  </Badge>
                )}
              </div>

              <div className="grid grid-cols-3 divide-x divide-line rounded-lg bg-surface-2/40">
                <div className="p-3 text-center">
                  <p className="text-lg font-bold tabular-nums text-fg">
                    {schedule.rsvpSummary?.going ?? 0}
                  </p>
                  <p className="text-xs text-muted">{t("liturgi.rsvpGoing")}</p>
                </div>
                <div className="p-3 text-center">
                  <p className="text-lg font-bold tabular-nums text-fg">
                    {schedule.rsvpSummary?.maybe ?? 0}
                  </p>
                  <p className="text-xs text-muted">{t("liturgi.rsvpMaybe")}</p>
                </div>
                <div className="p-3 text-center">
                  <p className="text-lg font-bold tabular-nums text-fg">
                    {schedule.rsvpSummary?.notGoing ?? 0}
                  </p>
                  <p className="text-xs text-muted">
                    {t("liturgi.rsvpNotGoing")}
                  </p>
                </div>
              </div>

              {schedule.canRsvp && schedule.rsvpOpen ? (
                <div className="space-y-3">
                  <input
                    type="text"
                    aria-label={t("liturgi.rsvpNotePlaceholder")}
                    value={rsvpNote}
                    onChange={(e) => setRsvpNote(e.target.value)}
                    placeholder={t("liturgi.rsvpNotePlaceholder")}
                    className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
                  />
                  <div className="flex flex-col gap-2 sm:flex-row sm:flex-wrap">
                    <Button
                      type="button"
                      variant={myRsvpStatus === "going" ? "primary" : "outline"}
                      disabled={upsertRSVP.isPending}
                      onClick={() => handleSubmitRsvp("going")}
                      className="h-11 w-full sm:w-auto"
                    >
                      {t("liturgi.rsvpGoing")}
                    </Button>
                    <Button
                      type="button"
                      variant={myRsvpStatus === "maybe" ? "primary" : "outline"}
                      disabled={upsertRSVP.isPending}
                      onClick={() => handleSubmitRsvp("maybe")}
                      className="h-11 w-full sm:w-auto"
                    >
                      {t("liturgi.rsvpMaybe")}
                    </Button>
                    <Button
                      type="button"
                      variant={
                        myRsvpStatus === "not_going" ? "danger" : "outline"
                      }
                      disabled={upsertRSVP.isPending}
                      onClick={() => handleSubmitRsvp("not_going")}
                      className="h-11 w-full sm:w-auto"
                    >
                      {t("liturgi.rsvpNotGoing")}
                    </Button>
                    {schedule.myRsvp && (
                      <Button
                        type="button"
                        variant="ghost"
                        disabled={deleteRSVP.isPending}
                        onClick={handleDeleteRsvp}
                        className="h-11 w-full sm:w-auto"
                      >
                        {t("liturgi.rsvpRemove")}
                      </Button>
                    )}
                  </div>
                </div>
              ) : (
                <p className="text-sm text-muted">
                  {t("liturgi.rsvpClosedNote")}
                </p>
              )}
            </Card>

            {/* Zona Bahaya (pada tab Ringkasan & RSVP) */}
            {schedule.canManageSchedule && (
              <InductiveDangerZone
                title={t("liturgi.dangerZoneTitle")}
                description={t("liturgi.dangerZoneDescription")}
                action={
                  <div className="flex flex-col gap-2 sm:flex-row">
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() =>
                        setConfirmTarget({
                          type: "cancel-toggle",
                          nextStatus:
                            schedule.status === "cancelled"
                              ? "scheduled"
                              : "cancelled",
                        })
                      }
                      className="h-11 w-full sm:w-auto"
                    >
                      {schedule.status === "cancelled"
                        ? t("liturgi.reopenScheduleCta")
                        : t("liturgi.cancelScheduleCta")}
                    </Button>
                    <Button
                      type="button"
                      variant="danger"
                      onClick={() =>
                        setConfirmTarget({ type: "delete-schedule" })
                      }
                      className="h-11 w-full sm:w-auto"
                    >
                      <Trash2 aria-hidden className="size-4" />
                      {t("liturgi.deleteScheduleCta")}
                    </Button>
                  </div>
                }
              />
            )}
          </>
        )}

        {/* Tab 2: Petugas Liturgi */}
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

        {/* Tab 3: Daftar Lagu Perayaan */}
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
          confirmTarget?.type === "cancel-toggle"
            ? confirmTarget.nextStatus === "cancelled"
              ? t("liturgi.cancelScheduleTitle")
              : t("liturgi.reopenScheduleTitle")
            : confirmTarget?.type === "delete-schedule"
              ? t("liturgi.deleteScheduleTitle")
              : confirmTarget?.type === "delete-petugas"
                ? t("liturgi.petugasDeleteTitle")
                : t("liturgi.laguDeleteTitle")
        }
        description={
          confirmTarget?.type === "cancel-toggle"
            ? confirmTarget.nextStatus === "cancelled"
              ? t("liturgi.cancelScheduleDescription")
              : t("liturgi.reopenScheduleDescription")
            : confirmTarget?.type === "delete-schedule"
              ? t("liturgi.deleteScheduleDescription", {
                  title: schedule.title ?? "",
                })
              : confirmTarget?.type === "delete-petugas"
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
          confirmTarget?.type === "cancel-toggle"
            ? confirmTarget.nextStatus === "cancelled"
              ? t("liturgi.cancelScheduleCta")
              : t("liturgi.reopenScheduleCta")
            : t("liturgi.petugasDeleteCta")
        }
        confirmVariant={
          confirmTarget?.type === "cancel-toggle" &&
          confirmTarget.nextStatus === "scheduled"
            ? "primary"
            : "danger"
        }
        pending={confirmPending}
        onConfirm={handleConfirmDialog}
        onCancel={() => setConfirmTarget(null)}
      />
    </div>
  );
}
