import { ArrowLeft, CheckCircle2, LogOut } from "lucide-react";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Navigate, useNavigate, useSearchParams } from "react-router";
import { ApiError } from "~/shared/api/client";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { formatPhone } from "~/shared/ui/PhoneInput";
import {
  DEFAULT_TIMEZONE,
  detectBrowserTimezone,
} from "~/shared/util/timezone";
import { useLogout, useUpdateMe } from "../api/actions";
import {
  useAgentStatus,
  useAuthProviders,
  useDirectoryParoki,
  useDirectoryTenants,
  useMe,
} from "../api/queries";
import { GabrielOnboardingPanel } from "../components/GabrielOnboardingPanel";
import { OnboardingBiodataForm } from "../components/OnboardingBiodataForm";
import { TelegramLinkPanel } from "../components/TelegramLinkPanel";
import { WhatsAppLinkForm } from "../components/WhatsAppLinkForm";
import {
  buildOnboardingSteps,
  isPlaceholderEmail,
  isPlaceholderName,
  type OnboardingStep,
  providerLabel,
  resolveOnboardingStep,
  sanitizeRedirect,
} from "../model";
import type { Route } from "./+types/OnboardingPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("onboarding.title")} · Domus` }];
}

export default function OnboardingPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const [params, setSearchParams] = useSearchParams();
  const nextPath = sanitizeRedirect(params.get("next"));

  const {
    data: me,
    isLoading: meLoading,
    isError: meError,
    refetch: refetchMe,
  } = useMe();
  const providersQuery = useAuthProviders();
  const agentStatusQuery = useAgentStatus(Boolean(me));
  const parokiQuery = useDirectoryParoki(Boolean(me));
  const parokiTenantsQuery = useDirectoryTenants(
    { filter: { scopeType: "paroki", status: "active" }, limit: 100 },
    Boolean(me),
  );
  const updateMe = useUpdateMe();
  const logout = useLogout();

  const [initialLinked, setInitialLinked] = useState<string[] | null>(null);
  const [phone, setPhone] = useState("");
  const [selectedParokiId, setSelectedParokiId] = useState("");
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const initializedRef = useRef(false);
  const completingRef = useRef(false);
  const stepHeadingRef = useRef<HTMLHeadingElement>(null);
  const alertRef = useRef<HTMLDivElement>(null);
  const prevStepRef = useRef<OnboardingStep | null>(null);

  useEffect(() => {
    if (me && !initializedRef.current) {
      initializedRef.current = true;
      setInitialLinked(me.linkedProviders ?? []);
      setPhone(me.phone ?? "");
    }
  }, [me]);

  const activeParokis = useMemo(() => {
    const tenants = parokiTenantsQuery.data ?? [];
    const parokis = parokiQuery.data ?? [];
    const parokiById = new Map(parokis.map((p) => [p.id, p]));
    const seen = new Set<string>();
    const list: Array<{ id: string; nama: string }> = [];
    for (const tnt of tenants) {
      if (!tnt.parokiId || seen.has(tnt.parokiId)) continue;
      seen.add(tnt.parokiId);
      const p = parokiById.get(tnt.parokiId);
      if (p?.id && p.nama) {
        list.push({ id: p.id, nama: p.nama });
      }
    }
    return list;
  }, [parokiQuery.data, parokiTenantsQuery.data]);

  useEffect(() => {
    if (me?.activeParokiId) {
      setSelectedParokiId(me.activeParokiId);
    } else if (me?.defaultParokiId) {
      setSelectedParokiId(me.defaultParokiId);
    } else if (activeParokis.length === 1 && !selectedParokiId) {
      setSelectedParokiId(activeParokis[0]?.id ?? "");
    }
  }, [
    activeParokis,
    me?.activeParokiId,
    me?.defaultParokiId,
    selectedParokiId,
  ]);

  const otpChannels = providersQuery.data?.otpChannels ?? ["email"];
  const aiEnabled =
    Boolean(agentStatusQuery.data?.enabled) &&
    Boolean(me?.activeParokiId || selectedParokiId);
  const steps = useMemo(
    () => buildOnboardingSteps(otpChannels, initialLinked ?? [], aiEnabled),
    [aiEnabled, initialLinked, otpChannels],
  );
  const currentStep = resolveOnboardingStep(params.get("step"), steps);
  const safeIndex = Math.max(0, steps.indexOf(currentStep));
  const isFinalStep = safeIndex >= steps.length - 1;

  const goToStep = useCallback(
    (step: OnboardingStep) => {
      setErrorMsg(null);
      setSearchParams((prev) => {
        const next = new URLSearchParams(prev);
        next.set("step", step);
        return next;
      });
    },
    [setSearchParams],
  );

  const completeOnboarding = useCallback(
    async (targetPath?: string) => {
      if (completingRef.current) return;
      completingRef.current = true;
      setErrorMsg(null);
      try {
        await updateMe.mutateAsync({ onboarded: true });
        const dest =
          targetPath && targetPath !== "/onboarding" ? targetPath : nextPath;
        navigate(dest, { replace: true });
      } catch (err) {
        completingRef.current = false;
        setErrorMsg(
          err instanceof ApiError
            ? (err.details[0]?.message ?? err.message)
            : t("auth.genericError"),
        );
      }
    },
    [navigate, nextPath, t, updateMe],
  );

  const telegramLinked = Boolean(me?.linkedProviders?.includes("telegram"));
  const whatsappLinked = Boolean(me?.linkedProviders?.includes("whatsapp"));

  useEffect(() => {
    if (prevStepRef.current !== null && prevStepRef.current !== currentStep) {
      const prefersReducedMotion = window.matchMedia(
        "(prefers-reduced-motion: reduce)",
      ).matches;
      window.scrollTo({
        top: 0,
        behavior: prefersReducedMotion ? "auto" : "smooth",
      });
      stepHeadingRef.current?.focus();
    }
    prevStepRef.current = currentStep;
  }, [currentStep]);

  if (me?.onboarded === true) {
    return <Navigate to={nextPath} replace />;
  }

  async function handleLogout() {
    setErrorMsg(null);
    try {
      await logout.mutateAsync();
      navigate("/login", { replace: true });
    } catch (err) {
      setErrorMsg(
        err instanceof ApiError ? err.message : t("auth.genericError"),
      );
    }
  }

  function skipChannels() {
    void completeOnboarding();
  }

  function advanceOrFinish() {
    const nextStep = steps[safeIndex + 1];
    if (isFinalStep || !nextStep) {
      void completeOnboarding();
    } else {
      goToStep(nextStep);
    }
  }

  function handlePrevious() {
    const prevStep = steps[Math.max(0, safeIndex - 1)];
    if (prevStep) goToStep(prevStep);
  }

  const stepLabel = t(`onboarding.stepLabels.${currentStep}`);
  const accountIdentity =
    (isPlaceholderEmail(me?.email) ? me?.phone : me?.email) ||
    me?.phone ||
    (me?.linkedProviders?.[0] ? providerLabel(me.linkedProviders[0]) : null);

  return (
    <div className="flex min-h-dvh flex-col bg-canvas pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)]">
      <header className="border-b border-line bg-surface">
        <div className="mx-auto flex h-16 max-w-2xl items-center justify-between px-4 sm:px-6">
          <div className="flex items-center gap-2.5">
            <img
              src="/logo.svg"
              alt=""
              aria-hidden
              className="size-9 rounded-lg"
            />
            <span className="text-lg font-bold tracking-tight text-fg">
              Domus
            </span>
          </div>

          <Button
            type="button"
            variant="ghost"
            disabled={logout.isPending}
            onClick={handleLogout}
          >
            <LogOut aria-hidden className="size-4" />
            {t("onboarding.logout")}
          </Button>
        </div>
      </header>

      <main className="flex flex-1 items-start justify-center px-4 pt-6 pb-10 sm:pt-12">
        <Card className="w-full max-w-lg p-6 sm:p-8">
          {meLoading ||
          providersQuery.isLoading ||
          agentStatusQuery.isLoading ||
          parokiQuery.isLoading ||
          parokiTenantsQuery.isLoading ? (
            <div
              role="status"
              aria-live="polite"
              className="py-12 text-center text-sm font-medium text-muted"
            >
              {t("onboarding.loading")}
            </div>
          ) : meError ||
            providersQuery.isError ||
            parokiQuery.isError ||
            parokiTenantsQuery.isError ? (
            <div className="flex flex-col items-center gap-4 py-8 text-center">
              <div
                role="alert"
                className="w-full rounded-lg bg-danger-bg px-3.5 py-2.5 text-sm font-medium text-danger-fg"
              >
                {t("onboarding.loadError")}
              </div>
              <Button
                type="button"
                variant="outline"
                onClick={() => {
                  if (meError) void refetchMe();
                  if (providersQuery.isError) void providersQuery.refetch();
                  if (parokiQuery.isError) void parokiQuery.refetch();
                  if (parokiTenantsQuery.isError)
                    void parokiTenantsQuery.refetch();
                }}
              >
                {t("onboarding.retry")}
              </Button>
            </div>
          ) : (
            <div className="flex flex-col gap-6">
              <div className="flex flex-col gap-2">
                <div className="flex items-center justify-between gap-2">
                  <span className="text-xs font-semibold text-primary">
                    {t("onboarding.stepIndicator", {
                      current: safeIndex + 1,
                      total: steps.length,
                      label: stepLabel,
                    })}
                  </span>
                  <div
                    role="progressbar"
                    aria-valuenow={safeIndex + 1}
                    aria-valuemin={1}
                    aria-valuemax={steps.length}
                    aria-label={t("onboarding.stepIndicator", {
                      current: safeIndex + 1,
                      total: steps.length,
                      label: stepLabel,
                    })}
                    className="flex items-center gap-1.5"
                  >
                    {steps.map((stepKey, idx) => (
                      <span
                        key={stepKey}
                        aria-hidden
                        className={`h-1.5 w-6 rounded-full transition-colors ${
                          idx <= safeIndex ? "bg-primary" : "bg-line"
                        }`}
                      />
                    ))}
                  </div>
                </div>
                {accountIdentity && (
                  <p className="truncate text-xs text-muted">
                    {t("onboarding.signedInAs", { email: accountIdentity })}
                  </p>
                )}
                {currentStep === "biodata" && (
                  <>
                    <h1
                      ref={stepHeadingRef}
                      tabIndex={-1}
                      className="text-2xl font-bold text-fg focus:outline-none"
                    >
                      {t("onboarding.title")}
                    </h1>
                    <p className="text-sm text-muted">
                      {t("onboarding.subtitle")}
                    </p>
                    <p className="text-xs text-muted">
                      {t("onboarding.privacyNote")}
                    </p>
                  </>
                )}
              </div>

              {errorMsg && (
                <div
                  ref={alertRef}
                  tabIndex={-1}
                  role="alert"
                  className="rounded-lg bg-danger-bg px-3.5 py-2.5 text-sm font-medium text-danger-fg focus:outline-none"
                >
                  {errorMsg}
                </div>
              )}

              {currentStep === "biodata" && (
                <OnboardingBiodataForm
                  initialName={
                    isPlaceholderName(me?.name, me?.phone)
                      ? ""
                      : (me?.name ?? "")
                  }
                  initialEmail={
                    isPlaceholderEmail(me?.email) ? "" : (me?.email ?? "")
                  }
                  initialGender={me?.gender ?? ""}
                  initialBirthDate={me?.birthDate ?? ""}
                  initialTimezone={
                    !me?.onboarded &&
                    (!me?.timezone || me?.timezone === DEFAULT_TIMEZONE)
                      ? detectBrowserTimezone()
                      : me?.timezone || DEFAULT_TIMEZONE
                  }
                  phone={phone}
                  onPhoneChange={setPhone}
                  selectedParokiId={selectedParokiId}
                  onParokiChange={setSelectedParokiId}
                  activeParokiId={me?.activeParokiId}
                  activeParokis={activeParokis}
                  otpChannels={otpChannels}
                  initialLinked={initialLinked ?? []}
                  agentEnabled={Boolean(agentStatusQuery.data?.enabled)}
                  nextPath={nextPath}
                  onAdvanceStep={goToStep}
                  onTopError={setErrorMsg}
                  alertRef={alertRef}
                />
              )}

              {currentStep === "whatsapp" && (
                <div className="flex flex-col gap-4">
                  <div>
                    <h1
                      ref={stepHeadingRef}
                      tabIndex={-1}
                      className="text-2xl font-bold text-fg focus:outline-none"
                    >
                      {t("onboarding.whatsappTitle")}
                    </h1>
                    <p className="mt-1 text-sm text-muted">
                      {t("onboarding.whatsappDescription")}
                    </p>
                  </div>

                  {whatsappLinked ? (
                    <div
                      role="status"
                      aria-live="polite"
                      className="flex flex-col gap-2 rounded-xl border border-line bg-success-bg p-4"
                    >
                      <div className="flex items-center gap-2">
                        <CheckCircle2
                          aria-hidden
                          className="size-5 text-success-fg"
                        />
                        <Badge tone="success">
                          {t("onboarding.whatsappLinkedTitle")}
                        </Badge>
                      </div>
                      {me?.phone && (
                        <p className="text-sm text-success-fg">
                          {t("onboarding.whatsappLinkedNumber", {
                            phone: formatPhone(me.phone),
                          })}
                        </p>
                      )}
                    </div>
                  ) : (
                    <>
                      <WhatsAppLinkForm
                        initialPhone={phone || me?.phone || ""}
                        onLinked={(acc) => {
                          if (acc.subject) setPhone(acc.subject);
                        }}
                      />
                      <p className="text-xs text-muted">
                        {t("onboarding.channelsLaterHint")}
                      </p>
                    </>
                  )}

                  <div className="flex flex-col-reverse gap-3 pt-2 sm:grid sm:grid-cols-2">
                    <Button
                      type="button"
                      variant="outline"
                      onClick={handlePrevious}
                      className="w-full"
                    >
                      <ArrowLeft aria-hidden className="size-4" />
                      {t("onboarding.previous")}
                    </Button>

                    {whatsappLinked ? (
                      <Button
                        type="button"
                        disabled={updateMe.isPending}
                        onClick={advanceOrFinish}
                        className="w-full"
                      >
                        {isFinalStep
                          ? t("onboarding.finish")
                          : t("onboarding.next")}
                      </Button>
                    ) : (
                      <Button
                        type="button"
                        variant="outline"
                        disabled={updateMe.isPending}
                        onClick={advanceOrFinish}
                        className="w-full"
                      >
                        {t("onboarding.skipStep", {
                          channel: t("onboarding.stepLabels.whatsapp"),
                        })}
                      </Button>
                    )}
                  </div>

                  {!whatsappLinked && !isFinalStep && (
                    <div className="text-center">
                      <button
                        type="button"
                        disabled={updateMe.isPending}
                        onClick={skipChannels}
                        className="min-h-11 px-2 text-xs font-medium text-muted underline-offset-4 hover:text-fg hover:underline"
                      >
                        {t("onboarding.skipAllLink")}
                      </button>
                    </div>
                  )}
                </div>
              )}

              {currentStep === "telegram" && (
                <div className="flex flex-col gap-4">
                  <div>
                    <h1
                      ref={stepHeadingRef}
                      tabIndex={-1}
                      className="text-2xl font-bold text-fg focus:outline-none"
                    >
                      {t("onboarding.telegramTitle")}
                    </h1>
                    <p className="mt-1 text-sm text-muted">
                      {t("onboarding.telegramDescription")}
                    </p>
                  </div>

                  {telegramLinked ? (
                    <div
                      role="status"
                      aria-live="polite"
                      className="flex flex-col gap-2 rounded-xl border border-line bg-success-bg p-4"
                    >
                      <div className="flex items-center gap-2">
                        <CheckCircle2
                          aria-hidden
                          className="size-5 text-success-fg"
                        />
                        <Badge tone="success">
                          {t("onboarding.telegramLinkedSuccess")}
                        </Badge>
                      </div>
                      <p className="text-sm text-success-fg">
                        {t("onboarding.telegramReadyHint")}
                      </p>
                    </div>
                  ) : (
                    <>
                      <TelegramLinkPanel autoStart />
                      <p className="text-xs text-muted">
                        {t("onboarding.channelsLaterHint")}
                      </p>
                    </>
                  )}

                  <div className="flex flex-col-reverse gap-3 pt-2 sm:grid sm:grid-cols-2">
                    <Button
                      type="button"
                      variant="outline"
                      onClick={handlePrevious}
                      className="w-full"
                    >
                      <ArrowLeft aria-hidden className="size-4" />
                      {t("onboarding.previous")}
                    </Button>

                    <Button
                      type="button"
                      variant={telegramLinked ? "primary" : "outline"}
                      disabled={updateMe.isPending}
                      onClick={advanceOrFinish}
                      className="w-full"
                    >
                      {telegramLinked
                        ? isFinalStep
                          ? t("onboarding.finish")
                          : t("onboarding.next")
                        : t("onboarding.skipStep", {
                            channel: t("onboarding.stepLabels.telegram"),
                          })}
                    </Button>
                  </div>

                  {!telegramLinked && !isFinalStep && (
                    <div className="text-center">
                      <button
                        type="button"
                        disabled={updateMe.isPending}
                        onClick={skipChannels}
                        className="min-h-11 px-2 text-xs font-medium text-muted underline-offset-4 hover:text-fg hover:underline"
                      >
                        {t("onboarding.skipAllLink")}
                      </button>
                    </div>
                  )}
                </div>
              )}

              {currentStep === "ai" && (
                <div className="flex flex-col gap-5">
                  <div className="flex items-center gap-3.5">
                    <img
                      src="/agent/gabriel.png"
                      alt=""
                      aria-hidden
                      className="size-12 shrink-0 rounded-full border border-line bg-surface-2 object-cover object-top"
                    />
                    <div className="min-w-0">
                      <h1
                        ref={stepHeadingRef}
                        tabIndex={-1}
                        className="text-2xl font-bold text-fg focus:outline-none"
                      >
                        {t("onboarding.aiTitle")}
                      </h1>
                      <p className="mt-1 text-sm text-muted">
                        {t("onboarding.aiSubtitle")}
                      </p>
                    </div>
                  </div>

                  <GabrielOnboardingPanel
                    onComplete={(path) => completeOnboarding(path)}
                    onFallbackSkip={() => completeOnboarding()}
                    onPrevious={safeIndex > 0 ? handlePrevious : undefined}
                    completing={updateMe.isPending}
                  />
                </div>
              )}
            </div>
          )}
        </Card>
      </main>
    </div>
  );
}
