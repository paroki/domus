import { Check, Copy, Link2, MessageSquare, Unlink } from "lucide-react";
import { type FormEvent, useEffect, useId, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Badge } from "~/shared/ui/Badge";
import { Button } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import {
  useGenerateWhatsAppBindCode,
  useUnlinkWhatsAppGroup,
  useUpdateOrg,
} from "../api/actions";
import { resolveOrgError } from "../api/errors";
import type {
  OrganizationResponse,
  WhatsAppBindCodeResponse,
} from "../api/types";

export const WHATSAPP_PROMPT_MAX_LENGTH = 2000;

/** Count Unicode code points to match Go's `utf8.RuneCountInString`. */
export function countUnicodeCodePoints(value: string): number {
  return [...value].length;
}

export function formatCountdown(totalSeconds: number): string {
  const clamped = Math.max(0, Math.floor(totalSeconds));
  const minutes = Math.floor(clamped / 60);
  const seconds = clamped % 60;
  return `${String(minutes).padStart(2, "0")}:${String(seconds).padStart(2, "0")}`;
}

function formatLinkedTimestamp(iso?: string): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return new Intl.DateTimeFormat("id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(d);
}

interface OrgWhatsAppSectionProps {
  org: OrganizationResponse;
  canManageOrg: boolean;
  onError: (msg: string | null) => void;
}

export function OrgWhatsAppSection({
  org,
  canManageOrg,
  onError,
}: OrgWhatsAppSectionProps) {
  const { t } = useTranslation();
  const headingId = useId();
  const promptId = useId();
  const orgId = org.id ?? "";

  const generateBindCode = useGenerateWhatsAppBindCode(orgId);
  const unlinkGroup = useUnlinkWhatsAppGroup(orgId);
  const updateOrg = useUpdateOrg(orgId);

  const [bindCode, setBindCode] = useState<WhatsAppBindCodeResponse | null>(
    null,
  );
  const [remainingSeconds, setRemainingSeconds] = useState<number>(0);
  const [copied, setCopied] = useState(false);
  const [prompt, setPrompt] = useState(org.whatsappAgentPrompt ?? "");
  const [confirmUnlinkOpen, setConfirmUnlinkOpen] = useState(false);

  const copyTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const isLinked = Boolean(org.whatsappGroupJid);

  useEffect(() => {
    setPrompt(org.whatsappAgentPrompt ?? "");
  }, [org.whatsappAgentPrompt]);

  useEffect(() => {
    if (isLinked) {
      setBindCode(null);
      setRemainingSeconds(0);
    }
  }, [isLinked]);

  useEffect(() => {
    return () => {
      if (copyTimerRef.current) clearTimeout(copyTimerRef.current);
    };
  }, []);

  useEffect(() => {
    if (!bindCode?.expiresAt) {
      setRemainingSeconds(0);
      return;
    }

    const expiresAtMs = new Date(bindCode.expiresAt).getTime();
    if (Number.isNaN(expiresAtMs)) {
      setRemainingSeconds(0);
      return;
    }

    const updateRemaining = () => {
      const next = Math.max(0, Math.floor((expiresAtMs - Date.now()) / 1000));
      setRemainingSeconds(next);
    };

    updateRemaining();
    const interval = setInterval(updateRemaining, 1000);
    return () => clearInterval(interval);
  }, [bindCode?.expiresAt]);

  if (!canManageOrg) {
    return null;
  }

  const charCount = countUnicodeCodePoints(prompt);
  const isPromptTooLong = charCount > WHATSAPP_PROMPT_MAX_LENGTH;
  const isPromptDirty = prompt !== (org.whatsappAgentPrompt ?? "");
  const bindCommand =
    bindCode?.command ||
    (bindCode?.code ? `@Gabriel /link ${bindCode.code}` : "");

  async function handleGenerateBindCode() {
    onError(null);
    setCopied(false);
    try {
      const res = await generateBindCode.mutateAsync();
      setBindCode(res);
    } catch (err) {
      onError(resolveOrgError(err));
    }
  }

  async function handleCopyCommand() {
    if (!bindCommand) return;
    onError(null);
    try {
      await navigator.clipboard.writeText(bindCommand);
      setCopied(true);
      if (copyTimerRef.current) clearTimeout(copyTimerRef.current);
      copyTimerRef.current = setTimeout(() => setCopied(false), 2000);
    } catch (err) {
      onError(resolveOrgError(err));
    }
  }

  async function handleSavePrompt(e: FormEvent) {
    e.preventDefault();
    if (isPromptTooLong) {
      onError(t("org.whatsapp.promptTooLong"));
      return;
    }
    onError(null);
    try {
      await updateOrg.mutateAsync({ whatsappAgentPrompt: prompt });
    } catch (err) {
      onError(resolveOrgError(err));
    }
  }

  async function handleConfirmUnlink() {
    onError(null);
    try {
      await unlinkGroup.mutateAsync();
      setConfirmUnlinkOpen(false);
      setBindCode(null);
    } catch (err) {
      setConfirmUnlinkOpen(false);
      onError(resolveOrgError(err));
    }
  }

  return (
    <section aria-labelledby={headingId} className="mt-6">
      <Card className="p-4 sm:p-6">
        <div className="flex flex-wrap items-start justify-between gap-3 border-b border-line pb-4">
          <div className="space-y-1">
            <div className="flex flex-wrap items-center gap-2">
              <MessageSquare aria-hidden className="size-5 text-primary" />
              <h2 id={headingId} className="text-lg font-semibold text-fg">
                {t("org.whatsapp.title")}
              </h2>
              <Badge tone={isLinked ? "success" : "neutral"}>
                {isLinked
                  ? t("org.whatsapp.statusLinked")
                  : t("org.whatsapp.statusUnlinked")}
              </Badge>
            </div>
            <p className="text-sm text-muted">
              {t("org.whatsapp.description")}
            </p>
          </div>

          {isLinked && (
            <Button
              variant="outline"
              onClick={() => setConfirmUnlinkOpen(true)}
              disabled={unlinkGroup.isPending}
              className="min-h-11 w-full sm:min-h-10 sm:w-auto"
            >
              <Unlink aria-hidden className="size-4" />
              {t("org.whatsapp.unlinkButton")}
            </Button>
          )}
        </div>

        {!isLinked ? (
          <div className="mt-4 space-y-4">
            <div>
              <Button
                onClick={handleGenerateBindCode}
                disabled={generateBindCode.isPending || !orgId}
                className="w-full sm:w-auto"
              >
                <Link2 aria-hidden className="size-4" />
                {generateBindCode.isPending
                  ? t("org.whatsapp.generatingBindCode")
                  : bindCode
                    ? t("org.whatsapp.regenerateBindCode")
                    : t("org.whatsapp.generateBindCode")}
              </Button>
            </div>

            {bindCode && bindCommand && (
              <div className="space-y-3 rounded-lg border border-line bg-surface-subtle p-4">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <p className="text-sm font-medium text-fg">
                    {t("org.whatsapp.bindCommandLabel")}
                  </p>
                  <span
                    className={`text-xs font-medium ${
                      remainingSeconds > 0 ? "text-muted" : "text-danger"
                    }`}
                  >
                    {remainingSeconds > 0
                      ? t("org.whatsapp.countdownRemaining", {
                          time: formatCountdown(remainingSeconds),
                        })
                      : t("org.whatsapp.countdownExpired")}
                  </span>
                </div>

                <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
                  <code className="flex-1 rounded-md border border-line bg-surface px-3 py-2 font-mono text-sm text-fg">
                    {bindCommand}
                  </code>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={handleCopyCommand}
                    className="w-full sm:w-auto"
                  >
                    {copied ? (
                      <Check aria-hidden className="size-4" />
                    ) : (
                      <Copy aria-hidden className="size-4" />
                    )}
                    {copied
                      ? t("org.whatsapp.copiedCommand")
                      : t("org.whatsapp.copyCommand")}
                  </Button>
                </div>
              </div>
            )}
          </div>
        ) : (
          <div className="mt-4 space-y-4">
            {org.whatsappLinkedAt && (
              <p className="text-sm text-muted">
                {t("org.whatsapp.linkedAtLabel", {
                  date: formatLinkedTimestamp(org.whatsappLinkedAt),
                })}
              </p>
            )}

            <form onSubmit={handleSavePrompt} className="space-y-3">
              <div>
                <label
                  htmlFor={promptId}
                  className="mb-1.5 block text-sm font-medium text-fg"
                >
                  {t("org.whatsapp.promptLabel")}
                </label>
                <textarea
                  id={promptId}
                  rows={4}
                  value={prompt}
                  onChange={(e) => setPrompt(e.target.value)}
                  placeholder={t("org.whatsapp.promptPlaceholder")}
                  aria-invalid={isPromptTooLong}
                  className="w-full rounded-lg border border-line bg-surface px-3 py-2 text-base sm:text-sm text-fg placeholder:text-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
                />
                <div className="mt-1.5 flex flex-wrap items-center justify-between gap-2 text-xs">
                  <span className="text-muted">
                    {t("org.whatsapp.promptHelp")}
                  </span>
                  <span
                    className={
                      isPromptTooLong
                        ? "font-semibold text-danger"
                        : "text-muted"
                    }
                  >
                    {t("org.whatsapp.promptCounter", { count: charCount })}
                  </span>
                </div>
                {isPromptTooLong && (
                  <p className="mt-1 text-xs font-medium text-danger">
                    {t("org.whatsapp.promptTooLong")}
                  </p>
                )}
              </div>

              <div className="flex justify-end">
                <Button
                  type="submit"
                  disabled={
                    updateOrg.isPending || isPromptTooLong || !isPromptDirty
                  }
                  className="w-full sm:w-auto"
                >
                  {updateOrg.isPending
                    ? t("org.whatsapp.savingPrompt")
                    : t("org.whatsapp.savePrompt")}
                </Button>
              </div>
            </form>
          </div>
        )}
      </Card>

      <ConfirmDialog
        open={confirmUnlinkOpen}
        title={t("org.whatsapp.confirmUnlinkTitle")}
        description={t("org.whatsapp.confirmUnlinkDesc")}
        confirmLabel={t("org.whatsapp.confirmUnlinkAction")}
        pending={unlinkGroup.isPending}
        onCancel={() => setConfirmUnlinkOpen(false)}
        onConfirm={handleConfirmUnlink}
      />
    </section>
  );
}
