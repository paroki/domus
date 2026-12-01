import { useQueryClient } from "@tanstack/react-query";
import type { TFunction } from "i18next";
import { Globe } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import {
  getServerUrl,
  hasCustomServerUrl,
  type ProbeServerUrlResult,
  resetServerUrl,
  setServerUrl,
  validateAndProbeServerUrl,
} from "~/shared/api/serverUrl";
import { isTauri } from "~/shared/platform/runtime";
import { Button } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";

interface ServerUrlSwitcherProps {
  variant?: "inline" | "card";
  onServerChange?: () => void;
}

function formatProbeError(
  result: Extract<ProbeServerUrlResult, { ok: false }>,
  t: TFunction,
): string {
  switch (result.reason) {
    case "empty":
      return t("serverUrl.errorEmpty");
    case "invalid_url":
      return t("serverUrl.errorInvalid");
    case "insecure_scheme":
      return t("serverUrl.errorInsecure");
    case "unhealthy":
      return t("serverUrl.errorUnhealthy", { status: result.status ?? 0 });
    case "unreachable":
      return t("serverUrl.errorUnreachable");
  }
}

export function ServerUrlSwitcher({
  variant = "card",
  onServerChange,
}: ServerUrlSwitcherProps) {
  // Only render inside the Tauri native shell; Web SPA users see zero clutter.
  if (!isTauri()) {
    return null;
  }
  return (
    <ServerUrlSwitcherInner variant={variant} onServerChange={onServerChange} />
  );
}

function ServerUrlSwitcherInner({
  variant = "card",
  onServerChange,
}: ServerUrlSwitcherProps) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();

  const [open, setOpen] = useState(variant === "card");
  const [currentUrl, setCurrentUrl] = useState(() => getServerUrl());
  const [inputUrl, setInputUrl] = useState(() => getServerUrl());
  const [hasCustom, setHasCustom] = useState(() => hasCustomServerUrl());
  const [probing, setProbing] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [statusMsg, setStatusMsg] = useState<string | null>(null);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setErrorMsg(null);
    setStatusMsg(null);
    setProbing(true);

    try {
      const result = await validateAndProbeServerUrl(inputUrl);
      if (!result.ok) {
        setErrorMsg(formatProbeError(result, t));
        return;
      }
      setServerUrl(result.url);
      setCurrentUrl(result.url);
      setInputUrl(result.url);
      setHasCustom(hasCustomServerUrl());
      setStatusMsg(t("serverUrl.saved"));
      queryClient.clear();
      onServerChange?.();
      if (variant === "inline") {
        setOpen(false);
      }
    } finally {
      setProbing(false);
    }
  }

  function handleReset() {
    resetServerUrl();
    const fallback = getServerUrl();
    setCurrentUrl(fallback);
    setInputUrl(fallback);
    setHasCustom(false);
    setErrorMsg(null);
    setStatusMsg(t("serverUrl.resetDone"));
    queryClient.clear();
    onServerChange?.();
  }

  const formContent = (
    <form onSubmit={handleSubmit} className="flex flex-col gap-3">
      <div className="flex flex-col gap-1">
        <span className="text-xs text-muted">
          {t("serverUrl.currentLabel")}:{" "}
          <span className="font-mono text-fg">
            {currentUrl || t("serverUrl.notConfigured")}
          </span>
        </span>
      </div>

      <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
        {t("serverUrl.inputLabel")}
        <input
          type="url"
          value={inputUrl}
          onChange={(e) => setInputUrl(e.target.value)}
          placeholder={t("serverUrl.inputPlaceholder")}
          autoCapitalize="none"
          autoCorrect="off"
          spellCheck={false}
          className="h-11 rounded-lg border border-line bg-canvas px-3.5 font-mono text-base text-fg placeholder:font-sans placeholder:text-muted transition-colors focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 sm:text-sm"
        />
      </label>

      {errorMsg && (
        <p role="alert" className="text-xs font-medium text-danger">
          {errorMsg}
        </p>
      )}
      {statusMsg && (
        <p role="status" className="text-xs font-medium text-primary">
          {statusMsg}
        </p>
      )}

      <div className="flex flex-wrap items-center gap-2">
        <Button type="submit" disabled={probing}>
          {probing ? t("serverUrl.probing") : t("serverUrl.saveButton")}
        </Button>
        {hasCustom && (
          <Button
            type="button"
            variant="ghost"
            disabled={probing}
            onClick={handleReset}
          >
            {t("serverUrl.resetButton")}
          </Button>
        )}
        {variant === "inline" && (
          <Button
            type="button"
            variant="ghost"
            disabled={probing}
            onClick={() => {
              setOpen(false);
              setErrorMsg(null);
            }}
          >
            {t("serverUrl.cancelButton")}
          </Button>
        )}
      </div>
    </form>
  );

  if (variant === "inline") {
    return (
      <div className="mt-4 border-t border-line pt-4">
        {!open ? (
          <div className="flex flex-col gap-1.5">
            <button
              type="button"
              onClick={() => {
                setOpen(true);
                setStatusMsg(null);
              }}
              className="inline-flex min-h-11 cursor-pointer items-center gap-1.5 self-start rounded-md text-xs font-medium text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25"
            >
              <Globe aria-hidden className="size-3.5" />
              {t("serverUrl.title")}
            </button>
            {currentUrl && (
              <span className="font-mono text-xs text-muted">{currentUrl}</span>
            )}
            {statusMsg && (
              <p role="status" className="text-xs font-medium text-primary">
                {statusMsg}
              </p>
            )}
          </div>
        ) : (
          <div className="flex flex-col gap-3">
            <div className="flex items-center gap-1.5 text-xs font-semibold text-fg">
              <Globe aria-hidden className="size-3.5" />
              {t("serverUrl.title")}
            </div>
            {formContent}
          </div>
        )}
      </div>
    );
  }

  return (
    <Card>
      <div className="mb-3 flex items-center gap-2">
        <Globe aria-hidden className="size-4 text-muted" />
        <div>
          <h2 className="text-base font-semibold text-fg">
            {t("serverUrl.title")}
          </h2>
          <p className="text-xs text-muted">{t("serverUrl.description")}</p>
        </div>
      </div>
      {formContent}
    </Card>
  );
}
