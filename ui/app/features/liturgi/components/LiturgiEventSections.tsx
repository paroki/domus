import { Users } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Card } from "~/shared/ui/Card";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import {
  useApproveLiturgiPengganti,
  useDeleteLiturgiPetugas,
  useRespondLiturgiPetugas,
  useRespondLiturgiPetugasMember,
  useSyncLiturgiAutoRsvp,
} from "../api/actions";
import { resolveLiturgiError } from "../api/errors";
import { useLiturgiJadwal } from "../api/queries";
import type { LiturgiPetugas } from "../api/types";
import { deriveAutoRsvpStatus, groupPetugasByRole } from "../model";
import { LiturgiPetugasTab } from "./LiturgiPetugasTab";

type ConfirmTarget = { type: "delete-petugas"; petugas: LiturgiPetugas } | null;

export function useLiturgiEventExtension(ctx: {
  eventId: string;
  parokiTimezone: string;
  hasParish: boolean;
  isParishMass: boolean;
}) {
  const { t } = useTranslation();
  const enabled = ctx.hasParish && ctx.isParishMass;

  const scheduleQuery = useLiturgiJadwal(ctx.eventId, enabled);
  const schedule = scheduleQuery.data;

  const respondPetugas = useRespondLiturgiPetugas(ctx.eventId);
  const respondPetugasMember = useRespondLiturgiPetugasMember(ctx.eventId);
  const syncAutoRsvp = useSyncLiturgiAutoRsvp(ctx.eventId);
  const approveSubstitute = useApproveLiturgiPengganti(ctx.eventId);
  const deletePetugas = useDeleteLiturgiPetugas(ctx.eventId);

  const [actionFeedback, setActionFeedback] = useState<{
    tone: "success" | "error";
    message: string;
  } | null>(null);
  const [confirmTarget, setConfirmTarget] = useState<ConfirmTarget>(null);

  if (!enabled) {
    return { tabs: [] };
  }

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

  const loadingSkeleton = (
    <div
      role="status"
      aria-label={t("liturgi.loadingDetail")}
      className="space-y-4 rounded-xl border border-line bg-surface p-4 sm:p-6"
    >
      <div className="h-5 w-44 animate-pulse rounded bg-surface-2 motion-reduce:animate-none" />
      <div className="h-16 animate-pulse rounded-lg bg-surface-2 motion-reduce:animate-none" />
      <div className="h-16 animate-pulse rounded-lg bg-surface-2 motion-reduce:animate-none" />
    </div>
  );

  const errorCard = scheduleQuery.isError ? (
    <Card className="border-danger/30 bg-danger-bg p-4 text-sm text-danger-fg">
      {resolveLiturgiError(scheduleQuery.error)}
    </Card>
  ) : null;

  const groupedPetugas = groupPetugasByRole(schedule?.petugas);
  const manageableRoles = new Set(schedule?.manageableRoles ?? []);
  const confirmPending = deletePetugas.isPending;

  return {
    tabs: [
      {
        id: "petugas" as const,
        label: t("liturgi.tabPetugas"),
        icon: Users,
        count: schedule ? (schedule.petugas ?? []).length : undefined,
        content: scheduleQuery.isLoading ? (
          loadingSkeleton
        ) : errorCard || !schedule ? (
          errorCard
        ) : (
          <LiturgiPetugasTab
            scheduleId={schedule.id ?? ctx.eventId}
            parokiTimezone={ctx.parokiTimezone}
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
        ),
      },
    ],
    feedback: actionFeedback,
    dialogs: (
      <ConfirmDialog
        open={confirmTarget !== null}
        title={t("liturgi.petugasDeleteTitle")}
        description={
          confirmTarget?.type === "delete-petugas"
            ? t("liturgi.petugasDeleteDescription", {
                name: confirmTarget.petugas.name ?? "",
              })
            : ""
        }
        confirmLabel={t("liturgi.petugasDeleteCta")}
        confirmVariant="danger"
        pending={confirmPending}
        onConfirm={handleConfirmDialog}
        onCancel={() => setConfirmTarget(null)}
      />
    ),
  };
}
