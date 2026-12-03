import { ExternalLink, Music, Pencil, Plus, Trash2 } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import type { LiturgiLagu } from "../api/types";
import { songPartLabel } from "../model";

interface LiturgiLaguTabProps {
  scheduleId: string;
  sortedLagu: LiturgiLagu[];
  songPartLookups: Array<{ code?: string; label?: string; active?: boolean }>;
  canManageLagu: boolean;
  onRequestDelete: (lagu: LiturgiLagu) => void;
}

export function LiturgiLaguTab({
  scheduleId,
  sortedLagu,
  songPartLookups,
  canManageLagu,
  onRequestDelete,
}: LiturgiLaguTabProps) {
  const { t } = useTranslation();

  return (
    <Card className="space-y-4 p-4 sm:p-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-center gap-2">
          <Music aria-hidden className="size-5 text-muted" />
          <h2 className="text-base font-semibold text-fg">
            {t("liturgi.laguCardTitle")}
          </h2>
        </div>
        {canManageLagu && (
          <Link
            to={`/liturgi/${scheduleId}/lagu/new`}
            className={`${buttonClass("primary")} h-11 w-full sm:w-auto`}
          >
            <Plus aria-hidden className="size-4" />
            {t("liturgi.laguAddCta")}
          </Link>
        )}
      </div>

      {sortedLagu.length === 0 ? (
        <p className="text-sm text-muted">{t("liturgi.laguEmpty")}</p>
      ) : (
        <ul className="divide-y divide-line/70">
          {sortedLagu.map((lagu, idx) => {
            const partLabel = songPartLabel(lagu.bagian, songPartLookups);
            const orderNumber =
              lagu.urutan && lagu.urutan > 0 ? lagu.urutan : idx + 1;
            const codeLabel = [lagu.sumber, lagu.nomor]
              .filter(Boolean)
              .join(" · ");

            return (
              <li
                key={lagu.id}
                className="flex flex-col gap-3 py-3 first:pt-0 last:pb-0 sm:flex-row sm:items-center sm:justify-between"
              >
                <div className="space-y-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="inline-flex size-6 shrink-0 items-center justify-center rounded-full border border-line bg-canvas text-xs font-semibold tabular-nums text-fg">
                      {orderNumber}
                    </span>
                    {partLabel && <Badge tone="neutral">{partLabel}</Badge>}
                    {codeLabel && <Badge tone="neutral">{codeLabel}</Badge>}
                    {lagu.nadaDasar && (
                      <Badge tone="neutral">{`1=${lagu.nadaDasar}`}</Badge>
                    )}
                    {lagu.cantusId && (
                      <Badge tone="success">
                        {t("liturgi.laguCatalogBadge")}
                      </Badge>
                    )}
                  </div>
                  <div>
                    {lagu.cantusId ? (
                      <Link
                        to={`/cantus/${lagu.cantusId}`}
                        className="inline-flex items-center gap-1.5 py-1 text-sm font-semibold text-primary hover:underline"
                      >
                        {lagu.judul}
                        <ExternalLink aria-hidden className="size-3.5" />
                      </Link>
                    ) : (
                      <span className="text-sm font-semibold text-fg">
                        {lagu.judul}
                      </span>
                    )}
                  </div>
                  {lagu.note && (
                    <p className="text-sm text-muted">{lagu.note}</p>
                  )}
                </div>

                {canManageLagu && lagu.id && (
                  <div className="grid grid-cols-2 gap-2 sm:flex sm:flex-row">
                    <Link
                      to={`/liturgi/${scheduleId}/lagu/${lagu.id}/edit`}
                      className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
                    >
                      <Pencil aria-hidden className="size-4" />
                      {t("liturgi.petugasEditCta")}
                    </Link>
                    <Button
                      type="button"
                      variant="danger"
                      onClick={() => onRequestDelete(lagu)}
                      className="h-11 w-full sm:w-auto"
                    >
                      <Trash2 aria-hidden className="size-4" />
                      {t("liturgi.petugasDeleteCta")}
                    </Button>
                  </div>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </Card>
  );
}
