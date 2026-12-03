import { Check, Pencil, Plus, Trash2, Users } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import type { LiturgiPetugas } from "../api/types";
import {
  formatRespondedAt,
  formatSubstituteLabel,
  hasSubstituteProposal,
  LITURGI_BIDANG,
  type LiturgiRoleSlug,
  petugasStatusMeta,
} from "../model";

interface LiturgiPetugasTabProps {
  scheduleId: string;
  parokiTimezone: string;
  groupedPetugas: Record<LiturgiRoleSlug, LiturgiPetugas[]>;
  manageableRoles: Set<string>;
  isRespondingPetugas: boolean;
  isRespondingMember: boolean;
  isApprovingSubstitute: boolean;
  onReadyPetugas: (petugasId: string) => void;
  onMemberConfirmation: (
    petugasId: string,
    nextStatus: "confirmed" | "declined",
  ) => void;
  onApproveSubstitute: (petugasId: string) => void;
  onRequestDelete: (petugas: LiturgiPetugas) => void;
}

export function LiturgiPetugasTab({
  scheduleId,
  parokiTimezone,
  groupedPetugas,
  manageableRoles,
  isRespondingPetugas,
  isRespondingMember,
  isApprovingSubstitute,
  onReadyPetugas,
  onMemberConfirmation,
  onApproveSubstitute,
  onRequestDelete,
}: LiturgiPetugasTabProps) {
  const { t } = useTranslation();

  return (
    <Card className="space-y-5 p-4 sm:p-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-center gap-2">
          <Users aria-hidden className="size-5 text-muted" />
          <h2 className="text-base font-semibold text-fg">
            {t("liturgi.petugasCardTitle")}
          </h2>
        </div>
        {manageableRoles.size > 0 && (
          <Link
            to={`/liturgi/${scheduleId}/petugas/new`}
            className={`${buttonClass("primary")} h-11 w-full sm:w-auto`}
          >
            <Plus aria-hidden className="size-4" />
            {t("liturgi.petugasAddCta")}
          </Link>
        )}
      </div>

      <div className="space-y-5">
        {LITURGI_BIDANG.filter(
          (ministry) =>
            manageableRoles.size > 0 ||
            groupedPetugas[ministry.slug].length > 0,
        ).map((ministry) => {
          const rows = groupedPetugas[ministry.slug];
          const canAddRole = manageableRoles.has(ministry.slug);
          return (
            <section
              key={ministry.slug}
              className="space-y-3 border-t border-line pt-4 first:border-t-0 first:pt-0"
            >
              <div className="flex items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                  <h3 className="text-sm font-semibold text-fg">
                    {ministry.label}
                  </h3>
                  <Badge tone="neutral">{rows.length}</Badge>
                </div>
                {canAddRole && (
                  <Link
                    to={`/liturgi/${scheduleId}/petugas/new?role=${ministry.slug}`}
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
                    const memberConfs = p.memberConfirmations ?? [];
                    const confirmedCount = memberConfs.filter(
                      (c) => c.status === "confirmed",
                    ).length;
                    const declinedCount = memberConfs.filter(
                      (c) => c.status === "declined",
                    ).length;

                    return (
                      <li
                        key={p.id}
                        className="flex flex-col gap-3 py-3 first:pt-0 last:pb-0"
                      >
                        <div className="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
                          <div className="space-y-1">
                            <div className="flex flex-wrap items-center gap-2">
                              {p.slotLabel && (
                                <Badge tone="neutral">{p.slotLabel}</Badge>
                              )}
                              <span className="text-sm font-semibold text-fg">
                                {p.name}
                              </span>
                              {p.orgId && (
                                <Badge tone="neutral">
                                  {t("liturgi.petugasOrgIndicator")}
                                </Badge>
                              )}
                              <Badge tone={pMeta.tone}>{pMeta.label}</Badge>
                              {p.myMemberConfirmation && (
                                <Badge
                                  tone={
                                    p.myMemberConfirmation.status ===
                                    "confirmed"
                                      ? "success"
                                      : "danger"
                                  }
                                >
                                  {p.myMemberConfirmation.status === "confirmed"
                                    ? t("liturgi.petugasMemberConfirmedBadge")
                                    : t("liturgi.petugasMemberDeclinedBadge")}
                                </Badge>
                              )}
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
                            {p.orgId && memberConfs.length > 0 && (
                              <div className="mt-2 space-y-1.5 border-t border-line/60 pt-2">
                                <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                                  <span className="font-medium text-fg">
                                    {t("liturgi.petugasMemberListTitle")}
                                  </span>
                                  <span className="text-muted">
                                    {t("liturgi.petugasMemberSummary", {
                                      confirmed: confirmedCount,
                                      declined: declinedCount,
                                    })}
                                  </span>
                                </div>
                                <ul className="flex flex-wrap gap-1.5">
                                  {memberConfs.map((mc) => (
                                    <li key={mc.id}>
                                      <Badge
                                        tone={
                                          mc.status === "confirmed"
                                            ? "success"
                                            : "danger"
                                        }
                                      >
                                        {mc.userName}
                                      </Badge>
                                    </li>
                                  ))}
                                </ul>
                              </div>
                            )}
                          </div>

                          <div className="flex flex-col gap-2 sm:items-end">
                            <div className="flex flex-col gap-2 sm:flex-row sm:flex-wrap sm:justify-end">
                              {p.canConfirmMember && p.id && (
                                <>
                                  {p.myMemberConfirmation?.status !==
                                    "confirmed" && (
                                    <Button
                                      type="button"
                                      variant="primary"
                                      disabled={isRespondingMember}
                                      onClick={() =>
                                        onMemberConfirmation(
                                          p.id as string,
                                          "confirmed",
                                        )
                                      }
                                      className="h-11 w-full sm:w-auto"
                                    >
                                      <Check aria-hidden className="size-4" />
                                      {t("liturgi.petugasMemberConfirmCta")}
                                    </Button>
                                  )}
                                  {p.myMemberConfirmation?.status !==
                                    "declined" && (
                                    <Button
                                      type="button"
                                      variant="outline"
                                      disabled={isRespondingMember}
                                      onClick={() =>
                                        onMemberConfirmation(
                                          p.id as string,
                                          "declined",
                                        )
                                      }
                                      className="h-11 w-full sm:w-auto"
                                    >
                                      {t("liturgi.petugasMemberDeclineCta")}
                                    </Button>
                                  )}
                                </>
                              )}

                              {p.canRespond && p.id && (
                                <>
                                  {p.status !== "confirmed" && (
                                    <Button
                                      type="button"
                                      variant="primary"
                                      disabled={isRespondingPetugas}
                                      onClick={() =>
                                        onReadyPetugas(p.id as string)
                                      }
                                      className="h-11 w-full sm:w-auto"
                                    >
                                      <Check aria-hidden className="size-4" />
                                      {t("liturgi.petugasReadyCta")}
                                    </Button>
                                  )}
                                  <Link
                                    to={`/liturgi/${scheduleId}/petugas/${p.id}/respond`}
                                    className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
                                  >
                                    {t("liturgi.petugasRespondCta")}
                                  </Link>
                                </>
                              )}

                              {canApproveSub && p.id && (
                                <Button
                                  type="button"
                                  variant="primary"
                                  disabled={isApprovingSubstitute}
                                  onClick={() =>
                                    onApproveSubstitute(p.id as string)
                                  }
                                  className="h-11 w-full sm:w-auto"
                                >
                                  {t("liturgi.petugasApproveSubstituteCta")}
                                </Button>
                              )}
                            </div>

                            {p.canEdit && p.id && (
                              <div className="grid grid-cols-2 gap-2 sm:flex sm:flex-row">
                                <Link
                                  to={`/liturgi/${scheduleId}/petugas/${p.id}/edit`}
                                  className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
                                >
                                  <Pencil aria-hidden className="size-4" />
                                  {t("liturgi.petugasEditCta")}
                                </Link>
                                <Button
                                  type="button"
                                  variant="danger"
                                  onClick={() => onRequestDelete(p)}
                                  className="h-11 w-full sm:w-auto"
                                >
                                  <Trash2 aria-hidden className="size-4" />
                                  {t("liturgi.petugasDeleteCta")}
                                </Button>
                              </div>
                            )}
                          </div>
                        </div>
                      </li>
                    );
                  })}
                </ul>
              )}
            </section>
          );
        })}
        {manageableRoles.size === 0 &&
          (() => {
            const emptyCount = LITURGI_BIDANG.filter(
              (m) => groupedPetugas[m.slug].length === 0,
            ).length;
            if (emptyCount === 0) return null;
            return (
              <p className="border-t border-line pt-3 text-xs text-muted">
                {emptyCount === LITURGI_BIDANG.length
                  ? t("liturgi.petugasEmptyMinistry")
                  : t("liturgi.petugasEmptySummary", { count: emptyCount })}
              </p>
            );
          })()}
      </div>
    </Card>
  );
}
