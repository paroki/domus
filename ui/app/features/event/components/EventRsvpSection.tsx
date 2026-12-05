import { useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Badge } from "~/shared/ui/Badge";
import { Button } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import { useDebouncedValue } from "~/shared/util/use-debounced-value";
import { useDeleteEventRSVP, useUpsertEventRSVP } from "../api/actions";
import { resolveEventError } from "../api/errors";
import { useEventRSVPSummary, useEventRSVPs } from "../api/queries";
import type { EventResponse } from "../api/types";
import { formatEventRange, type RSVPStatus, rsvpStatusMeta } from "../model";

/** RSVP response form, summary counters, and searchable participant roster. */
export function EventRsvpSection({
  eventId,
  ev,
  parokiTimezone,
  hasParish,
}: {
  eventId: string;
  ev: EventResponse;
  parokiTimezone: string;
  hasParish: boolean;
}) {
  const { t } = useTranslation();
  const rsvpNoteId = useId();
  const canRsvp = Boolean(ev.canRsvp);

  const [rsvpNote, setRsvpNote] = useState(ev.myRsvp?.note ?? "");
  const [rsvpError, setRsvpError] = useState<string | null>(null);
  const [rsvpSaved, setRsvpSaved] = useState(false);
  const [rosterQ, setRosterQ] = useState("");
  const [rosterStatus, setRosterStatus] = useState("");
  const [pendingDeleteRsvp, setPendingDeleteRsvp] = useState(false);

  const debouncedRosterQ = useDebouncedValue(rosterQ.trim(), 250);

  useEffect(() => {
    setRsvpNote(ev.myRsvp?.note ?? "");
  }, [ev.myRsvp?.note]);

  const summaryQuery = useEventRSVPSummary(eventId, hasParish && canRsvp);
  const rsvpsQuery = useEventRSVPs(
    eventId,
    {
      q: debouncedRosterQ || undefined,
      filter: rosterStatus ? { status: rosterStatus as RSVPStatus } : undefined,
    },
    hasParish && canRsvp,
  );

  const upsertRSVP = useUpsertEventRSVP();
  const deleteRSVP = useDeleteEventRSVP(eventId);

  if (!canRsvp) {
    return (
      <Card className="p-4 sm:p-6">
        <h2 className="text-base font-semibold text-fg">
          {t("event.rsvpRestrictedTitle")}
        </h2>
        {ev.orgId ? (
          <p className="mt-1 text-sm text-muted">
            {t("event.rsvpRestrictedOrg")}{" "}
            <Link
              to={`/org/${ev.orgId}`}
              className="font-medium text-accent hover:underline"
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
    );
  }

  const summary = summaryQuery.data ?? ev.rsvpSummary;
  const rsvpRows = rsvpsQuery.data?.pages.flatMap((p) => p.data ?? []) ?? [];
  const myRsvpMeta = ev.myRsvp ? rsvpStatusMeta(ev.myRsvp.status ?? "") : null;
  const myRsvpStatus = ev.myRsvp?.status as RSVPStatus | undefined;
  const isNoteDirty =
    Boolean(ev.myRsvp) && rsvpNote.trim() !== (ev.myRsvp?.note ?? "").trim();

  async function handleSubmitRSVP(status: RSVPStatus) {
    setRsvpError(null);
    setRsvpSaved(false);
    try {
      await upsertRSVP.mutateAsync({
        eventId,
        body: { status, note: rsvpNote.trim() || undefined },
      });
      setRsvpSaved(true);
    } catch (err) {
      setRsvpError(resolveEventError(err));
    }
  }

  async function confirmDeleteRSVP() {
    setRsvpError(null);
    setRsvpSaved(false);
    try {
      await deleteRSVP.mutateAsync();
      setRsvpNote("");
      setPendingDeleteRsvp(false);
    } catch (err) {
      setRsvpError(resolveEventError(err));
      setPendingDeleteRsvp(false);
    }
  }

  return (
    <>
      <Card className="space-y-4 p-4 sm:p-6">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h2 className="text-lg font-semibold text-fg">
            {t("event.rsvpLabel")}
          </h2>
          {myRsvpMeta && (
            <Badge tone={myRsvpMeta.tone}>
              {t("event.rsvpStatusBadge", { status: myRsvpMeta.label })}
            </Badge>
          )}
        </div>

        {rsvpError && (
          <div
            role="alert"
            className="rounded-lg border border-danger-fg/30 bg-danger-bg px-3.5 py-2.5 text-sm text-danger-fg"
          >
            {rsvpError}
          </div>
        )}

        {rsvpSaved && (
          <p
            role="status"
            aria-live="polite"
            className="rounded-lg border border-success-fg/30 bg-success-bg px-3.5 py-2 text-sm font-medium text-success-fg"
          >
            {t("event.rsvpSavedFeedback")}
          </p>
        )}

        {ev.rsvpOpen ? (
          <div className="space-y-3">
            <form
              onSubmit={(e) => {
                e.preventDefault();
                if (myRsvpStatus && isNoteDirty && !upsertRSVP.isPending) {
                  void handleSubmitRSVP(myRsvpStatus);
                }
              }}
              className="space-y-1.5"
            >
              <label
                htmlFor={rsvpNoteId}
                className="block text-xs font-medium text-muted"
              >
                {t("event.rsvpNoteLabel")}
              </label>
              <div className="flex flex-col gap-2 sm:flex-row">
                <input
                  id={rsvpNoteId}
                  type="text"
                  value={rsvpNote}
                  onChange={(e) => {
                    setRsvpNote(e.target.value);
                    setRsvpSaved(false);
                  }}
                  placeholder={t("event.rsvpNotePlaceholder")}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
                />
                {isNoteDirty && myRsvpStatus && (
                  <Button
                    type="submit"
                    variant="outline"
                    disabled={upsertRSVP.isPending}
                    className="w-full shrink-0 sm:w-auto"
                  >
                    {t("event.rsvpNoteSaveAction")}
                  </Button>
                )}
              </div>
            </form>
            <div className="flex flex-col gap-2 sm:flex-row sm:flex-wrap sm:items-center">
              <div className="grid grid-cols-1 gap-2 min-[380px]:grid-cols-3 sm:flex sm:items-center">
                {(
                  [
                    { status: "going", label: t("event.rsvpGoing") },
                    { status: "maybe", label: t("event.rsvpMaybe") },
                    { status: "not_going", label: t("event.rsvpNotGoing") },
                  ] as const
                ).map((opt) => (
                  <Button
                    key={opt.status}
                    type="button"
                    aria-pressed={ev.myRsvp?.status === opt.status}
                    variant={
                      ev.myRsvp?.status === opt.status ? "primary" : "outline"
                    }
                    disabled={upsertRSVP.isPending}
                    onClick={() => handleSubmitRSVP(opt.status)}
                    className="w-full px-3 sm:w-auto sm:px-5"
                  >
                    {opt.label}
                  </Button>
                ))}
              </div>
              {ev.myRsvp && (
                <Button
                  type="button"
                  variant="danger"
                  disabled={deleteRSVP.isPending}
                  onClick={() => setPendingDeleteRsvp(true)}
                  className="w-full sm:w-auto"
                >
                  {t("event.removeRsvp")}
                </Button>
              )}
            </div>
          </div>
        ) : (
          <p className="text-sm text-muted">{t("event.rsvpClosed")}</p>
        )}
      </Card>

      {summary && (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
          <Card className="p-4 sm:p-6">
            <p className="text-xs font-medium text-muted">
              {t("event.rsvpGoing")}
            </p>
            <p className="mt-1 text-2xl font-bold text-success-fg">
              {summary.going}
            </p>
          </Card>
          <Card className="p-4 sm:p-6">
            <p className="text-xs font-medium text-muted">
              {t("event.rsvpMaybe")}
            </p>
            <p className="mt-1 text-2xl font-bold text-warning-fg">
              {summary.maybe}
            </p>
          </Card>
          <Card className="p-4 sm:p-6">
            <p className="text-xs font-medium text-muted">
              {t("event.rsvpNotGoing")}
            </p>
            <p className="mt-1 text-2xl font-bold text-danger-fg">
              {summary.notGoing}
            </p>
          </Card>
          <Card className="p-4 sm:p-6">
            <p className="text-xs font-medium text-muted">
              {t("event.rsvpUnresponded")}
            </p>
            <p className="mt-1 text-2xl font-bold text-fg">
              {summary.unresponded}
            </p>
            <p className="text-xs text-muted">
              {ev.scope === "organisasi"
                ? t("event.rsvpTotalOrgMembers", {
                    count: summary.totalActiveMembers,
                  })
                : t("event.rsvpTotalParishMembers", {
                    count: summary.totalActiveMembers,
                  })}
            </p>
          </Card>
        </div>
      )}

      <Card className="space-y-4 p-4 sm:p-6">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <h2 className="text-lg font-semibold text-fg">
            {t("event.rsvpRosterTitle")}
          </h2>
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
            <select
              aria-label={t("event.rsvpRosterFilterLabel")}
              value={rosterStatus}
              onChange={(e) => setRosterStatus(e.target.value)}
              className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:w-auto sm:text-sm"
            >
              <option value="">{t("event.allStatus")}</option>
              <option value="going">{t("event.rsvpGoing")}</option>
              <option value="maybe">{t("event.rsvpMaybe")}</option>
              <option value="not_going">{t("event.rsvpNotGoing")}</option>
            </select>
            <input
              type="search"
              aria-label={t("event.rsvpRosterSearchPlaceholder")}
              value={rosterQ}
              onChange={(e) => setRosterQ(e.target.value)}
              placeholder={t("event.rsvpRosterSearchPlaceholder")}
              className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:w-auto sm:text-sm"
            />
          </div>
        </div>

        {rsvpsQuery.isLoading ? (
          <p className="text-sm text-muted">{t("event.rsvpRosterLoading")}</p>
        ) : rsvpsQuery.isError ? (
          <div
            role="alert"
            className="flex flex-col gap-3 rounded-lg border border-danger-fg/30 bg-danger-bg px-3.5 py-3 text-sm text-danger-fg sm:flex-row sm:items-center sm:justify-between"
          >
            <span>{resolveEventError(rsvpsQuery.error)}</span>
            <Button
              type="button"
              variant="outline"
              onClick={() => rsvpsQuery.refetch()}
              className="w-full shrink-0 sm:w-auto"
            >
              {t("event.retry")}
            </Button>
          </div>
        ) : rsvpRows.length === 0 ? (
          <p className="text-sm text-muted">{t("event.rsvpRosterEmpty")}</p>
        ) : (
          <div className="divide-y divide-line">
            {rsvpRows.map((row) => {
              const st = rsvpStatusMeta(row.status ?? "");
              return (
                <div
                  key={row.id}
                  className="flex flex-wrap items-center justify-between gap-3 py-3"
                >
                  <div className="min-w-0 flex-1 space-y-0.5">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="truncate font-medium text-fg">
                        {row.name}
                      </span>
                      {row.orgRole && (
                        <Badge tone="neutral">{row.orgRole}</Badge>
                      )}
                    </div>
                    <p className="truncate text-xs text-muted">{row.email}</p>
                    {row.note && <p className="text-sm text-fg">{row.note}</p>}
                  </div>
                  <div className="shrink-0 text-left sm:text-right">
                    <Badge tone={st.tone}>{st.label}</Badge>
                    <p className="mt-1 text-xs text-muted">
                      {formatEventRange(
                        row.updatedAt,
                        undefined,
                        parokiTimezone,
                      )}
                    </p>
                  </div>
                </div>
              );
            })}
          </div>
        )}

        {rsvpsQuery.hasNextPage && (
          <div className="flex justify-center pt-2">
            <Button
              type="button"
              variant="outline"
              disabled={rsvpsQuery.isFetchingNextPage}
              onClick={() => rsvpsQuery.fetchNextPage()}
              className="w-full sm:w-auto"
            >
              {rsvpsQuery.isFetchingNextPage
                ? t("event.loadingMore")
                : t("event.loadMore")}
            </Button>
          </div>
        )}
      </Card>

      <ConfirmDialog
        open={pendingDeleteRsvp}
        title={t("event.removeRsvp")}
        description={t("event.confirmDeleteRsvpDescription")}
        confirmLabel={t("event.removeRsvp")}
        confirmVariant="danger"
        pending={deleteRSVP.isPending}
        onConfirm={confirmDeleteRSVP}
        onCancel={() => setPendingDeleteRsvp(false)}
      />
    </>
  );
}
