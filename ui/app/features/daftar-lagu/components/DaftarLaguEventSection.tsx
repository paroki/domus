import { ExternalLink, ListMusic, Plus, Unlink } from "lucide-react";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import { useUpdateEventDaftarLagu } from "../api/actions";
import { resolveDaftarLaguError } from "../api/errors";
import {
  useDaftarLaguDetail,
  useDaftarLaguPickerOptions,
  useDaftarLaguSongPartLookups,
} from "../api/queries";
import { songPartLabel, sortDaftarLaguItems } from "../model";

export interface DaftarLaguEventExtensionContext {
  eventId: string;
  daftarLaguId?: string;
  daftarLaguTitle?: string;
  canManage: boolean;
  isParishMass: boolean;
  hasParish: boolean;
}

export function useDaftarLaguEventExtension(
  ctx: DaftarLaguEventExtensionContext,
) {
  const { t } = useTranslation();
  const showTab =
    ctx.hasParish &&
    (Boolean(ctx.daftarLaguId) || ctx.isParishMass || ctx.canManage);

  const detailQuery = useDaftarLaguDetail(
    ctx.daftarLaguId,
    showTab && Boolean(ctx.daftarLaguId),
  );
  const pickerQuery = useDaftarLaguPickerOptions(showTab && ctx.canManage);
  const songPartLookupsQuery = useDaftarLaguSongPartLookups(showTab);
  const updateEventDaftarLagu = useUpdateEventDaftarLagu(ctx.eventId);

  const [selectedPickerId, setSelectedPickerId] = useState("");
  const [confirmDetach, setConfirmDetach] = useState(false);
  const [feedback, setFeedback] = useState<{
    tone: "success" | "error";
    message: string;
  } | null>(null);

  const daftarLagu = detailQuery.data;
  const sortedItems = useMemo(
    () => sortDaftarLaguItems(daftarLagu?.items),
    [daftarLagu?.items],
  );
  const songPartLookups = songPartLookupsQuery.data ?? [];
  const availableDaftarLagu = pickerQuery.data ?? [];

  if (!showTab) {
    return { tabs: [] };
  }

  async function handleAttachDaftarLagu(targetId: string) {
    if (!targetId) return;
    setFeedback(null);
    try {
      await updateEventDaftarLagu.mutateAsync({ daftarLaguId: targetId });
      setSelectedPickerId("");
      setFeedback({
        tone: "success",
        message: t("daftarLagu.eventAttachSuccess"),
      });
    } catch (err) {
      setFeedback({
        tone: "error",
        message: resolveDaftarLaguError(err),
      });
    }
  }

  async function handleDetachDaftarLagu() {
    setFeedback(null);
    try {
      await updateEventDaftarLagu.mutateAsync({ clearDaftarLaguId: true });
      setConfirmDetach(false);
      setFeedback({
        tone: "success",
        message: t("daftarLagu.eventDetachSuccess"),
      });
    } catch (err) {
      setConfirmDetach(false);
      setFeedback({
        tone: "error",
        message: resolveDaftarLaguError(err),
      });
    }
  }

  const content = ctx.daftarLaguId ? (
    detailQuery.isLoading ? (
      <div
        role="status"
        aria-label={t("daftarLagu.loadingDetail")}
        className="space-y-4 rounded-xl border border-line bg-surface p-4 sm:p-6"
      >
        <div className="h-5 w-44 animate-pulse rounded bg-surface-2 motion-reduce:animate-none" />
        <div className="h-16 animate-pulse rounded-lg bg-surface-2 motion-reduce:animate-none" />
        <div className="h-16 animate-pulse rounded-lg bg-surface-2 motion-reduce:animate-none" />
      </div>
    ) : detailQuery.isError || !daftarLagu ? (
      <Card className="border-danger/30 bg-danger-bg p-4 text-sm text-danger-fg">
        {detailQuery.isError
          ? resolveDaftarLaguError(detailQuery.error)
          : t("daftarLagu.notFound")}
      </Card>
    ) : (
      <Card className="space-y-4 p-4 sm:p-6">
        <div className="flex flex-col gap-3 border-b border-line pb-4 sm:flex-row sm:items-start sm:justify-between">
          <div className="min-w-0 space-y-1.5">
            <div className="flex flex-wrap items-center gap-2">
              <Badge tone={daftarLagu.orgId ? "warning" : "neutral"}>
                {daftarLagu.orgName || t("daftarLagu.parishOwnerBadge")}
              </Badge>
              <Badge tone="success">
                <span className="tabular-nums">{sortedItems.length}</span>{" "}
                {t("daftarLagu.songUnit")}
              </Badge>
            </div>
            <h2 className="text-base font-semibold text-fg">
              {daftarLagu.title || ctx.daftarLaguTitle}
            </h2>
            {daftarLagu.description && (
              <p className="text-sm text-muted">{daftarLagu.description}</p>
            )}
          </div>

          <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row">
            <Link
              to={`/daftar-lagu/${ctx.daftarLaguId}`}
              className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
            >
              <ExternalLink aria-hidden className="size-4" />
              {t("daftarLagu.openMasterCta")}
            </Link>
            {ctx.canManage && (
              <Button
                type="button"
                variant="outline"
                onClick={() => setConfirmDetach(true)}
                disabled={updateEventDaftarLagu.isPending}
                className="h-11 w-full sm:w-auto"
              >
                <Unlink aria-hidden className="size-4" />
                {t("daftarLagu.eventDetachCta")}
              </Button>
            )}
          </div>
        </div>

        {sortedItems.length === 0 ? (
          <p className="text-sm text-muted">{t("daftarLagu.itemsEmpty")}</p>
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

        {ctx.canManage && availableDaftarLagu.length > 1 && (
          <div className="border-t border-line pt-4">
            <div className="flex flex-col gap-2 sm:flex-row sm:items-end">
              <label className="flex flex-1 flex-col gap-1.5 text-sm font-medium text-fg">
                {t("daftarLagu.eventSwitchLabel")}
                <select
                  value={selectedPickerId}
                  onChange={(e) => setSelectedPickerId(e.target.value)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
                >
                  <option value="">
                    {t("daftarLagu.eventPickerPlaceholder")}
                  </option>
                  {availableDaftarLagu
                    .filter((dl) => dl.id && dl.id !== ctx.daftarLaguId)
                    .map((dl) => (
                      <option key={dl.id} value={dl.id}>
                        {dl.title} ({dl.itemCount ?? 0}{" "}
                        {t("daftarLagu.songUnit")})
                      </option>
                    ))}
                </select>
              </label>
              <Button
                type="button"
                variant="outline"
                disabled={!selectedPickerId || updateEventDaftarLagu.isPending}
                onClick={() => handleAttachDaftarLagu(selectedPickerId)}
                className="h-11 w-full sm:w-auto"
              >
                {t("daftarLagu.eventSwitchCta")}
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
          {t("daftarLagu.eventEmptyTitle")}
        </h2>
      </div>
      <p className="text-sm text-muted">
        {ctx.canManage
          ? t("daftarLagu.eventEmptyManageHint")
          : t("daftarLagu.eventEmptyViewerHint")}
      </p>

      {ctx.canManage && (
        <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
          <label className="flex flex-1 flex-col gap-1.5 text-sm font-medium text-fg">
            {t("daftarLagu.eventPickerLabel")}
            <select
              value={selectedPickerId}
              onChange={(e) => setSelectedPickerId(e.target.value)}
              className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
            >
              <option value="">{t("daftarLagu.eventPickerPlaceholder")}</option>
              {availableDaftarLagu.map((dl) => (
                <option key={dl.id} value={dl.id}>
                  {dl.title} ({dl.itemCount ?? 0} {t("daftarLagu.songUnit")})
                </option>
              ))}
            </select>
          </label>
          <div className="flex flex-col gap-2 sm:flex-row">
            <Button
              type="button"
              disabled={!selectedPickerId || updateEventDaftarLagu.isPending}
              onClick={() => handleAttachDaftarLagu(selectedPickerId)}
              className="h-11 w-full sm:w-auto"
            >
              {t("daftarLagu.eventAttachCta")}
            </Button>
            <Link
              to={`/daftar-lagu/new?eventId=${ctx.eventId}`}
              className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
            >
              <Plus aria-hidden className="size-4" />
              {t("daftarLagu.createCta")}
            </Link>
          </div>
        </div>
      )}
    </Card>
  );

  return {
    tabs: [
      {
        id: "daftar-lagu" as const,
        label: t("event.tabDaftarLagu"),
        icon: ListMusic,
        count: ctx.daftarLaguId && daftarLagu ? sortedItems.length : undefined,
        content,
      },
    ],
    feedback,
    dialogs: (
      <ConfirmDialog
        open={confirmDetach}
        title={t("daftarLagu.eventDetachTitle")}
        description={t("daftarLagu.eventDetachDescription", {
          title: daftarLagu?.title ?? ctx.daftarLaguTitle ?? "",
        })}
        confirmLabel={t("daftarLagu.eventDetachCta")}
        confirmVariant="danger"
        pending={updateEventDaftarLagu.isPending}
        onConfirm={handleDetachDaftarLagu}
        onCancel={() => setConfirmDetach(false)}
      />
    ),
  };
}
