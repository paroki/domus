import { ArrowLeft, ShieldAlert } from "lucide-react";
import { type FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { InductiveFormSection, InductivePageHeader } from "~/shared/ui/iui";
import { useUpdateLiturgiJadwal } from "../api/actions";
import { resolveLiturgiError } from "../api/errors";
import { useActiveParoki, useLiturgiJadwal } from "../api/queries";
import {
  DEFAULT_PAROKI_TIMEZONE,
  formatLiturgiRange,
  formatParokiTimezoneShort,
  fromLocalDatetimeInputValue,
  toLocalDatetimeInputValue,
} from "../model";
import type { Route } from "./+types/LiturgiJadwalEditPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("liturgi.scheduleEditCta")} · Domus` }];
}

export default function LiturgiJadwalEditPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { eventId = "" } = useParams();
  const { data: me } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const activeParokiQuery = useActiveParoki();
  const parokiTimezone =
    activeParokiQuery.data?.timezone || DEFAULT_PAROKI_TIMEZONE;
  const tzShort = formatParokiTimezoneShort(parokiTimezone);

  const scheduleQuery = useLiturgiJadwal(eventId, hasParish);
  const schedule = scheduleQuery.data;
  const updateSchedule = useUpdateLiturgiJadwal(eventId);

  const [title, setTitle] = useState("");
  const [location, setLocation] = useState("");
  const [startAt, setStartAt] = useState("");
  const [endAt, setEndAt] = useState("");
  const [description, setDescription] = useState("");
  const [rsvpEnabled, setRsvpEnabled] = useState(true);
  const [rsvpDeadline, setRsvpDeadline] = useState("");
  const [clearRsvpDeadline, setClearRsvpDeadline] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  useEffect(() => {
    if (!schedule) return;
    setTitle(schedule.title ?? "");
    setLocation(schedule.location ?? "");
    setStartAt(toLocalDatetimeInputValue(schedule.startAt, parokiTimezone));
    setEndAt(toLocalDatetimeInputValue(schedule.endAt, parokiTimezone));
    setDescription(schedule.description ?? "");
    setRsvpEnabled(schedule.rsvpEnabled ?? true);
    setRsvpDeadline(
      toLocalDatetimeInputValue(schedule.rsvpDeadline, parokiTimezone),
    );
    setClearRsvpDeadline(false);
  }, [schedule, parokiTimezone]);

  if (!hasParish) {
    return (
      <div className="mx-auto max-w-4xl px-4 py-8">
        <Card className="p-6">
          <h1 className="text-xl font-bold text-fg">
            {t("liturgi.noParishTitle")}
          </h1>
          <p className="mt-2 text-sm text-muted">
            {t("liturgi.noParishDescription")}
          </p>
        </Card>
      </div>
    );
  }

  if (scheduleQuery.isLoading) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-8">
        <Card role="status" className="p-6">
          <p className="text-sm text-muted">{t("liturgi.loadingDetail")}</p>
        </Card>
      </div>
    );
  }

  if (scheduleQuery.isError || !schedule) {
    return (
      <div className="mx-auto max-w-3xl space-y-4 px-4 py-8">
        <Link to={`/liturgi/${eventId}`} className={buttonClass("outline")}>
          <ArrowLeft aria-hidden className="size-4" />
          {t("liturgi.backToDetail")}
        </Link>
        <Card className="border-danger/30 bg-danger-bg p-4 text-sm text-danger-fg">
          {resolveLiturgiError(scheduleQuery.error)}
        </Card>
      </div>
    );
  }

  if (!schedule.canManageSchedule) {
    return (
      <div className="mx-auto flex w-full max-w-2xl flex-col items-center gap-4 px-4 py-16 text-center">
        <span className="flex size-12 items-center justify-center rounded-xl bg-danger-bg text-danger-fg">
          <ShieldAlert aria-hidden className="size-6" />
        </span>
        <h1 className="text-xl font-bold text-fg">
          {t("liturgi.createForbiddenTitle")}
        </h1>
        <p className="text-sm text-muted">
          {t("liturgi.createForbiddenDescription")}
        </p>
        <Link to={`/liturgi/${eventId}`} className={buttonClass("outline")}>
          <ArrowLeft aria-hidden className="size-4" />
          {t("liturgi.backToDetail")}
        </Link>
      </div>
    );
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setErrorMsg(null);

    const trimmedTitle = title.trim();
    if (!trimmedTitle) {
      setErrorMsg(t("liturgi.validationTitleRequired"));
      return;
    }
    if (!startAt || !endAt) {
      setErrorMsg(t("liturgi.validationStartEndRequired"));
      return;
    }
    const startIso = fromLocalDatetimeInputValue(startAt, parokiTimezone);
    const endIso = fromLocalDatetimeInputValue(endAt, parokiTimezone);
    if (!startIso || !endIso || new Date(endIso) <= new Date(startIso)) {
      setErrorMsg(t("liturgi.validationEndAfterStart"));
      return;
    }

    try {
      await updateSchedule.mutateAsync({
        title: trimmedTitle,
        location: location.trim(),
        startAt: startIso,
        endAt: endIso,
        description: description.trim(),
        rsvpEnabled,
        clearRsvpDeadline: clearRsvpDeadline || undefined,
        rsvpDeadline:
          rsvpEnabled && !clearRsvpDeadline && rsvpDeadline
            ? fromLocalDatetimeInputValue(rsvpDeadline, parokiTimezone)
            : undefined,
      });
      navigate(`/liturgi/${eventId}`, { replace: true });
    } catch (err) {
      setErrorMsg(resolveLiturgiError(err));
    }
  }

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 px-4 py-8 sm:px-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("liturgi.breadcrumbHome"), to: "/" },
          { label: t("liturgi.breadcrumbLiturgi"), to: "/liturgi" },
          {
            label: schedule.title ?? t("liturgi.detailTitle"),
            to: `/liturgi/${eventId}`,
          },
          { label: t("liturgi.scheduleEditCta") },
        ]}
        title={t("liturgi.scheduleEditCta")}
        subtitle={`${schedule.title ?? t("liturgi.detailTitle")} · ${formatLiturgiRange(schedule.startAt, schedule.endAt, parokiTimezone)}`}
        action={
          <Link
            to={`/liturgi/${eventId}`}
            className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
          >
            <ArrowLeft aria-hidden className="size-4" />
            {t("liturgi.backToDetail")}
          </Link>
        }
      />

      {errorMsg && (
        <Card
          id="liturgi-edit-error"
          role="alert"
          className="border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
        >
          {errorMsg}
        </Card>
      )}

      <Card className="p-4 sm:p-6">
        <form onSubmit={handleSubmit} className="space-y-6">
          <InductiveFormSection
            title={t("liturgi.scheduleInfoTitle")}
            description={t("liturgi.createSubtitle")}
          >
            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              <span>
                {t("liturgi.fieldTitle")}{" "}
                <span aria-hidden className="text-danger-fg">
                  *
                </span>
              </span>
              <input
                type="text"
                required
                aria-invalid={Boolean(errorMsg && !title.trim())}
                aria-describedby={
                  errorMsg && !title.trim() ? "liturgi-edit-error" : undefined
                }
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
              />
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("liturgi.fieldLocation")}
              <input
                type="text"
                value={location}
                onChange={(e) => setLocation(e.target.value)}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
              />
            </label>

            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                <span>
                  {`${t("liturgi.fieldStartAt")} (${tzShort})`}{" "}
                  <span aria-hidden className="text-danger-fg">
                    *
                  </span>
                </span>
                <input
                  type="datetime-local"
                  required
                  aria-invalid={Boolean(errorMsg && !startAt)}
                  aria-describedby={
                    errorMsg && !startAt ? "liturgi-edit-error" : undefined
                  }
                  value={startAt}
                  onChange={(e) => setStartAt(e.target.value)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                />
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                <span>
                  {`${t("liturgi.fieldEndAt")} (${tzShort})`}{" "}
                  <span aria-hidden className="text-danger-fg">
                    *
                  </span>
                </span>
                <input
                  type="datetime-local"
                  required
                  aria-invalid={Boolean(
                    errorMsg &&
                      (!endAt ||
                        (startAt && new Date(endAt) <= new Date(startAt))),
                  )}
                  aria-describedby={
                    errorMsg &&
                    (!endAt ||
                      (startAt && new Date(endAt) <= new Date(startAt)))
                      ? "liturgi-edit-error"
                      : undefined
                  }
                  value={endAt}
                  onChange={(e) => setEndAt(e.target.value)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                />
              </label>
            </div>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("liturgi.fieldDescription")}
              <textarea
                rows={3}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                className="w-full rounded-lg border border-line bg-canvas px-3.5 py-2.5 text-base text-fg sm:text-sm"
              />
            </label>

            <label className="flex min-h-11 items-center gap-2.5 text-sm font-medium text-fg">
              <input
                type="checkbox"
                checked={rsvpEnabled}
                onChange={(e) => setRsvpEnabled(e.target.checked)}
                className="size-4 rounded border-line"
              />
              {t("liturgi.fieldRsvpEnabled")}
            </label>

            {rsvpEnabled && (
              <div className="space-y-2">
                <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                  {`${t("liturgi.fieldRsvpDeadline")} (${tzShort})`}
                  <input
                    type="datetime-local"
                    disabled={clearRsvpDeadline}
                    value={clearRsvpDeadline ? "" : rsvpDeadline}
                    onChange={(e) => setRsvpDeadline(e.target.value)}
                    className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg disabled:opacity-50 sm:text-sm"
                  />
                </label>
                {schedule.rsvpDeadline && (
                  <label className="flex min-h-11 items-center gap-2 text-xs text-muted">
                    <input
                      type="checkbox"
                      checked={clearRsvpDeadline}
                      onChange={(e) => setClearRsvpDeadline(e.target.checked)}
                      className="size-4 rounded border-line"
                    />
                    {t("liturgi.scheduleClearRsvpDeadline")}
                  </label>
                )}
              </div>
            )}
          </InductiveFormSection>

          <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
            <Link
              to={`/liturgi/${eventId}`}
              className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
            >
              {t("liturgi.ministriesCancel")}
            </Link>
            <Button
              type="submit"
              disabled={updateSchedule.isPending}
              className="h-11 w-full sm:w-auto"
            >
              {updateSchedule.isPending
                ? t("liturgi.scheduleSaving")
                : t("liturgi.scheduleSaveCta")}
            </Button>
          </div>
        </form>
      </Card>
    </div>
  );
}
