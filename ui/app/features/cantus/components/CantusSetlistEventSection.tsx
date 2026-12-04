import { ExternalLink, ListMusic, Music2, Plus, Unlink } from "lucide-react";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import { useUpdateEventSetlist } from "../api/actions";
import { resolveCantusErrorMessage } from "../api/errors";
import {
  useCantusSetlistDetail,
  useCantusSetlistPickerOptions,
  useCantusSetlistSongPartLookups,
} from "../api/queries";
import { songPartLabel, sortSetlistItems } from "../model";

export interface CantusSetlistEventExtensionContext {
  eventId: string;
  setlistId?: string;
  setlistTitle?: string;
  canManage: boolean;
  isParishMass: boolean;
  hasParish: boolean;
}

export function useCantusSetlistEventExtension(
  ctx: CantusSetlistEventExtensionContext,
) {
  const { t } = useTranslation();
  const showTab =
    ctx.hasParish &&
    (Boolean(ctx.setlistId) || ctx.isParishMass || ctx.canManage);

  const detailQuery = useCantusSetlistDetail(
    ctx.setlistId,
    showTab && Boolean(ctx.setlistId),
  );
  const pickerQuery = useCantusSetlistPickerOptions(showTab && ctx.canManage);
  const songPartLookupsQuery = useCantusSetlistSongPartLookups(showTab);
  const updateEventSetlist = useUpdateEventSetlist(ctx.eventId);

  const [selectedPickerId, setSelectedPickerId] = useState("");
  const [confirmDetach, setConfirmDetach] = useState(false);
  const [feedback, setFeedback] = useState<{
    tone: "success" | "error";
    message: string;
  } | null>(null);

  const setlist = detailQuery.data;
  const sortedItems = useMemo(
    () => sortSetlistItems(setlist?.items),
    [setlist?.items],
  );
  const songPartLookups = songPartLookupsQuery.data ?? [];
  const availableSetlists = pickerQuery.data ?? [];

  if (!showTab) {
    return { tabs: [] };
  }

  async function handleAttachSetlist(targetId: string) {
    if (!targetId) return;
    setFeedback(null);
    try {
      await updateEventSetlist.mutateAsync({ setlistId: targetId });
      setSelectedPickerId("");
      setFeedback({
        tone: "success",
        message: t("cantusSetlist.eventAttachSuccess"),
      });
    } catch (err) {
      setFeedback({
        tone: "error",
        message: resolveCantusErrorMessage(err),
      });
    }
  }

  async function handleDetachSetlist() {
    setFeedback(null);
    try {
      await updateEventSetlist.mutateAsync({ clearSetlistId: true });
      setConfirmDetach(false);
      setFeedback({
        tone: "success",
        message: t("cantusSetlist.eventDetachSuccess"),
      });
    } catch (err) {
      setConfirmDetach(false);
      setFeedback({
        tone: "error",
        message: resolveCantusErrorMessage(err),
      });
    }
  }

  const content = ctx.setlistId ? (
    detailQuery.isLoading ? (
      <div
        role="status"
        aria-label={t("cantusSetlist.loadingDetail")}
        className="space-y-4 rounded-xl border border-line bg-surface p-4 sm:p-6"
      >
        <div className="h-5 w-44 animate-pulse rounded bg-surface-2 motion-reduce:animate-none" />
        <div className="h-16 animate-pulse rounded-lg bg-surface-2 motion-reduce:animate-none" />
        <div className="h-16 animate-pulse rounded-lg bg-surface-2 motion-reduce:animate-none" />
      </div>
    ) : detailQuery.isError || !setlist ? (
      <Card className="space-y-3 border-danger/30 bg-danger-bg p-4 text-sm text-danger-fg sm:p-6">
        <p>{t("cantusSetlist.notFound")}</p>
        {ctx.canManage && (
          <div>
            <Button
              type="button"
              variant="outline"
              onClick={() => setConfirmDetach(true)}
              disabled={updateEventSetlist.isPending}
              className="h-11 w-full sm:w-auto"
            >
              <Unlink aria-hidden className="size-4" />
              {t("cantusSetlist.eventDetachCta")}
            </Button>
          </div>
        )}
      </Card>
    ) : (
      <Card className="space-y-4 p-4 sm:p-6">
        <div className="flex flex-col gap-3 border-b border-line pb-4 sm:flex-row sm:items-start sm:justify-between">
          <div className="min-w-0 space-y-1.5">
            <div className="flex flex-wrap items-center gap-2">
              <Badge tone={setlist.orgId ? "warning" : "neutral"}>
                {setlist.orgName || t("cantusSetlist.parishOwnerBadge")}
              </Badge>
              <Badge tone="success">
                <span className="tabular-nums">{sortedItems.length}</span>{" "}
                {t("cantusSetlist.songUnit")}
              </Badge>
            </div>
            <h2 className="text-base font-semibold text-fg">
              {setlist.title || ctx.setlistTitle}
            </h2>
            {setlist.description && (
              <p className="text-sm text-muted">{setlist.description}</p>
            )}
          </div>

          <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row">
            <Link
              to={`/cantus/setlists/${ctx.setlistId}/sing`}
              className={`${buttonClass("primary")} h-11 w-full sm:w-auto`}
            >
              <Music2 aria-hidden className="size-4" />
              {t("cantusSetlist.singModeCta")}
            </Link>
            <Link
              to={`/cantus/setlists/${ctx.setlistId}`}
              className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
            >
              <ExternalLink aria-hidden className="size-4" />
              {t("cantusSetlist.openMasterCta")}
            </Link>
            {ctx.canManage && (
              <Button
                type="button"
                variant="outline"
                onClick={() => setConfirmDetach(true)}
                disabled={updateEventSetlist.isPending}
                className="h-11 w-full sm:w-auto"
              >
                <Unlink aria-hidden className="size-4" />
                {t("cantusSetlist.eventDetachCta")}
              </Button>
            )}
          </div>
        </div>

        {sortedItems.length === 0 ? (
          <p className="text-sm text-muted">{t("cantusSetlist.itemsEmpty")}</p>
        ) : (
          <ul className="divide-y divide-line/70">
            {sortedItems.map((item, idx) => {
              const partLabel = songPartLabel(item.bagian, songPartLookups);
              const orderNumber =
                item.urutan && item.urutan > 0 ? item.urutan : idx + 1;
              const codeLabel = [item.sumber, item.nomor]
                .filter(Boolean)
                .join(" ");

              return (
                <li key={item.id} className="py-3 first:pt-0 last:pb-0">
                  <div className="min-w-0 space-y-1">
                    <p className="text-xs font-medium text-muted">
                      <span className="tabular-nums">{orderNumber}.</span>{" "}
                      {partLabel && <span>{partLabel}</span>}
                      {codeLabel && <span> · {codeLabel}</span>}
                      {item.nadaDasar && <span> · {item.nadaDasar}</span>}
                    </p>
                    <div>
                      {item.cantusId ? (
                        <Link
                          to={`/cantus/${item.cantusId}`}
                          className="inline-flex min-h-11 items-center gap-1.5 py-0.5 text-base font-semibold text-primary hover:underline sm:min-h-0"
                        >
                          <span>{item.judul}</span>
                          <ExternalLink
                            aria-hidden
                            className="size-3.5 shrink-0"
                          />
                        </Link>
                      ) : (
                        <span className="text-base font-semibold text-fg">
                          {item.judul}
                        </span>
                      )}
                    </div>
                    {item.note && (
                      <p className="text-sm text-muted">{item.note}</p>
                    )}
                  </div>
                </li>
              );
            })}
          </ul>
        )}

        {ctx.canManage && availableSetlists.length > 1 && (
          <div className="border-t border-line pt-4">
            <div className="flex flex-col gap-2 sm:flex-row sm:items-end">
              <label className="flex flex-1 flex-col gap-1.5 text-sm font-medium text-fg">
                {t("cantusSetlist.eventSwitchLabel")}
                <select
                  value={selectedPickerId}
                  onChange={(e) => setSelectedPickerId(e.target.value)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
                >
                  <option value="">
                    {t("cantusSetlist.eventPickerPlaceholder")}
                  </option>
                  {availableSetlists
                    .filter((sl) => sl.id && sl.id !== ctx.setlistId)
                    .map((sl) => (
                      <option key={sl.id} value={sl.id}>
                        {sl.title} ({sl.itemCount ?? 0}{" "}
                        {t("cantusSetlist.songUnit")})
                      </option>
                    ))}
                </select>
              </label>
              <Button
                type="button"
                variant="outline"
                disabled={!selectedPickerId || updateEventSetlist.isPending}
                onClick={() => handleAttachSetlist(selectedPickerId)}
                className="h-11 w-full sm:w-auto"
              >
                {t("cantusSetlist.eventSwitchCta")}
              </Button>
            </div>
          </div>
        )}
      </Card>
    )
  ) : (
    <Card className="space-y-4 p-4 sm:p-6">
      <div className="flex items-center gap-2">
        <ListMusic aria-hidden className="size-5 text-muted" />
        <h2 className="text-base font-semibold text-fg">
          {t("cantusSetlist.eventEmptyTitle")}
        </h2>
      </div>
      <p className="text-sm text-muted">
        {ctx.canManage
          ? t("cantusSetlist.eventEmptyManageHint")
          : t("cantusSetlist.eventEmptyViewerHint")}
      </p>

      {ctx.canManage && (
        <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
          <label className="flex flex-1 flex-col gap-1.5 text-sm font-medium text-fg">
            {t("cantusSetlist.eventPickerLabel")}
            <select
              value={selectedPickerId}
              onChange={(e) => setSelectedPickerId(e.target.value)}
              className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
            >
              <option value="">
                {t("cantusSetlist.eventPickerPlaceholder")}
              </option>
              {availableSetlists.map((sl) => (
                <option key={sl.id} value={sl.id}>
                  {sl.title} ({sl.itemCount ?? 0} {t("cantusSetlist.songUnit")})
                </option>
              ))}
            </select>
          </label>
          <div className="flex flex-col gap-2 sm:flex-row">
            <Button
              type="button"
              disabled={!selectedPickerId || updateEventSetlist.isPending}
              onClick={() => handleAttachSetlist(selectedPickerId)}
              className="h-11 w-full sm:w-auto"
            >
              {t("cantusSetlist.eventAttachCta")}
            </Button>
            <Link
              to={`/cantus/setlists/new?eventId=${ctx.eventId}`}
              className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
            >
              <Plus aria-hidden className="size-4" />
              {t("cantusSetlist.createCta")}
            </Link>
          </div>
        </div>
      )}
    </Card>
  );

  return {
    tabs: [
      {
        id: "setlist" as const,
        label: t("event.tabSetlist"),
        icon: ListMusic,
        count: ctx.setlistId && setlist ? sortedItems.length : undefined,
        content,
      },
    ],
    feedback,
    dialogs: (
      <ConfirmDialog
        open={confirmDetach}
        title={t("cantusSetlist.eventDetachTitle")}
        description={t("cantusSetlist.eventDetachDescription", {
          title: setlist?.title ?? ctx.setlistTitle ?? "",
        })}
        confirmLabel={t("cantusSetlist.eventDetachCta")}
        confirmVariant="danger"
        pending={updateEventSetlist.isPending}
        onConfirm={handleDetachSetlist}
        onCancel={() => setConfirmDetach(false)}
      />
    ),
  };
}
