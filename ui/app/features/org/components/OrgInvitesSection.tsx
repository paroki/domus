import { Check, Copy, Link2, Plus } from "lucide-react";
import { useEffect, useId, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { resolveOrgError } from "../api/errors";
import type { OrgInviteResponse } from "../api/types";
import { computeInviteStatus, inviteStatusMeta } from "../model";

interface OrgInvitesSectionProps {
  orgId: string;
  invites: OrgInviteResponse[];
  isLoading: boolean;
  isRevoking: boolean;
  hasNextPage: boolean;
  isFetchingNextPage: boolean;
  onFetchNextPage: () => void;
  onRequestRevoke: (invite: OrgInviteResponse) => void;
  onError: (msg: string | null) => void;
}

export function OrgInvitesSection({
  orgId,
  invites,
  isLoading,
  isRevoking,
  hasNextPage,
  isFetchingNextPage,
  onFetchNextPage,
  onRequestRevoke,
  onError,
}: OrgInvitesSectionProps) {
  const { t } = useTranslation();
  const headingId = useId();
  const [copiedId, setCopiedId] = useState<string | null>(null);
  const copyTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    return () => {
      if (copyTimerRef.current) clearTimeout(copyTimerRef.current);
    };
  }, []);

  async function handleCopyInvite(inviteId: string, code: string) {
    onError(null);
    try {
      await navigator.clipboard.writeText(code);
      setCopiedId(inviteId);
      if (copyTimerRef.current) clearTimeout(copyTimerRef.current);
      copyTimerRef.current = setTimeout(() => setCopiedId(null), 2000);
    } catch (err) {
      onError(resolveOrgError(err));
    }
  }

  return (
    <section aria-labelledby={headingId}>
      <Card id="invites" className="flex flex-col gap-4 p-4 sm:p-6">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2">
            <Link2 aria-hidden className="size-5 text-primary" />
            <h2 id={headingId} className="text-lg font-semibold text-fg">
              {t("org.invitesTitle")}
            </h2>
          </div>
          <Link
            to={`/org/${orgId}/invites/new`}
            className={`${buttonClass("primary")} min-h-11 w-full sm:w-auto`}
          >
            <Plus aria-hidden className="size-4" />
            {t("org.createInvite")}
          </Link>
        </div>

        <span role="status" aria-live="polite" className="sr-only">
          {copiedId ? t("org.copied") : ""}
        </span>

        {isLoading ? (
          <p role="status" className="text-sm text-muted">
            {t("org.loadingInvites")}
          </p>
        ) : invites.length === 0 ? (
          <p className="text-sm text-muted">{t("org.noInvites")}</p>
        ) : (
          <ul className="divide-y divide-line">
            {invites.map((inv) => {
              const invId = inv.id ?? "";
              const invCode = inv.code ?? "";
              const status = computeInviteStatus({
                revokedAt: inv.revokedAt,
                expiresAt: inv.expiresAt ?? "",
                maxUses: inv.maxUses,
                usedCount: inv.usedCount ?? 0,
              });
              const meta = inviteStatusMeta(status);
              return (
                <li
                  key={invId}
                  className="flex flex-wrap items-center justify-between gap-3 py-3"
                >
                  <div className="flex min-w-0 flex-1 flex-col gap-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="rounded bg-canvas px-2 py-0.5 font-mono text-base font-bold tracking-wide text-fg">
                        {invCode}
                      </span>
                      <Badge tone={meta.tone}>{meta.label}</Badge>
                      <Badge tone="neutral">{inv.role}</Badge>
                    </div>
                    <p className="min-w-0 break-all text-xs text-muted">
                      {t("org.inviteUsageMeta", {
                        used: inv.usedCount ?? 0,
                        max: inv.maxUses != null ? ` / ${inv.maxUses}` : "",
                        expires: inv.expiresAt
                          ? new Date(inv.expiresAt).toLocaleString("id-ID")
                          : "-",
                      })}
                    </p>
                  </div>

                  <div className="flex flex-wrap gap-2">
                    <Button
                      variant="outline"
                      aria-label={`${t("org.copyCode")} ${invCode}`}
                      className="min-h-11 sm:min-h-10"
                      onClick={() => handleCopyInvite(invId, invCode)}
                    >
                      {copiedId === invId ? (
                        <>
                          <Check aria-hidden className="size-4" />
                          {t("org.copied")}
                        </>
                      ) : (
                        <>
                          <Copy aria-hidden className="size-4" />
                          {t("org.copyCode")}
                        </>
                      )}
                    </Button>
                    {status === "active" && (
                      <Button
                        variant="danger"
                        aria-label={`${t("org.revokeInvite")} ${invCode}`}
                        className="min-h-11 sm:min-h-10"
                        disabled={isRevoking}
                        onClick={() => onRequestRevoke(inv)}
                      >
                        {t("org.revokeInvite")}
                      </Button>
                    )}
                  </div>
                </li>
              );
            })}
          </ul>
        )}

        {hasNextPage && (
          <div className="flex justify-center pt-2">
            <Button
              variant="outline"
              disabled={isFetchingNextPage}
              onClick={onFetchNextPage}
              className="w-full sm:w-auto"
            >
              {t("org.loadMore")}
            </Button>
          </div>
        )}
      </Card>
    </section>
  );
}
