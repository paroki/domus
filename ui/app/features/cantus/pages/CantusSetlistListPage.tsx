import { ChevronRight, ListMusic, Plus, Search } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useSearchParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import {
  InductiveEmptyState,
  InductiveFilterBar,
  InductivePageHeader,
} from "~/shared/ui/iui";
import { useDebouncedValue } from "~/shared/util/use-debounced-value";
import { resolveCantusErrorMessage } from "../api/errors";
import { useCantusSetlistOrgs, useCantusSetlistSearch } from "../api/queries";
import { CantusSubNav } from "../components/CantusSubNav";
import { canCreateParishSetlist, type SetlistScopeFilter } from "../model";

export function meta() {
  return [{ title: `${i18n.t("cantusSetlist.title")} · Domus` }];
}

const SCOPE_CHIPS: ReadonlyArray<{
  value: SetlistScopeFilter;
  labelKey:
    | "cantusSetlist.filterAll"
    | "cantusSetlist.filterParoki"
    | "cantusSetlist.filterMyOrgs";
}> = [
  { value: "all", labelKey: "cantusSetlist.filterAll" },
  { value: "paroki", labelKey: "cantusSetlist.filterParoki" },
  { value: "my_orgs", labelKey: "cantusSetlist.filterMyOrgs" },
];

export default function CantusSetlistListPage() {
  const { t } = useTranslation();
  const { data: me, isLoading: meLoading } = useMe();
  const hasParish = Boolean(me?.activeParokiId);
  const [searchParams, setSearchParams] = useSearchParams();

  const rawScope = searchParams.get("scope");
  const scope: SetlistScopeFilter =
    rawScope === "paroki" || rawScope === "my_orgs" ? rawScope : "all";

  const [qInput, setQInput] = useState(searchParams.get("q") ?? "");
  const debouncedQ = useDebouncedValue(qInput.trim(), 250);

  const orgsQuery = useCantusSetlistOrgs(hasParish);
  const adminOrgs = (orgsQuery.data ?? []).filter((o) => o.myRole === "admin");
  const canCreate = canCreateParishSetlist(me?.roles) || adminOrgs.length > 0;

  const searchQuery = useCantusSetlistSearch(
    {
      q: debouncedQ || undefined,
      filter:
        scope === "paroki"
          ? { parokiWideOnly: true }
          : scope === "my_orgs"
            ? { myOrgsOnly: true }
            : undefined,
      limit: 20,
    },
    hasParish,
  );

  const rows = searchQuery.data?.pages.flatMap((p) => p.data ?? []) ?? [];

  function updateParam(key: string, value: string) {
    const next = new URLSearchParams(searchParams);
    if (value && value !== "all") next.set(key, value);
    else next.delete(key);
    setSearchParams(next, { replace: true });
  }

  function resetFilters() {
    setQInput("");
    setSearchParams(new URLSearchParams(), { replace: true });
  }

  return (
    <div className="mx-auto flex w-full max-w-6xl flex-col gap-6 px-4 py-8 sm:px-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("cantusSetlist.breadcrumbHome"), to: "/" },
          { label: t("cantusSetlist.breadcrumbCantus"), to: "/cantus" },
          { label: t("cantusSetlist.tabSetlist") },
        ]}
        title={t("cantusSetlist.title")}
        subtitle={t("cantusSetlist.subtitle")}
        action={
          hasParish && canCreate ? (
            <Link
              to="/cantus/setlists/new"
              className="w-full no-underline sm:w-auto"
            >
              <Button className="h-11 w-full sm:w-auto">
                <Plus aria-hidden className="size-4" />
                {t("cantusSetlist.createCta")}
              </Button>
            </Link>
          ) : undefined
        }
      />

      <CantusSubNav active="setlist" />

      {!meLoading && !hasParish ? (
        <InductiveEmptyState
          icon={ListMusic}
          title={t("cantusSetlist.noParishTitle")}
          description={t("cantusSetlist.noParishDescription")}
        />
      ) : (
        <>
          <InductiveFilterBar>
            <div className="flex flex-col gap-3">
              <div className="relative w-full">
                <Search
                  aria-hidden
                  className="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-muted"
                />
                <input
                  type="search"
                  value={qInput}
                  onChange={(e) => {
                    setQInput(e.target.value);
                    updateParam("q", e.target.value.trim());
                  }}
                  placeholder={t("cantusSetlist.searchPlaceholder")}
                  aria-label={t("cantusSetlist.searchPlaceholder")}
                  className="h-11 w-full rounded-lg border border-line bg-canvas pr-3.5 pl-10 text-base text-fg placeholder:text-muted sm:text-sm"
                />
              </div>

              <div className="flex flex-wrap items-center gap-2">
                {SCOPE_CHIPS.map((chip) => {
                  const selected = scope === chip.value;
                  return (
                    <button
                      key={chip.value}
                      type="button"
                      onClick={() => updateParam("scope", chip.value)}
                      className={`min-h-11 rounded-full px-4 text-xs font-semibold transition-colors ${
                        selected
                          ? "bg-primary text-on-primary"
                          : "border border-line bg-surface text-muted hover:text-fg"
                      }`}
                    >
                      {t(chip.labelKey)}
                    </button>
                  );
                })}
              </div>
            </div>
          </InductiveFilterBar>

          {searchQuery.isLoading ? (
            <div
              role="status"
              aria-label={t("cantusSetlist.loadingList")}
              className="space-y-3"
            >
              {[0, 1, 2].map((i) => (
                <div
                  key={i}
                  className="h-24 animate-pulse rounded-xl border border-line bg-surface motion-reduce:animate-none"
                />
              ))}
            </div>
          ) : searchQuery.isError ? (
            <Card className="border-danger/30 bg-danger-bg p-4 text-sm text-danger-fg">
              {resolveCantusErrorMessage(searchQuery.error)}
            </Card>
          ) : rows.length === 0 ? (
            <InductiveEmptyState
              icon={ListMusic}
              title={
                debouncedQ || scope !== "all"
                  ? t("cantusSetlist.emptyFilteredTitle")
                  : t("cantusSetlist.emptyTitle")
              }
              description={
                debouncedQ || scope !== "all"
                  ? t("cantusSetlist.emptyFilteredDescription")
                  : t("cantusSetlist.emptyDescription")
              }
              action={
                debouncedQ || scope !== "all" ? (
                  <Button
                    type="button"
                    variant="outline"
                    onClick={resetFilters}
                  >
                    {t("cantusSetlist.resetFilterCta")}
                  </Button>
                ) : canCreate ? (
                  <Link to="/cantus/setlists/new" className="no-underline">
                    <Button className="h-11">
                      <Plus aria-hidden className="size-4" />
                      {t("cantusSetlist.createCta")}
                    </Button>
                  </Link>
                ) : undefined
              }
            />
          ) : (
            <div className="space-y-3">
              {rows.map((sl) => (
                <Link
                  key={sl.id}
                  to={`/cantus/setlists/${sl.id}`}
                  className="block no-underline"
                >
                  <Card className="flex items-center justify-between gap-4 p-4 transition-colors hover:border-primary/40 sm:p-5">
                    <div className="min-w-0 flex-1 space-y-1.5">
                      <div className="flex flex-wrap items-center gap-2">
                        <Badge tone={sl.orgId ? "warning" : "neutral"}>
                          {sl.orgName || t("cantusSetlist.parishOwnerBadge")}
                        </Badge>
                        <Badge tone="success">
                          <span className="tabular-nums">
                            {sl.itemCount ?? 0}
                          </span>{" "}
                          {t("cantusSetlist.songUnit")}
                        </Badge>
                      </div>
                      <h2 className="truncate text-base font-semibold text-fg">
                        {sl.title}
                      </h2>
                      {sl.description && (
                        <p className="line-clamp-2 text-sm text-muted">
                          {sl.description}
                        </p>
                      )}
                    </div>
                    <ChevronRight
                      aria-hidden
                      className="size-5 shrink-0 text-muted"
                    />
                  </Card>
                </Link>
              ))}

              {searchQuery.hasNextPage && (
                <div className="flex justify-center pt-2">
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => searchQuery.fetchNextPage()}
                    disabled={searchQuery.isFetchingNextPage}
                    className="h-11"
                  >
                    {searchQuery.isFetchingNextPage
                      ? t("cantusSetlist.loadingMore")
                      : t("cantusSetlist.loadMore")}
                  </Button>
                </div>
              )}
            </div>
          )}
        </>
      )}
    </div>
  );
}
