import { Mail, MessageCircle, Send } from "lucide-react";
import { type FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate, useSearchParams } from "react-router";
import { ApiError } from "~/shared/api/client";
import { openNativeOAuth } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { setAuthToken } from "~/shared/platform/authStorage";
import { isTauri } from "~/shared/platform/runtime";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { useRequestOTP, useVerifyOTP } from "../api/actions";
import { useAuthProviders } from "../api/queries";
import { ServerUrlSwitcher } from "../components/ServerUrlSwitcher";
import {
  type OtpChannel,
  providerLabel,
  resolveDefaultOtpChannel,
  resolveLoginOtpChannels,
  sanitizeRedirect,
} from "../model";
import type { Route } from "./+types/LoginPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("auth.title")} · Domus` }];
}

export default function LoginPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const redirectTo = sanitizeRedirect(params.get("redirect"));
  const initialInviteCode = (params.get("inviteCode") ?? "")
    .trim()
    .toLowerCase();

  const { data: authConfig, isLoading: isProvidersLoading } =
    useAuthProviders();
  const providers = authConfig?.providers ?? [];
  const otpChannels = resolveLoginOtpChannels(authConfig?.otpChannels);
  const defaultChannel = resolveDefaultOtpChannel(otpChannels);

  const requestOTP = useRequestOTP();
  const verifyOTP = useVerifyOTP();

  const [selectedChannel, setSelectedChannel] = useState<OtpChannel | null>(
    null,
  );
  const [step, setStep] = useState<"target" | "code">("target");
  const [target, setTarget] = useState("");
  const [code, setCode] = useState("");
  const [name, setName] = useState("");
  const [inviteCode, setInviteCode] = useState(initialInviteCode);
  const [showInviteField, setShowInviteField] = useState(
    Boolean(initialInviteCode),
  );
  const [cooldown, setCooldown] = useState(0);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const normalizedInviteCode = inviteCode.trim().toLowerCase();
  const activeChannel: OtpChannel | null =
    selectedChannel && otpChannels.includes(selectedChannel)
      ? selectedChannel
      : defaultChannel;

  useEffect(() => {
    if (cooldown <= 0) return;
    const timer = setTimeout(() => setCooldown((c) => c - 1), 1000);
    return () => clearTimeout(timer);
  }, [cooldown]);

  function handleSelectChannel(next: OtpChannel) {
    if (next === activeChannel) return;
    setSelectedChannel(next);
    setStep("target");
    setTarget("");
    setCode("");
    setCooldown(0);
    setErrorMsg(null);
  }

  async function handleRequestOTP(e: FormEvent) {
    e.preventDefault();
    if (!activeChannel) return;
    setErrorMsg(null);
    try {
      await requestOTP.mutateAsync({
        channel: activeChannel,
        target: target.trim(),
        inviteCode: normalizedInviteCode || undefined,
      });
      setStep("code");
      setCooldown(60);
    } catch (err) {
      setErrorMsg(err instanceof ApiError ? err.message : t("auth.sendingOtp"));
    }
  }

  async function handleVerifyOTP(e: FormEvent) {
    e.preventDefault();
    if (!activeChannel) return;
    setErrorMsg(null);
    try {
      const session = await verifyOTP.mutateAsync({
        channel: activeChannel,
        target: target.trim(),
        code: code.trim(),
        name: name.trim() || undefined,
        inviteCode: normalizedInviteCode || undefined,
      });
      if (session.token) {
        await setAuthToken(session.token);
      }
      navigate(redirectTo, { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        setErrorMsg(err.message);
      }
    }
  }

  const channelMeta: Record<
    OtpChannel,
    {
      tabLabel: string;
      inputLabel: string;
      inputType: "email" | "tel" | "text";
      autoComplete: string;
      placeholder: string;
      Icon: typeof Mail;
    }
  > = {
    email: {
      tabLabel: t("auth.channelEmail"),
      inputLabel: t("auth.emailLabel"),
      inputType: "email",
      autoComplete: "email",
      placeholder: t("auth.emailPlaceholder"),
      Icon: Mail,
    },
    whatsapp: {
      tabLabel: t("auth.channelWhatsapp"),
      inputLabel: t("auth.whatsappLabel"),
      inputType: "tel",
      autoComplete: "tel",
      placeholder: t("auth.whatsappPlaceholder"),
      Icon: MessageCircle,
    },
    telegram: {
      tabLabel: t("auth.channelTelegram"),
      inputLabel: t("auth.telegramLabel"),
      inputType: "text",
      autoComplete: "username",
      placeholder: t("auth.telegramPlaceholder"),
      Icon: Send,
    },
  };

  const activeMeta = activeChannel ? channelMeta[activeChannel] : null;
  const ChannelIcon = activeMeta?.Icon ?? Mail;

  return (
    <main className="flex min-h-dvh items-center justify-center bg-canvas px-4 pt-[calc(2.5rem+env(safe-area-inset-top))] pb-[calc(2.5rem+env(safe-area-inset-bottom))]">
      <Card className="w-full max-w-md p-6 sm:p-8">
        <div className="mb-6 flex flex-col items-center gap-2 text-center">
          <img
            src="/logo.svg"
            alt=""
            aria-hidden
            className="size-12 rounded-lg"
          />
          <h1 className="text-2xl font-bold text-fg">{t("auth.title")}</h1>
          <p className="text-sm text-muted">{t("auth.subtitle")}</p>
        </div>

        {providers.length > 0 && (
          <div className="mb-6 flex flex-col gap-2.5">
            {providers.map((provider) => {
              const oauthPath = `/api/auth/${encodeURIComponent(provider)}?redirect=${encodeURIComponent(redirectTo)}${normalizedInviteCode ? `&inviteCode=${encodeURIComponent(normalizedInviteCode)}` : ""}`;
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

            {otpChannels.length > 0 && (
              <div className="relative my-2 flex items-center justify-center">
                <span className="h-px w-full bg-line" />
                <span className="bg-surface px-3 text-xs font-medium text-muted">
                  {otpChannels.length === 1 && otpChannels[0] === "email"
                    ? t("auth.orEmail")
                    : t("auth.orOtp")}
                </span>
                <span className="h-px w-full bg-line" />
              </div>
            )}
          </div>
        )}

        {!isProvidersLoading &&
          providers.length === 0 &&
          otpChannels.length === 0 && (
            <div
              role="status"
              className="rounded-lg border border-line bg-canvas px-4 py-3 text-center text-sm text-muted"
            >
              {t("auth.noProvidersConfigured")}
            </div>
          )}

        {otpChannels.length > 1 && (
          <div
            role="tablist"
            aria-label="OTP Channel"
            className={`mb-5 grid ${otpChannels.length === 2 ? "grid-cols-2" : "grid-cols-3"} gap-1 rounded-lg bg-canvas p-1 border border-line`}
          >
            {otpChannels.map((ch) => {
              const meta = channelMeta[ch];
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
                  {meta.tabLabel}
                </button>
              );
            })}
          </div>
        )}

        {activeChannel && activeMeta && (
          <>
            {errorMsg && (
              <div
                role="alert"
                className="mb-4 rounded-lg bg-danger-bg px-3.5 py-2.5 text-sm font-medium text-danger-fg"
              >
                {errorMsg}
              </div>
            )}

            {step === "target" ? (
              <form onSubmit={handleRequestOTP} className="flex flex-col gap-4">
                <div className="flex flex-col gap-2">
                  {!showInviteField ? (
                    <button
                      type="button"
                      onClick={() => setShowInviteField(true)}
                      className="self-start text-xs font-medium text-primary hover:underline"
                    >
                      Punya kode undangan organisasi?
                    </button>
                  ) : (
                    <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                      Kode Undangan (opsional)
                      <input
                        type="text"
                        value={inviteCode}
                        onChange={(e) =>
                          setInviteCode(e.target.value.toLowerCase())
                        }
                        autoCapitalize="none"
                        autoCorrect="off"
                        spellCheck={false}
                        placeholder="Contoh: pkrbt1937 atau melayani"
                        className="h-11 rounded-lg border border-line bg-canvas px-3.5 font-mono text-sm text-fg placeholder:font-sans placeholder:text-muted"
                      />
                    </label>
                  )}
                  {normalizedInviteCode && activeChannel === "email" && (
                    <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                      Nama lengkap (untuk pengguna baru)
                      <input
                        type="text"
                        value={name}
                        onChange={(e) => setName(e.target.value)}
                        placeholder="Nama lengkap Anda"
                        className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-sm text-fg placeholder:text-muted"
                      />
                    </label>
                  )}
                </div>

                <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                  {activeMeta.inputLabel}
                  <input
                    type={activeMeta.inputType}
                    required
                    autoComplete={activeMeta.autoComplete}
                    value={target}
                    onChange={(e) => setTarget(e.target.value)}
                    placeholder={activeMeta.placeholder}
                    className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-sm text-fg placeholder:text-muted"
                  />
                </label>
                <Button
                  type="submit"
                  disabled={requestOTP.isPending}
                  className="w-full sm:w-auto"
                >
                  <ChannelIcon aria-hidden className="size-4" />
                  {requestOTP.isPending
                    ? t("auth.sendingOtp")
                    : t("auth.sendOtp")}
                </Button>
              </form>
            ) : (
              <form onSubmit={handleVerifyOTP} className="flex flex-col gap-4">
                <p className="text-sm text-muted">
                  {t("auth.otpSentTo", { target: target.trim() })}
                </p>
                <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                  {t("auth.otpLabel")}
                  <input
                    type="text"
                    inputMode="numeric"
                    pattern="[0-9]{6}"
                    maxLength={6}
                    required
                    autoComplete="one-time-code"
                    value={code}
                    onChange={(e) => setCode(e.target.value)}
                    placeholder={t("auth.otpPlaceholder")}
                    className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-center font-mono text-lg tracking-widest text-fg placeholder:text-muted"
                  />
                </label>
                <Button
                  type="submit"
                  disabled={verifyOTP.isPending}
                  className="w-full sm:w-auto"
                >
                  {verifyOTP.isPending
                    ? t("auth.verifyingOtp")
                    : t("auth.verifyOtp")}
                </Button>

                <div className="flex items-center justify-between text-sm">
                  <button
                    type="button"
                    onClick={() => {
                      setStep("target");
                      setCode("");
                      setErrorMsg(null);
                    }}
                    className="min-h-11 px-1 font-medium text-primary hover:underline"
                  >
                    {t("auth.changeEmail")}
                  </button>
                  <button
                    type="button"
                    disabled={cooldown > 0 || requestOTP.isPending}
                    onClick={handleRequestOTP}
                    className="min-h-11 px-1 font-medium text-primary hover:underline disabled:text-muted disabled:no-underline"
                  >
                    {cooldown > 0
                      ? t("auth.resendIn", { seconds: cooldown })
                      : t("auth.resendOtp")}
                  </button>
                </div>
              </form>
            )}
          </>
        )}
        <ServerUrlSwitcher variant="inline" />
      </Card>
    </main>
  );
}
