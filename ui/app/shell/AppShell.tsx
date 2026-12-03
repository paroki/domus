import { useQueryClient } from "@tanstack/react-query";
import { WifiOff } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Outlet, useLocation } from "react-router";
import { AgentBottomDock } from "~/features/agent/components/AgentBottomDock";
import { setActiveParokiId } from "~/shared/api/client";
import { clearPersistedQueryCache } from "~/shared/api/query-client";
import { setActiveKeuskupanId, useMe } from "~/shared/api/session";
import { Header } from "./Header";
import { PwaInstallBanner } from "./PwaInstallBanner";

export default function AppShell() {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const qc = useQueryClient();
  const { data: me } = useMe();
  const [isOffline, setIsOffline] = useState(
    typeof navigator !== "undefined" ? !navigator.onLine : false,
  );
  const prevContextRef = useRef<{
    keuskupanId: string | null;
    parokiId: string | null;
  } | null>(null);

  useEffect(() => {
    const goOffline = () => setIsOffline(true);
    const goOnline = () => setIsOffline(false);
    window.addEventListener("offline", goOffline);
    window.addEventListener("online", goOnline);
    return () => {
      window.removeEventListener("offline", goOffline);
      window.removeEventListener("online", goOnline);
    };
  }, []);

  useEffect(() => {
    if (!me) return;
    const nextKeuskupanId = me.activeKeuskupanId ?? null;
    const nextParokiId = me.activeParokiId ?? null;
    setActiveKeuskupanId(nextKeuskupanId);
    setActiveParokiId(nextParokiId);

    const prev = prevContextRef.current;
    prevContextRef.current = {
      keuskupanId: nextKeuskupanId,
      parokiId: nextParokiId,
    };
    if (
      prev &&
      (prev.keuskupanId !== nextKeuskupanId || prev.parokiId !== nextParokiId)
    ) {
      clearPersistedQueryCache(qc, { keepMe: true });
      void qc.invalidateQueries({
        predicate: (query) =>
          query.queryKey[0] !== "user" || query.queryKey[1] !== "me",
      });
    }
  }, [me, qc]);

  const isAgentRoute = pathname === "/agent" || pathname.startsWith("/agent/");
  const isAgentWorkspace =
    pathname === "/agent" || pathname.startsWith("/agent/sessions/");

  return (
    <div
      className={
        isAgentWorkspace
          ? "flex h-dvh flex-col overflow-hidden pb-[env(safe-area-inset-bottom)]"
          : isAgentRoute
            ? "flex min-h-screen flex-col pb-[env(safe-area-inset-bottom)]"
            : "flex min-h-screen flex-col pb-[calc(4.5rem+env(safe-area-inset-bottom))]"
      }
    >
      <Header />
      <PwaInstallBanner />
      {isOffline ? (
        <div
          role="status"
          aria-live="polite"
          className="border-b border-line bg-warning-bg px-4 py-1.5 text-center text-xs font-medium text-warning-fg"
        >
          <span className="inline-flex items-center gap-1.5">
            <WifiOff aria-hidden className="size-3.5 shrink-0" />
            {t("pwa.offlineBanner")}
          </span>
        </div>
      ) : null}
      <main className="flex min-h-0 flex-1 flex-col">
        <Outlet />
      </main>
      {!isAgentRoute ? <AgentBottomDock /> : null}
    </div>
  );
}
