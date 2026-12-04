import {
  ArrowLeft,
  CalendarDays,
  Check,
  HelpCircle,
  Loader2,
  MapPin,
  Trash2,
  X,
} from "lucide-react";
import { type FormEvent, useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams, useSearchParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import { InductivePageHeader } from "~/shared/ui/iui";
import { resolveReturnTo } from "~/shared/util/return-to";
import { useDeleteEventRSVP, useUpsertEventRSVP } from "../api/actions";
import { resolveEventError } from "../api/errors";
import { useActiveParoki, useEvent } from "../api/queries";
import {
  DEFAULT_PAROKI_TIMEZONE,
  formatEventRange,
  type RSVPStatus,
  rsvpStatusMeta,
} from "../model";
import type { Route } from "./+types/EventRsvpPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("event.rsvpPageTitle")} · Domus` }];
}

const RSVP_OPTIONS: ReadonlyArray<{
  status: RSVPStatus;
  labelKey: "event.rsvpGoing" | "event.rsvpMaybe" | "event.rsvpNotGoing";
  icon: typeof Check;
  activeClass: string;
}> = [
  {
    status: "going",
    labelKey: "event.rsvpGoing",
    icon: Check,
    activeClass:
      "border-success-fg bg-success-bg text-success-fg hover:bg-success-bg/85",
  },
  {
    status: "maybe",
    labelKey: "event.rsvpMaybe",
    icon: HelpCircle,
    activeClass:
      "border-warning-fg bg-warning-bg text-warning-fg hover:bg-warning-bg/85",
  },
  {
    status: "not_going",
    labelKey: "event.rsvpNotGoing",
    icon: X,
    activeClass:
      "border-danger-fg bg-danger-bg text-danger-fg hover:bg-danger-bg/85",
  },
];

export default function EventRsvpPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { eventId = "" } = useParams();
  const [searchParams] = useSearchParams();
  const returnTo = resolveReturnTo(
    searchParams.get("returnTo"),
    `/event/${eventId}`,
  );

  const { data: me } = useMe();
  const hasParish = Boolean(me?.activeParokiId);
  const activeParokiQuery = useActiveParoki();
  const parokiTimezone =
    activeParokiQuery.data?.timezone || DEFAULT_PAROKI_TIMEZONE;

  const eventQuery = useEvent(eventId, hasParish);
  const ev = eventQuery.data;

  const upsertRSVP = useUpsertEventRSVP();
  const deleteRSVP = useDeleteEventRSVP(eventId);

  const noteId = useId();
  const [selectedStatus, setSelectedStatus] = useState<RSVPStatus>("going");
  const [note, setNote] = useState("");
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [confirmClear, setConfirmClear] = useState(false);

  useEffect(() => {
    if (!ev?.myRsvp) return;
    if (
      ev.myRsvp.status === "going" ||
      ev.myRsvp.status === "maybe" ||
      ev.myRsvp.status === "not_going"
    ) {
      setSelectedStatus(ev.myRsvp.status);
    }
    setNote(ev.myRsvp.note ?? "");
  }, [ev?.myRsvp]);

  const pending = upsertRSVP.isPending || deleteRSVP.isPending;

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setErrorMsg(null);
    try {
      await upsertRSVP.mutateAsync({
        eventId,
        body: {
          status: selectedStatus,
          note:
            selectedStatus === "going" ? undefined : note.trim() || undefined,
        },
      });
      navigate(returnTo);
    } catch (err) {
      setErrorMsg(resolveEventError(err));
    }
  }

  async function handleDelete() {
    setErrorMsg(null);
    try {
      await deleteRSVP.mutateAsync();
      setConfirmClear(false);
      navigate(returnTo);
    } catch (err) {
      setErrorMsg(resolveEventError(err));
      setConfirmClear(false);
    }
  }

  const myRsvpMeta = ev?.myRsvp?.status
    ? rsvpStatusMeta(ev.myRsvp.status)
    : null;

  return (
    <div className="mx-auto flex w-full max-w-2xl flex-col gap-6 px-4 py-8 sm:px-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("liturgi.breadcrumbHome"), to: "/" },
          { label: t("event.title"), to: "/event" },
          {
            label: ev?.title ?? t("event.detailTitle"),
            to: `/event/${eventId}`,
          },
          { label: "RSVP" },
        ]}
        title={t("event.rsvpPageTitle")}
        subtitle={t("event.rsvpPageSubtitle")}
        action={
          <Link
            to={returnTo}
            className={`${buttonClass("secondary")} h-11 w-full sm:w-auto`}
          >
            <ArrowLeft aria-hidden className="size-4" />
            {t("event.rsvpBack")}
          </Link>
        }
      />

      {eventQuery.isLoading ? (
        <div
          role="status"
          aria-busy="true"
          className="h-40 animate-pulse rounded-xl border border-line bg-surface motion-reduce:animate-none"
        />
      ) : eventQuery.isError || !ev ? (
        <Card className="p-6 text-sm text-danger-fg">
          {eventQuery.error
            ? resolveEventError(eventQuery.error)
            : t("event.notFound")}
        </Card>
      ) : (
        <>
          <Card className="space-y-2 border-line bg-surface p-4 sm:p-5">
            <div className="flex flex-wrap items-start justify-between gap-2">
              <h2 className="text-base font-semibold text-fg">{ev.title}</h2>
              {myRsvpMeta ? (
                <Badge tone={myRsvpMeta.tone} className="px-2.5 py-0.5 text-xs">
                  {myRsvpMeta.label}
                </Badge>
              ) : null}
            </div>
            <p className="flex items-center gap-1.5 text-sm tabular-nums text-muted">
              <CalendarDays aria-hidden className="size-4 shrink-0" />
              <span>
                {formatEventRange(ev.startAt, ev.endAt, parokiTimezone)}
              </span>
            </p>
            {ev.location ? (
              <p className="flex items-center gap-1.5 text-sm text-muted">
                <MapPin aria-hidden className="size-4 shrink-0" />
                <span>{ev.location}</span>
              </p>
            ) : null}
            {ev.description ? (
              <p className="pt-1 text-sm leading-relaxed text-muted">
                {ev.description}
              </p>
            ) : null}
          </Card>

          {!ev.canRsvp ? (
            <Card className="border-line bg-surface p-4 sm:p-6">
              <h3 className="text-base font-semibold text-fg">
                {t("event.rsvpRestrictedTitle")}
              </h3>
              {ev.orgId ? (
                <p className="mt-1 text-sm text-muted">
                  {t("event.rsvpRestrictedOrg")}{" "}
                  <Link
                    to={`/org/${ev.orgId}`}
                    className="font-medium text-primary hover:underline"
                  >
                    {ev.orgName}
                  </Link>
                  .
                </p>
              ) : (
                <p className="mt-1 text-sm text-muted">
                  {t("event.rsvpRestrictedParish")}
                </p>
              )}
            </Card>
          ) : !ev.rsvpEnabled || !ev.rsvpOpen ? (
            <Card className="space-y-2 border-line bg-surface p-4 sm:p-6">
              <p className="text-sm font-medium text-muted">
                {t("event.rsvpClosed")}
              </p>
              {ev.myRsvp?.note ? (
                <p className="text-sm text-muted">
                  {t("event.rsvpYourNote")} {ev.myRsvp.note}
                </p>
              ) : null}
            </Card>
          ) : (
            <Card className="border-line bg-surface p-4 sm:p-6">
              <form onSubmit={handleSubmit} className="space-y-4">
                <div className="space-y-2">
                  <span className="block text-sm font-medium text-fg">
                    {t("event.rsvpPrompt")}
                  </span>
                  <div
                    role="radiogroup"
                    aria-label={t("event.rsvpPrompt")}
                    className="grid grid-cols-1 gap-2 sm:grid-cols-3"
                  >
                    {RSVP_OPTIONS.map((opt) => {
                      const Icon = opt.icon;
                      const active = selectedStatus === opt.status;
                      return (
                        <button
                          key={opt.status}
                          type="button"
                          role="radio"
                          aria-checked={active}
                          disabled={pending}
                          onClick={() => setSelectedStatus(opt.status)}
                          className={`inline-flex min-h-11 items-center justify-center gap-2 rounded-lg border px-3 text-sm font-semibold transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary disabled:opacity-50 ${
                            active
                              ? opt.activeClass
                              : "border-line bg-canvas text-fg hover:border-primary/40 hover:bg-fg/5"
                          }`}
                        >
                          <Icon aria-hidden className="size-4 shrink-0" />
                          <span>{t(opt.labelKey)}</span>
                        </button>
                      );
                    })}
                  </div>
                </div>

                {selectedStatus !== "going" ? (
                  <div className="space-y-1.5">
                    <label
                      htmlFor={noteId}
                      className="block text-sm font-medium text-fg"
                    >
                      {t("event.rsvpNoteLabel")}
                    </label>
                    <input
                      id={noteId}
                      type="text"
                      value={note}
                      onChange={(e) => setNote(e.target.value)}
                      placeholder={t("event.rsvpNotePlaceholder")}
                      maxLength={200}
                      disabled={pending}
                      className="h-11 w-full rounded-md border border-line bg-canvas px-3 text-base text-fg placeholder:text-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary sm:text-sm"
                    />
                  </div>
                ) : null}

                {errorMsg ? (
                  <p
                    role="alert"
                    className="text-sm font-medium text-danger-fg"
                  >
                    {errorMsg}
                  </p>
                ) : null}

                <div className="flex flex-wrap items-center justify-between gap-3 pt-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <Button
                      type="submit"
                      variant="primary"
                      disabled={pending}
                      className="min-h-11 px-5"
                    >
                      {upsertRSVP.isPending ? (
                        <Loader2
                          aria-hidden
                          className="size-4 animate-spin motion-reduce:animate-none"
                        />
                      ) : (
                        <Check aria-hidden className="size-4" />
                      )}
                      {t("home.feeds.saveRsvpNote")}
                    </Button>
                    <Link
                      to={returnTo}
                      className={`${buttonClass("secondary")} min-h-11 px-4`}
                    >
                      <X aria-hidden className="size-4" />
                      {t("home.feeds.cancelEdit")}
                    </Link>
                  </div>

                  {ev.myRsvp ? (
                    <Button
                      type="button"
                      variant="danger"
                      disabled={pending}
                      onClick={() => setConfirmClear(true)}
                      className="min-h-11"
                    >
                      <Trash2 aria-hidden className="size-4" />
                      {t("event.removeRsvp")}
                    </Button>
                  ) : null}
                </div>
              </form>
            </Card>
          )}
        </>
      )}

      <ConfirmDialog
        open={confirmClear}
        title={t("event.removeRsvp")}
        description={t("home.feeds.clearedStatus")}
        confirmLabel={t("event.removeRsvp")}
        cancelLabel={t("home.feeds.cancelEdit")}
        confirmVariant="danger"
        pending={deleteRSVP.isPending}
        onConfirm={() => void handleDelete()}
        onCancel={() => setConfirmClear(false)}
      />
    </div>
  );
}
