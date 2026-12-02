import {
  Building2,
  Check,
  ChevronDown,
  Church,
  Home,
  Loader2,
  LogOut,
  Search,
  Shield,
  User,
} from "lucide-react";
import {
  type KeyboardEvent as ReactKeyboardEvent,
  useEffect,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { Link, useLocation, useNavigate } from "react-router";

import {
  useLogout,
  useMe,
  useSessionTenants,
  useSwitchTenant,
} from "~/shared/api/session";
import { ThemeToggle } from "./ThemeToggle";

function getInitials(name?: string): string {
  if (!name) return "";
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return "";
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return `${parts[0][0]}${parts[parts.length - 1][0]}`.toUpperCase();
}

function handleMenuKeyDown(e: ReactKeyboardEvent<HTMLDivElement>) {
  if (e.key !== "ArrowDown" && e.key !== "ArrowUp") return;
  const items = Array.from(
    e.currentTarget.querySelectorAll<HTMLElement>(
      '[role="menuitem"]:not(:disabled)',
    ),
  );
  if (items.length === 0) return;
  e.preventDefault();
  const idx = items.indexOf(document.activeElement as HTMLElement);
  const delta = e.key === "ArrowDown" ? 1 : -1;
  const nextIdx =
    idx === -1
      ? delta === 1
        ? 0
        : items.length - 1
      : (idx + delta + items.length) % items.length;
  items[nextIdx]?.focus();
}

export function Header() {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const { data: me } = useMe();
  const [avatarFailed, setAvatarFailed] = useState(false);
  const logout = useLogout();
  const switchTenant = useSwitchTenant();
  const canSwitchKeuskupan = Boolean(
    me?.roles?.includes("user:super-admin") ||
      me?.roles?.includes("tenant:keuskupan-admin"),
  );
  const tenantsQuery = useSessionTenants(
    {
      filter: { status: "active" },
    },
    Boolean(me),
  );
  const tenantList =
    tenantsQuery.data?.pages.flatMap((page) => page.data ?? []) ?? [];
  const activeParokiTenant = me?.activeParokiId
    ? tenantList.find(
        (item) =>
          item.scopeType === "paroki" && item.parokiId === me.activeParokiId,
      )
    : undefined;
  const activeKeuskupanTenant =
    !me?.activeParokiId && me?.activeKeuskupanId
      ? tenantList.find(
          (item) =>
            item.scopeType === "keuskupan" &&
            item.keuskupanId === me.activeKeuskupanId,
        )
      : undefined;
  const activeTenant = activeParokiTenant ?? activeKeuskupanTenant;

  const [parokiOpen, setParokiOpen] = useState(false);
  const [parokiSearch, setParokiSearch] = useState("");
  const [parokiError, setParokiError] = useState<string | null>(null);
  const parokiRef = useRef<HTMLDivElement>(null);
  const parokiBtnRef = useRef<HTMLButtonElement>(null);

  const normalizedParokiSearch = parokiSearch.trim().toLowerCase();
  const visibleTenants = tenantList.filter((item) => {
    if (item.scopeType === "keuskupan" && !canSwitchKeuskupan) {
      return false;
    }
    if (!normalizedParokiSearch) return true;
    return (
      item.nama?.toLowerCase().includes(normalizedParokiSearch) ||
      item.kode?.toLowerCase().includes(normalizedParokiSearch)
    );
  });
  const keuskupanTenants = visibleTenants.filter(
    (item) => item.scopeType === "keuskupan",
  );
  const parokiTenants = visibleTenants.filter(
    (item) => item.scopeType === "paroki",
  );

  const [open, setOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);
  const menuBtnRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!open && !parokiOpen) return;
    function onPointerDown(e: MouseEvent) {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
      if (parokiRef.current && !parokiRef.current.contains(e.target as Node)) {
        setParokiOpen(false);
      }
    }
    function onKeyDown(e: KeyboardEvent) {
      if (e.key === "Escape") {
        const wasOpen = open;
        const wasParokiOpen = parokiOpen;
        setOpen(false);
        setParokiOpen(false);
        if (wasOpen) menuBtnRef.current?.focus();
        if (wasParokiOpen) parokiBtnRef.current?.focus();
      }
    }
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [open, parokiOpen]);

  async function handleSelectTenant(item: (typeof tenantList)[number]) {
    setParokiError(null);
    try {
      if (item.scopeType === "keuskupan" && item.keuskupanId) {
        await switchTenant.mutateAsync({
          activeKeuskupanId: item.keuskupanId,
          activeParokiId: null,
        });
      } else if (item.scopeType === "paroki" && item.parokiId) {
        await switchTenant.mutateAsync({ activeParokiId: item.parokiId });
      }
      setParokiOpen(false);
    } catch {
      setParokiError(t("header.parishSwitchError"));
    }
  }

  async function handleLogout() {
    setOpen(false);
    try {
      await logout.mutateAsync();
    } finally {
      navigate("/login", { replace: true });
    }
  }

  const initials = getInitials(me?.name);
  const isHome = pathname === "/";

  return (
    <header className="flex min-h-15 flex-wrap items-center gap-x-3 gap-y-2 border-b border-line bg-surface px-4 py-2 pt-[env(safe-area-inset-top)] sm:px-6">
      <Link
        to="/"
        aria-label={t("header.homeLabel")}
        className="flex min-h-11 items-center gap-2.5 text-lg font-bold text-fg no-underline"
      >
        <img src="/logo.svg" alt="" aria-hidden className="size-8 rounded-lg" />
        <span>Domus</span>
        {!isHome ? (
          <span className="inline-flex items-center gap-1 rounded-full border border-line bg-canvas px-2 py-0.5 text-xs font-medium text-muted">
            <Home aria-hidden className="size-3" />
            {t("header.homeLink")}
          </span>
        ) : null}
      </Link>

      <div className="ml-auto flex items-center gap-2">
        {me && (
          <div ref={parokiRef} className="relative">
            <button
              ref={parokiBtnRef}
              type="button"
              aria-label={t("header.parishSwitcher")}
              aria-expanded={parokiOpen}
              aria-haspopup="menu"
              onClick={() => {
                setParokiError(null);
                setParokiSearch("");
                setParokiOpen((v) => !v);
              }}
              className="inline-flex min-h-11 max-w-48 items-center gap-1.5 rounded-full border border-line bg-canvas px-3 text-xs font-semibold text-fg hover:bg-fg/8 sm:max-w-60"
            >
              {switchTenant.isPending || tenantsQuery.isLoading ? (
                <Loader2
                  aria-hidden
                  className="size-3.5 shrink-0 animate-spin text-primary motion-reduce:animate-none"
                />
              ) : activeTenant?.scopeType === "keuskupan" ? (
                <Building2
                  aria-hidden
                  className="size-3.5 shrink-0 text-muted"
                />
              ) : (
                <Church aria-hidden className="size-3.5 shrink-0 text-muted" />
              )}
              <span className="truncate">
                {tenantsQuery.isLoading && !activeTenant
                  ? t("header.loadingParish")
                  : (activeTenant?.nama ?? t("header.selectParish"))}
              </span>
              <ChevronDown
                aria-hidden
                className="size-3.5 shrink-0 text-muted"
              />
            </button>
            {parokiOpen && (
              <div className="absolute right-0 z-50 mt-2 w-72 rounded-xl border border-line bg-surface p-1.5 shadow-lg">
                {tenantList.length > 4 ||
                parokiSearch.length > 0 ||
                tenantsQuery.hasNextPage ? (
                  <div className="relative mb-1.5 px-1 pt-0.5">
                    <Search
                      aria-hidden
                      className="pointer-events-none absolute top-1/2 left-3 size-3.5 -translate-y-1/2 text-muted"
                    />
                    <input
                      type="search"
                      value={parokiSearch}
                      onChange={(e) => setParokiSearch(e.target.value)}
                      placeholder={t("header.parishSearchPlaceholder")}
                      aria-label={t("header.parishSearchPlaceholder")}
                      className="min-h-11 w-full rounded-lg border border-line bg-canvas py-1.5 pr-2.5 pl-8 text-base text-fg placeholder:text-muted focus:border-primary/60 focus:outline-none sm:text-xs"
                    />
                  </div>
                ) : null}
                {parokiError ? (
                  <p
                    role="alert"
                    className="mb-1 rounded-lg border border-danger/30 bg-danger-bg px-3 py-2 text-xs text-danger-fg"
                  >
                    {parokiError}
                  </p>
                ) : null}
                <div
                  role="menu"
                  aria-label={t("header.parishSwitcher")}
                  onKeyDown={handleMenuKeyDown}
                  className="max-h-72 overflow-y-auto"
                >
                  {tenantsQuery.isError ? (
                    <div
                      role="alert"
                      className="flex flex-col gap-2 rounded-lg border border-danger/30 bg-danger-bg p-3 text-xs text-danger-fg"
                    >
                      <span>{t("header.parishLoadError")}</span>
                      <button
                        type="button"
                        onClick={() => void tenantsQuery.refetch()}
                        className="inline-flex min-h-11 items-center justify-center rounded-lg border border-danger/30 bg-danger/10 px-3 font-semibold text-danger-fg hover:bg-danger/20"
                      >
                        {t("header.parishRetry")}
                      </button>
                    </div>
                  ) : visibleTenants.length === 0 ? (
                    <p className="px-3 py-2 text-xs text-muted">
                      {t("ref.emptyList")}
                    </p>
                  ) : (
                    <>
                      {keuskupanTenants.length > 0 ? (
                        <div>
                          <p className="px-3 py-1 text-[11px] font-semibold tracking-wider text-muted uppercase">
                            {t("header.dioceseSection")}
                          </p>
                          {keuskupanTenants.map((item) => {
                            const isActive =
                              !me.activeParokiId &&
                              item.keuskupanId === me.activeKeuskupanId;
                            return (
                              <button
                                key={item.id ?? item.keuskupanId}
                                type="button"
                                role="menuitem"
                                aria-current={isActive ? "true" : undefined}
                                disabled={switchTenant.isPending}
                                onClick={() => void handleSelectTenant(item)}
                                className={`flex min-h-11 w-full items-center justify-between gap-2 rounded-lg px-3 py-2 text-left text-sm hover:bg-fg/8 disabled:opacity-50 ${
                                  isActive
                                    ? "font-semibold text-primary"
                                    : "text-fg"
                                }`}
                              >
                                <span className="flex min-w-0 items-center gap-2">
                                  <Check
                                    aria-hidden
                                    className={`size-4 shrink-0 ${
                                      isActive ? "opacity-100" : "opacity-0"
                                    }`}
                                  />
                                  <span className="truncate">{item.nama}</span>
                                </span>
                                <span className="shrink-0 font-mono text-xs text-muted">
                                  {item.kode}
                                </span>
                              </button>
                            );
                          })}
                        </div>
                      ) : null}
                      {parokiTenants.length > 0 ? (
                        <div>
                          {keuskupanTenants.length > 0 ? (
                            <p className="mt-1 border-t border-line px-3 pt-2 pb-1 text-[11px] font-semibold tracking-wider text-muted uppercase">
                              {t("header.parishSection")}
                            </p>
                          ) : null}
                          {parokiTenants.map((item) => {
                            const isActive =
                              item.parokiId === me.activeParokiId;
                            return (
                              <button
                                key={item.id ?? item.parokiId}
                                type="button"
                                role="menuitem"
                                aria-current={isActive ? "true" : undefined}
                                disabled={switchTenant.isPending}
                                onClick={() => void handleSelectTenant(item)}
                                className={`flex min-h-11 w-full items-center justify-between gap-2 rounded-lg px-3 py-2 text-left text-sm hover:bg-fg/8 disabled:opacity-50 ${
                                  isActive
                                    ? "font-semibold text-primary"
                                    : "text-fg"
                                }`}
                              >
                                <span className="flex min-w-0 items-center gap-2">
                                  <Check
                                    aria-hidden
                                    className={`size-4 shrink-0 ${
                                      isActive ? "opacity-100" : "opacity-0"
                                    }`}
                                  />
                                  <span className="truncate">{item.nama}</span>
                                </span>
                                <span className="shrink-0 font-mono text-xs text-muted">
                                  {item.kode}
                                </span>
                              </button>
                            );
                          })}
                        </div>
                      ) : null}
                    </>
                  )}
                  {tenantsQuery.hasNextPage ? (
                    <button
                      type="button"
                      role="menuitem"
                      disabled={tenantsQuery.isFetchingNextPage}
                      onClick={() => void tenantsQuery.fetchNextPage()}
                      className="mt-1 flex min-h-11 w-full items-center justify-center gap-2 rounded-lg border border-line bg-canvas px-3 py-2 text-xs font-medium text-fg hover:bg-fg/8 disabled:opacity-50"
                    >
                      {tenantsQuery.isFetchingNextPage ? (
                        <Loader2
                          aria-hidden
                          className="size-3.5 animate-spin motion-reduce:animate-none"
                        />
                      ) : null}
                      {t("header.parishLoadMore")}
                    </button>
                  ) : null}
                </div>
              </div>
            )}
          </div>
        )}
        <div ref={menuRef} className="relative">
          <button
            ref={menuBtnRef}
            type="button"
            aria-label={t("header.account")}
            aria-expanded={open}
            aria-haspopup="menu"
            onClick={() => setOpen((v) => !v)}
            className="flex size-11 items-center justify-center overflow-hidden rounded-full bg-primary text-sm font-bold text-on-primary transition-opacity hover:opacity-90"
          >
            {me?.avatarUrl && !avatarFailed ? (
              <img
                src={me.avatarUrl}
                alt={me.name}
                referrerPolicy="no-referrer"
                onError={() => setAvatarFailed(true)}
                className="size-full object-cover"
              />
            ) : initials ? (
              <span>{initials}</span>
            ) : (
              <User aria-hidden className="size-5" />
            )}
          </button>

          {open && (
            <div
              role="menu"
              aria-label={t("header.account")}
              onKeyDown={handleMenuKeyDown}
              className="absolute right-0 z-50 mt-2 w-60 rounded-xl border border-line bg-surface p-1.5 shadow-lg"
            >
              {me && (
                <div className="border-b border-line px-3 py-2">
                  <p className="truncate text-sm font-semibold text-fg">
                    {me.name}
                  </p>
                  <p className="truncate text-xs text-muted">{me.email}</p>
                </div>
              )}
              <Link
                to="/me"
                role="menuitem"
                onClick={() => setOpen(false)}
                className="mt-1 flex min-h-11 items-center gap-2.5 rounded-lg px-3 py-2 text-sm font-medium text-fg no-underline hover:bg-fg/8"
              >
                <Shield aria-hidden className="size-4 text-muted" />
                {t("header.profileSecurity")}
              </Link>
              <ThemeToggle />
              <button
                type="button"
                role="menuitem"
                disabled={logout.isPending}
                onClick={handleLogout}
                className="flex min-h-11 w-full items-center gap-2.5 rounded-lg px-3 py-2 text-left text-sm font-medium text-danger hover:bg-danger/10 disabled:opacity-50"
              >
                <LogOut aria-hidden className="size-4" />
                {t("header.logout")}
              </button>
            </div>
          )}
        </div>
      </div>
    </header>
  );
}
