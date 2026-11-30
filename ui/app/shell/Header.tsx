import {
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
  useSessionParoki,
  useSwitchParoki,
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
  const logout = useLogout();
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
  const activeParoki = parokiList.find((p) => p.id === me?.activeParokiId);

  const [parokiOpen, setParokiOpen] = useState(false);
  const [parokiSearch, setParokiSearch] = useState("");
  const [parokiError, setParokiError] = useState<string | null>(null);
  const parokiRef = useRef<HTMLDivElement>(null);
  const parokiBtnRef = useRef<HTMLButtonElement>(null);

  const normalizedParokiSearch = parokiSearch.trim().toLowerCase();
  const filteredParokiList = normalizedParokiSearch
    ? parokiList.filter(
        (p) =>
          p.nama?.toLowerCase().includes(normalizedParokiSearch) ||
          p.kode?.toLowerCase().includes(normalizedParokiSearch),
      )
    : parokiList;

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

  async function handleSelectParoki(id: string) {
    setParokiError(null);
    try {
      await switchParoki.mutateAsync({ activeParokiId: id });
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
              {switchParoki.isPending || parokiQuery.isLoading ? (
                <Loader2
                  aria-hidden
                  className="size-3.5 shrink-0 animate-spin text-primary"
                />
              ) : (
                <Church aria-hidden className="size-3.5 shrink-0 text-muted" />
              )}
              <span className="truncate">
                {parokiQuery.isLoading && !activeParoki
                  ? t("header.loadingParish")
                  : (activeParoki?.nama ?? t("header.selectParish"))}
              </span>
              <ChevronDown
                aria-hidden
                className="size-3.5 shrink-0 text-muted"
              />
            </button>
            {parokiOpen && (
              <div
                role="menu"
                aria-label={t("header.parishSwitcher")}
                onKeyDown={handleMenuKeyDown}
                className="absolute right-0 z-50 mt-2 max-h-72 w-64 overflow-y-auto rounded-xl border border-line bg-surface p-1.5 shadow-lg"
              >
                {parokiList.length > 4 ||
                parokiSearch.length > 0 ||
                parokiQuery.hasNextPage ? (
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
                      className="min-h-9 w-full rounded-lg border border-line bg-canvas py-1.5 pr-2.5 pl-8 text-xs text-fg placeholder:text-muted focus:border-primary/60 focus:outline-none"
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
                {filteredParokiList.length === 0 ? (
                  <p className="px-3 py-2 text-xs text-muted">
                    {t("ref.emptyList")}
                  </p>
                ) : (
                  filteredParokiList.map((p) => {
                    const isActive = p.id === me.activeParokiId;
                    return (
                      <button
                        key={p.id}
                        type="button"
                        role="menuitem"
                        aria-current={isActive ? "true" : undefined}
                        disabled={switchParoki.isPending}
                        onClick={() => {
                          if (p.id) void handleSelectParoki(p.id);
                        }}
                        className={`flex min-h-11 w-full items-center justify-between gap-2 rounded-lg px-3 py-2 text-left text-sm hover:bg-fg/8 disabled:opacity-50 ${
                          isActive ? "font-semibold text-primary" : "text-fg"
                        }`}
                      >
                        <span className="flex min-w-0 items-center gap-2">
                          <Check
                            aria-hidden
                            className={`size-4 shrink-0 ${
                              isActive ? "opacity-100" : "opacity-0"
                            }`}
                          />
                          <span className="truncate">{p.nama}</span>
                        </span>
                        <span className="shrink-0 font-mono text-xs text-muted">
                          {p.kode}
                        </span>
                      </button>
                    );
                  })
                )}
                {parokiQuery.hasNextPage ? (
                  <button
                    type="button"
                    role="menuitem"
                    disabled={parokiQuery.isFetchingNextPage}
                    onClick={() => void parokiQuery.fetchNextPage()}
                    className="mt-1 flex min-h-11 w-full items-center justify-center gap-2 rounded-lg border border-line bg-canvas px-3 py-2 text-xs font-medium text-fg hover:bg-fg/8 disabled:opacity-50"
                  >
                    {parokiQuery.isFetchingNextPage ? (
                      <Loader2 aria-hidden className="size-3.5 animate-spin" />
                    ) : null}
                    {t("header.parishLoadMore")}
                  </button>
                ) : null}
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
            {me?.avatarUrl ? (
              <img
                src={me.avatarUrl}
                alt={me.name}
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
