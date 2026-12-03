import {
  AlertCircle,
  ChevronDown,
  KeyRound,
  Mail,
  MessageCircle,
  Send,
  Ticket,
} from "lucide-react";
import {
  type FormEvent,
  type KeyboardEvent,
  useEffect,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { useNavigate, useSearchParams } from "react-router";
import { ApiError } from "~/shared/api/client";
import { openNativeOAuth } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { setAuthToken } from "~/shared/platform/authStorage";
import {
  isIosDevice,
  isStandalonePwa,
  isTauri,
} from "~/shared/platform/runtime";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { formatPhone, PhoneInput } from "~/shared/ui/PhoneInput";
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

function ProviderIcon({ provider }: { provider: string }) {
  if (provider.toLowerCase() === "google") {
    return (
      <svg aria-hidden viewBox="0 0 24 24" className="size-4 shrink-0">
        <path
          fill="#4285F4"
          d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.06 5.06 0 0 1-2.2 3.32v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.1z"
        />
        <path
          fill="#34A853"
          d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"
        />
        <path
          fill="#FBBC05"
          d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"
        />
        <path
          fill="#EA4335"
          d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"
        />
      </svg>
    );
  }
  return <KeyRound aria-hidden className="size-4 shrink-0" />;
}

export function shouldDemoteOAuthInIosStandalone(
  iosStandalone: boolean,
  otpChannelCount: number,
): boolean {
  return iosStandalone && otpChannelCount > 0;
}

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("auth.title")} · Domus` }];
}

export default function LoginPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const redirectTo = sanitizeRedirect(params.get("redirect"));
  const initialInviteCode = (params.get("inviteCode") ?? "")
    .replace(/\s+/g, "")
    .toLowerCase();

  const {
    data: authConfig,
    isLoading: isProvidersLoading,
    isError: isProvidersError,
    refetch: refetchProviders,
  } = useAuthProviders();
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
  const prevStepRef = useRef(step);
  const targetInputRef = useRef<HTMLInputElement>(null);
  const codeInputRef = useRef<HTMLInputElement>(null);
  const tabRefs = useRef<Partial<Record<OtpChannel, HTMLButtonElement | null>>>(
    {},
  );

  const normalizedInviteCode = inviteCode.replace(/\s+/g, "").toLowerCase();
  const activeChannel: OtpChannel | null =
    selectedChannel && otpChannels.includes(selectedChannel)
      ? selectedChannel
      : defaultChannel;

  useEffect(() => {
    if (cooldown <= 0) return;
    const timer = setTimeout(() => setCooldown((c) => c - 1), 1000);
    return () => clearTimeout(timer);
  }, [cooldown]);

  useEffect(() => {
    if (prevStepRef.current === step) return;
    prevStepRef.current = step;
    if (step === "code") {
      codeInputRef.current?.focus();
    } else {
      targetInputRef.current?.focus();
    }
  }, [step]);

  function handleSelectChannel(next: OtpChannel) {
    if (next === activeChannel) return;
    setSelectedChannel(next);
    setStep("target");
    setCode("");
    setCooldown(0);
    setErrorMsg(null);
  }

  function handleTabKeyDown(
    e: KeyboardEvent<HTMLButtonElement>,
    index: number,
  ) {
    if (otpChannels.length < 2) return;
    let nextIndex: number | null = null;
    if (e.key === "ArrowRight") {
      nextIndex = (index + 1) % otpChannels.length;
    } else if (e.key === "ArrowLeft") {
      nextIndex = (index - 1 + otpChannels.length) % otpChannels.length;
    } else if (e.key === "Home") {
      nextIndex = 0;
    } else if (e.key === "End") {
      nextIndex = otpChannels.length - 1;
    }
    if (nextIndex === null) return;
    e.preventDefault();
    const nextChannel = otpChannels[nextIndex];
    if (!nextChannel) return;
    handleSelectChannel(nextChannel);
    tabRefs.current[nextChannel]?.focus();
  }

  async function sendOtp() {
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
      setErrorMsg(
        err instanceof ApiError ? err.message : t("auth.genericError"),
      );
    }
  }

  function handleRequestOTP(e: FormEvent) {
    e.preventDefault();
    void sendOtp();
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
      setErrorMsg(
        err instanceof ApiError ? err.message : t("auth.genericError"),
      );
      requestAnimationFrame(() => codeInputRef.current?.select());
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
      hint?: string;
      otpCheckHint: string;
      Icon: typeof Mail;
    }
  > = {
    email: {
      tabLabel: t("auth.channelEmail"),
      inputLabel: t("auth.emailLabel"),
      inputType: "email",
      autoComplete: "email",
      placeholder: t("auth.emailPlaceholder"),
      otpCheckHint: t("auth.otpCheckHintEmail"),
      Icon: Mail,
    },
    whatsapp: {
      tabLabel: t("auth.channelWhatsapp"),
      inputLabel: t("auth.whatsappLabel"),
      inputType: "tel",
      autoComplete: "tel",
      placeholder: t("auth.whatsappPlaceholder"),
      otpCheckHint: t("auth.otpCheckHintWhatsapp"),
      Icon: MessageCircle,
    },
    telegram: {
      tabLabel: t("auth.channelTelegram"),
      inputLabel: t("auth.telegramLabel"),
      inputType: "text",
      autoComplete: "off",
      placeholder: t("auth.telegramPlaceholder"),
      hint: t("auth.telegramHint"),
      otpCheckHint: t("auth.otpCheckHintTelegram"),
      Icon: Send,
    },
  };

  const inputBaseClass =
    "h-11 rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted transition-colors focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 aria-[invalid=true]:border-danger sm:text-sm";

  const activeMeta = activeChannel ? channelMeta[activeChannel] : null;
  const ChannelIcon = activeMeta?.Icon ?? Mail;
  const targetDescribedBy =
    [errorMsg ? "login-error" : null, activeMeta?.hint ? "target-hint" : null]
      .filter(Boolean)
      .join(" ") || undefined;

  const otpFormContent = activeChannel && activeMeta && (
    <>
      {errorMsg && (
        <div
          id="login-error"
          role="alert"
          className="mb-4 flex items-start gap-2.5 rounded-lg border border-danger-border bg-danger-bg px-3.5 py-2.5 text-sm font-medium text-danger-fg"
        >
          <AlertCircle aria-hidden className="mt-0.5 size-4 shrink-0" />
          <span>{errorMsg}</span>
        </div>
      )}

      {step === "target" ? (
        <form onSubmit={handleRequestOTP} className="flex flex-col gap-4">
          <div className="flex flex-col gap-1.5">
            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="login-target"
                className="text-sm font-medium text-fg"
              >
                {activeMeta.inputLabel}
              </label>
              {activeChannel === "whatsapp" ? (
                <PhoneInput
                  id="login-target"
                  inputRef={targetInputRef}
                  required
                  aria-invalid={Boolean(errorMsg)}
                  aria-describedby={targetDescribedBy}
                  value={target}
                  onChange={(val) => {
                    setTarget(val);
                    if (errorMsg) setErrorMsg(null);
                  }}
                />
              ) : (
                <input
                  id="login-target"
                  ref={targetInputRef}
                  type={activeMeta.inputType}
                  required
                  autoComplete={activeMeta.autoComplete}
                  aria-invalid={Boolean(errorMsg)}
                  aria-describedby={targetDescribedBy}
                  value={target}
                  onChange={(e) => {
                    setTarget(e.target.value);
                    if (errorMsg) setErrorMsg(null);
                  }}
                  placeholder={activeMeta.placeholder}
                  className={inputBaseClass}
                />
              )}
            </div>
            {activeMeta.hint && (
              <p
                id="target-hint"
                className="text-xs leading-relaxed text-muted"
              >
                {activeMeta.hint}
              </p>
            )}
          </div>

          <Button
            type="submit"
            disabled={requestOTP.isPending}
            className="w-full"
          >
            {requestOTP.isPending ? t("auth.sendingOtp") : t("auth.sendOtp")}
          </Button>
        </form>
      ) : (
        <form onSubmit={handleVerifyOTP} className="flex flex-col gap-4">
          <div className="flex items-center justify-between gap-3 rounded-lg border border-line bg-canvas px-3.5 py-2.5">
            <div className="flex min-w-0 items-center gap-2.5">
              <span className="flex size-8 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary">
                <ChannelIcon aria-hidden className="size-4" />
              </span>
              <div role="status" aria-live="polite" className="min-w-0">
                <p className="text-xs font-medium text-muted">
                  {activeMeta.tabLabel}
                </p>
                <p className="truncate text-sm font-semibold text-fg">
                  {activeChannel === "whatsapp"
                    ? formatPhone(target) || target.trim()
                    : target.trim()}
                </p>
              </div>
            </div>
            <button
              type="button"
              disabled={verifyOTP.isPending}
              onClick={() => {
                setStep("target");
                setCode("");
                setErrorMsg(null);
              }}
              className="inline-flex min-h-11 shrink-0 cursor-pointer items-center rounded-md px-2.5 text-xs font-semibold text-primary transition-colors hover:bg-primary/10 disabled:cursor-not-allowed disabled:text-muted disabled:hover:bg-transparent"
            >
              {t("auth.changeEmail")}
            </button>
          </div>

          <div className="flex flex-col gap-1.5">
            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("auth.otpLabel")}
              <input
                ref={codeInputRef}
                type="text"
                inputMode="numeric"
                pattern="[0-9]{6}"
                maxLength={6}
                required
                autoComplete="one-time-code"
                aria-invalid={Boolean(errorMsg)}
                aria-describedby={
                  errorMsg ? "login-error otp-check-hint" : "otp-check-hint"
                }
                value={code}
                onChange={(e) => {
                  setCode(e.target.value.replace(/\D/g, ""));
                  if (errorMsg) setErrorMsg(null);
                }}
                placeholder={t("auth.otpPlaceholder")}
                className="h-12 rounded-lg border border-line bg-canvas px-3.5 text-center font-mono text-lg tracking-widest tabular-nums text-fg placeholder:text-muted transition-colors focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 aria-[invalid=true]:border-danger"
              />
            </label>
            <p
              id="otp-check-hint"
              className="text-xs leading-relaxed text-muted"
            >
              {activeMeta.otpCheckHint}
            </p>
          </div>

          <Button
            type="submit"
            disabled={verifyOTP.isPending}
            className="w-full"
          >
            {verifyOTP.isPending ? t("auth.verifyingOtp") : t("auth.verifyOtp")}
          </Button>

          <div className="flex justify-center">
            <button
              type="button"
              disabled={cooldown > 0 || requestOTP.isPending}
              onClick={() => void sendOtp()}
              className="inline-flex min-h-11 cursor-pointer items-center rounded-md px-3 text-sm font-medium tabular-nums text-primary transition-colors hover:underline disabled:cursor-not-allowed disabled:text-muted disabled:no-underline"
            >
              {cooldown > 0
                ? t("auth.resendIn", { seconds: cooldown })
                : t("auth.resendOtp")}
            </button>
          </div>
        </form>
      )}
    </>
  );

  const hasAnyAuthMethod = providers.length > 0 || otpChannels.length > 0;
  const iosStandalone = !isTauri() && isStandalonePwa() && isIosDevice();
  const demoteOAuth = shouldDemoteOAuthInIosStandalone(
    iosStandalone,
    otpChannels.length,
  );
  const oauthBlock =
    providers.length > 0 && step === "target" ? (
      <div className="flex flex-col gap-2.5">
        {iosStandalone ? (
          <p
            role="note"
            className="rounded-lg border border-amber-500/30 bg-amber-500/10 px-3 py-2 text-xs text-fg"
          >
            {t("auth.iosStandaloneOauthWarning")}
          </p>
        ) : null}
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
              <ProviderIcon provider={provider} />
              {t("auth.continueWith", {
                provider: providerLabel(provider),
              })}
            </a>
          );
        })}
      </div>
    ) : null;

  return (
    <main className="flex min-h-dvh items-center justify-center bg-canvas px-4 pt-[calc(2.5rem+env(safe-area-inset-top))] pb-[calc(2.5rem+env(safe-area-inset-bottom))]">
      <Card
        aria-busy={isProvidersLoading}
        className="w-full max-w-md p-6 sm:p-8"
      >
        <div className="mb-7 flex flex-col items-center gap-2 text-center">
          <img
            src="/logo.svg"
            alt=""
            aria-hidden
            width={48}
            height={48}
            className="size-12 rounded-lg"
          />
          <h1 className="mt-1 text-2xl font-bold tracking-tight text-balance text-fg">
            {t("auth.title")}
          </h1>
          <p className="text-sm text-pretty text-muted">{t("auth.subtitle")}</p>
        </div>

        {isProvidersLoading && (
          <div role="status" className="flex flex-col gap-3.5">
            <span className="sr-only">{t("auth.loading")}</span>
            <div className="h-11 animate-pulse rounded-lg bg-surface-2 motion-reduce:animate-none" />
            <div className="my-1 h-4 animate-pulse rounded bg-surface-2/60 motion-reduce:animate-none" />
            <div className="h-11 animate-pulse rounded-lg bg-surface-2 motion-reduce:animate-none" />
            <div className="h-11 animate-pulse rounded-lg bg-surface-2 motion-reduce:animate-none" />
            <div className="h-11 animate-pulse rounded-lg bg-surface-2 motion-reduce:animate-none" />
          </div>
        )}

        {!isProvidersLoading && isProvidersError && (
          <div
            role="alert"
            className="flex flex-col items-center gap-3 rounded-lg border border-danger-border bg-danger-bg px-4 py-4 text-center text-sm text-danger-fg"
          >
            <p>{t("auth.providersError")}</p>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => void refetchProviders()}
            >
              {t("auth.retry")}
            </Button>
          </div>
        )}

        {!isProvidersLoading && !isProvidersError && !hasAnyAuthMethod && (
          <div
            role="status"
            className="rounded-lg border border-line bg-canvas px-4 py-3 text-center text-sm text-muted"
          >
            {t("auth.noProvidersConfigured")}
          </div>
        )}

        {!isProvidersLoading && !isProvidersError && hasAnyAuthMethod && (
          <div className="flex flex-col gap-5">
            {!demoteOAuth ? oauthBlock : null}

            {!demoteOAuth &&
              providers.length > 0 &&
              otpChannels.length > 0 &&
              step === "target" && (
                <div className="flex items-center gap-3">
                  <span className="h-px flex-1 bg-line" />
                  <span className="shrink-0 text-xs font-medium text-muted">
                    {otpChannels.length === 1 && otpChannels[0] === "email"
                      ? t("auth.orEmail")
                      : t("auth.orOtp")}
                  </span>
                  <span className="h-px flex-1 bg-line" />
                </div>
              )}

            {otpChannels.length > 0 && (
              <div className="flex flex-col gap-4">
                {otpChannels.length > 1 && step === "target" && (
                  <div
                    role="tablist"
                    aria-label={t("auth.otpChannelTabsLabel")}
                    className={`grid ${otpChannels.length === 2 ? "grid-cols-2" : "grid-cols-3"} gap-1 rounded-lg border border-line bg-canvas p-1`}
                  >
                    {otpChannels.map((ch, idx) => {
                      const meta = channelMeta[ch];
                      const TabIcon = meta.Icon;
                      const isSelected = ch === activeChannel;
                      return (
                        <button
                          key={ch}
                          ref={(el) => {
                            tabRefs.current[ch] = el;
                          }}
                          id={`otp-tab-${ch}`}
                          type="button"
                          role="tab"
                          aria-selected={isSelected}
                          aria-controls="otp-panel"
                          tabIndex={isSelected ? 0 : -1}
                          disabled={requestOTP.isPending}
                          onClick={() => handleSelectChannel(ch)}
                          onKeyDown={(e) => handleTabKeyDown(e, idx)}
                          className={`inline-flex min-h-11 min-w-0 cursor-pointer items-center justify-center gap-1.5 rounded-md px-2 py-1.5 text-xs font-semibold transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 sm:px-3 ${
                            isSelected
                              ? "bg-primary text-on-primary"
                              : "text-muted hover:text-fg"
                          }`}
                        >
                          <TabIcon aria-hidden className="size-3.5 shrink-0" />
                          <span className="truncate">{meta.tabLabel}</span>
                        </button>
                      );
                    })}
                  </div>
                )}

                {otpChannels.length > 1 &&
                step === "target" &&
                activeChannel ? (
                  <div
                    id="otp-panel"
                    role="tabpanel"
                    aria-labelledby={`otp-tab-${activeChannel}`}
                  >
                    {otpFormContent}
                  </div>
                ) : (
                  otpFormContent
                )}
              </div>
            )}

            {demoteOAuth && oauthBlock ? (
              <details className="rounded-lg border border-line bg-canvas/50 p-3">
                <summary className="cursor-pointer text-xs font-medium text-muted">
                  {t("auth.iosStandaloneOauthToggle")}
                </summary>
                <div className="mt-3">{oauthBlock}</div>
              </details>
            ) : null}

            {step === "target" && (
              <div className="border-t border-line pt-4">
                <button
                  type="button"
                  aria-expanded={showInviteField}
                  aria-controls="invite-code-panel"
                  onClick={() => setShowInviteField((v) => !v)}
                  className="flex min-h-11 w-full cursor-pointer items-center justify-between gap-2 rounded-lg px-1 text-left text-xs font-medium text-muted transition-colors hover:text-fg"
                >
                  <span className="inline-flex items-center gap-2">
                    <Ticket
                      aria-hidden
                      className="size-3.5 shrink-0 text-primary"
                    />
                    {t("auth.hasInviteCode")}
                  </span>
                  <ChevronDown
                    aria-hidden
                    className={`size-4 shrink-0 transition-transform motion-reduce:transition-none ${showInviteField ? "rotate-180" : ""}`}
                  />
                </button>

                {showInviteField && (
                  <div
                    id="invite-code-panel"
                    className="mt-3 flex flex-col gap-3 rounded-lg border border-line bg-canvas p-3.5"
                  >
                    <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                      {t("auth.inviteCodeLabel")}
                      <input
                        type="text"
                        value={inviteCode}
                        onChange={(e) => {
                          setInviteCode(
                            e.target.value.replace(/\s+/g, "").toLowerCase(),
                          );
                          if (errorMsg) setErrorMsg(null);
                        }}
                        autoCapitalize="none"
                        autoCorrect="off"
                        spellCheck={false}
                        placeholder={t("auth.inviteCodePlaceholder")}
                        className={`${inputBaseClass} bg-surface font-mono placeholder:font-sans`}
                      />
                    </label>
                    {normalizedInviteCode && (
                      <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                        {t("auth.fullNameNewUserLabel")}
                        <input
                          type="text"
                          autoComplete="name"
                          value={name}
                          onChange={(e) => {
                            setName(e.target.value);
                            if (errorMsg) setErrorMsg(null);
                          }}
                          placeholder={t("auth.fullNamePlaceholder")}
                          className={`${inputBaseClass} bg-surface`}
                        />
                      </label>
                    )}
                  </div>
                )}
              </div>
            )}
          </div>
        )}

        <ServerUrlSwitcher
          variant="inline"
          onServerChange={() => {
            setStep("target");
            setCode("");
            setCooldown(0);
            setErrorMsg(null);
          }}
        />
      </Card>
    </main>
  );
}
