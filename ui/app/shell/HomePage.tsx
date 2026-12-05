import {
  CalendarDays,
  Church,
  ClipboardCheck,
  Info,
  LayoutGrid,
  Loader2,
  RotateCcw,
} from "lucide-react";
import { type KeyboardEvent, useId, useRef } from "react";
import { useTranslation } from "react-i18next";
import { Link, useSearchParams } from "react-router";

import { apps } from "~/apps";
import { useMe, useSessionParoki, useSwitchParoki } from "~/shared/api/session";
import type { AppDef } from "~/shared/app-def";
import i18n from "~/shared/i18n";
import { Button } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { plateBg } from "~/shared/ui/plate";

import type { Route } from "./+types/HomePage";
import { HomeDutyFeeds, useMyLiturgiDuties } from "./HomeDutyFeeds";
import { HomeEventFeeds } from "./HomeEventFeeds";

type HomeTab = "feeds" | "duties" | "menu";

const ADMIN_APP_IDS = new Set(["umat", "user", "tenant", "settings"]);
const GLOBAL_APP_IDS = new Set(["ref", "user", "tenant", "settings", "klerus"]);

export function meta({}: Route.MetaArgs) {
  return [
    { title: "Domus" },
    { name: "description", content: i18n.t("home.subtitle") },
  ];
}

function AppGrid({
  items,
  label,
  needsParish,
}: {
  items: AppDef[];
  label: string;
  needsParish: boolean;
}) {
  const { t } = useTranslation();
  const gatedHintId = useId();

  return (
    <section aria-label={label} className="flex flex-col gap-3">
      <h2 className="text-xs font-semibold uppercase tracking-wider text-muted">
        {label}
      </h2>
      {needsParish ? (
        <p id={gatedHintId} className="sr-only">
          {t("home.needsParishAppHint")}
        </p>
      ) : null}
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {items.map((app) => {
          const Icon = app.icon;
          const gated = needsParish && !GLOBAL_APP_IDS.has(app.id);
          const content = (
            <>
              <span
                className={`flex size-12 shrink-0 items-center justify-center rounded-[14px] text-white ${plateBg[app.plate]}`}
              >
                <Icon aria-hidden className="size-6" strokeWidth={1.75} />
              </span>
              <span className="min-w-0 flex-1">
                <span className="flex items-center justify-between gap-2">
                  <span className="block text-sm font-semibold text-fg">
                    {t(`apps.${app.id}.name`)}
                  </span>
                  {gated ? (
                    <span className="shrink-0 rounded-full border border-line bg-canvas px-2 py-0.5 text-xs font-medium text-muted">
                      {t("home.needsParishBadge")}
                    </span>
                  ) : null}
                </span>
                <span className="mt-0.5 line-clamp-2 block text-xs leading-relaxed text-muted">
                  {t(`apps.${app.id}.description`)}
                </span>
              </span>
            </>
          );

          if (gated) {
            return (
              <div
                key={app.id}
                aria-disabled="true"
                aria-describedby={gatedHintId}
                className="flex min-h-11 cursor-not-allowed items-start gap-3.5 rounded-xl border border-line bg-surface p-4 text-fg opacity-60"
              >
                {content}
              </div>
            );
          }

          return (
            <Link
              key={app.id}
              to={app.path}
              className="flex min-h-11 items-start gap-3.5 rounded-xl border border-line bg-surface p-4 text-fg no-underline transition-colors hover:border-primary/40 hover:bg-fg/4 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
            >
              {content}
            </Link>
          );
        })}
      </div>
    </section>
  );
}

export default function HomePage() {
  const { t } = useTranslation();
  const [searchParams, setSearchParams] = useSearchParams();
  const rawTab = searchParams.get("tab");
  const activeTab: HomeTab =
    rawTab === "duties" ? "duties" : rawTab === "menu" ? "menu" : "feeds";
  const tabRefs = useRef<Record<HomeTab, HTMLButtonElement | null>>({
    feeds: null,
    duties: null,
    menu: null,
  });

  const selectTab = (tab: HomeTab) => {
    const next = new URLSearchParams(searchParams);
    if (tab === "feeds") {
      next.delete("tab");
    } else {
      next.set("tab", tab);
    }
    setSearchParams(next, { replace: true });
  };

  const handleTabKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    const order: HomeTab[] = ["feeds", "duties", "menu"];
    const idx = order.indexOf(activeTab);
    let nextTab: HomeTab | null = null;
    if (e.key === "ArrowRight" || e.key === "ArrowDown") {
      nextTab = order[(idx + 1) % order.length];
    } else if (e.key === "ArrowLeft" || e.key === "ArrowUp") {
      nextTab = order[(idx - 1 + order.length) % order.length];
    } else if (e.key === "Home") {
      nextTab = order[0];
    } else if (e.key === "End") {
      nextTab = order[order.length - 1];
    }
    if (nextTab) {
      e.preventDefault();
      selectTab(nextTab);
      tabRefs.current[nextTab]?.focus();
    }
  };

  const {
    data: me,
    isLoading: meLoading,
    isError: meError,
    refetch: refetchMe,
  } = useMe();
  const switchParoki = useSwitchParoki();
  const isSuperAdmin = Boolean(me?.roles?.includes("user:super-admin"));
  const parokiQuery = useSessionParoki(
    {
      filter: isSuperAdmin
        ? { active: true }
        : { active: true, memberOnly: true },
    },
    Boolean(me),
  );
  const parokiList =
    parokiQuery.data?.pages.flatMap((page) => page.data ?? []) ?? [];

  const userRoles = me?.roles ?? [];
  const visible = apps.filter(
    (app) => !app.roles?.length || app.roles.some((r) => userRoles.includes(r)),
  );
  const parishApps = visible.filter(
    (app) => !ADMIN_APP_IDS.has(app.id) && app.id !== "agent",
  );
  const adminApps = visible.filter((app) => ADMIN_APP_IDS.has(app.id));
  const needsParish = Boolean(me && !me.activeParokiId);
  const { pendingCount: pendingDutiesCount } = useMyLiturgiDuties({
    meId: me?.id,
    activeParokiId: me?.activeParokiId,
    enabled: Boolean(me?.activeParokiId) && !needsParish,
  });

  return (
    <div className="mx-auto flex w-full max-w-4xl flex-1 flex-col gap-8 px-4 pt-8 pb-12 sm:px-6 sm:pt-12">
      <h1 className="sr-only">{t("app.name")}</h1>
      {meError || parokiQuery.isError ? (
        <div
          role="alert"
          className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
        >
          <span>{t("home.loadError")}</span>
          <Button
            variant="outline"
            onClick={() => {
              if (meError) void refetchMe();
              if (parokiQuery.isError) void parokiQuery.refetch();
            }}
            className="border-danger/30 bg-danger/10 text-danger-fg hover:bg-danger/20"
          >
            <RotateCcw aria-hidden className="size-3.5" />
            {t("home.retry")}
          </Button>
        </div>
      ) : null}

      {needsParish ? (
        <Card className="flex flex-col gap-3 border-primary/25 bg-surface p-4">
          <div className="flex items-start gap-3">
            <Info aria-hidden className="mt-0.5 size-5 shrink-0 text-primary" />
            <div className="min-w-0">
              <p className="text-sm font-semibold text-fg">
                {t("home.noParishTitle")}
              </p>
              <p className="mt-0.5 text-sm text-muted">
                {t("home.noParishHint")}
              </p>
            </div>
          </div>
          {parokiQuery.isLoading ? (
            <div className="flex items-center gap-2 text-xs text-muted">
              <Loader2
                aria-hidden
                className="size-4 animate-spin text-primary motion-reduce:animate-none"
              />
              <span>{t("header.loadingParish")}</span>
            </div>
          ) : parokiList.length === 0 ? (
            <p className="text-xs text-muted">
              {t("home.noParishesAvailable")}
            </p>
          ) : (
            <div className="flex flex-col gap-2">
              <div className="flex flex-wrap gap-2">
                {parokiList.slice(0, 4).map((p) => (
                  <button
                    key={p.id}
                    type="button"
                    disabled={switchParoki.isPending}
                    onClick={() => {
                      if (p.id) switchParoki.mutate({ activeParokiId: p.id });
                    }}
                    className="inline-flex min-h-11 items-center gap-2 rounded-xl border border-line bg-canvas px-3 py-2 text-sm font-medium text-fg transition-colors hover:border-primary/40 hover:bg-fg/6 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary disabled:opacity-50"
                  >
                    <Church
                      aria-hidden
                      className="size-4 shrink-0 text-primary"
                    />
                    <span>{p.nama}</span>
                  </button>
                ))}
              </div>
              {parokiList.length > 4 ? (
                <p className="text-xs text-muted">
                  {t("home.moreParishesHint")}
                </p>
              ) : null}
            </div>
          )}
        </Card>
      ) : null}

      {meLoading ? (
        <div
          role="status"
          aria-busy="true"
          aria-label={t("home.loading")}
          className="flex flex-col gap-6"
        >
          {activeTab === "feeds" || activeTab === "duties" ? (
            [1, 2, 3].map((n) => (
              <div
                key={n}
                className="h-32 animate-pulse rounded-xl border border-line bg-surface motion-reduce:animate-none"
              />
            ))
          ) : (
            <>
              <div className="flex flex-col gap-3">
                <div className="h-4 w-40 animate-pulse rounded bg-surface motion-reduce:animate-none" />
                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
                  {[1, 2, 3, 4].map((n) => (
                    <div
                      key={n}
                      className="h-20 animate-pulse rounded-xl border border-line bg-surface motion-reduce:animate-none"
                    />
                  ))}
                </div>
              </div>
              <div className="flex flex-col gap-3">
                <div className="h-4 w-44 animate-pulse rounded bg-surface motion-reduce:animate-none" />
                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
                  {[1, 2, 3].map((n) => (
                    <div
                      key={n}
                      className="h-20 animate-pulse rounded-xl border border-line bg-surface motion-reduce:animate-none"
                    />
                  ))}
                </div>
              </div>
            </>
          )}
        </div>
      ) : (
        <div className="flex flex-col gap-6">
          <div
            role="tablist"
            aria-label={t("home.tabsLabel")}
            onKeyDown={handleTabKeyDown}
            className="flex gap-1 overflow-x-auto overflow-y-hidden border-b border-line"
          >
            {(
              [
                {
                  id: "feeds" as const,
                  label: t("home.tabs.feeds"),
                  icon: CalendarDays,
                  badge: 0,
                },
                {
                  id: "duties" as const,
                  label: t("home.tabs.duties"),
                  icon: ClipboardCheck,
                  badge: pendingDutiesCount,
                },
                {
                  id: "menu" as const,
                  label: t("home.tabs.menu"),
                  icon: LayoutGrid,
                  badge: 0,
                },
              ] as const
            ).map((tab) => {
              const Icon = tab.icon;
              const selected = activeTab === tab.id;
              return (
                <button
                  key={tab.id}
                  ref={(el) => {
                    tabRefs.current[tab.id] = el;
                  }}
                  type="button"
                  role="tab"
                  id={`home-tab-${tab.id}`}
                  aria-selected={selected}
                  aria-controls={`home-tabpanel-${tab.id}`}
                  tabIndex={selected ? 0 : -1}
                  onClick={() => selectTab(tab.id)}
                  className={`-mb-px inline-flex min-h-11 shrink-0 items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-semibold transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary ${
                    selected
                      ? "border-primary text-primary"
                      : "border-transparent text-muted hover:border-line hover:text-fg"
                  }`}
                >
                  <Icon aria-hidden className="size-4" />
                  <span>{tab.label}</span>
                  {tab.badge > 0 ? (
                    <span className="inline-flex min-w-5 items-center justify-center rounded-full bg-primary px-1.5 py-0.5 text-xs font-semibold leading-none tabular-nums text-on-primary">
                      {tab.badge}
                    </span>
                  ) : null}
                </button>
              );
            })}
          </div>

          {activeTab === "feeds" ? (
            <div
              role="tabpanel"
              id="home-tabpanel-feeds"
              aria-labelledby="home-tab-feeds"
            >
              <HomeEventFeeds
                activeParokiId={me?.activeParokiId}
                needsParish={needsParish}
              />
            </div>
          ) : activeTab === "duties" ? (
            <div
              role="tabpanel"
              id="home-tabpanel-duties"
              aria-labelledby="home-tab-duties"
            >
              <HomeDutyFeeds
                meId={me?.id}
                activeParokiId={me?.activeParokiId}
                needsParish={needsParish}
              />
            </div>
          ) : (
            <div
              role="tabpanel"
              id="home-tabpanel-menu"
              aria-labelledby="home-tab-menu"
            >
              <nav
                aria-label={t("home.menuLabel")}
                className="flex flex-col gap-8"
              >
                <AppGrid
                  items={parishApps}
                  label={t("home.groupParish")}
                  needsParish={needsParish}
                />
                {adminApps.length > 0 ? (
                  <AppGrid
                    items={adminApps}
                    label={t("home.groupAdmin")}
                    needsParish={needsParish}
                  />
                ) : null}
              </nav>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
