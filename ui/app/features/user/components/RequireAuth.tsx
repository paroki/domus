import { useIsRestoring, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { useTranslation } from "react-i18next";
import { Navigate, Outlet, useLocation } from "react-router";
import { ApiError, setActiveParoki } from "~/shared/api/client";
import { clearPersistedQueryCache } from "~/shared/api/query-client";
import {
  clearActiveKeuskupanId,
  setActiveKeuskupanId,
} from "~/shared/api/session";
import { useMe } from "../api/queries";
import { shouldRedirectToOnboarding } from "../model";

export default function RequireAuth() {
  const { t } = useTranslation();
  const location = useLocation();
  const qc = useQueryClient();
  const isRestoring = useIsRestoring();
  const { data: me, isLoading, error } = useMe();

  useEffect(() => {
    if (me) {
      setActiveParoki(me.activeParokiId ?? null);
      setActiveKeuskupanId(me.activeKeuskupanId ?? null);
    } else if (error instanceof ApiError && error.status === 401) {
      setActiveParoki(null);
      clearActiveKeuskupanId();
      clearPersistedQueryCache(qc, { keepMe: true });
    }
  }, [me, error, qc]);

  if ((isRestoring || isLoading) && !me) {
    return (
      <div
        role="status"
        aria-live="polite"
        className="flex min-h-dvh items-center justify-center bg-canvas text-sm font-medium text-muted"
      >
        {t("auth.loading")}
      </div>
    );
  }

  const isUnauthorized = error instanceof ApiError && error.status === 401;
  if (!me || isUnauthorized) {
    const redirectTarget = encodeURIComponent(
      `${location.pathname}${location.search}`,
    );
    return <Navigate to={`/login?redirect=${redirectTarget}`} replace />;
  }

  if (shouldRedirectToOnboarding(me.onboarded, location.pathname)) {
    const nextTarget = encodeURIComponent(
      `${location.pathname}${location.search}`,
    );
    return <Navigate to={`/onboarding?next=${nextTarget}`} replace />;
  }

  return <Outlet />;
}
