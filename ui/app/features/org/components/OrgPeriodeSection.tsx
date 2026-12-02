import { CalendarRange, Pencil, Plus, Trash2 } from "lucide-react";
import { useId } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { resolveOrgError } from "../api/errors";
import type { OrgPeriodeResponse } from "../api/types";

interface OrgPeriodeSectionProps {
  orgId: string;
  periods: OrgPeriodeResponse[];
  isLoading: boolean;
  canManageOrg: boolean;
  isUpdating: boolean;
  isDeleting: boolean;
  onUpdatePeriode: (args: {
    periodeId: string;
    body: { isCurrent?: boolean; status?: "open" | "closed" };
  }) => Promise<unknown>;
  onRequestDelete: (periode: OrgPeriodeResponse) => void;
  onError: (msg: string | null) => void;
}

export function OrgPeriodeSection({
  orgId,
  periods,
  isLoading,
  canManageOrg,
  isUpdating,
  isDeleting,
  onUpdatePeriode,
  onRequestDelete,
  onError,
}: OrgPeriodeSectionProps) {
  const { t } = useTranslation();
  const headingId = useId();

  return (
    <section aria-labelledby={headingId}>
      <Card className="flex flex-col gap-4 p-4 sm:p-6">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2">
            <CalendarRange aria-hidden className="size-5 text-primary" />
            <h2 id={headingId} className="text-lg font-semibold text-fg">
              {t("org.periodeTitle")}
            </h2>
          </div>
          {canManageOrg && (
            <Link
              to={`/org/${orgId}/periode/new`}
              className={`${buttonClass("primary")} min-h-11 w-full sm:w-auto`}
            >
              <Plus aria-hidden className="size-4" />
              {t("org.addPeriode")}
            </Link>
          )}
        </div>

        {isLoading ? (
          <p role="status" className="text-sm text-muted">
            {t("org.loadingPeriode")}
          </p>
        ) : periods.length === 0 ? (
          <p className="text-sm text-muted">{t("org.emptyPeriode")}</p>
        ) : (
          <ul className="divide-y divide-line">
            {periods.map((p) => {
              const nameLabel = p.nama ?? "";
              return (
                <li
                  key={p.id}
                  className="flex flex-wrap items-center justify-between gap-3 py-3"
                >
                  <div className="flex min-w-0 flex-1 flex-col gap-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-semibold text-fg">{p.nama}</span>
                      <span className="font-mono text-xs text-muted">
                        ({p.kode})
                      </span>
                      <Badge tone={p.status === "open" ? "success" : "neutral"}>
                        {p.status === "open"
                          ? t("org.periodeOpen")
                          : t("org.periodeClosed")}
                      </Badge>
                      {p.isCurrent && (
                        <Badge tone="warning">
                          {t("org.periodeCurrentBadge")}
                        </Badge>
                      )}
                    </div>
                    <p className="text-xs text-muted">
                      {p.tanggalMulai} – {p.tanggalSelesai}
                    </p>
                  </div>

                  {canManageOrg && (
                    <div className="flex flex-wrap items-center gap-2">
                      {!p.isCurrent && (
                        <Button
                          variant="outline"
                          className="min-h-11 px-3 text-xs sm:min-h-10"
                          aria-label={`${t("org.setPeriodeCurrent")} ${nameLabel}`}
                          disabled={isUpdating}
                          onClick={async () => {
                            onError(null);
                            try {
                              await onUpdatePeriode({
                                periodeId: p.id ?? "",
                                body: { isCurrent: true },
                              });
                            } catch (err) {
                              onError(resolveOrgError(err));
                            }
                          }}
                        >
                          {t("org.setPeriodeCurrent")}
                        </Button>
                      )}
                      <Button
                        variant="outline"
                        className="min-h-11 px-3 text-xs sm:min-h-10"
                        aria-label={`${
                          p.status === "open"
                            ? t("org.closePeriode")
                            : t("org.openPeriode")
                        } ${nameLabel}`}
                        disabled={isUpdating}
                        onClick={async () => {
                          onError(null);
                          try {
                            await onUpdatePeriode({
                              periodeId: p.id ?? "",
                              body: {
                                status: p.status === "open" ? "closed" : "open",
                              },
                            });
                          } catch (err) {
                            onError(resolveOrgError(err));
                          }
                        }}
                      >
                        {p.status === "open"
                          ? t("org.closePeriode")
                          : t("org.openPeriode")}
                      </Button>
                      <Link
                        to={`/org/${orgId}/periode/${p.id}/edit`}
                        aria-label={`${t("org.editAction")} ${nameLabel}`}
                        className={`${buttonClass("outline")} min-h-11 px-3 text-xs sm:min-h-10`}
                      >
                        <Pencil aria-hidden className="size-3.5" />
                        {t("org.editAction")}
                      </Link>
                      <Button
                        variant="danger"
                        className="min-h-11 px-3 text-xs sm:min-h-10"
                        aria-label={`${t("org.deleteAction")} ${nameLabel}`}
                        disabled={isDeleting}
                        onClick={() => onRequestDelete(p)}
                      >
                        <Trash2 aria-hidden className="size-3.5" />
                        {t("org.deleteAction")}
                      </Button>
                    </div>
                  )}
                </li>
              );
            })}
          </ul>
        )}
      </Card>
    </section>
  );
}
