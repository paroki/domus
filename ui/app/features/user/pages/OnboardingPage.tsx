import { ArrowLeft, CheckCircle2, LogOut } from "lucide-react";
import {
  type FormEvent,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { Navigate, useNavigate, useSearchParams } from "react-router";
import { ApiError } from "~/shared/api/client";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import {
  DEFAULT_TIMEZONE,
  detectBrowserTimezone,
  getTimezoneOptions,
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
import { TelegramLinkPanel } from "../components/TelegramLinkPanel";
import { WhatsAppLinkForm } from "../components/WhatsAppLinkForm";
import {
  buildOnboardingSteps,
  getBirthDateBounds,
  isPlaceholderEmail,
  type OnboardingStep,
  resolveOnboardingStep,
  sanitizeRedirect,
  USER_GENDERS,
} from "../model";
import type { Route } from "./+types/OnboardingPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("onboarding.title")} · Domus` }];
}

type FieldErrors = Partial<
  Record<
    | "name"
    | "email"
    | "phone"
    | "gender"
    | "birthDate"
    | "timezone"
    | "defaultParokiId",
    string
  >
>;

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
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [phone, setPhone] = useState("");
  const [gender, setGender] = useState("");
  const [birthDate, setBirthDate] = useState("");
  const [timezone, setTimezone] = useState(() => detectBrowserTimezone());
  const [selectedParokiId, setSelectedParokiId] = useState("");
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});

  const initializedRef = useRef(false);
  const completingRef = useRef(false);
  const stepHeadingRef = useRef<HTMLHeadingElement>(null);
  const alertRef = useRef<HTMLDivElement>(null);
  const prevStepRef = useRef<OnboardingStep | null>(null);

  useEffect(() => {
    if (me && !initializedRef.current) {
      initializedRef.current = true;
      setInitialLinked(me.linkedProviders ?? []);
      setName(me.name ?? "");
      setEmail(isPlaceholderEmail(me.email) ? "" : (me.email ?? ""));
      setPhone(me.phone ?? "");
      setGender(me.gender ?? "");
      setBirthDate(me.birthDate ?? "");
      if (!me.onboarded && (!me.timezone || me.timezone === DEFAULT_TIMEZONE)) {
        setTimezone(detectBrowserTimezone());
      } else {
        setTimezone(me.timezone || DEFAULT_TIMEZONE);
      }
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

  const birthDateBounds = useMemo(() => getBirthDateBounds(), []);
  const timezoneOptions = useMemo(
    () => getTimezoneOptions(timezone),
    [timezone],
  );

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
      setFieldErrors({});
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
      window.scrollTo({ top: 0, behavior: "smooth" });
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

  function applyApiError(err: unknown) {
    if (!(err instanceof ApiError)) {
      setErrorMsg(t("auth.genericError"));
      return;
    }
    const nextFieldErrors: FieldErrors = {};
    for (const detail of err.details) {
      if (
        detail.field &&
        detail.message &&
        (detail.field === "name" ||
          detail.field === "email" ||
          detail.field === "phone" ||
          detail.field === "gender" ||
          detail.field === "birthDate" ||
          detail.field === "timezone" ||
          detail.field === "defaultParokiId")
      ) {
        nextFieldErrors[detail.field] = detail.message;
      }
    }
    if (Object.keys(nextFieldErrors).length > 0) {
      setFieldErrors(nextFieldErrors);
      setErrorMsg(err.details[0]?.message ?? err.message);
      const firstKey = (
        [
          "name",
          "email",
          "gender",
          "birthDate",
          "phone",
          "timezone",
          "defaultParokiId",
        ] as const
      ).find((k) => Boolean(nextFieldErrors[k]));
      if (firstKey) {
        const inputId =
          firstKey === "birthDate"
            ? "ob-birthdate"
            : firstKey === "defaultParokiId"
              ? "ob-paroki"
              : `ob-${firstKey}`;
        requestAnimationFrame(() => {
          document.getElementById(inputId)?.focus();
        });
      }
    } else {
      setErrorMsg(err.message);
      requestAnimationFrame(() => alertRef.current?.focus());
    }
  }

  async function handleBiodataSubmit(e: FormEvent) {
    e.preventDefault();
    setErrorMsg(null);
    setFieldErrors({});
    if (activeParokis.length > 0 && !me?.activeParokiId && !selectedParokiId) {
      setFieldErrors({ defaultParokiId: t("onboarding.parokiRequired") });
      requestAnimationFrame(() => {
        document.getElementById("ob-paroki")?.focus();
      });
      return;
    }
    try {
      const payload = {
        email: email.trim(),
        name: name.trim(),
        phone: phone.trim(),
        gender,
        birthDate,
        timezone,
        ...(!me?.activeParokiId && selectedParokiId
          ? { defaultParokiId: selectedParokiId }
          : {}),
      };
      const willHaveAi =
        Boolean(agentStatusQuery.data?.enabled) &&
        Boolean(me?.activeParokiId || selectedParokiId);
      const nextSteps = buildOnboardingSteps(
        otpChannels,
        initialLinked ?? [],
        willHaveAi,
      );
      if (nextSteps.length === 1) {
        await updateMe.mutateAsync({ ...payload, onboarded: true });
        navigate(nextPath, { replace: true });
      } else {
        await updateMe.mutateAsync(payload);
        const nextStep = nextSteps[1];
        if (nextStep) goToStep(nextStep);
      }
    } catch (err) {
      applyApiError(err);
    }
  }

  function skipChannels() {
    if (steps.includes("ai")) {
      goToStep("ai");
    } else {
      void completeOnboarding();
    }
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
    me?.linkedProviders?.[0] ||
    null;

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
          ) : meError || providersQuery.isError ? (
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
                  void refetchMe();
                  void providersQuery.refetch();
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
                <form
                  onSubmit={handleBiodataSubmit}
                  className="flex flex-col gap-6"
                >
                  <fieldset className="flex flex-col gap-4 border-t border-line pt-4">
                    <legend className="px-1 text-xs font-semibold uppercase tracking-wide text-muted">
                      {t("onboarding.biodataIdentityGroup")}
                    </legend>

                    <div className="flex flex-col gap-1.5">
                      <label
                        htmlFor="ob-name"
                        className="text-sm font-medium text-fg"
                      >
                        {t("onboarding.nameLabel")}{" "}
                        <span aria-hidden className="text-danger-fg">
                          *
                        </span>
                      </label>
                      <input
                        id="ob-name"
                        type="text"
                        required
                        aria-invalid={Boolean(fieldErrors.name)}
                        aria-describedby={
                          fieldErrors.name ? "ob-name-err" : undefined
                        }
                        autoComplete="name"
                        value={name}
                        onChange={(e) => {
                          setName(e.target.value);
                          setFieldErrors((f) => ({ ...f, name: undefined }));
                        }}
                        placeholder={t("onboarding.namePlaceholder")}
                        className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 sm:text-sm"
                      />
                      {fieldErrors.name && (
                        <p id="ob-name-err" className="text-xs text-danger-fg">
                          {fieldErrors.name}
                        </p>
                      )}
                    </div>

                    <div className="flex flex-col gap-1.5">
                      <label
                        htmlFor="ob-email"
                        className="text-sm font-medium text-fg"
                      >
                        {t("auth.emailLabel")}{" "}
                        <span aria-hidden className="text-danger-fg">
                          *
                        </span>
                      </label>
                      <input
                        id="ob-email"
                        type="email"
                        required
                        aria-invalid={Boolean(fieldErrors.email)}
                        aria-describedby={
                          fieldErrors.email ? "ob-email-err" : undefined
                        }
                        autoComplete="email"
                        value={email}
                        onChange={(e) => {
                          setEmail(e.target.value);
                          setFieldErrors((f) => ({ ...f, email: undefined }));
                        }}
                        placeholder={t("auth.emailPlaceholder")}
                        className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 sm:text-sm"
                      />
                      {fieldErrors.email && (
                        <p id="ob-email-err" className="text-xs text-danger-fg">
                          {fieldErrors.email}
                        </p>
                      )}
                    </div>

                    <div className="flex flex-col gap-1.5">
                      <label
                        htmlFor="ob-gender"
                        className="text-sm font-medium text-fg"
                      >
                        {t("onboarding.genderLabel")}{" "}
                        <span aria-hidden className="text-danger-fg">
                          *
                        </span>
                      </label>
                      <select
                        id="ob-gender"
                        required
                        aria-invalid={Boolean(fieldErrors.gender)}
                        aria-describedby={
                          fieldErrors.gender ? "ob-gender-err" : undefined
                        }
                        value={gender}
                        onChange={(e) => {
                          setGender(e.target.value);
                          setFieldErrors((f) => ({ ...f, gender: undefined }));
                        }}
                        className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-base text-fg focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 sm:text-sm"
                      >
                        <option value="" disabled>
                          {t("onboarding.genderPlaceholder")}
                        </option>
                        {USER_GENDERS.map((g) => (
                          <option key={g} value={g}>
                            {g === "pria"
                              ? t("onboarding.genderPria")
                              : t("onboarding.genderWanita")}
                          </option>
                        ))}
                      </select>
                      {fieldErrors.gender && (
                        <p
                          id="ob-gender-err"
                          className="text-xs text-danger-fg"
                        >
                          {fieldErrors.gender}
                        </p>
                      )}
                    </div>

                    <div className="flex flex-col gap-1.5">
                      <label
                        htmlFor="ob-birthdate"
                        className="text-sm font-medium text-fg"
                      >
                        {t("onboarding.birthDateLabel")}{" "}
                        <span aria-hidden className="text-danger-fg">
                          *
                        </span>
                      </label>
                      <input
                        id="ob-birthdate"
                        type="date"
                        required
                        aria-invalid={Boolean(fieldErrors.birthDate)}
                        aria-describedby={
                          fieldErrors.birthDate
                            ? "ob-birthdate-err"
                            : "ob-birthdate-hint"
                        }
                        autoComplete="bday"
                        min={birthDateBounds.min}
                        max={birthDateBounds.max}
                        value={birthDate}
                        onChange={(e) => {
                          setBirthDate(e.target.value);
                          setFieldErrors((f) => ({
                            ...f,
                            birthDate: undefined,
                          }));
                        }}
                        className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-base text-fg focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 sm:text-sm"
                      />
                      {fieldErrors.birthDate ? (
                        <p
                          id="ob-birthdate-err"
                          className="text-xs text-danger-fg"
                        >
                          {fieldErrors.birthDate}
                        </p>
                      ) : (
                        <p
                          id="ob-birthdate-hint"
                          className="text-xs text-muted"
                        >
                          {t("onboarding.birthDateHint")}
                        </p>
                      )}
                    </div>
                  </fieldset>

                  <fieldset className="flex flex-col gap-4 border-t border-line pt-4">
                    <legend className="px-1 text-xs font-semibold uppercase tracking-wide text-muted">
                      {t("onboarding.biodataContactGroup")}
                    </legend>

                    <div className="flex flex-col gap-1.5">
                      <label
                        htmlFor="ob-phone"
                        className="text-sm font-medium text-fg"
                      >
                        {t("onboarding.phoneLabel")}
                      </label>
                      <input
                        id="ob-phone"
                        type="tel"
                        autoComplete="tel"
                        aria-invalid={Boolean(fieldErrors.phone)}
                        aria-describedby={
                          fieldErrors.phone ? "ob-phone-err" : "ob-phone-hint"
                        }
                        value={phone}
                        onChange={(e) => {
                          setPhone(e.target.value);
                          setFieldErrors((f) => ({ ...f, phone: undefined }));
                        }}
                        placeholder={t("onboarding.phonePlaceholder")}
                        className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 sm:text-sm"
                      />
                      {fieldErrors.phone ? (
                        <p id="ob-phone-err" className="text-xs text-danger-fg">
                          {fieldErrors.phone}
                        </p>
                      ) : (
                        <p id="ob-phone-hint" className="text-xs text-muted">
                          {t("onboarding.phoneHint")}
                        </p>
                      )}
                    </div>

                    <div className="flex flex-col gap-1.5">
                      <label
                        htmlFor="ob-timezone"
                        className="text-sm font-medium text-fg"
                      >
                        {t("onboarding.timezoneLabel")}{" "}
                        <span aria-hidden className="text-danger-fg">
                          *
                        </span>
                      </label>
                      <select
                        id="ob-timezone"
                        required
                        aria-invalid={Boolean(fieldErrors.timezone)}
                        aria-describedby={
                          fieldErrors.timezone ? "ob-tz-err" : "ob-tz-hint"
                        }
                        value={timezone}
                        onChange={(e) => {
                          setTimezone(e.target.value);
                          setFieldErrors((f) => ({
                            ...f,
                            timezone: undefined,
                          }));
                        }}
                        className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-base text-fg focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 sm:text-sm"
                      >
                        {timezoneOptions.map((tz) => (
                          <option key={tz.value} value={tz.value}>
                            {tz.label}
                          </option>
                        ))}
                      </select>
                      {fieldErrors.timezone ? (
                        <p id="ob-tz-err" className="text-xs text-danger-fg">
                          {fieldErrors.timezone}
                        </p>
                      ) : (
                        <p id="ob-tz-hint" className="text-xs text-muted">
                          {t("onboarding.timezoneHint")}
                        </p>
                      )}
                    </div>

                    {!me?.activeParokiId && activeParokis.length > 0 && (
                      <div className="flex flex-col gap-1.5">
                        <label
                          htmlFor="ob-paroki"
                          className="text-sm font-medium text-fg"
                        >
                          {t("onboarding.parokiLabel")}{" "}
                          <span aria-hidden className="text-danger-fg">
                            *
                          </span>
                        </label>
                        <select
                          id="ob-paroki"
                          required
                          aria-invalid={Boolean(fieldErrors.defaultParokiId)}
                          aria-describedby={
                            fieldErrors.defaultParokiId
                              ? "ob-paroki-err"
                              : "ob-paroki-hint"
                          }
                          value={selectedParokiId}
                          onChange={(e) => {
                            setSelectedParokiId(e.target.value);
                            setFieldErrors((f) => ({
                              ...f,
                              defaultParokiId: undefined,
                            }));
                          }}
                          className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-base text-fg focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 sm:text-sm"
                        >
                          <option value="">
                            {t("onboarding.parokiPlaceholder")}
                          </option>
                          {activeParokis.map((p) => (
                            <option key={p.id} value={p.id}>
                              {p.nama}
                            </option>
                          ))}
                        </select>
                        {fieldErrors.defaultParokiId ? (
                          <p
                            id="ob-paroki-err"
                            className="text-xs text-danger-fg"
                          >
                            {fieldErrors.defaultParokiId}
                          </p>
                        ) : (
                          <p id="ob-paroki-hint" className="text-xs text-muted">
                            {t("onboarding.parokiHint")}
                          </p>
                        )}
                      </div>
                    )}
                  </fieldset>

                  <div className="flex justify-end pt-2">
                    <Button
                      type="submit"
                      disabled={updateMe.isPending}
                      className="w-full sm:w-auto"
                    >
                      {updateMe.isPending
                        ? t("onboarding.saving")
                        : steps.length === 1
                          ? t("onboarding.saveAndFinish")
                          : t("onboarding.saveAndContinue")}
                    </Button>
                  </div>
                </form>
              )}

              {currentStep === "whatsapp" && (
                <div className="flex flex-col gap-4">
                  <div>
                    <h1
                      ref={stepHeadingRef}
                      tabIndex={-1}
                      className="text-xl font-bold text-fg focus:outline-none"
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
                            phone: me.phone,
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

                  <div className="flex flex-col-reverse gap-3 pt-2 sm:flex-row sm:items-center sm:justify-between">
                    <Button
                      type="button"
                      variant="ghost"
                      onClick={handlePrevious}
                      className="w-full sm:w-auto"
                    >
                      <ArrowLeft aria-hidden className="size-4" />
                      {t("onboarding.previous")}
                    </Button>

                    {whatsappLinked ? (
                      <Button
                        type="button"
                        disabled={updateMe.isPending}
                        onClick={advanceOrFinish}
                        className="w-full sm:w-auto"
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
                        className="w-full sm:w-auto"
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
                      className="text-xl font-bold text-fg focus:outline-none"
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
                      className="flex items-start gap-2.5 rounded-xl border border-line bg-success-bg px-4 py-3 text-sm font-medium text-success-fg"
                    >
                      <CheckCircle2
                        aria-hidden
                        className="mt-0.5 size-5 shrink-0"
                      />
                      <div>
                        <p>{t("onboarding.telegramLinkedSuccess")}</p>
                        <p className="mt-1 text-xs opacity-90">
                          {t("onboarding.telegramReadyHint")}
                        </p>
                      </div>
                    </div>
                  ) : (
                    <>
                      <TelegramLinkPanel autoStart />
                      <p className="text-xs text-muted">
                        {t("onboarding.channelsLaterHint")}
                      </p>
                    </>
                  )}

                  <div className="flex flex-col-reverse gap-3 pt-2 sm:flex-row sm:items-center sm:justify-between">
                    <Button
                      type="button"
                      variant="ghost"
                      onClick={handlePrevious}
                      className="w-full sm:w-auto"
                    >
                      <ArrowLeft aria-hidden className="size-4" />
                      {t("onboarding.previous")}
                    </Button>

                    <Button
                      type="button"
                      variant={telegramLinked ? "primary" : "outline"}
                      disabled={updateMe.isPending}
                      onClick={advanceOrFinish}
                      className="w-full sm:w-auto"
                    >
                      {telegramLinked
                        ? steps.includes("ai")
                          ? t("onboarding.next")
                          : t("onboarding.finish")
                        : t("onboarding.skipStep", {
                            channel: t("onboarding.stepLabels.telegram"),
                          })}
                    </Button>
                  </div>
                </div>
              )}

              {currentStep === "ai" && (
                <div className="flex flex-col gap-5">
                  <div>
                    <h1
                      ref={stepHeadingRef}
                      tabIndex={-1}
                      className="text-xl font-bold text-fg focus:outline-none"
                    >
                      {t("onboarding.aiTitle")}
                    </h1>
                    <p className="mt-1 text-sm text-muted">
                      {t("onboarding.aiSubtitle")}
                    </p>
                  </div>

                  <GabrielOnboardingPanel
                    onComplete={(path) => completeOnboarding(path)}
                    onFallbackSkip={() => completeOnboarding()}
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
