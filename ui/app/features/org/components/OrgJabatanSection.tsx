import { Network, Pencil, Plus, Trash2 } from "lucide-react";
import { type ReactNode, useId } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import type { OrgJabatanResponse, OrgPeriodeResponse } from "../api/types";
import type { OrgJabatanNode } from "../model";

interface OrgJabatanSectionProps {
  orgId: string;
  periods: OrgPeriodeResponse[];
  selectedPeriodeId: string;
  onSelectPeriode: (id: string) => void;
  jabatanTree: OrgJabatanNode<OrgJabatanResponse>[];
  isLoading: boolean;
  canManageOrg: boolean;
  isDeleting: boolean;
  onRequestDelete: (jabatan: OrgJabatanResponse) => void;
}

export function OrgJabatanSection({
  orgId,
  periods,
  selectedPeriodeId,
  onSelectPeriode,
  jabatanTree,
  isLoading,
  canManageOrg,
  isDeleting,
  onRequestDelete,
}: OrgJabatanSectionProps) {
  const { t } = useTranslation();
  const headingId = useId();

  function renderJabatanNodes(
    nodes: OrgJabatanNode<OrgJabatanResponse>[],
  ): ReactNode[] {
    return nodes.flatMap((node) => {
      const j = node.item;
      const roleTitle = j.jabatan ?? "";
      // ponytail: cap visual tree indentation at 48px (3 levels) to prevent horizontal overflow on 360px screens
      const indentPx = Math.min(node.depth, 3) * 16;
      const row = (
        <li
          key={j.id}
          className="flex flex-wrap items-center justify-between gap-3 py-3"
          style={{ paddingLeft: `${indentPx}px` }}
        >
          <div className="flex min-w-0 flex-1 flex-col gap-1">
            <div className="flex flex-wrap items-center gap-2">
              {node.depth > 0 && (
                <span aria-hidden className="text-xs text-muted">
                  ↳
                </span>
              )}
              <span className="font-semibold text-fg">{j.jabatan}</span>
              {j.nama ? (
                <span className="text-sm text-fg">· {j.nama}</span>
              ) : (
                <Badge tone="neutral">{t("org.unassignedJabatan")}</Badge>
              )}
              {j.userId && (
                <Badge tone="neutral">{t("org.userAccountBadge")}</Badge>
              )}
              {j.umatId && (
                <Badge tone="neutral">{t("org.umatDataBadge")}</Badge>
              )}
              {!j.active && (
                <Badge tone="danger">{t("org.statusInactive")}</Badge>
              )}
            </div>
            {(j.startDate || j.endDate) && (
              <p className="text-xs text-muted">
                {t("org.jabatanTenure", {
                  start: j.startDate ?? "—",
                  end: j.endDate ?? "—",
                })}
              </p>
            )}
          </div>

          {canManageOrg && (
            <div className="flex flex-wrap items-center gap-2">
              <Link
                to={`/org/${orgId}/periode/${selectedPeriodeId}/jabatan/new?parentId=${j.id}`}
                aria-label={`${t("org.addSubJabatan")} ${roleTitle}`}
                className={`${buttonClass("outline")} min-h-11 px-3 text-xs sm:min-h-10`}
              >
                <Plus aria-hidden className="size-3.5" />
                {t("org.addSubJabatan")}
              </Link>
              <Link
                to={`/org/${orgId}/periode/${selectedPeriodeId}/jabatan/${j.id}/edit`}
                aria-label={`${t("org.editAction")} ${roleTitle}`}
                className={`${buttonClass("outline")} min-h-11 px-3 text-xs sm:min-h-10`}
              >
                <Pencil aria-hidden className="size-3.5" />
                {t("org.editAction")}
              </Link>
              <Button
                variant="danger"
                className="min-h-11 px-3 text-xs sm:min-h-10"
                aria-label={`${t("org.deleteAction")} ${roleTitle}`}
                disabled={isDeleting}
                onClick={() => onRequestDelete(j)}
              >
                <Trash2 aria-hidden className="size-3.5" />
                {t("org.deleteAction")}
              </Button>
            </div>
          )}
        </li>
      );
      return [row, ...renderJabatanNodes(node.children)];
    });
  }

  return (
    <section aria-labelledby={headingId}>
      <Card className="flex flex-col gap-4 p-4 sm:p-6">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2">
            <Network aria-hidden className="size-5 text-primary" />
            <h2 id={headingId} className="text-lg font-semibold text-fg">
              {t("org.jabatanTitle")}
            </h2>
          </div>
          <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row sm:items-center">
            {periods.length > 0 && (
              <select
                aria-label={t("org.selectPeriodeAria")}
                value={selectedPeriodeId}
                onChange={(e) => onSelectPeriode(e.target.value)}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:w-auto sm:text-sm"
              >
                {periods.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.nama}
                    {p.isCurrent ? ` (${t("org.statusActive")})` : ""}
                  </option>
                ))}
              </select>
            )}
            {canManageOrg && selectedPeriodeId && (
              <Link
                to={`/org/${orgId}/periode/${selectedPeriodeId}/jabatan/new`}
                className={`${buttonClass("primary")} min-h-11 w-full sm:w-auto`}
              >
                <Plus aria-hidden className="size-4" />
                {t("org.addJabatan")}
              </Link>
            )}
          </div>
        </div>

        {!selectedPeriodeId ? (
          <p className="text-sm text-muted">{t("org.noPeriodeForJabatan")}</p>
        ) : isLoading ? (
          <p role="status" className="text-sm text-muted">
            {t("org.loadingJabatan")}
          </p>
        ) : jabatanTree.length === 0 ? (
          <p className="text-sm text-muted">{t("org.emptyJabatan")}</p>
        ) : (
          <ul className="divide-y divide-line">
            {renderJabatanNodes(jabatanTree)}
          </ul>
        )}
      </Card>
    </section>
  );
}
