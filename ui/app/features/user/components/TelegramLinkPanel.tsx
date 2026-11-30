import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Check,
  ChevronDown,
  ChevronUp,
  Copy,
  ExternalLink,
  RefreshCw,
  Send,
} from "lucide-react";
import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiError } from "~/shared/api/client";
import { Button, buttonClass } from "~/shared/ui/Button";
import { useCreateTelegramLinkToken } from "../api/actions";
import { userKeys } from "../api/keys";
import { meQueryOptions, useMyAccounts } from "../api/queries";
import type { TelegramLinkTokenResponse, UserAccount } from "../api/types";
import { QrCodeSvg } from "./QrCodeSvg";

interface TelegramLinkPanelProps {
  autoStart?: boolean;
  isAlreadyLinked?: boolean;
  onLinked?: () => void;
}

function telegramAccountKey(accounts: UserAccount[]): string | null {
  const acc = accounts.find((a) => a.provider === "telegram");
  if (!acc) return null;
  return `${acc.id ?? ""}:${acc.subject ?? ""}:${acc.createdAt ?? ""}`;
}

export function TelegramLinkPanel({
  autoStart = false,
  isAlreadyLinked = false,
  onLinked,
}: TelegramLinkPanelProps) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const createToken = useCreateTelegramLinkToken();
  const { data: accountsData } = useMyAccounts();

  const [token, setToken] = useState<TelegramLinkTokenResponse | null>(null);
  const [awaitingLink, setAwaitingLink] = useState(false);
  const [copied, setCopied] = useState(false);
  const [showAlt, setShowAlt] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const baselineRef = useRef<{
    hadTelegram: boolean;
    accountKey: string | null;
  } | null>(null);
  const autoStartedRef = useRef(false);

  const meQuery = useQuery({
    ...meQueryOptions(),
    refetchInterval: awaitingLink ? 3000 : false,
  });

  const generateToken = useCallback(async () => {
    setErrorMsg(null);
    setCopied(false);
    const currentAccounts = accountsData?.data ?? [];
    const currentMe = meQuery.data;
    baselineRef.current = {
      hadTelegram:
        isAlreadyLinked ||
        Boolean(currentMe?.linkedProviders?.includes("telegram")) ||
        currentAccounts.some((a) => a.provider === "telegram"),
      accountKey: telegramAccountKey(currentAccounts),
    };

    try {
      const res = await createToken.mutateAsync();
      setToken(res);
      setAwaitingLink(true);
    } catch (err) {
      setAwaitingLink(false);
      setErrorMsg(
        err instanceof ApiError
          ? (err.details[0]?.message ?? err.message)
          : t("auth.genericError"),
      );
    }
  }, [accountsData?.data, createToken, isAlreadyLinked, meQuery.data, t]);

  useEffect(() => {
    if (autoStart && !autoStartedRef.current) {
      autoStartedRef.current = true;
      void generateToken();
    }
  }, [autoStart, generateToken]);

  useEffect(() => {
    if (!awaitingLink || !baselineRef.current?.hadTelegram) return;
    if (meQuery.dataUpdatedAt === 0) return;
    void qc.invalidateQueries({ queryKey: userKeys.accounts() });
  }, [awaitingLink, meQuery.dataUpdatedAt, qc]);

  useEffect(() => {
    if (!awaitingLink || !baselineRef.current) return;
    const baseline = baselineRef.current;

    const freshLinked =
      !baseline.hadTelegram &&
      Boolean(meQuery.data?.linkedProviders?.includes("telegram"));

    const currentKey = telegramAccountKey(accountsData?.data ?? []);
    const relinked =
      baseline.hadTelegram &&
      currentKey !== null &&
      currentKey !== baseline.accountKey;

    if (freshLinked || relinked) {
      setAwaitingLink(false);
      void Promise.all([
        qc.invalidateQueries({ queryKey: userKeys.accounts() }),
        qc.invalidateQueries({ queryKey: userKeys.me() }),
      ]);
      onLinked?.();
    }
  }, [
    accountsData?.data,
    awaitingLink,
    meQuery.data?.linkedProviders,
    onLinked,
    qc,
  ]);

  async function handleCopy() {
    if (!token?.deepLinkUrl) return;
    setErrorMsg(null);
    try {
      await navigator.clipboard.writeText(token.deepLinkUrl);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      setErrorMsg(t("me.telegramCopyFailed"));
    }
  }

  return (
    <div className="flex flex-col gap-4">
      {errorMsg && (
        <div
          role="alert"
          className="rounded-lg bg-danger-bg px-3.5 py-2.5 text-sm font-medium text-danger-fg"
        >
          {errorMsg}
        </div>
      )}

      {!token?.deepLinkUrl ? (
        autoStart && createToken.isPending ? (
          <div
            role="status"
            aria-live="polite"
            className="rounded-lg border border-line bg-canvas px-4 py-3 text-center text-sm font-medium text-muted"
          >
            {t("me.telegramGenerating")}
          </div>
        ) : (
          <div className="flex items-center gap-3">
            <Button
              type="button"
              disabled={createToken.isPending}
              onClick={() => void generateToken()}
            >
              <Send aria-hidden className="size-4" />
              {createToken.isPending
                ? t("me.telegramGenerating")
                : t("me.telegramGenerate")}
            </Button>
          </div>
        )
      ) : (
        <div className="flex flex-col gap-4">
          <p className="text-sm text-muted">
            {token.botUsername
              ? t("me.telegramHint", { bot: `@${token.botUsername}` })
              : t("me.telegramHintNoBot")}
          </p>

          <a
            href={token.deepLinkUrl}
            target="_blank"
            rel="noopener noreferrer"
            className={`${buttonClass("primary")} w-full`}
          >
            <ExternalLink aria-hidden className="size-4" />
            {t("me.telegramOpenBot")}
          </a>

          {awaitingLink && (
            <p
              role="status"
              aria-live="polite"
              className="text-center text-xs font-medium text-muted"
            >
              {t("me.telegramWaiting")}
            </p>
          )}

          <div className="flex justify-center">
            <Button
              type="button"
              variant="ghost"
              disabled={createToken.isPending}
              onClick={() => void generateToken()}
              className="w-full sm:w-auto"
            >
              <RefreshCw aria-hidden className="size-4" />
              {t("me.telegramRegenerate")}
            </Button>
          </div>

          <div className="flex flex-col items-center gap-3 border-t border-line pt-3">
            <button
              type="button"
              aria-expanded={showAlt}
              onClick={() => setShowAlt((v) => !v)}
              className="inline-flex min-h-11 items-center gap-1.5 text-sm font-medium text-primary hover:underline"
            >
              {showAlt ? t("me.telegramHideAlt") : t("me.telegramShowAlt")}
              {showAlt ? (
                <ChevronUp aria-hidden className="size-4" />
              ) : (
                <ChevronDown aria-hidden className="size-4" />
              )}
            </button>

            {showAlt && (
              <div className="flex w-full flex-col items-center gap-3">
                <div className="overflow-hidden rounded-xl border border-line bg-surface p-2">
                  <QrCodeSvg
                    value={token.deepLinkUrl}
                    size={176}
                    label={t("me.telegramQrAlt")}
                  />
                </div>

                <Button
                  type="button"
                  variant="outline"
                  onClick={handleCopy}
                  className="w-full sm:w-auto"
                >
                  {copied ? (
                    <Check aria-hidden className="size-4" />
                  ) : (
                    <Copy aria-hidden className="size-4" />
                  )}
                  {copied ? t("me.telegramCopied") : t("me.telegramCopyLink")}
                </Button>
              </div>
            )}
          </div>

          <span className="sr-only" role="status" aria-live="polite">
            {copied ? t("me.telegramCopied") : ""}
          </span>
        </div>
      )}
    </div>
  );
}
