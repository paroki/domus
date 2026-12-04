import { Users } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Badge } from "~/shared/ui/Badge";
import { Card } from "~/shared/ui/Card";
import type { LiturgiPetugas } from "../api/types";
import {
  formatSubstituteLabel,
  LITURGI_BIDANG,
  type LiturgiRoleSlug,
} from "../model";

interface LiturgiPetugasTabProps {
  groupedPetugas: Record<LiturgiRoleSlug, LiturgiPetugas[]>;
}

export function LiturgiPetugasTab({ groupedPetugas }: LiturgiPetugasTabProps) {
  const { t } = useTranslation();

  return (
    <Card className="space-y-5 p-4 sm:p-6">
      <div className="flex items-center gap-2">
        <Users aria-hidden className="size-5 text-muted" />
        <h2 className="text-base font-semibold text-fg">
          {t("liturgi.petugasCardTitle")}
        </h2>
      </div>

      <div className="space-y-5">
        {LITURGI_BIDANG.map((ministry) => {
          const rows = groupedPetugas[ministry.slug];
          return (
            <section
              key={ministry.slug}
              className="space-y-3 border-t border-line pt-4 first:border-t-0 first:pt-0"
            >
              <div className="flex items-center gap-2">
                <h3 className="text-sm font-semibold text-fg">
                  {ministry.label}
                </h3>
                <Badge tone="neutral">{rows.length}</Badge>
              </div>

              {rows.length === 0 ? (
                <p className="text-sm text-muted">
                  {t("liturgi.petugasEmptyMinistry")}
                </p>
              ) : (
                <ul className="divide-y divide-line/70">
                  {rows.map((p) => {
                    const subLabel = formatSubstituteLabel(p);

                    return (
                      <li
                        key={p.id}
                        className="space-y-1.5 py-3 first:pt-0 last:pb-0"
                      >
                        <div className="flex flex-wrap items-center gap-2">
                          {p.slotLabel && (
                            <Badge tone="neutral">{p.slotLabel}</Badge>
                          )}
                          <span className="text-sm font-semibold text-fg">
                            {p.name}
                          </span>
                          {p.orgId && (
                            <span
                              className="inline-flex items-center gap-1 text-xs text-muted"
                              title={t("liturgi.petugasOrgIndicator")}
                            >
                              <Users aria-hidden className="size-3.5" />
                              <span className="sr-only sm:not-sr-only">
                                {t("liturgi.petugasOrgIndicator")}
                              </span>
                            </span>
                          )}
                        </div>

                        {p.note && (
                          <p className="text-sm text-muted">{p.note}</p>
                        )}
                        {subLabel && (
                          <p className="rounded-lg border border-line bg-canvas px-3 py-2 text-xs font-medium text-fg">
                            {subLabel}
                          </p>
                        )}
                      </li>
                    );
                  })}
                </ul>
              )}
            </section>
          );
        })}
      </div>
    </Card>
  );
}
