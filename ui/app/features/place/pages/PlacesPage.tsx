import {
  ExternalLink,
  Loader2,
  MapPin,
  Plus,
  RotateCcw,
  Search,
} from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useSearchParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { InductiveEmptyState, InductivePageHeader } from "~/shared/ui/iui";
import { useDebouncedValue } from "~/shared/util/use-debounced-value";
import { resolvePlaceError } from "../api/errors";
import { usePlaceOrgs, usePlaces } from "../api/queries";
import {
  buildGoogleMapsSearchUrl,
  canCreateParishPlace,
  type PlaceScopeTab,
  placeVisibilityMeta,
} from "../model";
import type { Route } from "./+types/PlacesPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("place.title")} · Domus` }];
}

export default function PlacesPage() {
  const { t } = useTranslation();
  const { data: me } = useMe();
  const hasParish = Boolean(me?.activeParokiId);
  const [searchParams, setSearchParams] = useSearchParams();

  const rawScope = searchParams.get("scope");
  const scope: PlaceScopeTab =
    rawScope === "parish" || rawScope === "mine" ? rawScope : "all";
  const [searchInput, setSearchInput] = useState(
    () => searchParams.get("q") ?? "",
  );
  const debouncedQ = useDebouncedValue(searchInput.trim(), 250);

  const orgsQuery = usePlaceOrgs(hasParish);
  const adminOrgs = (orgsQuery.data ?? []).filter((o) => o.myRole === "admin");
  const canCreate = canCreateParishPlace(me?.roles) || adminOrgs.length > 0;

  const placesQuery = usePlaces(
    {
      q: debouncedQ || undefined,
      filter:
        scope === "parish"
          ? { parokiWideOnly: true }
          : scope === "mine"
            ? { myOrgsOnly: true }
            : undefined,
      limit: 20,
    },
    hasParish,
  );

  const places = placesQuery.data?.pages.flatMap((p) => p.data) ?? [];
  const hasFilter = Boolean(debouncedQ) || scope !== "all";

  function setScopeTab(next: PlaceScopeTab) {
    const nextParams = new URLSearchParams(searchParams);
    if (next === "all") {
      nextParams.delete("scope");
    } else {
      nextParams.set("scope", next);
    }
    setSearchParams(nextParams, { replace: true });
  }

  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("place.breadcrumbHome"), to: "/" },
          { label: t("place.title") },
        ]}
        title={t("place.title")}
        subtitle={t("place.subtitle")}
        action={
          hasParish && canCreate ? (
            <Link to="/place/new" className={buttonClass()}>
              <Plus aria-hidden className="size-4" />
              {t("place.createPlace")}
            </Link>
          ) : undefined
        }
      />

      {!hasParish ? (
        <InductiveEmptyState
          icon={MapPin}
          title={t("place.noParishTitle")}
          description={t("place.noParishDescription")}
        />
      ) : (
        <>
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div
              role="tablist"
              aria-label={t("place.title")}
              className="inline-flex rounded-xl border border-line bg-surface p-1"
            >
              {(
                [
                  { id: "all", label: t("place.scopeAll") },
                  { id: "parish", label: t("place.scopeParish") },
                  { id: "mine", label: t("place.scopeMyOrgs") },
                ] as const
              ).map((tab) => {
                const active = scope === tab.id;
                return (
                  <button
                    key={tab.id}
                    type="button"
                    role="tab"
                    aria-selected={active}
                    onClick={() => setScopeTab(tab.id)}
                    className={`min-h-9 rounded-lg px-3.5 text-sm font-medium transition-colors ${
                      active
                        ? "bg-primary text-primary-fg"
                        : "text-muted hover:text-fg"
                    }`}
                  >
                    {tab.label}
                  </button>
                );
              })}
            </div>

            <div className="relative w-full sm:max-w-xs">
              <Search
                aria-hidden
                className="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-muted"
              />
              <input
                type="search"
                value={searchInput}
                onChange={(e) => {
                  const val = e.target.value;
                  setSearchInput(val);
                  const next = new URLSearchParams(searchParams);
                  if (val.trim()) {
                    next.set("q", val.trim());
                  } else {
                    next.delete("q");
                  }
                  setSearchParams(next, { replace: true });
                }}
                placeholder={t("place.searchPlaceholder")}
                className="h-11 w-full rounded-lg border border-line bg-canvas pr-3.5 pl-10 text-base text-fg placeholder:text-muted sm:text-sm"
              />
            </div>
          </div>

          {placesQuery.isLoading ? (
            <Card className="flex items-center justify-center gap-2 py-12 text-sm text-muted">
              <Loader2 aria-hidden className="size-4 animate-spin" />
              {t("place.loading")}
            </Card>
          ) : placesQuery.isError ? (
            <Card className="flex flex-col items-center gap-3 py-10 text-center">
              <p className="text-sm text-danger-fg">
                {resolvePlaceError(placesQuery.error)}
              </p>
              <Button
                type="button"
                variant="outline"
                onClick={() => placesQuery.refetch()}
              >
                <RotateCcw aria-hidden className="size-4" />
                {t("place.retry")}
              </Button>
            </Card>
          ) : places.length === 0 ? (
            <InductiveEmptyState
              icon={MapPin}
              title={t("place.emptyTitle")}
              description={
                hasFilter ? t("place.emptyFiltered") : t("place.emptyDefault")
              }
              action={
                canCreate ? (
                  <Link to="/place/new" className={buttonClass()}>
                    <Plus aria-hidden className="size-4" />
                    {t("place.createPlace")}
                  </Link>
                ) : undefined
              }
            />
          ) : (
            <div className="grid gap-4 sm:grid-cols-2">
              {places.map((place) => {
                const vis = placeVisibilityMeta(place.visibility);
                const hasCoords =
                  place.latitude != null && place.longitude != null;
                const mapsHref = hasCoords
                  ? buildGoogleMapsSearchUrl(
                      place.latitude as number,
                      place.longitude as number,
                    )
                  : place.mapUrl;

                return (
                  <Card
                    key={place.id}
                    className="flex flex-col justify-between gap-3 p-4 transition-colors hover:border-primary/40"
                  >
                    <div className="space-y-2">
                      <div className="flex flex-wrap items-center gap-1.5">
                        <Badge tone="neutral">
                          {place.orgName || t("place.parishBadge")}
                        </Badge>
                        <Badge tone={vis.tone}>{vis.label}</Badge>
                        <Badge tone="neutral">
                          {t("place.radiusUnit", {
                            meters: place.radiusMeters,
                          })}
                        </Badge>
                      </div>

                      <Link
                        to={`/place/${place.id}`}
                        className="block text-base font-semibold text-fg no-underline hover:text-primary"
                      >
                        {place.name}
                      </Link>

                      {place.address && (
                        <p className="line-clamp-2 text-sm text-muted">
                          {place.address}
                        </p>
                      )}
                    </div>

                    <div className="flex flex-wrap items-center justify-between gap-2 border-t border-line pt-3 text-xs text-muted">
                      <span>
                        {hasCoords
                          ? `${place.latitude?.toFixed(5)}, ${place.longitude?.toFixed(5)}`
                          : t("place.noCoordinates")}
                      </span>

                      <div className="flex items-center gap-3">
                        {mapsHref && (
                          <a
                            href={mapsHref}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="inline-flex items-center gap-1 font-medium text-accent hover:underline"
                          >
                            <ExternalLink aria-hidden className="size-3.5" />
                            {t("place.openGoogleMaps")}
                          </a>
                        )}
                        <Link
                          to={`/place/${place.id}`}
                          className="font-medium text-primary hover:underline"
                        >
                          {t("place.detailFallbackTitle")}
                        </Link>
                      </div>
                    </div>
                  </Card>
                );
              })}
            </div>
          )}

          {placesQuery.hasNextPage && (
            <div className="flex justify-center">
              <Button
                type="button"
                variant="outline"
                disabled={placesQuery.isFetchingNextPage}
                onClick={() => placesQuery.fetchNextPage()}
              >
                {placesQuery.isFetchingNextPage ? (
                  <>
                    <Loader2 aria-hidden className="size-4 animate-spin" />
                    {t("place.loadingMore")}
                  </>
                ) : (
                  t("place.loadMore")
                )}
              </Button>
            </div>
          )}
        </>
      )}
    </div>
  );
}
