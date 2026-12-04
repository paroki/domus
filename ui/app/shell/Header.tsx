import { LogOut, Shield, User } from "lucide-react";
import {
  type KeyboardEvent as ReactKeyboardEvent,
  useEffect,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate } from "react-router";

import { useLogout, useMe } from "~/shared/api/session";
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
  const navigate = useNavigate();
  const { data: me } = useMe();
  const [avatarFailed, setAvatarFailed] = useState(false);
  const logout = useLogout();

  const [open, setOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);
  const menuBtnRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!open) return;
    function onPointerDown(e: MouseEvent) {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    }
    function onKeyDown(e: KeyboardEvent) {
      if (e.key === "Escape") {
        setOpen(false);
        menuBtnRef.current?.focus();
      }
    }
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [open]);

  async function handleLogout() {
    setOpen(false);
    try {
      await logout.mutateAsync();
    } finally {
      navigate("/login", { replace: true });
    }
  }

  const initials = getInitials(me?.name);

  return (
    <header className="flex min-h-15 items-center gap-2 border-b border-line bg-surface px-4 py-2 pt-[env(safe-area-inset-top)] sm:gap-3 sm:px-6">
      <Link
        to="/"
        aria-label={t("header.homeLabel")}
        className="flex min-h-11 shrink-0 items-center gap-2 text-lg font-bold text-fg no-underline"
      >
        <img src="/logo.svg" alt="" aria-hidden className="size-8 rounded-lg" />
        <span>Domus</span>
      </Link>

      <div className="ml-auto flex min-w-0 items-center gap-2">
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
