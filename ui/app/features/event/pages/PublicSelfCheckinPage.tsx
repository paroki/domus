import { CalendarDays, CheckCircle2, LogIn } from "lucide-react";
import { type FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams, useSearchParams } from "react-router";
import i18n from "~/shared/i18n";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { InductiveEmptyState } from "~/shared/ui/iui";
import { usePublicSelfCheckin } from "../api/actions";
import { resolveEventError } from "../api/errors";
import { usePublicEvent } from "../api/queries";
import {
  clearGuestFromStorage,
  loadSavedGuest,
  type SavedPublicGuest,
} from "../guestStorage";
import { DEFAULT_PAROKI_TIMEZONE, formatEventRange } from "../model";
import type { Route } from "./+types/PublicSelfCheckinPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("event.publicSelfCheckinTitle")} · Domus` }];
}

export default function PublicSelfCheckinPage() {
  const { t } = useTranslation();
  const { shareToken = "" } = useParams();
  const [searchParams] = useSearchParams();
  const sig = searchParams.get("v") ?? "";

  const eventQuery = usePublicEvent(shareToken);
  const ev = eventQuery.data;
  const selfCheckin = usePublicSelfCheckin(shareToken);

  const [savedGuest, setSavedGuest] = useState<SavedPublicGuest | null>(null);
  const [ticketCode, setTicketCode] = useState("");
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [result, setResult] = useState<{
    alreadyCheckedIn?: boolean;
    attendeeName?: string;
    checkedInAt?: string;
  } | null>(null);

  useEffect(() => {
    setSavedGuest(loadSavedGuest(shareToken));
  }, [shareToken]);

  async function submitCheckin(code?: string) {
    setErrorMsg(null);
    try {
      const res = await selfCheckin.mutateAsync({
        v: sig,
        ticketCode: code ? code.trim().toUpperCase() : undefined,
      });
      setResult(res ?? {});
    } catch (err) {
      setErrorMsg(resolveEventError(err));
    }
  }

  function handleCodeSubmit(e: FormEvent) {
    e.preventDefault();
    if (!ticketCode.trim()) return;
    void submitCheckin(ticketCode);
  }

  if (eventQuery.isLoading) {
    return (
      <div className="mx-auto max-w-xl px-4 py-8">
        <p className="text-sm text-muted">{t("event.loadingDetail")}</p>
      </div>
    );
  }

  if (eventQuery.isError || !ev) {
    return (
      <div className="mx-auto max-w-xl px-4 py-8">
        <InductiveEmptyState
          icon={CalendarDays}
          title={t("event.publicEventNotFoundTitle")}
          description={t("event.publicEventNotFoundDescription")}
        />
      </div>
    );
  }

  const tz = ev.timezone || DEFAULT_PAROKI_TIMEZONE;
  const redirectTarget = `/e/${shareToken}/checkin${sig ? `?v=${encodeURIComponent(sig)}` : ""}`;
  const loginHref = `/login?redirect=${encodeURIComponent(redirectTarget)}`;

  if (result || ev.myCheckedInAt) {
    const checkedInAt = result?.checkedInAt ?? ev.myCheckedInAt;
    const isAlready = Boolean(result?.alreadyCheckedIn || ev.myCheckedInAt);
    return (
      <div className="mx-auto flex max-w-xl flex-col gap-6 px-4 py-8">
        <Card className="flex flex-col items-center gap-4 p-6 text-center">
          <CheckCircle2 aria-hidden className="size-12 text-success-fg" />
          <h1 className="text-xl font-bold text-fg">
            {isAlready
              ? t("event.publicSelfCheckinAlreadyTitle")
              : t("event.publicSelfCheckinSuccessTitle")}
          </h1>
          {result?.attendeeName && (
            <p className="text-base font-medium text-fg">
              {result.attendeeName}
            </p>
          )}
          <p className="text-sm text-muted">{ev.title}</p>
          {checkedInAt && (
            <p className="text-xs text-muted">
              {t("event.ticketCheckedInAt", {
                time: formatEventRange(checkedInAt, undefined, tz),
              })}
            </p>
          )}
          <Link to={`/e/${shareToken}`} className={buttonClass("outline")}>
            {t("event.publicSelfCheckinBackToEvent")}
          </Link>
        </Card>
      </div>
    );
  }

  return (
    <div className="mx-auto flex max-w-xl flex-col gap-6 px-4 py-6 sm:px-6 sm:py-10">
      <Card className="space-y-4 p-5 sm:p-6">
        <div className="space-y-1">
          <p className="text-xs font-semibold uppercase tracking-wider text-primary">
            {t("event.publicSelfCheckinTitle")}
          </p>
          <h1 className="text-2xl font-bold text-fg">{ev.title}</h1>
          <p className="text-sm text-muted">
            {formatEventRange(ev.startAt, ev.endAt, tz)}
          </p>
        </div>

        {errorMsg && (
          <div
            role="alert"
            className="rounded-lg border border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
          >
            {errorMsg}
          </div>
        )}

        {/* Parish-only event */}
        {ev.scope === "paroki" && !ev.isAuthenticated && (
          <div className="space-y-3 pt-2">
            <p className="text-sm text-muted">
              {t("event.publicEventLoginPromptDescription")}
            </p>
            <Link to={loginHref} className={buttonClass("primary")}>
              <LogIn aria-hidden className="size-4" />
              {t("event.publicEventLoginAction")}
            </Link>
          </div>
        )}

        {ev.scope === "paroki" && ev.isAuthenticated && (
          <div className="space-y-3 pt-2">
            {ev.myRsvpStatus !== "going" && (
              <p className="text-sm text-warning-fg">
                {t("event.publicSelfCheckinMemberRsvpHint")}
              </p>
            )}
            <Button
              type="button"
              variant="primary"
              disabled={selfCheckin.isPending}
              onClick={() => submitCheckin()}
              className="min-h-11 w-full sm:w-auto"
            >
              {selfCheckin.isPending
                ? t("event.publicSelfCheckinSubmitting")
                : t("event.publicSelfCheckinMemberButton")}
            </Button>
          </div>
        )}

        {/* Open event (terbuka) */}
        {ev.scope === "terbuka" && (
          <div className="space-y-5 pt-2">
            {ev.isAuthenticated &&
              ev.isParokiMember &&
              ev.myRsvpStatus === "going" && (
                <div className="space-y-2 border-b border-line pb-4">
                  <Button
                    type="button"
                    variant="primary"
                    disabled={selfCheckin.isPending}
                    onClick={() => submitCheckin()}
                    className="min-h-11 w-full sm:w-auto"
                  >
                    {selfCheckin.isPending
                      ? t("event.publicSelfCheckinSubmitting")
                      : t("event.publicSelfCheckinMemberButton")}
                  </Button>
                </div>
              )}

            {savedGuest ? (
              <div className="space-y-3">
                <p className="text-sm text-fg">
                  {t("event.publicGuestSavedBanner", {
                    name: savedGuest.name,
                    code: savedGuest.ticketCode,
                  })}
                </p>
                <div className="flex flex-wrap items-center gap-2">
                  <Button
                    type="button"
                    variant="primary"
                    disabled={selfCheckin.isPending}
                    onClick={() => submitCheckin(savedGuest.ticketCode)}
                    className="min-h-11"
                  >
                    {selfCheckin.isPending
                      ? t("event.publicSelfCheckinSubmitting")
                      : t("event.publicSelfCheckinGuestConfirmButton", {
                          name: savedGuest.name,
                        })}
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => {
                      clearGuestFromStorage(shareToken);
                      setSavedGuest(null);
                    }}
                    className="min-h-11"
                  >
                    {t("event.publicSelfCheckinOtherTicketAction")}
                  </Button>
                </div>
              </div>
            ) : (
              <form onSubmit={handleCodeSubmit} className="space-y-3">
                <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                  {t("event.publicSelfCheckinOtherTicketLabel")}
                  <input
                    type="text"
                    required
                    value={ticketCode}
                    onChange={(e) => setTicketCode(e.target.value)}
                    placeholder={t("event.checkinTicketCodePlaceholder")}
                    className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
                  />
                </label>
                <Button
                  type="submit"
                  variant="primary"
                  disabled={!ticketCode.trim() || selfCheckin.isPending}
                  className="min-h-11 w-full sm:w-auto"
                >
                  {selfCheckin.isPending
                    ? t("event.publicSelfCheckinSubmitting")
                    : t("event.checkinSubmitScan")}
                </Button>
              </form>
            )}

            {!ev.isAuthenticated && (
              <div className="border-t border-line pt-4">
                <Link
                  to={loginHref}
                  className="inline-flex min-h-11 items-center gap-1.5 text-sm font-medium text-accent hover:underline sm:min-h-0"
                >
                  <LogIn aria-hidden className="size-4" />
                  {t("event.publicEventLoginAction")}
                </Link>
              </div>
            )}
          </div>
        )}
      </Card>
    </div>
  );
}
