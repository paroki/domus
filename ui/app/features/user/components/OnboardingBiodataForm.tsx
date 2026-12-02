import { type FormEvent, type RefObject, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { ApiError } from "~/shared/api/client";
import { Button } from "~/shared/ui/Button";
import { DateInput } from "~/shared/ui/DateInput";
import { getTimezoneOptions } from "~/shared/util/timezone";
import { useUpdateMe } from "../api/actions";
import {
  buildOnboardingSteps,
  getBirthDateBounds,
  type OnboardingStep,
  USER_GENDERS,
} from "../model";

export type BiodataFieldErrors = Partial<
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

interface OnboardingBiodataFormProps {
  initialName: string;
  initialEmail: string;
  initialGender: string;
  initialBirthDate: string;
  initialTimezone: string;
  phone: string;
  onPhoneChange: (value: string) => void;
  selectedParokiId: string;
  onParokiChange: (value: string) => void;
  activeParokiId?: string;
  activeParokis: Array<{ id: string; nama: string }>;
  otpChannels: string[];
  initialLinked: string[];
  agentEnabled: boolean;
  nextPath: string;
  onAdvanceStep: (step: OnboardingStep) => void;
  onTopError: (msg: string | null) => void;
  alertRef: RefObject<HTMLDivElement | null>;
}

const INPUT_CLASS =
  "h-11 rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 sm:text-sm";

const SELECT_CLASS =
  "h-11 rounded-lg border border-line bg-canvas px-3.5 text-base text-fg focus-visible:border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25 sm:text-sm";

export function OnboardingBiodataForm({
  initialName,
  initialEmail,
  initialGender,
  initialBirthDate,
  initialTimezone,
  phone,
  onPhoneChange,
  selectedParokiId,
  onParokiChange,
  activeParokiId,
  activeParokis,
  otpChannels,
  initialLinked,
  agentEnabled,
  nextPath,
  onAdvanceStep,
  onTopError,
  alertRef,
}: OnboardingBiodataFormProps) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const updateMe = useUpdateMe();

  const [name, setName] = useState(initialName);
  const [email, setEmail] = useState(initialEmail);
  const [gender, setGender] = useState(initialGender);
  const [birthDate, setBirthDate] = useState(initialBirthDate);
  const [timezone, setTimezone] = useState(initialTimezone);
  const [showTimezoneSelect, setShowTimezoneSelect] = useState(false);
  const [fieldErrors, setFieldErrors] = useState<BiodataFieldErrors>({});

  const birthDateBounds = useMemo(() => getBirthDateBounds(), []);
  const timezoneOptions = useMemo(
    () => getTimezoneOptions(timezone),
    [timezone],
  );
  const selectedTimezoneLabel =
    timezoneOptions.find((tz) => tz.value === timezone)?.label ?? timezone;

  const willHaveAi =
    agentEnabled && Boolean(activeParokiId || selectedParokiId);
  const plannedSteps = useMemo(
    () => buildOnboardingSteps(otpChannels, initialLinked, willHaveAi),
    [initialLinked, otpChannels, willHaveAi],
  );

  function applyApiError(err: unknown) {
    if (!(err instanceof ApiError)) {
      onTopError(t("auth.genericError"));
      return;
    }
    const nextFieldErrors: BiodataFieldErrors = {};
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
      onTopError(err.details[0]?.message ?? err.message);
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
      onTopError(err.message);
      requestAnimationFrame(() => alertRef.current?.focus());
    }
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    onTopError(null);
    setFieldErrors({});
    if (activeParokis.length > 0 && !activeParokiId && !selectedParokiId) {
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
        ...(!activeParokiId && selectedParokiId
          ? { defaultParokiId: selectedParokiId }
          : {}),
      };
      if (plannedSteps.length === 1) {
        await updateMe.mutateAsync({ ...payload, onboarded: true });
        navigate(nextPath, { replace: true });
      } else {
        await updateMe.mutateAsync(payload);
        const nextStep = plannedSteps[1];
        if (nextStep) onAdvanceStep(nextStep);
      }
    } catch (err) {
      applyApiError(err);
    }
  }

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-6">
      <fieldset className="flex flex-col gap-4 border-t border-line pt-4">
        <legend className="px-1 text-xs font-semibold uppercase tracking-wide text-muted">
          {t("onboarding.biodataIdentityGroup")}
        </legend>

        <div className="flex flex-col gap-1.5">
          <label htmlFor="ob-name" className="text-sm font-medium text-fg">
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
            aria-describedby={fieldErrors.name ? "ob-name-err" : undefined}
            autoComplete="name"
            value={name}
            onChange={(e) => {
              setName(e.target.value);
              setFieldErrors((f) => ({ ...f, name: undefined }));
            }}
            placeholder={t("onboarding.namePlaceholder")}
            className={INPUT_CLASS}
          />
          {fieldErrors.name && (
            <p id="ob-name-err" className="text-xs text-danger-fg">
              {fieldErrors.name}
            </p>
          )}
        </div>

        <div className="flex flex-col gap-1.5">
          <label htmlFor="ob-email" className="text-sm font-medium text-fg">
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
            aria-describedby={fieldErrors.email ? "ob-email-err" : undefined}
            autoComplete="email"
            value={email}
            onChange={(e) => {
              setEmail(e.target.value);
              setFieldErrors((f) => ({ ...f, email: undefined }));
            }}
            placeholder={t("auth.emailPlaceholder")}
            className={INPUT_CLASS}
          />
          {fieldErrors.email && (
            <p id="ob-email-err" className="text-xs text-danger-fg">
              {fieldErrors.email}
            </p>
          )}
        </div>

        <div className="flex flex-col gap-1.5">
          <label htmlFor="ob-gender" className="text-sm font-medium text-fg">
            {t("onboarding.genderLabel")}{" "}
            <span aria-hidden className="text-danger-fg">
              *
            </span>
          </label>
          <select
            id="ob-gender"
            required
            aria-invalid={Boolean(fieldErrors.gender)}
            aria-describedby={fieldErrors.gender ? "ob-gender-err" : undefined}
            value={gender}
            onChange={(e) => {
              setGender(e.target.value);
              setFieldErrors((f) => ({ ...f, gender: undefined }));
            }}
            className={SELECT_CLASS}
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
            <p id="ob-gender-err" className="text-xs text-danger-fg">
              {fieldErrors.gender}
            </p>
          )}
        </div>

        <div className="flex flex-col gap-1.5">
          <label htmlFor="ob-birthdate" className="text-sm font-medium text-fg">
            {t("onboarding.birthDateLabel")}{" "}
            <span aria-hidden className="text-danger-fg">
              *
            </span>
          </label>
          <DateInput
            id="ob-birthdate"
            required
            aria-invalid={Boolean(fieldErrors.birthDate)}
            aria-describedby={
              fieldErrors.birthDate ? "ob-birthdate-err" : "ob-birthdate-hint"
            }
            autoComplete="bday"
            min={birthDateBounds.min}
            max={birthDateBounds.max}
            value={birthDate}
            onChange={(iso) => {
              setBirthDate(iso);
              setFieldErrors((f) => ({ ...f, birthDate: undefined }));
            }}
            className={INPUT_CLASS}
          />
          {fieldErrors.birthDate ? (
            <p id="ob-birthdate-err" className="text-xs text-danger-fg">
              {fieldErrors.birthDate}
            </p>
          ) : (
            <p id="ob-birthdate-hint" className="text-xs text-muted">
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
          <label htmlFor="ob-phone" className="text-sm font-medium text-fg">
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
              onPhoneChange(e.target.value);
              setFieldErrors((f) => ({ ...f, phone: undefined }));
            }}
            placeholder={t("onboarding.phonePlaceholder")}
            className={INPUT_CLASS}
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
          {showTimezoneSelect || fieldErrors.timezone ? (
            <>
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
                  setFieldErrors((f) => ({ ...f, timezone: undefined }));
                }}
                className={SELECT_CLASS}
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
            </>
          ) : (
            <div className="flex items-center justify-between gap-2 rounded-lg border border-line bg-canvas px-3.5 py-2">
              <div className="min-w-0">
                <p className="text-xs font-medium text-muted">
                  {t("onboarding.timezoneLabel")}
                </p>
                <p className="truncate text-sm font-medium text-fg">
                  {selectedTimezoneLabel}
                </p>
              </div>
              <button
                type="button"
                onClick={() => setShowTimezoneSelect(true)}
                className="min-h-11 shrink-0 px-2 text-xs font-medium text-primary underline-offset-4 hover:underline"
              >
                {t("onboarding.timezoneChange")}
              </button>
            </div>
          )}
        </div>

        {!activeParokiId && activeParokis.length > 0 && (
          <div className="flex flex-col gap-1.5">
            <label htmlFor="ob-paroki" className="text-sm font-medium text-fg">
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
                fieldErrors.defaultParokiId ? "ob-paroki-err" : "ob-paroki-hint"
              }
              value={selectedParokiId}
              onChange={(e) => {
                onParokiChange(e.target.value);
                setFieldErrors((f) => ({ ...f, defaultParokiId: undefined }));
              }}
              className={SELECT_CLASS}
            >
              <option value="" disabled>
                {t("onboarding.parokiPlaceholder")}
              </option>
              {activeParokis.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.nama}
                </option>
              ))}
            </select>
            {fieldErrors.defaultParokiId ? (
              <p id="ob-paroki-err" className="text-xs text-danger-fg">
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
            : plannedSteps.length === 1
              ? t("onboarding.saveAndFinish")
              : t("onboarding.saveAndContinue")}
        </Button>
      </div>
    </form>
  );
}
