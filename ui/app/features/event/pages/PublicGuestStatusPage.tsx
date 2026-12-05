import { ArrowLeft, Ticket } from "lucide-react";
import { useEffect } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { InductiveEmptyState } from "~/shared/ui/iui";
import { resolveEventError } from "../api/errors";
import { usePublicEvent, usePublicGuestStatus } from "../api/queries";
import { EventQrSvg } from "../components/EventQrSvg";
import { clearGuestFromStorage, saveGuestToStorage } from "../guestStorage";
import { DEFAULT_PAROKI_TIMEZONE, formatEventRange } from "../model";
import type { Route } from "./+types/PublicGuestStatusPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("event.publicGuestStatusTitle")} · Domus` }];
}

export default function PublicGuestStatusPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { shareToken = "", statusToken = "" } = useParams();

  const eventQuery = usePublicEvent(shareToken);
  const statusQuery = usePublicGuestStatus(shareToken, statusToken);

  const ev = eventQuery.data;
  const guest = statusQuery.data;

  useEffect(() => {
    if (guest?.name && guest?.ticketCode && statusToken) {
      saveGuestToStorage(shareToken, {
        statusToken,
        ticketCode: guest.ticketCode,
        name: guest.name,
      });
    }
  }, [guest?.name, guest?.ticketCode, shareToken, statusToken]);

  if (statusQuery.isLoading || eventQuery.isLoading) {
    return (
      <div className="mx-auto max-w-xl px-4 py-8">
        <p className="text-sm text-muted">{t("event.loading")}</p>
      </div>
    );
  }

  if (statusQuery.isError || !guest) {
    return (
      <div className="mx-auto max-w-xl px-4 py-8">
        <InductiveEmptyState
          icon={Ticket}
          title={t("event.publicGuestStatusTitle")}
          description={
            statusQuery.error
              ? resolveEventError(statusQuery.error)
              : t("event.publicEventNotFoundDescription")
          }
          action={
            <Link to={`/e/${shareToken}`} className={buttonClass("outline")}>
              {t("event.publicSelfCheckinBackToEvent")}
            </Link>
          }
        />
      </div>
    );
  }

  const tz = ev?.timezone || DEFAULT_PAROKI_TIMEZONE;
  const statusTone =
    guest.status === "approved"
      ? "success"
      : guest.status === "rejected"
        ? "danger"
        : "warning";
  const statusLabel =
    guest.status === "approved"
      ? t("event.publicGuestStatusApproved")
      : guest.status === "rejected"
        ? t("event.publicGuestStatusRejected")
        : t("event.publicGuestStatusPending");

  return (
    <div className="mx-auto flex max-w-xl flex-col gap-6 px-4 py-6 sm:px-6 sm:py-10">
      <Link
        to={`/e/${shareToken}`}
        className="inline-flex min-h-11 items-center gap-1.5 text-sm font-medium text-muted hover:text-fg sm:min-h-0"
      >
        <ArrowLeft aria-hidden className="size-4" />
        {t("event.publicSelfCheckinBackToEvent")}
      </Link>

      <Card className="flex flex-col items-center gap-5 p-6 text-center">
        {ev?.title && (
          <div className="space-y-1">
            <h1 className="text-xl font-bold text-fg">{ev.title}</h1>
            <p className="text-sm text-muted">
              {formatEventRange(ev.startAt, ev.endAt, tz)}
            </p>
          </div>
        )}

        <div className="space-y-2">
          <p className="text-lg font-semibold text-fg">{guest.name}</p>
          <div className="flex flex-wrap items-center justify-center gap-2">
            <Badge tone={statusTone}>{statusLabel}</Badge>
            {guest.checkedInAt && (
              <Badge tone="info">{t("event.publicGuestStatusCheckedIn")}</Badge>
            )}
          </div>
          {guest.ticketCode && (
            <p className="text-sm font-medium text-fg">
              {t("event.publicGuestTicketCode", { code: guest.ticketCode })}
            </p>
          )}
        </div>

        {guest.status === "approved" && guest.qrPayload && (
          <div className="rounded-2xl border border-line bg-white p-4">
            <EventQrSvg
              value={guest.qrPayload}
              size={200}
              label={t("event.ticketCardTitle")}
            />
          </div>
        )}

        {guest.checkedInAt && (
          <p className="text-xs text-muted">
            {t("event.ticketCheckedInAt", {
              time: formatEventRange(guest.checkedInAt, undefined, tz),
            })}
          </p>
        )}

        <Button
          type="button"
          variant="outline"
          onClick={() => {
            clearGuestFromStorage(shareToken);
            navigate(`/e/${shareToken}`);
          }}
          className="min-h-11"
        >
          {t("event.publicGuestSwitchAction")}
        </Button>
      </Card>
    </div>
  );
}
