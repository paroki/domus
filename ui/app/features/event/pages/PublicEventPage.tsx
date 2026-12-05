import {
  CalendarDays,
  ExternalLink,
  LogIn,
  MapPin,
  Ticket,
} from "lucide-react";
import { type FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { InductiveEmptyState } from "~/shared/ui/iui";
import { usePublicRegister } from "../api/actions";
import { resolveEventError } from "../api/errors";
import { usePublicEvent } from "../api/queries";
import {
  clearGuestFromStorage,
  loadSavedGuest,
  type SavedPublicGuest,
  saveGuestToStorage,
} from "../guestStorage";
import { DEFAULT_PAROKI_TIMEZONE, formatEventRange } from "../model";
import type { Route } from "./+types/PublicEventPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("event.detailFallbackTitle")} · Domus` }];
}

export default function PublicEventPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { shareToken = "" } = useParams();
  const eventQuery = usePublicEvent(shareToken);
  const ev = eventQuery.data;

  const [savedGuest, setSavedGuest] = useState<SavedPublicGuest | null>(null);
  const [name, setName] = useState("");
  const [phone, setPhone] = useState("");
  const [email, setEmail] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  const registerMutation = usePublicRegister(shareToken);

  useEffect(() => {
    setSavedGuest(loadSavedGuest(shareToken));
  }, [shareToken]);

  async function handleRegister(e: FormEvent) {
    e.preventDefault();
    setFormError(null);
    if (!name.trim() || !phone.trim()) return;
    try {
      const res = await registerMutation.mutateAsync({
        name: name.trim(),
        phone: phone.trim(),
        email: email.trim() || undefined,
      });
      if (res?.statusToken) {
        const guest: SavedPublicGuest = {
          statusToken: res.statusToken,
          ticketCode: res.ticketCode ?? "",
          name: name.trim(),
        };
        saveGuestToStorage(shareToken, guest);
        setSavedGuest(guest);
        navigate(`/e/${shareToken}/status/${res.statusToken}`);
      }
    } catch (err) {
      setFormError(resolveEventError(err));
    }
  }

  if (eventQuery.isLoading) {
    return (
      <div className="mx-auto max-w-2xl px-4 py-8">
        <p className="text-sm text-muted">{t("event.loadingDetail")}</p>
      </div>
    );
  }

  if (eventQuery.isError || !ev) {
    return (
      <div className="mx-auto max-w-2xl px-4 py-8">
        <InductiveEmptyState
          icon={CalendarDays}
          title={t("event.publicEventNotFoundTitle")}
          description={t("event.publicEventNotFoundDescription")}
        />
      </div>
    );
  }

  const tz = ev.timezone || DEFAULT_PAROKI_TIMEZONE;
  const loginHref = `/login?redirect=${encodeURIComponent(`/e/${shareToken}`)}`;
  const isCancelled = ev.status === "cancelled";

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-6 px-4 py-6 sm:px-6 sm:py-10">
      <Card className="overflow-hidden p-5 sm:p-6">
        {ev.coverUrl && (
          <div className="-mx-5 -mt-5 mb-5 aspect-[16/9] max-h-64 overflow-hidden bg-surface-2 sm:-mx-6 sm:-mt-6">
            <img
              src={ev.coverUrl}
              alt={ev.title ?? t("event.coverAlt")}
              decoding="async"
              className="h-full w-full object-cover"
            />
          </div>
        )}

        <div className="space-y-3">
          <div className="flex flex-wrap items-center gap-2">
            {isCancelled && (
              <Badge tone="danger">{t("event.statusCancelled")}</Badge>
            )}
            {ev.maxCapacity != null && ev.maxCapacity > 0 && (
              <Badge tone={(ev.remainingSlots ?? 0) > 0 ? "info" : "warning"}>
                {(ev.remainingSlots ?? 0) > 0
                  ? t("event.publicEventSlotRemaining", {
                      count: ev.remainingSlots ?? 0,
                    })
                  : t("event.publicEventFull")}
              </Badge>
            )}
          </div>

          <h1 className="text-2xl font-bold text-fg">{ev.title}</h1>
          <p className="text-sm font-medium text-muted">
            {formatEventRange(ev.startAt, ev.endAt, tz)}
          </p>

          {(ev.location || ev.locationUrl) && (
            <div className="flex flex-wrap items-center gap-3 text-sm text-fg">
              {ev.location && (
                <span className="inline-flex items-center gap-1.5">
                  <MapPin aria-hidden className="size-4 text-muted" />
                  {ev.location}
                </span>
              )}
              {ev.locationUrl && (
                <a
                  href={ev.locationUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex min-h-11 items-center gap-1 text-xs font-medium text-accent hover:underline sm:min-h-0"
                >
                  <ExternalLink aria-hidden className="size-3.5" />
                  {t("event.locationUrlLabel")}
                </a>
              )}
            </div>
          )}

          {ev.description && (
            <p className="whitespace-pre-line pt-1 text-sm text-fg">
              {ev.description}
            </p>
          )}
        </div>
      </Card>

      {ev.scope === "paroki" && !ev.isAuthenticated && (
        <Card className="space-y-3 p-5 sm:p-6">
          <h2 className="text-base font-semibold text-fg">
            {t("event.publicEventLoginPromptTitle")}
          </h2>
          <p className="text-sm text-muted">
            {t("event.publicEventLoginPromptDescription")}
          </p>
          <Link to={loginHref} className={buttonClass("primary")}>
            <LogIn aria-hidden className="size-4" />
            {t("event.publicEventLoginAction")}
          </Link>
        </Card>
      )}

      {ev.scope === "paroki" && ev.isAuthenticated && ev.id && (
        <Card className="flex flex-wrap items-center justify-between gap-3 p-5 sm:p-6">
          <div className="space-y-1">
            <p className="text-sm font-semibold text-fg">
              {t("event.publicEventLoginPromptTitle")}
            </p>
            {ev.myRsvpStatus && (
              <p className="text-xs text-muted">
                {t("event.rsvpStatusBadge", { status: ev.myRsvpStatus })}
              </p>
            )}
          </div>
          <Link to={`/event/${ev.id}`} className={buttonClass("primary")}>
            {t("event.detailFallbackTitle")}
          </Link>
        </Card>
      )}

      {ev.scope === "terbuka" && savedGuest && (
        <Card className="flex flex-col gap-3 border-primary/30 bg-primary/5 p-5 sm:flex-row sm:items-center sm:justify-between">
          <div className="space-y-1">
            <p className="text-sm font-semibold text-fg">
              {t("event.publicGuestSavedBanner", {
                name: savedGuest.name,
                code: savedGuest.ticketCode || "—",
              })}
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Link
              to={`/e/${shareToken}/status/${savedGuest.statusToken}`}
              className={buttonClass("primary")}
            >
              <Ticket aria-hidden className="size-4" />
              {t("event.publicGuestViewStatus")}
            </Link>
            <Button
              type="button"
              variant="outline"
              onClick={() => {
                clearGuestFromStorage(shareToken);
                setSavedGuest(null);
              }}
              className="min-h-11"
            >
              {t("event.publicGuestSwitchAction")}
            </Button>
          </div>
        </Card>
      )}

      {ev.scope === "terbuka" && !savedGuest && (
        <Card className="space-y-4 p-5 sm:p-6">
          <h2 className="text-base font-semibold text-fg">
            {t("event.publicEventRegisterTitle")}
          </h2>

          {isCancelled || !ev.checkinEnabled ? (
            <p className="text-sm text-muted">
              {t("event.publicEventRegistrationClosed")}
            </p>
          ) : (
            <form onSubmit={handleRegister} className="space-y-4">
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("event.publicEventRegisterNameLabel")}
                <input
                  type="text"
                  required
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                />
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("event.publicEventRegisterPhoneLabel")}
                <input
                  type="tel"
                  required
                  value={phone}
                  onChange={(e) => setPhone(e.target.value)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                />
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("event.publicEventRegisterEmailLabel")}
                <input
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                />
              </label>

              {formError && (
                <div
                  role="alert"
                  className="rounded-lg border border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
                >
                  {formError}
                </div>
              )}

              <Button
                type="submit"
                variant="primary"
                disabled={registerMutation.isPending}
                className="min-h-11 w-full sm:w-auto"
              >
                {registerMutation.isPending
                  ? t("event.publicEventRegisterSubmitting")
                  : t("event.publicEventRegisterSubmit")}
              </Button>
            </form>
          )}
        </Card>
      )}
    </div>
  );
}
