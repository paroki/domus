import {
  AlertCircle,
  ArrowLeft,
  ArrowRight,
  KeyRound,
  MessageCircle,
  Ticket,
  UserCheck,
} from "lucide-react";
import { type FormEvent, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate, useSearchParams } from "react-router";
import { ApiError } from "~/shared/api/client";
import { resolveApiUrl } from "~/shared/api/serverUrl";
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
import {
  useRequestOTP,
  useValidateInviteCode,
  useVerifyOTP,
} from "../api/actions";
import { USER_ERRORS } from "../api/errors";
import { useAuthProviders } from "../api/queries";
import { ServerUrlSwitcher } from "../components/ServerUrlSwitcher";
import { providerLabel, sanitizeRedirect } from "../model";
import type { Route } from "./+types/LoginPage";

type WizardStep = "path" | "auth";
type UserPathType = "new" | "existing";

const INVITE_STATUS_ERROR_CODES: Record<string, string> = {
  revoked: "ORG_INVITE_REVOKED",
  expired: "ORG_INVITE_EXPIRED",
  exhausted: "ORG_INVITE_MAX_USES_REACHED",
};

function ProviderIcon({ provider }: { provider: string }) {
  switch (provider.toLowerCase()) {
    case "google":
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
    case "github":
      return (
        <svg
          aria-hidden
          viewBox="0 0 24 24"
          fill="currentColor"
          className="size-4 shrink-0"
        >
          <path d="M12 1.27a11 11 0 0 0-3.48 21.46c.55.09.73-.24.73-.53v-1.85c-3.03.66-3.67-1.45-3.67-1.45-.5-1.29-1.21-1.63-1.21-1.63-.99-.68.07-.67.07-.67 1.09.08 1.67 1.12 1.67 1.12.97 1.67 2.54 1.19 3.16.91.1-.71.38-1.19.69-1.46-2.42-.28-4.96-1.21-4.96-5.4 0-1.19.42-2.16 1.12-2.92-.11-.28-.49-1.4.11-2.91 0 0 .92-.29 3 1.12a10.4 10.4 0 0 1 5.5 0c2.08-1.41 3-1.12 3-1.12.6 1.51.22 2.63.11 2.91.7.76 1.12 1.73 1.12 2.92 0 4.2-2.55 5.12-4.98 5.39.39.34.74 1.01.74 2.03v3.01c0 .29.19.63.74.53A11 11 0 0 0 12 1.27z" />
        </svg>
      );
    default:
      return <KeyRound aria-hidden className="size-4 shrink-0" />;
  }
}

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("auth.title")} · Domus` }];
}

export default function LoginPage(_props: Route.ComponentProps) {
  return <LoginWizard />;
}

export function LoginWizard({
  initialStep = "path",
  initialPath,
}: {
  initialStep?: WizardStep;
  initialPath?: UserPathType;
}) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const redirectTo = sanitizeRedirect(params.get("redirect"));
  const initialInviteCode = params.get("inviteCode") ?? "";

  const {
    data: authConfig,
    isLoading: isProvidersLoading,
    isError: isProvidersError,
    refetch: refetchProviders,
  } = useAuthProviders();
  const oauthProviders = (authConfig?.providers ?? []).filter((p) => {
    const normalized = p.trim().toLowerCase();
    return normalized === "google" || normalized === "github";
  });
  const hasWhatsappOtp =
    authConfig?.otpChannels?.some(
      (ch) => ch.trim().toLowerCase() === "whatsapp",
    ) ?? false;
  const hasAnyAuthMethod = hasWhatsappOtp || oauthProviders.length > 0;

  const validateInviteCode = useValidateInviteCode();
  const requestOTP = useRequestOTP();
  const verifyOTP = useVerifyOTP();

  const isInviteMode = Boolean(initialInviteCode.trim());
  const [wizardStep, setWizardStep] = useState<WizardStep>(initialStep);
  const [userPath, setUserPath] = useState<UserPathType | null>(
    initialPath ?? (isInviteMode ? "new" : null),
  );
  const [otpStep, setOtpStep] = useState<"target" | "code">("target");
  const [target, setTarget] = useState("");
  const [code, setCode] = useState("");
  const [inviteCode, setInviteCode] = useState(initialInviteCode);
  const [cooldown, setCooldown] = useState(0);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const prevWizardStepRef = useRef(wizardStep);
  const prevOtpStepRef = useRef(otpStep);
  const inviteInputRef = useRef<HTMLInputElement>(null);
  const targetInputRef = useRef<HTMLInputElement>(null);
  const codeInputRef = useRef<HTMLInputElement>(null);

  const normalizedInviteCode = inviteCode.replace(/\s+/g, "").toLowerCase();
  const effectiveInviteCode = userPath === "new" ? normalizedInviteCode : "";

  useEffect(() => {
    if (cooldown <= 0) return;
    const timer = setTimeout(() => setCooldown((c) => c - 1), 1000);
    return () => clearTimeout(timer);
  }, [cooldown]);

  useEffect(() => {
    if (prevWizardStepRef.current === wizardStep) return;
    prevWizardStepRef.current = wizardStep;
    if (wizardStep === "auth") {
      if (otpStep === "code") {
        codeInputRef.current?.focus();
      } else {
        targetInputRef.current?.focus();
      }
    } else if (userPath === "new") {
      inviteInputRef.current?.focus();
    }
  }, [wizardStep, otpStep, userPath]);

  useEffect(() => {
    if (prevOtpStepRef.current === otpStep) return;
    prevOtpStepRef.current = otpStep;
    if (wizardStep !== "auth") return;
    if (otpStep === "code") {
      codeInputRef.current?.focus();
    } else {
      targetInputRef.current?.focus();
    }
  }, [otpStep, wizardStep]);

  function handleSelectPath(next: UserPathType) {
    setErrorMsg(null);
    if (next === "existing") {
      setUserPath("existing");
      setWizardStep("auth");
      return;
    }
    setUserPath("new");
    requestAnimationFrame(() => inviteInputRef.current?.focus());
  }

  async function handleContinueFromInvite(e: FormEvent) {
    e.preventDefault();
    if (!normalizedInviteCode) {
      setErrorMsg(t("auth.inviteCodeRequired"));
      inviteInputRef.current?.focus();
      return;
    }
    setErrorMsg(null);
    try {
      const preview =
        await validateInviteCode.mutateAsync(normalizedInviteCode);
      if (!preview.valid) {
        const codeKey =
          INVITE_STATUS_ERROR_CODES[preview.status ?? ""] ??
          "ORG_INVITE_NOT_FOUND";
        setErrorMsg(USER_ERRORS[codeKey] ?? t("auth.genericError"));
        inviteInputRef.current?.focus();
        return;
      }
      setUserPath("new");
      setWizardStep("auth");
    } catch (err) {
      setErrorMsg(
        err instanceof ApiError ? err.message : t("auth.genericError"),
      );
      inviteInputRef.current?.focus();
    }
  }

  function handleBackToPath() {
    if (requestOTP.isPending || verifyOTP.isPending) return;
    setWizardStep("path");
    setUserPath(isInviteMode ? "new" : null);
    setOtpStep("target");
    setCode("");
    setErrorMsg(null);
  }

  async function sendOtp() {
    setErrorMsg(null);
    try {
      await requestOTP.mutateAsync({
        channel: "whatsapp",
        target: target.trim(),
        inviteCode: effectiveInviteCode || undefined,
      });
      setOtpStep("code");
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
    setErrorMsg(null);
    try {
      const session = await verifyOTP.mutateAsync({
        channel: "whatsapp",
        target: target.trim(),
        code: code.trim(),
        inviteCode: effectiveInviteCode || undefined,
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

  const inputBaseClass =
    "h-11 rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted transition-colors focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 aria-[invalid=true]:border-danger sm:text-sm";

  const errorBanner = errorMsg ? (
    <div
      id="login-error"
      role="alert"
      className="flex items-start gap-2.5 rounded-lg border border-danger-border bg-danger-bg px-3.5 py-2.5 text-sm font-medium text-danger-fg"
    >
      <AlertCircle aria-hidden className="mt-0.5 size-4 shrink-0" />
      <span>{errorMsg}</span>
    </div>
  ) : null;

  const currentStepNumber = wizardStep === "path" ? 1 : 2;
  const PathIcon = userPath === "new" ? Ticket : UserCheck;
  const showOAuthForExisting =
    userPath !== "new" && oauthProviders.length > 0 && otpStep === "target";
  const iosStandalone = !isTauri() && isStandalonePwa() && isIosDevice();
  const demoteOAuth = iosStandalone && hasWhatsappOtp;

  const oauthBlock = showOAuthForExisting ? (
    <div className="flex flex-col gap-2.5">
      {iosStandalone ? (
        <p
          role="note"
          className="rounded-lg border border-warning-fg/30 bg-warning-bg px-3 py-2 text-xs text-warning-fg"
        >
          {t("auth.iosStandaloneOauthWarning")}
        </p>
      ) : null}
      {oauthProviders.map((provider) => {
        const oauthPath = `/api/auth/${encodeURIComponent(provider)}?redirect=${encodeURIComponent(redirectTo)}`;
        return (
          <a
            key={provider}
            href={resolveApiUrl(oauthPath)}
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
        <div className="mb-6 flex flex-col items-center gap-2 text-center">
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
            {/* 2-step wizard progress bar */}
            <div className="flex flex-col gap-2">
              <div className="flex items-center justify-between text-xs font-medium text-muted">
                <span>
                  {wizardStep === "path"
                    ? t("auth.step1Heading")
                    : t("auth.step2Heading")}
                </span>
                <span className="tabular-nums">
                  {t("auth.stepIndicator", {
                    current: currentStepNumber,
                    total: 2,
                  })}
                </span>
              </div>
              <div aria-hidden className="grid grid-cols-2 gap-1.5">
                <span className="h-1.5 rounded-full bg-primary transition-colors duration-200 motion-reduce:transition-none" />
                <span
                  className={`h-1.5 rounded-full transition-colors duration-200 motion-reduce:transition-none ${
                    wizardStep === "auth" ? "bg-primary" : "bg-surface-2"
                  }`}
                />
              </div>
            </div>

            {wizardStep === "path" ? (
              <div className="flex flex-col gap-4">
                {errorBanner}

                <div className="flex flex-col gap-2.5">
                  {hasWhatsappOtp && (
                    /* Option 1: User Baru (Redeem Invite Code) */
                    <div
                      className={`rounded-xl border transition-colors duration-150 motion-reduce:transition-none ${
                        userPath === "new"
                          ? "border-primary bg-primary/[0.04]"
                          : "border-line bg-canvas hover:border-line-strong"
                      }`}
                    >
                      <button
                        type="button"
                        onClick={() => handleSelectPath("new")}
                        className="flex min-h-11 w-full cursor-pointer items-center gap-3 rounded-xl p-3.5 text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25"
                      >
                        <span
                          className={`flex size-9 shrink-0 items-center justify-center rounded-lg border transition-colors ${
                            userPath === "new"
                              ? "border-primary/20 bg-primary text-on-primary"
                              : "border-line bg-surface text-muted"
                          }`}
                        >
                          <Ticket aria-hidden className="size-4" />
                        </span>
                        <span className="min-w-0 flex-1">
                          <span className="block text-sm font-semibold text-fg">
                            {t("auth.pathNewTitle")}
                          </span>
                          <span className="mt-0.5 block text-xs leading-relaxed text-muted">
                            {t("auth.pathNewDescription")}
                          </span>
                        </span>
                        {userPath !== "new" && (
                          <ArrowRight
                            aria-hidden
                            className="size-4 shrink-0 text-muted"
                          />
                        )}
                      </button>

                      {userPath === "new" && (
                        <form
                          onSubmit={handleContinueFromInvite}
                          className="flex flex-col gap-3 border-t border-line/80 px-3.5 pt-3 pb-3.5"
                        >
                          <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                            {t("auth.inviteCodeLabel")}
                            <input
                              ref={inviteInputRef}
                              type="text"
                              required
                              aria-invalid={Boolean(errorMsg)}
                              aria-describedby={
                                errorMsg ? "login-error" : undefined
                              }
                              value={inviteCode}
                              onChange={(e) => {
                                setInviteCode(e.target.value);
                                if (errorMsg) setErrorMsg(null);
                              }}
                              autoCapitalize="none"
                              autoCorrect="off"
                              spellCheck={false}
                              placeholder={t("auth.inviteCodePlaceholder")}
                              className={`${inputBaseClass} bg-surface font-mono placeholder:font-sans`}
                            />
                          </label>
                          <div className="grid grid-cols-2 gap-2">
                            <Button
                              type="button"
                              variant="outline"
                              disabled={validateInviteCode.isPending}
                              onClick={() => {
                                setUserPath(null);
                                setErrorMsg(null);
                              }}
                              className="w-full gap-2"
                            >
                              <ArrowLeft aria-hidden className="size-4" />
                              <span>{t("auth.backStep")}</span>
                            </Button>
                            <Button
                              type="submit"
                              disabled={validateInviteCode.isPending}
                              className="w-full gap-2"
                            >
                              <span>
                                {validateInviteCode.isPending
                                  ? t("auth.validatingInviteCode")
                                  : t("auth.continueStep")}
                              </span>
                              {!validateInviteCode.isPending && (
                                <ArrowRight aria-hidden className="size-4" />
                              )}
                            </Button>
                          </div>
                        </form>
                      )}
                    </div>
                  )}

                  {userPath !== "new" && (
                    /* Option 2: Existing User */
                    <button
                      type="button"
                      onClick={() => handleSelectPath("existing")}
                      className="flex min-h-11 w-full cursor-pointer items-center gap-3 rounded-xl border border-line bg-canvas p-3.5 text-left transition-colors duration-150 hover:border-line-strong focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 motion-reduce:transition-none"
                    >
                      <span className="flex size-9 shrink-0 items-center justify-center rounded-lg border border-line bg-surface text-muted">
                        <UserCheck aria-hidden className="size-4" />
                      </span>
                      <span className="min-w-0 flex-1">
                        <span className="block text-sm font-semibold text-fg">
                          {t("auth.pathExistingTitle")}
                        </span>
                        <span className="mt-0.5 block text-xs leading-relaxed text-muted">
                          {t("auth.pathExistingDescription")}
                        </span>
                      </span>
                      <ArrowRight
                        aria-hidden
                        className="size-4 shrink-0 text-muted"
                      />
                    </button>
                  )}
                </div>
              </div>
            ) : (
              <div className="flex flex-col gap-5">
                {/* Selected path summary bar */}
                <div className="flex items-center justify-between gap-3 rounded-lg border border-line bg-canvas px-3.5 py-2.5">
                  <div className="flex min-w-0 items-center gap-2.5">
                    <span className="flex size-8 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary">
                      <PathIcon aria-hidden className="size-4" />
                    </span>
                    <div className="min-w-0">
                      <p className="truncate text-sm font-semibold text-fg">
                        {userPath === "new"
                          ? t("auth.pathNewTitle")
                          : t("auth.pathExistingTitle")}
                      </p>
                      {userPath === "new" && normalizedInviteCode && (
                        <p className="truncate font-mono text-xs text-muted">
                          {normalizedInviteCode}
                        </p>
                      )}
                    </div>
                  </div>
                  <button
                    type="button"
                    disabled={requestOTP.isPending || verifyOTP.isPending}
                    onClick={handleBackToPath}
                    className="inline-flex min-h-11 shrink-0 cursor-pointer items-center gap-1 rounded-md px-2.5 text-xs font-semibold text-primary transition-colors hover:bg-primary/10 disabled:cursor-not-allowed disabled:text-muted disabled:hover:bg-transparent"
                  >
                    <ArrowLeft aria-hidden className="size-3.5" />
                    <span>{t("auth.backStep")}</span>
                  </button>
                </div>

                <div className="flex flex-col gap-4">
                  {errorBanner}

                  {!demoteOAuth ? oauthBlock : null}

                  {!demoteOAuth && showOAuthForExisting && hasWhatsappOtp && (
                    <div className="flex items-center gap-3">
                      <span className="h-px flex-1 bg-line" />
                      <span className="shrink-0 text-xs font-medium text-muted">
                        {t("auth.orOtp")}
                      </span>
                      <span className="h-px flex-1 bg-line" />
                    </div>
                  )}

                  {hasWhatsappOtp &&
                    (otpStep === "target" ? (
                      <form
                        onSubmit={handleRequestOTP}
                        className="flex flex-col gap-4"
                      >
                        <div className="flex flex-col gap-1.5">
                          <label
                            htmlFor="login-target"
                            className="text-sm font-medium text-fg"
                          >
                            {t("auth.whatsappLabel")}
                          </label>
                          <PhoneInput
                            id="login-target"
                            inputRef={targetInputRef}
                            required
                            aria-invalid={Boolean(errorMsg)}
                            aria-describedby={
                              errorMsg ? "login-error" : undefined
                            }
                            value={target}
                            onChange={(val) => {
                              setTarget(val);
                              if (errorMsg) setErrorMsg(null);
                            }}
                          />
                        </div>

                        <div className="grid grid-cols-2 gap-2">
                          <Button
                            type="button"
                            variant="outline"
                            disabled={requestOTP.isPending}
                            onClick={handleBackToPath}
                            className="w-full gap-2"
                          >
                            <ArrowLeft aria-hidden className="size-4" />
                            <span>{t("auth.backStep")}</span>
                          </Button>
                          <Button
                            type="submit"
                            disabled={requestOTP.isPending}
                            className="w-full"
                          >
                            {requestOTP.isPending
                              ? t("auth.sendingOtp")
                              : t("auth.sendOtp")}
                          </Button>
                        </div>
                      </form>
                    ) : (
                      <form
                        onSubmit={handleVerifyOTP}
                        className="flex flex-col gap-4"
                      >
                        <div className="flex items-center justify-between gap-3 rounded-lg border border-line bg-canvas px-3.5 py-2.5">
                          <div className="flex min-w-0 items-center gap-2.5">
                            <span className="flex size-8 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary">
                              <MessageCircle aria-hidden className="size-4" />
                            </span>
                            <div
                              role="status"
                              aria-live="polite"
                              className="min-w-0"
                            >
                              <p className="text-xs font-medium text-muted">
                                {t("auth.channelWhatsapp")}
                              </p>
                              <p className="truncate text-sm font-semibold text-fg">
                                {formatPhone(target) || target.trim()}
                              </p>
                            </div>
                          </div>
                          <button
                            type="button"
                            disabled={verifyOTP.isPending}
                            onClick={() => {
                              setOtpStep("target");
                              setCode("");
                              setErrorMsg(null);
                            }}
                            className="inline-flex min-h-11 shrink-0 cursor-pointer items-center rounded-md px-2.5 text-xs font-semibold text-primary transition-colors hover:bg-primary/10 disabled:cursor-not-allowed disabled:text-muted disabled:hover:bg-transparent"
                          >
                            {t("auth.changeWhatsapp")}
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
                                errorMsg
                                  ? "login-error otp-check-hint"
                                  : "otp-check-hint"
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
                            {t("auth.otpCheckHintWhatsapp")}
                          </p>
                        </div>

                        <Button
                          type="submit"
                          disabled={verifyOTP.isPending}
                          className="w-full"
                        >
                          {verifyOTP.isPending
                            ? t("auth.verifyingOtp")
                            : t("auth.verifyOtp")}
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
                    ))}

                  {demoteOAuth && oauthBlock ? (
                    <details className="rounded-lg border border-line bg-canvas/50 p-3">
                      <summary className="cursor-pointer text-xs font-medium text-muted">
                        {t("auth.iosStandaloneOauthToggle")}
                      </summary>
                      <div className="mt-3">{oauthBlock}</div>
                    </details>
                  ) : null}
                </div>
              </div>
            )}
          </div>
        )}

        <ServerUrlSwitcher
          variant="inline"
          onServerChange={() => {
            setWizardStep("path");
            setOtpStep("target");
            setCode("");
            setCooldown(0);
            setErrorMsg(null);
          }}
        />
      </Card>
    </main>
  );
}
