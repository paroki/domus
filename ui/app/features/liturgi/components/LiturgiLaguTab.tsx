import { ExternalLink, Music, Pencil, Plus, Trash2 } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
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
              .join(" ");

            return (
              <li
                key={lagu.id}
                className="flex flex-col gap-3 py-3 first:pt-0 last:pb-0 sm:flex-row sm:items-center sm:justify-between"
              >
                <div className="min-w-0 flex-1 space-y-1">
                  <p className="text-xs font-medium text-muted">
                    <span className="tabular-nums">{orderNumber}.</span>{" "}
                    {partLabel && <span>{partLabel}</span>}
                    {codeLabel && <span> · {codeLabel}</span>}
                  </p>
                  <div>
                    {lagu.cantusId ? (
                      <Link
                        to={`/cantus/${lagu.cantusId}`}
                        className="inline-flex items-center gap-1.5 py-0.5 text-base font-semibold text-primary hover:underline"
                      >
                        <span>{lagu.judul}</span>
                        <ExternalLink
                          aria-hidden
                          className="size-3.5 shrink-0"
                        />
                      </Link>
                    ) : (
                      <span className="text-base font-semibold text-fg">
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
