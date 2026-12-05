import { Printer, QrCode, RefreshCw } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { InductiveEmptyState, InductivePageHeader } from "~/shared/ui/iui";
import { useRotateVenueQR } from "../api/actions";
import { resolveEventError } from "../api/errors";
import { useActiveParoki, useEvent, useVenueQR } from "../api/queries";
import { EventQrSvg } from "../components/EventQrSvg";
import { DEFAULT_PAROKI_TIMEZONE, formatEventRange } from "../model";
import type { Route } from "./+types/EventCheckinPosterPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("event.posterTitle")} · Domus` }];
}

export default function EventCheckinPosterPage() {
  const { t } = useTranslation();
  const { eventId = "" } = useParams();
  const { data: me } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const activeParokiQuery = useActiveParoki(hasParish);
  const parokiTimezone =
    activeParokiQuery.data?.timezone || DEFAULT_PAROKI_TIMEZONE;

  const eventQuery = useEvent(eventId, hasParish);
  const ev = eventQuery.data;
  const venueQrQuery = useVenueQR(
    eventId,
    hasParish && Boolean(ev) && ev?.scope !== "organisasi",
  );
  const rotateVenueQr = useRotateVenueQR(eventId);
  const [rotateFeedback, setRotateFeedback] = useState<string | null>(null);
  const [rotateError, setRotateError] = useState<string | null>(null);

  if (!hasParish) {
    return (
      <div className="mx-auto max-w-2xl px-4 py-6 sm:px-6 sm:py-8">
        <InductiveEmptyState
          icon={QrCode}
          title={t("event.noParishTitle")}
          description={t("event.noParishDescription")}
        />
      </div>
    );
  }

  if (eventQuery.isLoading) {
    return (
      <div className="mx-auto max-w-2xl px-4 py-6 sm:px-6 sm:py-8">
        <p className="text-sm text-muted">{t("event.loadingDetail")}</p>
      </div>
    );
  }

  if (eventQuery.isError || !ev) {
    return (
      <div className="mx-auto max-w-2xl px-4 py-6 sm:px-6 sm:py-8">
        <InductiveEmptyState
          icon={QrCode}
          title={t("event.detailFallbackTitle")}
          description={
            eventQuery.error
              ? resolveEventError(eventQuery.error)
              : t("event.emptyTitle")
          }
          action={
            <Link to="/event" className={buttonClass("outline")}>
              {t("event.backToList")}
            </Link>
          }
        />
      </div>
    );
  }

  if (ev.scope === "organisasi") {
    return (
      <div className="mx-auto max-w-2xl px-4 py-6 sm:px-6 sm:py-8">
        <InductiveEmptyState
          icon={QrCode}
          title={t("event.posterTitle")}
          description={t("event.posterPrivateNotice")}
          action={
            <Link
              to={`/event/${eventId}/checkin`}
              className={buttonClass("outline")}
            >
              {t("event.checkinDashboardAction")}
            </Link>
          }
        />
      </div>
    );
  }

  const rawCheckinUrl = venueQrQuery.data?.checkinUrl ?? "";
  const absoluteCheckinUrl =
    rawCheckinUrl?.startsWith("/") && typeof window !== "undefined"
      ? `${window.location.origin}${rawCheckinUrl}`
      : rawCheckinUrl;

  async function handleRotate() {
    setRotateFeedback(null);
    setRotateError(null);
    try {
      const next = await rotateVenueQr.mutateAsync();
      setRotateFeedback(
        t("event.posterRotateSuccess", {
          version: next?.venueSecretVersion ?? 1,
        }),
      );
    } catch (err) {
      setRotateError(resolveEventError(err));
    }
  }

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-6 px-4 py-6 sm:px-6 sm:py-8">
      <div className="print:hidden">
        <InductivePageHeader
          breadcrumbs={[
            { label: t("event.breadcrumbHome"), to: "/" },
            {
              label: ev.title ?? t("event.detailFallbackTitle"),
              to: `/event/${eventId}`,
            },
            {
              label: t("event.checkinDashboardAction"),
              to: `/event/${eventId}/checkin`,
            },
            { label: t("event.posterTitle") },
          ]}
          title={t("event.posterTitle")}
          subtitle={ev.title ?? ""}
          action={
            <div className="flex flex-wrap items-center gap-2">
              {ev.canManage && (
                <Button
                  type="button"
                  variant="outline"
                  disabled={rotateVenueQr.isPending}
                  onClick={handleRotate}
                  className="min-h-11"
                >
                  <RefreshCw aria-hidden className="size-4" />
                  {rotateVenueQr.isPending
                    ? t("event.posterRotating")
                    : t("event.posterRotateAction")}
                </Button>
              )}
              <Button
                type="button"
                variant="primary"
                onClick={() => window.print()}
                className="min-h-11"
              >
                <Printer aria-hidden className="size-4" />
                {t("event.posterPrintAction")}
              </Button>
            </div>
          }
        />
      </div>

      {rotateFeedback && (
        <Card
          role="status"
          className="border-primary/30 bg-primary/10 px-4 py-3 text-sm text-fg print:hidden"
        >
          {rotateFeedback}
        </Card>
      )}
      {rotateError && (
        <Card
          role="alert"
          className="border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg print:hidden"
        >
          {rotateError}
        </Card>
      )}

      <Card className="flex flex-col items-center gap-5 p-6 text-center sm:p-10">
        <div className="space-y-1.5">
          <p className="text-xs font-semibold uppercase tracking-wider text-primary">
            {t("event.posterTitle")}
          </p>
          <h1 className="text-2xl font-bold text-fg sm:text-3xl">{ev.title}</h1>
          <p className="text-sm text-muted">
            {formatEventRange(ev.startAt, ev.endAt, parokiTimezone)}
          </p>
          {(ev.location || ev.place?.name) && (
            <p className="text-sm font-medium text-fg">
              {ev.location || ev.place?.name}
            </p>
          )}
        </div>

        {venueQrQuery.isLoading ? (
          <p className="text-sm text-muted">{t("event.loading")}</p>
        ) : venueQrQuery.isError ? (
          <p className="text-sm text-danger-fg">
            {resolveEventError(venueQrQuery.error)}
          </p>
        ) : (
          absoluteCheckinUrl && (
            <div className="rounded-2xl border-2 border-line bg-white p-4">
              <EventQrSvg
                value={absoluteCheckinUrl}
                size={280}
                label={t("event.posterTitle")}
              />
            </div>
          )
        )}

        <p className="max-w-md text-sm text-muted">
          {t("event.posterSubtitle")}
        </p>

        {venueQrQuery.data?.venueSecretVersion != null && (
          <p className="text-xs text-muted">
            {t("event.posterVersionLabel", {
              version: venueQrQuery.data.venueSecretVersion,
            })}
          </p>
        )}
      </Card>
    </div>
  );
}
