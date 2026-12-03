import {
  AlertTriangle,
  Building2,
  CheckCircle2,
  Mail,
  MessageCircle,
} from "lucide-react";
import { type FormEvent, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import { openNativeOAuth, useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { setAuthToken } from "~/shared/platform/authStorage";
import { isTauri } from "~/shared/platform/runtime";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { formatPhone, PhoneInput } from "~/shared/ui/PhoneInput";
import {
  type InviteOtpChannel,
  isPlaceholderEmail,
  resolveInviteOtpChannels,
} from "~/shared/util/auth";
import {
  useOrgRequestOTP,
  useOrgVerifyOTP,
  useRedeemOrgInvite,
} from "../api/actions";
import { resolveOrgError } from "../api/errors";
import { useOrgAuthProviders, useOrgInvitePreview } from "../api/queries";
import { inviteStatusMeta, jenisLabel, providerLabel } from "../model";
import type { Route } from "./+types/OrgJoinPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("org.joinTitle")} · Domus` }];
}

export default function OrgJoinPage() {
  const { t } = useTranslation();
  const { code: rawCode = "" } = useParams();
  const code = rawCode.replace(/\s+/g, "").toLowerCase();
  const navigate = useNavigate();

  const previewQuery = useOrgInvitePreview(code);
  const meQuery = useMe();
  const providersQuery = useOrgAuthProviders();

  const redeemInvite = useRedeemOrgInvite(code);
  const requestOTP = useOrgRequestOTP();
  const verifyOTP = useOrgVerifyOTP();

  const [entryCode, setEntryCode] = useState("");
  const [step, setStep] = useState<"target" | "code">("target");
  const [selectedChannel, setSelectedChannel] =
    useState<InviteOtpChannel | null>(null);
  const [target, setTarget] = useState("");
  const [otpCode, setOtpCode] = useState("");
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const preview = previewQuery.data;
  const me = meQuery.data;
  const providers = providersQuery.data?.providers ?? [];
  const inviteOtpChannels = resolveInviteOtpChannels(
    providersQuery.data?.otpChannels,
  );
  const activeChannel: InviteOtpChannel | null =
    selectedChannel && inviteOtpChannels.includes(selectedChannel)
      ? selectedChannel
      : (inviteOtpChannels[0] ?? null);

  function handleSelectChannel(ch: InviteOtpChannel) {
    if (ch === activeChannel) return;
    setSelectedChannel(ch);
    setTarget("");
    setOtpCode("");
    setStep("target");
    setErrorMsg(null);
  }

  async function handleRedeemAuthenticated() {
    if (!preview) return;
    setErrorMsg(null);
    try {
      await redeemInvite.mutateAsync();
      navigate(`/org/${preview.orgId}`, { replace: true });
    } catch (err) {
      setErrorMsg(resolveOrgError(err));
    }
  }

  async function handleRequestOTP(e: FormEvent) {
    e.preventDefault();
    if (!activeChannel) return;
    setErrorMsg(null);
    try {
      await requestOTP.mutateAsync({
        channel: activeChannel,
        target: target.trim(),
        inviteCode: code,
      });
      setStep("code");
    } catch (err) {
      setErrorMsg(resolveOrgError(err));
    }
  }

  async function handleVerifyOTP(e: FormEvent) {
    e.preventDefault();
    if (!preview || !activeChannel) return;
    setErrorMsg(null);
    try {
      const session = await verifyOTP.mutateAsync({
        channel: activeChannel,
        target: target.trim(),
        code: otpCode.trim(),
        inviteCode: code,
      });
      if (session.token) {
        await setAuthToken(session.token);
      }
      navigate(`/org/${preview.orgId}`, { replace: true });
    } catch (err) {
      setErrorMsg(resolveOrgError(err));
    }
  }

  const mainClass =
    "flex min-h-dvh items-center justify-center bg-canvas px-4 py-10 pt-[max(2.5rem,env(safe-area-inset-top))] pb-[max(2.5rem,env(safe-area-inset-bottom))] pl-[max(1rem,env(safe-area-inset-left))] pr-[max(1rem,env(safe-area-inset-right))]";

  function handleCodeEntrySubmit(e: FormEvent) {
    e.preventDefault();
    const norm = entryCode.replace(/\s+/g, "").toLowerCase();
    if (!norm) return;
    navigate(`/org/join/${encodeURIComponent(norm)}`);
  }

  if (!code) {
    return (
      <main className={mainClass}>
        <Card className="w-full max-w-md p-4 sm:p-6">
          <div className="mb-6 flex flex-col items-center gap-2 text-center">
            <span className="flex size-12 items-center justify-center rounded-xl bg-primary text-on-primary">
              <Building2 aria-hidden className="size-6" />
            </span>
            <h1 className="text-xl font-bold text-fg">{t("org.joinTitle")}</h1>
            <p className="text-sm text-muted">
              Masukkan kode undangan organisasi yang Anda terima dari pengurus.
            </p>
          </div>
          <form
            onSubmit={handleCodeEntrySubmit}
            className="flex flex-col gap-4"
          >
            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              Kode Undangan
              <input
                type="text"
                required
                value={entryCode}
                onChange={(e) =>
                  setEntryCode(e.target.value.replace(/\s+/g, "").toLowerCase())
                }
                autoCapitalize="none"
                autoCorrect="off"
                spellCheck={false}
                placeholder="Contoh: pkrbt1937 atau melayani"
                className="h-11 rounded-lg border border-line bg-canvas px-3.5 font-mono text-base sm:text-sm text-fg placeholder:font-sans placeholder:text-muted"
              />
            </label>
            <Button type="submit" className="w-full">
              Cek Kode Undangan
            </Button>
            <Link to="/" className={`${buttonClass("outline")} w-full`}>
              {t("org.backHome")}
            </Link>
          </form>
        </Card>
      </main>
    );
  }

  if (previewQuery.isLoading || meQuery.isLoading) {
    return (
      <main className={mainClass}>
        <p className="text-sm text-muted">Memuat undangan organisasi…</p>
      </main>
    );
  }

  if (previewQuery.isError || !preview) {
    return (
      <main className={mainClass}>
        <Card className="w-full max-w-md p-4 text-center sm:p-6">
          <AlertTriangle
            aria-hidden
            className="mx-auto mb-3 size-8 text-danger-fg"
          />
          <h1 className="text-lg font-bold text-fg">
            {t("org.invalidInviteTitle")}
          </h1>
          <p className="mt-1 text-sm text-muted">
            {resolveOrgError(previewQuery.error)}
          </p>
          <Link to="/" className={`${buttonClass("outline")} mt-5`}>
            {t("org.backHome")}
          </Link>
        </Card>
      </main>
    );
  }

  const statusMeta = inviteStatusMeta(preview.status ?? "");

  return (
    <main className={mainClass}>
      <Card className="w-full max-w-md p-4 sm:p-6">
        <div className="mb-6 flex flex-col items-center gap-2 text-center">
          <span className="flex size-12 items-center justify-center rounded-xl bg-primary text-on-primary">
            <Building2 aria-hidden className="size-6" />
          </span>
          <h1 className="text-xl font-bold text-fg">{preview.orgName}</h1>
          <p className="text-sm text-muted">{preview.parokiName}</p>
          <div className="mt-1 flex flex-wrap items-center justify-center gap-2">
            <Badge tone="neutral">{jenisLabel(preview.orgJenis ?? "")}</Badge>
            <Badge tone={statusMeta.tone}>{statusMeta.label}</Badge>
            <Badge tone="neutral">
              {preview.role === "admin"
                ? t("org.orgAdminBadge")
                : t("org.orgMemberBadge")}
            </Badge>
          </div>
          <p className="mt-1 text-xs text-muted">
            Berlaku hingga{" "}
            {preview.expiresAt
              ? new Date(preview.expiresAt).toLocaleString("id-ID")
              : "-"}
          </p>
        </div>

        {errorMsg && (
          <div
            role="alert"
            className="mb-4 rounded-lg bg-danger-bg px-3.5 py-2.5 text-sm font-medium text-danger-fg"
          >
            {errorMsg}
          </div>
        )}

        {!preview.valid ? (
          <div className="flex flex-col items-center gap-4 text-center">
            <p className="text-sm text-muted">
              Tautan undangan ini berstatus <strong>{statusMeta.label}</strong>{" "}
              dan tidak dapat digunakan lagi.
            </p>
            <Link to="/" className={buttonClass("outline")}>
              {t("org.backHome")}
            </Link>
          </div>
        ) : me ? (
          <div className="flex flex-col gap-4">
            <div className="rounded-lg border border-line bg-canvas p-3.5 text-sm text-fg">
              Masuk sebagai <strong>{me.name}</strong> (
              {isPlaceholderEmail(me.email)
                ? me.phone
                  ? formatPhone(me.phone)
                  : me.email
                : me.email}
              )
            </div>
            <Button
              disabled={redeemInvite.isPending}
              onClick={handleRedeemAuthenticated}
            >
              <CheckCircle2 aria-hidden className="size-4" />
              {redeemInvite.isPending
                ? t("org.joining")
                : t("org.joinButton", { orgName: preview.orgName })}
            </Button>
          </div>
        ) : (
          <div className="flex flex-col gap-5">
            {providers.length > 0 && (
              <div className="flex flex-col gap-2.5">
                {providers.map((provider) => {
                  const oauthPath = `/api/auth/${encodeURIComponent(provider)}?redirect=${encodeURIComponent(`/org/${preview.orgId}`)}&inviteCode=${encodeURIComponent(code)}`;
                  return (
                    <a
                      key={provider}
                      href={oauthPath}
                      onClick={(e) => {
                        if (!isTauri()) return;
                        e.preventDefault();
                        void openNativeOAuth(oauthPath);
                      }}
                      className={buttonClass("outline")}
                    >
                      {t("auth.continueWith", {
                        provider: providerLabel(provider),
                      })}
                    </a>
                  );
                })}
                {inviteOtpChannels.length > 0 && (
                  <div className="relative my-1 flex items-center justify-center">
                    <span className="h-px w-full bg-line" />
                    <span className="bg-surface px-3 text-xs font-medium text-muted">
                      {t("auth.orOtp")}
                    </span>
                    <span className="h-px w-full bg-line" />
                  </div>
                )}
              </div>
            )}

            {providers.length === 0 && inviteOtpChannels.length === 0 ? (
              <div
                role="status"
                className="rounded-lg border border-line bg-canvas px-4 py-3 text-center text-sm text-muted"
              >
                {t("auth.noProvidersConfigured")}
              </div>
            ) : activeChannel ? (
              <div>
                {inviteOtpChannels.length > 1 && (
                  <div
                    role="tablist"
                    aria-label="OTP Channel"
                    className="mb-4 grid grid-cols-2 gap-1 rounded-lg border border-line bg-canvas p-1"
                  >
                    {inviteOtpChannels.map((ch) => {
                      const isSelected = ch === activeChannel;
                      return (
                        <button
                          key={ch}
                          type="button"
                          role="tab"
                          aria-selected={isSelected}
                          onClick={() => handleSelectChannel(ch)}
                          className={`min-h-11 rounded-md px-3 py-1.5 text-xs font-semibold transition-colors ${
                            isSelected
                              ? "bg-primary text-on-primary"
                              : "text-muted hover:text-fg"
                          }`}
                        >
                          {ch === "whatsapp"
                            ? t("auth.channelWhatsapp")
                            : t("auth.channelEmail")}
                        </button>
                      );
                    })}
                  </div>
                )}

                {step === "target" ? (
                  <form
                    onSubmit={handleRequestOTP}
                    className="flex flex-col gap-3"
                  >
                    <div className="flex flex-col gap-1">
                      <label
                        htmlFor="join-target"
                        className="text-sm font-medium text-fg"
                      >
                        {activeChannel === "whatsapp"
                          ? t("auth.whatsappLabel")
                          : t("auth.emailLabel")}
                      </label>
                      {activeChannel === "whatsapp" ? (
                        <PhoneInput
                          id="join-target"
                          required
                          value={target}
                          onChange={setTarget}
                        />
                      ) : (
                        <input
                          id="join-target"
                          type="email"
                          required
                          value={target}
                          onChange={(e) => setTarget(e.target.value)}
                          placeholder={t("auth.emailPlaceholder")}
                          className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm text-fg"
                        />
                      )}
                    </div>
                    <Button type="submit" disabled={requestOTP.isPending}>
                      {activeChannel === "whatsapp" ? (
                        <MessageCircle aria-hidden className="size-4" />
                      ) : (
                        <Mail aria-hidden className="size-4" />
                      )}
                      {requestOTP.isPending
                        ? t("auth.sendingOtp")
                        : t("auth.sendOtp")}
                    </Button>
                  </form>
                ) : (
                  <form
                    onSubmit={handleVerifyOTP}
                    className="flex flex-col gap-3"
                  >
                    <p className="text-sm text-muted">
                      {t("auth.otpSentTo", { target: target.trim() })}
                    </p>
                    <label className="flex flex-col gap-1 text-sm font-medium text-fg">
                      {t("auth.otpLabel")}
                      <input
                        type="text"
                        inputMode="numeric"
                        pattern="[0-9]{6}"
                        maxLength={6}
                        required
                        value={otpCode}
                        onChange={(e) => setOtpCode(e.target.value)}
                        placeholder={t("auth.otpPlaceholder")}
                        className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm tracking-widest text-fg"
                      />
                    </label>
                    <Button type="submit" disabled={verifyOTP.isPending}>
                      {verifyOTP.isPending
                        ? t("org.joining")
                        : t("org.joinButton", { orgName: preview.orgName })}
                    </Button>
                    <Button
                      variant="ghost"
                      onClick={() => {
                        setStep("target");
                        setOtpCode("");
                      }}
                    >
                      {t("auth.changeEmail")}
                    </Button>
                  </form>
                )}
              </div>
            ) : null}
          </div>
        )}
      </Card>
    </main>
  );
}
