import { useQueryClient } from "@tanstack/react-query";
import {
  ArrowLeft,
  ChevronLeft,
  ChevronRight,
  ListMusic,
  Music,
} from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { InductiveEmptyState, InductivePageHeader } from "~/shared/ui/iui";
import { MediaViewer } from "~/shared/ui/media-viewer/MediaViewer";
import { resolveCantusErrorMessage } from "../api/errors";
import { cantusKeys } from "../api/keys";
import {
  useCantusSetlistDetail,
  useCantusSetlistSongPartLookups,
} from "../api/queries";
import {
  filterSingViewMedia,
  parseMazmurMeta,
  songPartLabel,
  sortSetlistItems,
} from "../model";

export function meta() {
  return [{ title: `${i18n.t("cantusSetlist.singMetaTitle")} · Domus` }];
}

export default function CantusSetlistSingPage() {
  const { t } = useTranslation();
  const { setlistId = "" } = useParams();
  const qc = useQueryClient();
  const { data: me, isLoading: meLoading } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const detailQuery = useCantusSetlistDetail(setlistId, hasParish);
  const setlist = detailQuery.data;

  const songPartLookupsQuery = useCantusSetlistSongPartLookups(hasParish);
  const songPartLookups = songPartLookupsQuery.data ?? [];

  const sortedItems = useMemo(
    () => sortSetlistItems(setlist?.items),
    [setlist?.items],
  );

  const [activeIndex, setActiveIndex] = useState(0);
  const [activeMediaIdx, setActiveMediaIdx] = useState(0);

  useEffect(() => {
    if (sortedItems.length > 0 && activeIndex >= sortedItems.length) {
      setActiveIndex(0);
    }
  }, [sortedItems.length, activeIndex]);

  const activeItem = sortedItems[activeIndex];
  const scoreMedia = useMemo(
    () => filterSingViewMedia(activeItem?.media),
    [activeItem?.media],
  );
  const activeMedia = scoreMedia[activeMediaIdx] ?? scoreMedia[0];
  const mazmurMeta = useMemo(
    () => parseMazmurMeta(activeItem?.meta ?? null),
    [activeItem?.meta],
  );

  function selectSong(idx: number) {
    setActiveIndex(idx);
    setActiveMediaIdx(0);
  }

  function handleRetryMedia() {
    void qc.invalidateQueries({
      queryKey: cantusKeys.setlistDetail(setlistId),
    });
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
        className="mx-auto max-w-6xl space-y-4 px-4 py-8 sm:px-6"
      >
        <div className="h-8 w-56 animate-pulse rounded bg-surface-2 motion-reduce:animate-none" />
        <div className="h-80 animate-pulse rounded-xl border border-line bg-surface motion-reduce:animate-none" />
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

  const hasMazmurContent = Boolean(
    mazmurMeta.refAlkitab ||
      mazmurMeta.ulangan ||
      mazmurMeta.bait ||
      mazmurMeta.bpi,
  );
  const hasLyricsContent = Boolean(
    activeItem?.lirik?.trim() || hasMazmurContent,
  );

  return (
    <div className="mx-auto flex w-full max-w-6xl flex-col gap-6 px-4 py-6 sm:px-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("cantusSetlist.breadcrumbHome"), to: "/" },
          { label: t("cantusSetlist.breadcrumbCantus"), to: "/cantus" },
          { label: t("cantusSetlist.tabSetlist"), to: "/cantus/setlists" },
          {
            label: setlist.title ?? "...",
            to: `/cantus/setlists/${setlistId}`,
          },
          { label: t("cantusSetlist.singMetaTitle") },
        ]}
        title={setlist.title ?? t("cantusSetlist.singMetaTitle")}
        subtitle={setlist.description ?? ""}
        action={
          <Link
            to={`/cantus/setlists/${setlistId}`}
            className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
          >
            <ArrowLeft aria-hidden className="size-4" />
            {t("cantusSetlist.backToDetail")}
          </Link>
        }
      />

      {sortedItems.length === 0 || !activeItem ? (
        <InductiveEmptyState
          icon={Music}
          title={t("cantusSetlist.singEmptyTitle")}
          description={t("cantusSetlist.singEmptyDescription")}
          action={
            <Link
              to={`/cantus/setlists/${setlistId}`}
              className={buttonClass("outline")}
            >
              {t("cantusSetlist.backToDetail")}
            </Link>
          }
        />
      ) : (
        <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
          <aside className="lg:col-span-4">
            <Card className="p-3 sm:p-4">
              <h2 className="mb-3 text-sm font-semibold text-fg">
                {t("cantusSetlist.singLineupTitle")}
              </h2>
              <ol className="space-y-1.5">
                {sortedItems.map((item, idx) => {
                  const selected = idx === activeIndex;
                  return (
                    <li key={item.id ?? `${item.bagian}-${idx}`}>
                      <button
                        type="button"
                        onClick={() => selectSong(idx)}
                        aria-current={selected ? "true" : undefined}
                        className={`flex min-h-11 w-full flex-col gap-1 rounded-lg border p-3 text-left transition-colors ${
                          selected
                            ? "border-primary bg-primary/5"
                            : "border-line bg-canvas hover:bg-surface-2"
                        }`}
                      >
                        <div className="flex flex-wrap items-center gap-1.5">
                          <span className="text-xs font-semibold tabular-nums text-muted">
                            {idx + 1}.
                          </span>
                          <Badge tone={selected ? "success" : "neutral"}>
                            {songPartLabel(item.bagian, songPartLookups)}
                          </Badge>
                          {item.nadaDasar && (
                            <Badge tone="warning">{item.nadaDasar}</Badge>
                          )}
                        </div>
                        <p className="text-sm font-semibold text-fg">
                          {item.judul}
                        </p>
                        {item.note && (
                          <p className="text-xs text-muted">{item.note}</p>
                        )}
                      </button>
                    </li>
                  );
                })}
              </ol>
            </Card>
          </aside>

          <section className="space-y-5 lg:col-span-8">
            <Card className="p-4 sm:p-5">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0 flex-1 space-y-1.5">
                  <div className="flex flex-wrap items-center gap-2">
                    <Badge tone="success">
                      {songPartLabel(activeItem.bagian, songPartLookups)}
                    </Badge>
                    {(activeItem.sumber || activeItem.nomor) && (
                      <Badge tone="neutral">
                        {[activeItem.sumber, activeItem.nomor]
                          .filter(Boolean)
                          .join(" ")}
                      </Badge>
                    )}
                    {activeItem.nadaDasar && (
                      <Badge tone="warning">{activeItem.nadaDasar}</Badge>
                    )}
                    <span className="text-xs text-muted">
                      {t("cantusSetlist.singCounter", {
                        current: activeIndex + 1,
                        total: sortedItems.length,
                      })}
                    </span>
                  </div>
                  <h2 className="text-lg font-bold text-fg">
                    {activeItem.judul}
                  </h2>
                  {activeItem.note && (
                    <p className="text-sm text-muted">{activeItem.note}</p>
                  )}
                </div>

                <div className="flex shrink-0 items-center gap-2">
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => selectSong(activeIndex - 1)}
                    disabled={activeIndex === 0}
                    className="h-11"
                  >
                    <ChevronLeft aria-hidden className="size-4" />
                    {t("cantusSetlist.singPrevCta")}
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => selectSong(activeIndex + 1)}
                    disabled={activeIndex >= sortedItems.length - 1}
                    className="h-11"
                  >
                    {t("cantusSetlist.singNextCta")}
                    <ChevronRight aria-hidden className="size-4" />
                  </Button>
                </div>
              </div>
            </Card>

            <Card className="space-y-4 p-4 sm:p-5">
              <h3 className="text-sm font-semibold text-fg">
                {t("cantusSetlist.singLyricsTitle")}
              </h3>
              {!hasLyricsContent ? (
                <p className="text-sm text-muted">
                  {t("cantusSetlist.singNoLyrics")}
                </p>
              ) : (
                <div className="space-y-4 text-sm text-fg">
                  {mazmurMeta.refAlkitab && (
                    <p className="text-xs font-medium text-muted">
                      {t("cantusSetlist.singBibleRefLabel")}:{" "}
                      {mazmurMeta.refAlkitab}
                    </p>
                  )}
                  {mazmurMeta.ulangan && (
                    <div className="rounded-lg border border-primary/20 bg-primary/5 p-3">
                      <p className="mb-1 text-xs font-semibold text-primary">
                        {t("cantusSetlist.singRefrainLabel")}
                      </p>
                      <p className="whitespace-pre-line font-medium">
                        {mazmurMeta.ulangan}
                      </p>
                    </div>
                  )}
                  {mazmurMeta.bait && (
                    <div>
                      <p className="mb-1 text-xs font-semibold text-muted">
                        {t("cantusSetlist.singVersesLabel")}
                      </p>
                      <p className="whitespace-pre-line leading-relaxed">
                        {mazmurMeta.bait}
                      </p>
                    </div>
                  )}
                  {mazmurMeta.bpi && (
                    <div className="rounded-lg border border-line bg-surface-2/40 p-3">
                      <p className="mb-1 text-xs font-semibold text-muted">
                        {t("cantusSetlist.singBpiLabel")}
                      </p>
                      <p className="whitespace-pre-line">{mazmurMeta.bpi}</p>
                    </div>
                  )}
                  {activeItem.lirik?.trim() && (
                    <p className="whitespace-pre-line leading-relaxed">
                      {activeItem.lirik}
                    </p>
                  )}
                </div>
              )}
            </Card>

            <Card className="space-y-3 p-4 sm:p-5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <h3 className="text-sm font-semibold text-fg">
                  {t("cantusSetlist.singScoreTitle")}
                </h3>
                {scoreMedia.length > 1 && (
                  <div className="flex flex-wrap items-center gap-1.5">
                    {scoreMedia.map((m, idx) => (
                      <button
                        key={`${m.s3Key || m.viewUrl || idx}`}
                        type="button"
                        onClick={() => setActiveMediaIdx(idx)}
                        className={`min-h-10 rounded-full px-3 text-xs font-semibold transition-colors ${
                          idx === activeMediaIdx
                            ? "bg-primary text-on-primary"
                            : "border border-line bg-surface text-muted hover:text-fg"
                        }`}
                      >
                        {m.title || `${m.type?.toUpperCase()} ${idx + 1}`}
                      </button>
                    ))}
                  </div>
                )}
              </div>

              {activeMedia &&
              (activeMedia.viewUrl || activeMedia.downloadUrl) ? (
                <MediaViewer
                  key={`${activeItem.id ?? activeIndex}:${activeMediaIdx}`}
                  src={activeMedia.viewUrl || activeMedia.downloadUrl || ""}
                  downloadSrc={activeMedia.downloadUrl || activeMedia.viewUrl}
                  mimeType={
                    activeMedia.type === "pdf" ? "application/pdf" : "image/png"
                  }
                  title={activeMedia.title || activeItem.judul}
                  onRetry={handleRetryMedia}
                />
              ) : (
                <p className="text-sm text-muted">
                  {t("cantusSetlist.singNoScore")}
                </p>
              )}
            </Card>
          </section>
        </div>
      )}
    </div>
  );
}
