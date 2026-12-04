import { ArrowLeft, Check, Pencil, Plus, Trash2, Users } from "lucide-react";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useLocation, useParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import { InductivePageHeader } from "~/shared/ui/iui";
import {
  useApproveLiturgiPengganti,
  useDeleteLiturgiPetugas,
} from "../api/actions";
import { resolveLiturgiError } from "../api/errors";
import { useActiveParoki, useLiturgiJadwal } from "../api/queries";
import type { LiturgiPetugas } from "../api/types";
import { LiturgiScheduleContextCard } from "../components/LiturgiScheduleContextCard";
import {
  DEFAULT_PAROKI_TIMEZONE,
  formatRespondedAt,
  formatSubstituteLabel,
  groupPetugasByRole,
  hasSubstituteProposal,
  LITURGI_BIDANG,
  petugasStatusMeta,
} from "../model";
import type { Route } from "./+types/LiturgiPetugasManagePage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("liturgi.petugasManageTitle")} · Domus` }];
}

export default function LiturgiPetugasManagePage() {
  const { t } = useTranslation();
  const location = useLocation();
  const { eventId = "" } = useParams();
  const { data: me } = useMe();
  const parokiId = me?.activeParokiId ?? "";

  const activeParokiQuery = useActiveParoki();
  const parokiTimezone =
    activeParokiQuery.data?.timezone || DEFAULT_PAROKI_TIMEZONE;
  const scheduleQuery = useLiturgiJadwal(eventId, Boolean(parokiId));
  const schedule = scheduleQuery.data;

  const approveSubstitute = useApproveLiturgiPengganti(eventId);
  const deletePetugas = useDeleteLiturgiPetugas(eventId);

  const locationFeedback = (
    location.state as {
      feedback?: { tone: "success" | "error"; message: string };
    } | null
  )?.feedback;

  const [actionFeedback, setActionFeedback] = useState<{
    tone: "success" | "error";
    message: string;
  } | null>(locationFeedback ?? null);
  const [confirmDelete, setConfirmDelete] = useState<LiturgiPetugas | null>(
    null,
  );

  const groupedPetugas = useMemo(
    () => groupPetugasByRole(schedule?.petugas),
    [schedule?.petugas],
  );
  const manageableRoles = useMemo(
    () => new Set(schedule?.manageableRoles ?? []),
    [schedule?.manageableRoles],
  );

  const returnTo = encodeURIComponent(`/liturgi/${eventId}/petugas`);
  const detailUrl = `/event/${eventId}?tab=petugas`;
  const listUrl = "/liturgi";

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

  async function handleConfirmDelete() {
    if (!confirmDelete?.id) return;
    setActionFeedback(null);
    try {
      await deletePetugas.mutateAsync(confirmDelete.id);
      setActionFeedback({
        tone: "success",
        message: t("liturgi.statusPetugasDeleted"),
      });
      setConfirmDelete(null);
    } catch (err) {
      setActionFeedback({
        tone: "error",
        message: resolveLiturgiError(err),
      });
      setConfirmDelete(null);
    }
  }

  if (scheduleQuery.isLoading) {
    return (
      <div className="mx-auto max-w-4xl px-4 py-8">
        <Card role="status" className="p-6">
          <p className="text-sm text-muted">{t("liturgi.loadingDetail")}</p>
        </Card>
      </div>
    );
  }

  if (scheduleQuery.isError || !schedule) {
    return (
      <div className="mx-auto max-w-4xl space-y-4 px-4 py-8">
        <Link to={listUrl} className={`${buttonClass("outline")} h-11 w-fit`}>
          <ArrowLeft aria-hidden className="size-4" />
          {t("liturgi.breadcrumbLiturgi")}
        </Link>
        <Card
          role="alert"
          className="flex flex-col items-start gap-3 border-danger/30 bg-danger-bg p-4 text-sm text-danger-fg sm:flex-row sm:items-center sm:justify-between"
        >
          <span>{resolveLiturgiError(scheduleQuery.error)}</span>
          <Button
            type="button"
            variant="outline"
            onClick={() => scheduleQuery.refetch()}
            className="h-11 shrink-0 bg-surface text-fg"
          >
            {t("liturgi.retryCta")}
          </Button>
        </Card>
      </div>
    );
  }

  const scheduleId = schedule.id ?? eventId;

  return (
    <div className="mx-auto flex w-full min-w-0 max-w-4xl flex-col gap-5 px-4 pt-6 pb-24 sm:gap-6 sm:px-6 sm:pt-8">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("event.breadcrumbHome"), to: "/" },
          { label: t("liturgi.breadcrumbLiturgi"), to: listUrl },
          {
            label: schedule.title ?? t("event.detailFallbackTitle"),
            to: detailUrl,
          },
          { label: t("liturgi.petugasManageTitle") },
        ]}
        title={t("liturgi.petugasManageTitle")}
        subtitle={t("liturgi.petugasManageSubtitle")}
        action={
          <Link to={listUrl} className={`${buttonClass("outline")} h-11`}>
            <ArrowLeft aria-hidden className="size-4" />
            {t("liturgi.breadcrumbLiturgi")}
          </Link>
        }
      />

      <LiturgiScheduleContextCard
        schedule={schedule}
        parokiTimezone={parokiTimezone}
      />

      {actionFeedback && (
        <div
          role={actionFeedback.tone === "error" ? "alert" : "status"}
          className={`rounded-xl border px-4 py-3 text-sm ${
            actionFeedback.tone === "error"
              ? "border-danger/30 bg-danger-bg text-danger-fg"
              : "border-success/30 bg-success-bg text-success-fg"
          }`}
        >
          {actionFeedback.message}
        </div>
      )}

      {manageableRoles.size === 0 ? (
        <Card className="p-6 text-sm text-muted">
          {t("liturgi.petugasManageNoAccess")}
        </Card>
      ) : (
        <Card className="space-y-5 p-4 sm:p-6">
          {LITURGI_BIDANG.map((ministry) => {
            const rows = groupedPetugas[ministry.slug];
            const canAddRole = manageableRoles.has(ministry.slug);
            return (
              <section
                key={ministry.slug}
                className="space-y-3 border-t border-line pt-4 first:border-t-0 first:pt-0"
              >
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    <h2 className="text-sm font-semibold text-fg">
                      {ministry.label}
                    </h2>
                    <Badge tone="neutral">{rows.length}</Badge>
                  </div>
                  {canAddRole && (
                    <Link
                      to={`/liturgi/${scheduleId}/petugas/new?role=${ministry.slug}&returnTo=${returnTo}`}
                      className={`${buttonClass("outline", "sm")} shrink-0`}
                    >
                      <Plus aria-hidden className="size-4" />
                      {t("liturgi.petugasAddShort")}
                    </Link>
                  )}
                </div>

                {rows.length === 0 ? (
                  <p className="text-sm text-muted">
                    {t("liturgi.petugasEmptyMinistry")}
                  </p>
                ) : (
                  <ul className="divide-y divide-line/70">
                    {rows.map((p) => {
                      const pMeta = petugasStatusMeta(p.status);
                      const subLabel = formatSubstituteLabel(p);
                      const canApproveSub =
                        Boolean(p.canApproveSubstitute) &&
                        hasSubstituteProposal(p);
                      const respondedLabel = formatRespondedAt(
                        p.respondedAt,
                        parokiTimezone,
                      );

                      return (
                        <li
                          key={p.id}
                          className="flex flex-col gap-3 py-3 first:pt-0 last:pb-0 sm:flex-row sm:items-start sm:justify-between"
                        >
                          <div className="min-w-0 flex-1 space-y-1">
                            <div className="flex flex-wrap items-center gap-2">
                              {p.slotLabel && (
                                <Badge tone="neutral">{p.slotLabel}</Badge>
                              )}
                              <span className="text-sm font-semibold text-fg">
                                {p.name}
                              </span>
                              {p.orgId && (
                                <span className="inline-flex items-center gap-1 text-xs text-muted">
                                  <Users aria-hidden className="size-3.5" />
                                  <span>
                                    {t("liturgi.petugasOrgIndicator")}
                                  </span>
                                </span>
                              )}
                              <Badge tone={pMeta.tone}>{pMeta.label}</Badge>
                            </div>
                            {respondedLabel && (
                              <p className="text-xs text-muted">
                                {t("liturgi.petugasRespondedPrefix", {
                                  time: respondedLabel,
                                })}
                              </p>
                            )}
                            {p.note && (
                              <p className="text-sm text-muted">{p.note}</p>
                            )}
                            {subLabel && (
                              <p className="rounded-lg border border-line bg-canvas px-3 py-2 text-xs font-medium text-fg">
                                {subLabel}
                              </p>
                            )}
                          </div>

                          {(canApproveSub || p.canEdit) && p.id && (
                            <div className="flex flex-wrap items-center gap-2 sm:shrink-0">
                              {canApproveSub && (
                                <Button
                                  type="button"
                                  variant="primary"
                                  disabled={approveSubstitute.isPending}
                                  onClick={() =>
                                    handleApproveSubstitute(p.id as string)
                                  }
                                  className="h-11 flex-1 sm:flex-initial"
                                >
                                  <Check aria-hidden className="size-4" />
                                  {t("liturgi.petugasApproveSubstituteCta")}
                                </Button>
                              )}
                              {p.canEdit && (
                                <>
                                  <Link
                                    to={`/liturgi/${scheduleId}/petugas/${p.id}/edit?returnTo=${returnTo}`}
                                    className={`${buttonClass("outline")} h-11 flex-1 sm:flex-initial`}
                                  >
                                    <Pencil aria-hidden className="size-4" />
                                    {t("liturgi.petugasEditCta")}
                                  </Link>
                                  <Button
                                    type="button"
                                    variant="danger"
                                    onClick={() => setConfirmDelete(p)}
                                    className="h-11 flex-1 sm:flex-initial"
                                  >
                                    <Trash2 aria-hidden className="size-4" />
                                    {t("liturgi.petugasDeleteCta")}
                                  </Button>
                                </>
                              )}
                            </div>
                          )}
                        </li>
                      );
                    })}
                  </ul>
                )}
              </section>
            );
          })}
        </Card>
      )}

      <ConfirmDialog
        open={confirmDelete !== null}
        title={t("liturgi.petugasDeleteTitle")}
        description={
          confirmDelete
            ? t("liturgi.petugasDeleteDescription", {
                name: confirmDelete.name ?? "",
              })
            : ""
        }
        confirmLabel={t("liturgi.petugasDeleteCta")}
        confirmVariant="danger"
        pending={deletePetugas.isPending}
        onConfirm={handleConfirmDelete}
        onCancel={() => setConfirmDelete(null)}
      />
    </div>
  );
}
