import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef } from "react";
import { Outlet, useLocation } from "react-router";
import { AgentBottomDock } from "~/features/agent/components/AgentBottomDock";
import { setActiveParokiId } from "~/shared/api/client";
import { setActiveKeuskupanId, useMe } from "~/shared/api/session";
import { Header } from "./Header";

export default function AppShell() {
  const { pathname } = useLocation();
  const qc = useQueryClient();
  const { data: me } = useMe();
  const prevContextRef = useRef<{
    keuskupanId: string | null;
    parokiId: string | null;
  } | null>(null);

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
      <main className="flex min-h-0 flex-1 flex-col">
        <Outlet />
      </main>
      {!isAgentRoute ? <AgentBottomDock /> : null}
    </div>
  );
}
