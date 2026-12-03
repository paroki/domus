import { Badge } from "~/shared/ui/Badge";
import { Card } from "~/shared/ui/Card";
import type { LiturgiJadwal, LiturgiPetugas } from "../api/types";
import { formatLiturgiRange, getLiturgiBidangMeta } from "../model";

interface LiturgiScheduleContextCardProps {
  schedule: LiturgiJadwal;
  parokiTimezone: string;
  petugas?: LiturgiPetugas;
  memberListTitle?: string;
}

export function LiturgiScheduleContextCard({
  schedule,
  parokiTimezone,
  petugas,
  memberListTitle,
}: LiturgiScheduleContextCardProps) {
  return (
    <Card className="max-w-2xl space-y-2 p-4 sm:p-5">
      <p className="text-sm font-semibold text-fg">{schedule.title}</p>
      <p className="text-xs text-muted">
        {formatLiturgiRange(schedule.startAt, schedule.endAt, parokiTimezone)}
        {schedule.location ? ` · ${schedule.location}` : ""}
      </p>
      {petugas && (
        <div className="flex flex-wrap items-center gap-2 pt-1">
          <Badge tone="neutral">
            {getLiturgiBidangMeta(petugas.role)?.label ?? petugas.role}
          </Badge>
          {petugas.slotLabel && (
            <Badge tone="neutral">{petugas.slotLabel}</Badge>
          )}
          <span className="text-sm font-medium text-fg">{petugas.name}</span>
        </div>
      )}
      {petugas?.orgId &&
        memberListTitle &&
        (petugas.memberConfirmations?.length ?? 0) > 0 && (
          <div className="mt-2 space-y-1.5 border-t border-line/60 pt-2">
            <p className="text-xs font-medium text-fg">{memberListTitle}</p>
            <div className="flex flex-wrap gap-1.5">
              {petugas.memberConfirmations?.map((mc) => (
                <Badge
                  key={mc.id}
                  tone={mc.status === "confirmed" ? "success" : "danger"}
                >
                  {mc.userName}
                </Badge>
              ))}
            </div>
          </div>
        )}
    </Card>
  );
}
