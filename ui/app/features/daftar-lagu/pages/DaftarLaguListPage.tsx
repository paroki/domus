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
import { resolveDaftarLaguError } from "../api/errors";
import { useDaftarLaguOrgs, useDaftarLaguSearch } from "../api/queries";
import {
  canCreateParishDaftarLagu,
  type DaftarLaguScopeFilter,
} from "../model";

export function meta() {
  return [{ title: `${i18n.t("daftarLagu.title")} · Domus` }];
}

const SCOPE_CHIPS: ReadonlyArray<{
  value: DaftarLaguScopeFilter;
  labelKey:
    | "daftarLagu.filterAll"
    | "daftarLagu.filterParoki"
    | "daftarLagu.filterMyOrgs";
}> = [
  { value: "all", labelKey: "daftarLagu.filterAll" },
  { value: "paroki", labelKey: "daftarLagu.filterParoki" },
  { value: "my_orgs", labelKey: "daftarLagu.filterMyOrgs" },
];

export default function DaftarLaguListPage() {
  const { t } = useTranslation();
  const { data: me, isLoading: meLoading } = useMe();
  const hasParish = Boolean(me?.activeParokiId);
  const [searchParams, setSearchParams] = useSearchParams();

  const rawScope = searchParams.get("scope");
  const scope: DaftarLaguScopeFilter =
    rawScope === "paroki" || rawScope === "my_orgs" ? rawScope : "all";

  const [qInput, setQInput] = useState(searchParams.get("q") ?? "");
  const debouncedQ = useDebouncedValue(qInput.trim(), 250);

  const orgsQuery = useDaftarLaguOrgs(hasParish);
  const adminOrgs = (orgsQuery.data ?? []).filter((o) => o.myRole === "admin");
  const canCreate =
    canCreateParishDaftarLagu(me?.roles) || adminOrgs.length > 0;

  const searchQuery = useDaftarLaguSearch(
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

  if (!meLoading && !hasParish) {
    return (
      <div className="mx-auto max-w-4xl px-4 py-8 sm:px-6">
        <InductiveEmptyState
          icon={ListMusic}
          title={t("daftarLagu.noParishTitle")}
          description={t("daftarLagu.noParishDescription")}
        />
      </div>
    );
  }

  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-6 px-4 py-8 sm:px-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("daftarLagu.breadcrumbHome"), to: "/" },
          { label: t("daftarLagu.title") },
        ]}
        title={t("daftarLagu.title")}
        subtitle={t("daftarLagu.subtitle")}
        action={
          canCreate ? (
            <Link
              to="/daftar-lagu/new"
              className="w-full no-underline sm:w-auto"
            >
              <Button className="h-11 w-full sm:w-auto">
                <Plus aria-hidden className="size-4" />
                {t("daftarLagu.createCta")}
              </Button>
            </Link>
          ) : undefined
        }
      />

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
              placeholder={t("daftarLagu.searchPlaceholder")}
              aria-label={t("daftarLagu.searchPlaceholder")}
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
          aria-label={t("daftarLagu.loadingList")}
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
          {resolveDaftarLaguError(searchQuery.error)}
        </Card>
      ) : rows.length === 0 ? (
        <InductiveEmptyState
          icon={ListMusic}
          title={
            debouncedQ || scope !== "all"
              ? t("daftarLagu.emptyFilteredTitle")
              : t("daftarLagu.emptyTitle")
          }
          description={
            debouncedQ || scope !== "all"
              ? t("daftarLagu.emptyFilteredDescription")
              : t("daftarLagu.emptyDescription")
          }
          action={
            debouncedQ || scope !== "all" ? (
              <Button type="button" variant="outline" onClick={resetFilters}>
                {t("daftarLagu.resetFilterCta")}
              </Button>
            ) : canCreate ? (
              <Link to="/daftar-lagu/new" className="no-underline">
                <Button className="h-11">
                  <Plus aria-hidden className="size-4" />
                  {t("daftarLagu.createCta")}
                </Button>
              </Link>
            ) : undefined
          }
        />
      ) : (
        <div className="space-y-3">
          {rows.map((dl) => (
            <Link
              key={dl.id}
              to={`/daftar-lagu/${dl.id}`}
              className="block no-underline"
            >
              <Card className="flex items-center justify-between gap-4 p-4 transition-colors hover:border-primary/40 sm:p-5">
                <div className="min-w-0 flex-1 space-y-1.5">
                  <div className="flex flex-wrap items-center gap-2">
                    <Badge tone={dl.orgId ? "warning" : "neutral"}>
                      {dl.orgName || t("daftarLagu.parishOwnerBadge")}
                    </Badge>
                    <Badge tone="success">
                      <span className="tabular-nums">{dl.itemCount ?? 0}</span>{" "}
                      {t("daftarLagu.songUnit")}
                    </Badge>
                  </div>
                  <h2 className="truncate text-base font-semibold text-fg">
                    {dl.title}
                  </h2>
                  {dl.description && (
                    <p className="line-clamp-2 text-sm text-muted">
                      {dl.description}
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
                  ? t("daftarLagu.loadingMore")
                  : t("daftarLagu.loadMore")}
              </Button>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
