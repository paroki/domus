import { Download, Share, X } from "lucide-react";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  getDeferredInstallPrompt,
  isIosDevice,
  isStandalonePwa,
  isTauri,
  promptPwaInstall,
  subscribeInstallPrompt,
} from "~/shared/platform/runtime";
import { Button } from "~/shared/ui/Button";

const INSTALL_DISMISSED_KEY = "domus:pwa-install-dismissed";

export function PwaInstallBanner() {
  const { t } = useTranslation();
  const [dismissed, setDismissed] = useState(true);
  const [hasPrompt, setHasPrompt] = useState(false);
  const [isIos, setIsIos] = useState(false);

  useEffect(() => {
    if (isTauri() || isStandalonePwa()) {
      return;
    }
    try {
      if (window.localStorage.getItem(INSTALL_DISMISSED_KEY) === "1") {
        return;
      }
    } catch {
      // Ignore storage read error
    }
    setIsIos(isIosDevice());
    setHasPrompt(Boolean(getDeferredInstallPrompt()));
    setDismissed(false);

    return subscribeInstallPrompt(() => {
      setHasPrompt(Boolean(getDeferredInstallPrompt()));
    });
  }, []);

  if (dismissed || (!hasPrompt && !isIos)) {
    return null;
  }

  function handleDismiss() {
    setDismissed(true);
    try {
      window.localStorage.setItem(INSTALL_DISMISSED_KEY, "1");
    } catch {
      // Ignore storage quota error
    }
  }

  async function handleInstall() {
    const accepted = await promptPwaInstall();
    if (accepted) {
      setDismissed(true);
    }
  }

  return (
    <div
      role="region"
      aria-label={t("pwa.installPromptTitle")}
      className="border-b border-line bg-primary/10 px-4 py-2 text-xs text-fg"
    >
      <div className="mx-auto flex max-w-5xl items-center justify-between gap-2">
        <div className="flex min-w-0 flex-1 items-center gap-2">
          {isIos ? (
            <Share aria-hidden className="size-4 shrink-0 text-primary" />
          ) : (
            <Download aria-hidden className="size-4 shrink-0 text-primary" />
          )}
          <span className="truncate font-medium">
            {isIos ? t("pwa.iosInstallHint") : t("pwa.installPromptTitle")}
          </span>
        </div>
        <div className="flex shrink-0 items-center gap-1.5">
          {hasPrompt && !isIos ? (
            <Button
              type="button"
              size="sm"
              variant="primary"
              onClick={() => void handleInstall()}
            >
              {t("pwa.installAction")}
            </Button>
          ) : null}
          <button
            type="button"
            aria-label={t("pwa.dismissInstall")}
            onClick={handleDismiss}
            className="inline-flex size-11 items-center justify-center rounded-md text-muted transition hover:bg-fg/5 hover:text-fg sm:size-8"
          >
            <X aria-hidden className="size-4" />
          </button>
        </div>
      </div>
    </div>
  );
}
