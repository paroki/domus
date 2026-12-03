import { Check, Pencil, Plus, Search, Trash2, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import { useDeleteAgentSession, useUpdateAgentSession } from "../api/actions";
import { useAgentProviders, useAgentSessions } from "../api/queries";
import type { SessionDetailResponse, SessionResponse } from "../api/types";

interface SessionSidebarProps {
  activeSession?: SessionDetailResponse;
  activeSessionId?: string;
  canManageProviders: boolean;
  desktopCollapsed?: boolean;
  mobileOpen: boolean;
  onCloseMobile: () => void;
  onSelectNew: () => void;
}

type SessionDateBucket = "today" | "yesterday" | "last7Days" | "older";

function getSessionTimestamp(sess: SessionResponse): Date | null {
  const raw = sess.lastMessageAt || sess.updatedAt || sess.createdAt;
  if (!raw) return null;
  const d = new Date(raw);
  return Number.isNaN(d.getTime()) ? null : d;
}

function getSessionBucket(date: Date | null, now: Date): SessionDateBucket {
  if (!date) return "older";
  const startOfToday = new Date(
    now.getFullYear(),
    now.getMonth(),
    now.getDate(),
  );
  const startOfDate = new Date(
    date.getFullYear(),
    date.getMonth(),
    date.getDate(),
  );
  const diffDays = Math.floor(
    (startOfToday.getTime() - startOfDate.getTime()) / 86_400_000,
  );
  if (diffDays <= 0) return "today";
  if (diffDays === 1) return "yesterday";
  if (diffDays <= 7) return "last7Days";
  return "older";
}

function formatSessionTime(
  date: Date | null,
  bucket: SessionDateBucket,
  locale: string,
  yesterdayLabel: string,
): string {
  if (!date) return "";
  if (bucket === "today") {
    return date.toLocaleTimeString(locale, {
      hour: "2-digit",
      minute: "2-digit",
    });
  }
  if (bucket === "yesterday") {
    return yesterdayLabel;
  }
  return date.toLocaleDateString(locale, { day: "numeric", month: "short" });
}

export function SessionSidebar({
  activeSession,
  activeSessionId,
  canManageProviders,
  desktopCollapsed = false,
  mobileOpen,
  onCloseMobile,
  onSelectNew,
}: SessionSidebarProps) {
  const { t, i18n } = useTranslation();
  const [query, setQuery] = useState("");
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editingTitle, setEditingTitle] = useState("");
  const [sidebarError, setSidebarError] = useState<string | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<{
    id: string;
    title: string;
  } | null>(null);
  const renameInputRef = useRef<HTMLInputElement>(null);
  const searchInputRef = useRef<HTMLInputElement>(null);
  const mobileDrawerRef = useRef<HTMLDivElement>(null);
  const previousFocusRef = useRef<HTMLElement | null>(null);

  useEffect(() => {
    function onGlobalKeyDown(e: KeyboardEvent) {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        searchInputRef.current?.focus();
        searchInputRef.current?.select();
      }
    }
    window.addEventListener("keydown", onGlobalKeyDown);
    return () => window.removeEventListener("keydown", onGlobalKeyDown);
  }, []);

  useEffect(() => {
    if (editingId) {
      renameInputRef.current?.focus();
      renameInputRef.current?.select();
    }
  }, [editingId]);

  const { data: sessions = [] } = useAgentSessions(query);
  const { data: providers = [] } = useAgentProviders(canManageProviders);
  const updateSession = useUpdateAgentSession();
  const deleteSession = useDeleteAgentSession();

  useEffect(() => {
    if (!mobileOpen) return;
    previousFocusRef.current =
      document.activeElement instanceof HTMLElement
        ? document.activeElement
        : null;

    const drawer = mobileDrawerRef.current;
    const getFocusables = () =>
      drawer
        ? Array.from(
            drawer.querySelectorAll<HTMLElement>(
              'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
            ),
          )
        : [];
    getFocusables()[0]?.focus();

    function onKeyDown(e: KeyboardEvent) {
      if (e.key === "Escape") {
        onCloseMobile();
        return;
      }
      if (e.key === "Tab") {
        const items = getFocusables();
        if (items.length === 0) return;
        const first = items[0];
        const last = items[items.length - 1];
        if (e.shiftKey && document.activeElement === first) {
          e.preventDefault();
          last.focus();
        } else if (!e.shiftKey && document.activeElement === last) {
          e.preventDefault();
          first.focus();
        }
      }
    }
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      previousFocusRef.current?.focus();
    };
  }, [mobileOpen, onCloseMobile]);

  const modelOptions: { value: string; label: string }[] = [];
  if (canManageProviders) {
    for (const p of providers) {
      if (!p.id) continue;
      for (const m of p.models ?? []) {
        if (!m.id) continue;
        const caps = m.capabilities ?? [];
        if (caps.length > 0 && !caps.includes("chat")) continue;
        modelOptions.push({
          value: `${p.id}:${m.id}`,
          label: `${p.name ?? p.provider} — ${m.name || m.id}`,
        });
      }
    }
  }

  async function handleSaveTitle(sessionId: string) {
    const trimmed = editingTitle.trim();
    if (!trimmed) {
      setEditingId(null);
      return;
    }
    setSidebarError(null);
    try {
      await updateSession.mutateAsync({
        sessionId,
        body: { title: trimmed },
      });
      setEditingId(null);
    } catch (err) {
      setSidebarError(
        err instanceof Error ? err.message : t("agent.genericError"),
      );
    }
  }

  async function handleDelete(sessionId: string) {
    setSidebarError(null);
    try {
      await deleteSession.mutateAsync(sessionId);
      if (sessionId === activeSessionId) {
        onSelectNew();
      }
    } catch (err) {
      setSidebarError(
        err instanceof Error ? err.message : t("agent.genericError"),
      );
    }
  }

  async function handleModelChange(value: string) {
    if (!activeSession) return;
    setSidebarError(null);
    try {
      if (!value) {
        await updateSession.mutateAsync({
          sessionId: activeSession.id,
          body: { providerId: "", modelId: "" },
        });
        return;
      }
      const idx = value.indexOf(":");
      if (idx === -1) return;
      await updateSession.mutateAsync({
        sessionId: activeSession.id,
        body: {
          providerId: value.slice(0, idx),
          modelId: value.slice(idx + 1),
        },
      });
    } catch (err) {
      setSidebarError(
        err instanceof Error ? err.message : t("agent.genericError"),
      );
    }
  }

  const currentOverrideValue =
    activeSession?.providerId && activeSession?.modelId
      ? `${activeSession.providerId}:${activeSession.modelId}`
      : "";

  const sidebarContent = (
    <div className="flex h-full w-72 flex-col border-r border-line bg-surface">
      <div className="flex items-center justify-between gap-2 border-b border-line p-3">
        <button
          type="button"
          onClick={() => {
            onSelectNew();
            onCloseMobile();
          }}
          className="inline-flex min-h-11 flex-1 items-center justify-center gap-1.5 rounded-lg bg-primary px-3 py-2 text-xs font-semibold text-on-primary hover:opacity-90"
        >
          <Plus aria-hidden className="size-4" />
          {t("agent.newSession")}
        </button>
        <button
          type="button"
          aria-label={t("agent.closeSidebar")}
          onClick={onCloseMobile}
          className="inline-flex size-11 items-center justify-center rounded-lg text-muted hover:bg-fg/8 hover:text-fg lg:hidden"
        >
          <X aria-hidden className="size-4" />
        </button>
      </div>

      <div className="border-b border-line p-3">
        <div className="relative">
          <Search
            aria-hidden
            className="pointer-events-none absolute top-1/2 left-3 size-3.5 -translate-y-1/2 text-muted"
          />
          <input
            ref={searchInputRef}
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={t("agent.searchSessionsPlaceholder")}
            className="h-11 w-full rounded-lg border border-line bg-canvas pr-11 pl-8 text-base text-fg placeholder:text-muted focus:border-primary focus:outline-none focus-visible:ring-2 focus-visible:ring-primary sm:text-sm"
          />
          {query ? (
            <button
              type="button"
              aria-label={t("agent.clearSearch")}
              onClick={() => setQuery("")}
              className="absolute top-1/2 right-1 inline-flex size-10 -translate-y-1/2 items-center justify-center rounded text-muted hover:text-fg sm:size-8"
            >
              <X aria-hidden className="size-3.5" />
            </button>
          ) : null}
        </div>
      </div>

      {sidebarError ? (
        <div
          role="alert"
          className="mx-3 mt-2 flex items-center justify-between gap-2 rounded-lg border border-danger/30 bg-danger-bg px-2.5 py-2 text-xs text-danger-fg"
        >
          <span className="min-w-0 flex-1">{sidebarError}</span>
          <button
            type="button"
            aria-label={t("agent.dismissError")}
            onClick={() => setSidebarError(null)}
            className="inline-flex size-7 shrink-0 items-center justify-center rounded hover:bg-danger/10"
          >
            <X aria-hidden className="size-3.5" />
          </button>
        </div>
      ) : null}

      <div className="flex-1 overflow-y-auto p-2">
        {sessions.length === 0 ? (
          <p className="px-2 py-4 text-center text-xs text-muted">
            {t("agent.emptySessions")}
          </p>
        ) : (
          (() => {
            const now = new Date();
            const bucketOrder: { key: SessionDateBucket; label: string }[] = [
              { key: "today", label: t("agent.sessionGroupToday") },
              { key: "yesterday", label: t("agent.sessionGroupYesterday") },
              { key: "last7Days", label: t("agent.sessionGroupLast7Days") },
              { key: "older", label: t("agent.sessionGroupOlder") },
            ];
            const grouped = new Map<SessionDateBucket, SessionResponse[]>();
            for (const b of bucketOrder) grouped.set(b.key, []);
            for (const sess of sessions) {
              const dt = getSessionTimestamp(sess);
              const bucket = getSessionBucket(dt, now);
              grouped.get(bucket)?.push(sess);
            }
            return (
              <div className="flex flex-col gap-3">
                {bucketOrder.map(({ key, label }) => {
                  const items = grouped.get(key) ?? [];
                  if (items.length === 0) return null;
                  return (
                    <div key={key}>
                      <p className="px-2.5 pb-1 text-xs font-semibold uppercase tracking-wider text-muted/80">
                        {label}
                      </p>
                      <ul className="flex flex-col gap-0.5">
                        {items.map((sess) => {
                          const isActive = sess.id === activeSessionId;
                          const isEditing = editingId === sess.id;
                          const dt = getSessionTimestamp(sess);
                          const timeText = formatSessionTime(
                            dt,
                            key,
                            i18n.language,
                            t("agent.sessionGroupYesterday"),
                          );
                          return (
                            <li
                              key={sess.id}
                              className={`group flex min-h-11 items-center gap-1 rounded-lg px-2.5 py-1.5 text-xs ${
                                isActive
                                  ? "bg-primary/10 font-semibold text-fg"
                                  : "text-muted hover:bg-fg/6 hover:text-fg"
                              }`}
                            >
                              {isEditing ? (
                                <div className="flex flex-1 items-center gap-1">
                                  <input
                                    ref={renameInputRef}
                                    type="text"
                                    value={editingTitle}
                                    onChange={(e) =>
                                      setEditingTitle(e.target.value)
                                    }
                                    onKeyDown={(e) => {
                                      if (e.key === "Enter") {
                                        void handleSaveTitle(sess.id);
                                      } else if (e.key === "Escape") {
                                        setEditingId(null);
                                      }
                                    }}
                                    className="h-11 min-w-0 flex-1 rounded border border-line bg-canvas px-2 text-base text-fg focus:border-primary focus:outline-none focus-visible:ring-2 focus-visible:ring-primary sm:h-10 sm:text-sm"
                                  />
                                  <button
                                    type="button"
                                    aria-label={t("agent.renameSession")}
                                    onClick={() =>
                                      void handleSaveTitle(sess.id)
                                    }
                                    className="inline-flex min-h-11 min-w-11 items-center justify-center rounded text-success-fg hover:bg-success-bg sm:min-h-9 sm:min-w-9"
                                  >
                                    <Check aria-hidden className="size-3.5" />
                                  </button>
                                </div>
                              ) : (
                                <>
                                  <Link
                                    to={`/agent/sessions/${sess.id}`}
                                    aria-current={isActive ? "page" : undefined}
                                    onClick={onCloseMobile}
                                    className="flex min-w-0 flex-1 flex-col py-1 text-inherit no-underline"
                                  >
                                    <span className="truncate">
                                      {sess.title}
                                    </span>
                                    {timeText ? (
                                      <span className="text-xs font-normal text-muted/80">
                                        {timeText}
                                      </span>
                                    ) : null}
                                  </Link>
                                  <button
                                    type="button"
                                    aria-label={t("agent.renameSession")}
                                    onClick={() => {
                                      setDeleteTarget(null);
                                      setEditingId(sess.id);
                                      setEditingTitle(sess.title);
                                    }}
                                    className="inline-flex min-h-9 min-w-9 items-center justify-center rounded text-muted opacity-100 transition-opacity hover:text-fg sm:opacity-55 sm:group-hover:opacity-100 sm:group-focus-within:opacity-100"
                                  >
                                    <Pencil aria-hidden className="size-3.5" />
                                  </button>
                                  <button
                                    type="button"
                                    aria-label={t("agent.deleteSession")}
                                    onClick={() =>
                                      setDeleteTarget({
                                        id: sess.id,
                                        title: sess.title,
                                      })
                                    }
                                    className="inline-flex min-h-9 min-w-9 items-center justify-center rounded text-muted opacity-100 transition-opacity hover:text-danger-fg sm:opacity-55 sm:group-hover:opacity-100 sm:group-focus-within:opacity-100"
                                  >
                                    <Trash2 aria-hidden className="size-3.5" />
                                  </button>
                                </>
                              )}
                            </li>
                          );
                        })}
                      </ul>
                    </div>
                  );
                })}
              </div>
            );
          })()
        )}
      </div>

      {activeSession ? (
        <div className="border-t border-line p-3">
          <p className="mb-1.5 text-xs font-semibold uppercase tracking-wide text-muted">
            {t("agent.modelOverrideLabel")}
          </p>
          {canManageProviders ? (
            <select
              aria-label={t("agent.modelOverrideLabel")}
              value={currentOverrideValue}
              disabled={updateSession.isPending}
              onChange={(e) => void handleModelChange(e.target.value)}
              className="h-11 w-full rounded-lg border border-line bg-canvas px-2.5 text-base text-fg focus:border-primary focus:outline-none focus-visible:ring-2 focus-visible:ring-primary sm:text-sm"
            >
              <option value="">{t("agent.modelDefaultBadge")}</option>
              {modelOptions.map((opt) => (
                <option key={opt.value} value={opt.value}>
                  {opt.label}
                </option>
              ))}
            </select>
          ) : (
            <div className="flex items-center justify-between gap-2">
              <span className="truncate rounded-md bg-canvas px-2 py-1 text-xs text-fg">
                {activeSession.modelId ||
                  activeSession.effectiveModelId ||
                  t("agent.modelDefaultBadge")}
              </span>
              {activeSession.modelId ? (
                <button
                  type="button"
                  disabled={updateSession.isPending}
                  onClick={() => void handleModelChange("")}
                  className="shrink-0 text-xs font-medium text-accent hover:underline"
                >
                  {t("agent.resetModelOverride")}
                </button>
              ) : null}
            </div>
          )}
        </div>
      ) : null}
    </div>
  );

  return (
    <>
      {!desktopCollapsed ? (
        <aside className="hidden h-full shrink-0 lg:block">
          {sidebarContent}
        </aside>
      ) : null}
      {mobileOpen ? (
        <div
          ref={mobileDrawerRef}
          role="dialog"
          aria-modal="true"
          aria-label={t("agent.sessionsTitle")}
          className="fixed inset-0 z-40 flex lg:hidden"
        >
          <div className="relative z-10 h-full">{sidebarContent}</div>
          <button
            type="button"
            aria-label={t("agent.cancel")}
            onClick={onCloseMobile}
            className="flex-1 bg-black/40"
          />
        </div>
      ) : null}
      <ConfirmDialog
        open={Boolean(deleteTarget)}
        title={t("agent.confirmDeleteSession")}
        description={
          deleteTarget
            ? `${t("agent.confirmDeleteSessionDescription")} “${deleteTarget.title}”`
            : t("agent.confirmDeleteSessionDescription")
        }
        confirmLabel={t("agent.deleteSession")}
        cancelLabel={t("agent.cancel")}
        pending={deleteSession.isPending}
        onConfirm={() => {
          if (!deleteTarget) return;
          const id = deleteTarget.id;
          setDeleteTarget(null);
          void handleDelete(id);
        }}
        onCancel={() => setDeleteTarget(null)}
      />
    </>
  );
}
