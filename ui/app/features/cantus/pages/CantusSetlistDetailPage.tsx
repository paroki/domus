import {
  ArrowDown,
  ArrowUp,
  Copy,
  ExternalLink,
  ListMusic,
  Music,
  Pencil,
  Play,
  Plus,
  Trash2,
} from "lucide-react";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import {
  InductiveDangerZone,
  InductiveEmptyState,
  InductivePageHeader,
} from "~/shared/ui/iui";
import {
  useDeleteCantusSetlist,
  useDeleteCantusSetlistItem,
  useReorderCantusSetlistItems,
} from "../api/actions";
import { resolveCantusErrorMessage } from "../api/errors";
import {
  useCantusSetlistDetail,
  useCantusSetlistOrgs,
  useCantusSetlistSongPartLookups,
} from "../api/queries";
import type { CantusSetlistItem } from "../api/types";
import {
  canCreateParishSetlist,
  songPartLabel,
  sortSetlistItems,
} from "../model";

export function meta() {
  return [{ title: `${i18n.t("cantusSetlist.detailMetaTitle")} · Domus` }];
}

export default function CantusSetlistDetailPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { setlistId = "" } = useParams();
  const { data: me, isLoading: meLoading } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const detailQuery = useCantusSetlistDetail(setlistId, hasParish);
  const setlist = detailQuery.data;
  const canManage = Boolean(setlist?.canManage);

  const orgsQuery = useCantusSetlistOrgs(hasParish);
  const adminOrgs = (orgsQuery.data ?? []).filter((o) => o.myRole === "admin");
  const canClone = canCreateParishSetlist(me?.roles) || adminOrgs.length > 0;

  const songPartLookupsQuery = useCantusSetlistSongPartLookups(hasParish);
  const songPartLookups = songPartLookupsQuery.data ?? [];

  const sortedItems = useMemo(
    () => sortSetlistItems(setlist?.items),
    [setlist?.items],
  );

  const deleteItem = useDeleteCantusSetlistItem(setlistId);
  const reorderItems = useReorderCantusSetlistItems(setlistId);
  const deleteSetlist = useDeleteCantusSetlist();

  const [feedback, setFeedback] = useState<{
    tone: "success" | "error";
    message: string;
  } | null>(null);
  const [pendingDeleteItem, setPendingDeleteItem] =
    useState<CantusSetlistItem | null>(null);
  const [pendingDeleteSetlist, setPendingDeleteSetlist] = useState(false);

  async function handleMoveItem(index: number, direction: -1 | 1) {
    const targetIdx = index + direction;
    if (targetIdx < 0 || targetIdx >= sortedItems.length) return;
    setFeedback(null);

    const next = [...sortedItems];
    const [moved] = next.splice(index, 1);
    if (!moved) return;
    next.splice(targetIdx, 0, moved);

    const itemIds = next
      .map((item) => item.id)
      .filter((id): id is string => Boolean(id));
    if (itemIds.length !== sortedItems.length) return;

    try {
      await reorderItems.mutateAsync({ itemIds });
      setFeedback({
        tone: "success",
        message: t("cantusSetlist.statusReordered"),
      });
    } catch (err) {
      setFeedback({
        tone: "error",
        message: resolveCantusErrorMessage(err),
      });
    }
  }

  async function handleConfirmDeleteItem() {
    if (!pendingDeleteItem?.id) return;
    setFeedback(null);
    try {
      await deleteItem.mutateAsync(pendingDeleteItem.id);
      setPendingDeleteItem(null);
      setFeedback({
        tone: "success",
        message: t("cantusSetlist.statusItemDeleted"),
      });
    } catch (err) {
      setPendingDeleteItem(null);
      setFeedback({
        tone: "error",
        message: resolveCantusErrorMessage(err),
      });
    }
  }

  async function handleConfirmDeleteSetlist() {
    if (!setlistId) return;
    try {
      await deleteSetlist.mutateAsync(setlistId);
      setPendingDeleteSetlist(false);
      navigate("/cantus/setlists", { replace: true });
    } catch (err) {
      setPendingDeleteSetlist(false);
      setFeedback({
        tone: "error",
        message: resolveCantusErrorMessage(err),
      });
    }
  }

  if (!meLoading && !hasParish) {
    return (
      <div className="mx-auto max-w-4xl px-4 py-8 sm:px-6">
        <InductiveEmptyState
          icon={ListMusic}
          title={t("cantusSetlist.noParishTitle")}
          description={t("cantusSetlist.noParishDescription")}
        />
      </div>
    );
  }

  if (detailQuery.isLoading) {
    return (
      <div
        role="status"
        aria-label={t("cantusSetlist.loadingDetail")}
        className="mx-auto max-w-4xl space-y-4 px-4 py-8 sm:px-6"
      >
        <div className="h-8 w-56 animate-pulse rounded bg-surface-2 motion-reduce:animate-none" />
        <div className="h-40 animate-pulse rounded-xl border border-line bg-surface motion-reduce:animate-none" />
      </div>
    );
  }

  if (detailQuery.isError || !setlist) {
    return (
      <div className="mx-auto max-w-4xl space-y-4 px-4 py-8 sm:px-6">
        <Card className="border-danger/30 bg-danger-bg p-4 text-sm text-danger-fg">
          {detailQuery.isError
            ? resolveCantusErrorMessage(detailQuery.error)
            : t("cantusSetlist.notFound")}
        </Card>
        <Link to="/cantus/setlists" className={buttonClass("outline")}>
          {t("cantusSetlist.backToList")}
        </Link>
      </div>
    );
  }

  return (
    <div className="mx-auto flex w-full max-w-4xl flex-col gap-6 px-4 py-8 sm:px-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("cantusSetlist.breadcrumbHome"), to: "/" },
          { label: t("cantusSetlist.breadcrumbCantus"), to: "/cantus" },
          { label: t("cantusSetlist.tabSetlist"), to: "/cantus/setlists" },
          { label: setlist.title ?? "..." },
        ]}
        title={setlist.title ?? ""}
        subtitle={setlist.description ?? ""}
        action={
          <div className="flex w-full flex-wrap items-center gap-2 sm:w-auto">
            <Link
              to={`/cantus/setlists/${setlistId}/sing`}
              className={`${buttonClass("primary")} h-11`}
            >
              <Play aria-hidden className="size-4" />
              {t("cantusSetlist.singModeCta")}
            </Link>
            {canClone && (
              <Link
                to={`/cantus/setlists/${setlistId}/clone`}
                className={`${buttonClass("outline")} h-11`}
              >
                <Copy aria-hidden className="size-4" />
                {t("cantusSetlist.cloneCta")}
              </Link>
            )}
            {canManage && (
              <>
                <Link
                  to={`/cantus/setlists/${setlistId}/edit`}
                  className={`${buttonClass("outline")} h-11`}
                >
                  <Pencil aria-hidden className="size-4" />
                  {t("cantusSetlist.editMetaCta")}
                </Link>
                <Link
                  to={`/cantus/setlists/${setlistId}/items/new`}
                  className={`${buttonClass("outline")} h-11`}
                >
                  <Plus aria-hidden className="size-4" />
                  {t("cantusSetlist.addItemCta")}
                </Link>
              </>
            )}
          </div>
        }
      />

      <div className="flex flex-wrap items-center gap-2">
        <Badge tone={setlist.orgId ? "warning" : "neutral"}>
          {setlist.orgName || t("cantusSetlist.parishOwnerBadge")}
        </Badge>
        <Badge tone="success">
          <span className="tabular-nums">{sortedItems.length}</span>{" "}
          {t("cantusSetlist.songUnit")}
        </Badge>
      </div>

      {feedback && (
        <div
          role="alert"
          className={`rounded-lg border px-4 py-3 text-sm ${
            feedback.tone === "error"
              ? "border-danger/30 bg-danger-bg text-danger-fg"
              : "border-success/30 bg-success-bg text-success-fg"
          }`}
        >
          {feedback.message}
        </div>
      )}

      <Card className="p-4 sm:p-5">
        <div className="mb-4 flex items-center justify-between gap-2">
          <h2 className="text-base font-semibold text-fg">
            {t("cantusSetlist.itemsCardTitle")}
          </h2>
        </div>

        {sortedItems.length === 0 ? (
          <InductiveEmptyState
            icon={Music}
            title={t("cantusSetlist.itemsEmpty")}
            description={t("cantusSetlist.emptyDescription")}
            action={
              canManage ? (
                <Link
                  to={`/cantus/setlists/${setlistId}/items/new`}
                  className={buttonClass("primary")}
                >
                  <Plus aria-hidden className="size-4" />
                  {t("cantusSetlist.addItemCta")}
                </Link>
              ) : undefined
            }
          />
        ) : (
          <ol className="divide-y divide-line">
            {sortedItems.map((item, idx) => (
              <li
                key={item.id ?? `${item.bagian}-${idx}`}
                className="flex flex-col gap-3 py-3.5 first:pt-0 last:pb-0 sm:flex-row sm:items-center sm:justify-between"
              >
                <div className="min-w-0 flex-1 space-y-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="text-xs font-semibold tabular-nums text-muted">
                      #{item.urutan ?? idx + 1}
                    </span>
                    <Badge tone="neutral">
                      {songPartLabel(item.bagian, songPartLookups)}
                    </Badge>
                    {(item.sumber || item.nomor) && (
                      <Badge tone="success">
                        {[item.sumber, item.nomor].filter(Boolean).join(" ")}
                      </Badge>
                    )}
                    {item.nadaDasar && (
                      <Badge tone="warning">{item.nadaDasar}</Badge>
                    )}
                  </div>
                  <div className="flex flex-wrap items-center gap-2">
                    <p className="text-sm font-semibold text-fg">
                      {item.judul}
                    </p>
                    {item.cantusId && (
                      <Link
                        to={`/cantus/${item.cantusId}`}
                        className="inline-flex items-center gap-1 text-xs font-medium text-primary hover:underline"
                      >
                        <ExternalLink aria-hidden className="size-3" />
                        Cantus
                      </Link>
                    )}
                  </div>
                  {item.note && (
                    <p className="text-xs text-muted">{item.note}</p>
                  )}
                </div>

                {canManage && item.id && (
                  <div className="flex shrink-0 flex-wrap items-center gap-1.5">
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() => void handleMoveItem(idx, -1)}
                      disabled={idx === 0 || reorderItems.isPending}
                      aria-label={t("cantusSetlist.moveUpCta")}
                      className="min-h-10 px-2.5 text-xs"
                    >
                      <ArrowUp aria-hidden className="size-3.5" />
                    </Button>
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() => void handleMoveItem(idx, 1)}
                      disabled={
                        idx === sortedItems.length - 1 || reorderItems.isPending
                      }
                      aria-label={t("cantusSetlist.moveDownCta")}
                      className="min-h-10 px-2.5 text-xs"
                    >
                      <ArrowDown aria-hidden className="size-3.5" />
                    </Button>
                    <Link
                      to={`/cantus/setlists/${setlistId}/items/${item.id}/edit`}
                      className={`${buttonClass("outline")} min-h-10 px-3 text-xs`}
                    >
                      <Pencil aria-hidden className="size-3.5" />
                      {t("cantusSetlist.editItemCta")}
                    </Link>
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() => setPendingDeleteItem(item)}
                      className="min-h-10 px-3 text-xs text-danger hover:bg-danger/10"
                    >
                      <Trash2 aria-hidden className="size-3.5" />
                      {t("cantusSetlist.deleteItemCta")}
                    </Button>
                  </div>
                )}
              </li>
            ))}
          </ol>
        )}
      </Card>

      {canManage && (
        <InductiveDangerZone
          title={t("cantusSetlist.dangerZoneTitle")}
          description={t("cantusSetlist.dangerZoneDescription")}
          action={
            <Button
              type="button"
              variant="danger"
              onClick={() => setPendingDeleteSetlist(true)}
              className="h-11"
            >
              <Trash2 aria-hidden className="size-4" />
              {t("cantusSetlist.deleteSetlistCta")}
            </Button>
          }
        />
      )}

      <ConfirmDialog
        open={Boolean(pendingDeleteItem)}
        title={t("cantusSetlist.itemDeleteTitle")}
        description={t("cantusSetlist.itemDeleteDescription", {
          title: pendingDeleteItem?.judul ?? "",
        })}
        confirmLabel={t("cantusSetlist.deleteItemCta")}
        confirmVariant="danger"
        pending={deleteItem.isPending}
        onConfirm={() => void handleConfirmDeleteItem()}
        onCancel={() => setPendingDeleteItem(null)}
      />

      <ConfirmDialog
        open={pendingDeleteSetlist}
        title={t("cantusSetlist.deleteTitle")}
        description={t("cantusSetlist.deleteDescription", {
          title: setlist.title ?? "",
        })}
        confirmLabel={t("cantusSetlist.deleteSetlistCta")}
        confirmVariant="danger"
        pending={deleteSetlist.isPending}
        onConfirm={() => void handleConfirmDeleteSetlist()}
        onCancel={() => setPendingDeleteSetlist(false)}
      />
    </div>
  );
}
