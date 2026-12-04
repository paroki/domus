import { Users } from "lucide-react";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { Card } from "~/shared/ui/Card";
import { resolveLiturgiError } from "../api/errors";
import { useLiturgiJadwal } from "../api/queries";
import { groupPetugasByRole } from "../model";
import { LiturgiPetugasTab } from "./LiturgiPetugasTab";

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

  const groupedPetugas = useMemo(
    () => groupPetugasByRole(schedule?.petugas),
    [schedule?.petugas],
  );

  if (!enabled) {
    return { tabs: [] };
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
          <LiturgiPetugasTab groupedPetugas={groupedPetugas} />
        ),
      },
    ],
  };
}
