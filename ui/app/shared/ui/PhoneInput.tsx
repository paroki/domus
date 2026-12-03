import { type RefObject, useEffect, useId, useRef, useState } from "react";

const LOCAL_MIN_DIGITS = 8;
const LOCAL_MAX_DIGITS = 13;

export function stripIdPhonePrefix(raw: string): string {
  const trimmed = raw.trim();
  if (!trimmed) return "";

  let normalized = trimmed.replace(/[\s\-().]/g, "");
  if (normalized.startsWith("+62")) {
    normalized = normalized.slice(3);
  } else if (normalized.startsWith("62")) {
    normalized = normalized.slice(2);
  }
  normalized = normalized.replace(/^0+/, "");

  return normalized.replace(/\D/g, "").slice(0, LOCAL_MAX_DIGITS);
}

export function formatLocalPhoneDigits(digits: string): string {
  const clean = digits.replace(/\D/g, "").slice(0, LOCAL_MAX_DIGITS);
  if (clean.length <= 3) return clean;
  if (clean.length <= 7) return `${clean.slice(0, 3)}-${clean.slice(3)}`;
  return `${clean.slice(0, 3)}-${clean.slice(3, 7)}-${clean.slice(7)}`;
}

export function e164ToLocalPhoneDisplay(value?: string | null): string {
  if (!value) return "";
  return formatLocalPhoneDigits(stripIdPhonePrefix(value));
}

export function formatPhone(value?: string | null): string {
  const trimmed = value?.trim() ?? "";
  if (!trimmed) return "";
  if (trimmed.startsWith("+") && !trimmed.startsWith("+62")) {
    return trimmed;
  }
  const digits = stripIdPhonePrefix(trimmed);
  if (!digits) return trimmed;
  return `+62 ${formatLocalPhoneDigits(digits)}`;
}

export interface PhoneValidationResult {
  e164: string | null;
  error: string | null;
}

export function validateLocalPhone(digits: string): PhoneValidationResult {
  const clean = digits.replace(/\D/g, "");
  if (!clean) {
    return { e164: "", error: null };
  }
  if (!/^[1-9]/.test(clean)) {
    return { e164: null, error: "Nomor HP tidak valid" };
  }
  if (clean.length < LOCAL_MIN_DIGITS || clean.length > LOCAL_MAX_DIGITS) {
    return {
      e164: null,
      error: `Nomor HP harus ${LOCAL_MIN_DIGITS}–${LOCAL_MAX_DIGITS} digit setelah +62`,
    };
  }
  return { e164: `+62${clean}`, error: null };
}

export interface PhoneInputProps {
  id?: string;
  name?: string;
  inputRef?: RefObject<HTMLInputElement | null>;
  value: string;
  onChange: (e164Phone: string) => void;
  required?: boolean;
  disabled?: boolean;
  readOnly?: boolean;
  placeholder?: string;
  autoComplete?: string;
  className?: string;
  "aria-invalid"?: boolean;
  "aria-describedby"?: string;
}

const DEFAULT_WRAPPER_CLASS =
  "flex h-11 w-full items-stretch rounded-lg border border-line bg-canvas focus-within:border-accent focus-within:ring-2 focus-within:ring-accent/20";

export function PhoneInput({
  id,
  name,
  inputRef: externalRef,
  value,
  onChange,
  required,
  disabled,
  readOnly,
  placeholder = "812-3456-7890",
  autoComplete = "tel-national",
  className,
  "aria-invalid": ariaInvalidProp,
  "aria-describedby": ariaDescribedByProp,
}: PhoneInputProps) {
  const autoErrorId = useId();
  const internalRef = useRef<HTMLInputElement>(null);
  const inputRef = externalRef ?? internalRef;
  const lastEmittedRef = useRef<string>(value);
  const [display, setDisplay] = useState<string>(() =>
    e164ToLocalPhoneDisplay(value),
  );
  const [localError, setLocalError] = useState<string | null>(null);

  useEffect(() => {
    if (value !== lastEmittedRef.current) {
      lastEmittedRef.current = value;
      setDisplay(e164ToLocalPhoneDisplay(value));
      setLocalError(null);
      inputRef.current?.setCustomValidity("");
    }
  }, [value]);

  const emit = (e164: string) => {
    if (lastEmittedRef.current !== e164) {
      lastEmittedRef.current = e164;
      onChange(e164);
    }
  };

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const digits = stripIdPhonePrefix(e.target.value);
    const nextDisplay = formatLocalPhoneDigits(digits);
    setDisplay(nextDisplay);

    if (!digits) {
      setLocalError(null);
      e.target.setCustomValidity("");
      emit("");
      return;
    }

    const result = validateLocalPhone(digits);
    if (result.e164) {
      setLocalError(null);
      e.target.setCustomValidity("");
      emit(result.e164);
      return;
    }

    setLocalError(null);
    e.target.setCustomValidity(result.error ?? "Nomor HP tidak valid");
    emit("");
  };

  const handleBlur = () => {
    const digits = stripIdPhonePrefix(display);
    const result = validateLocalPhone(digits);
    setLocalError(result.error);
    inputRef.current?.setCustomValidity(result.error ?? "");
  };

  const handleInvalid = () => {
    const digits = stripIdPhonePrefix(display);
    const result = validateLocalPhone(digits);
    if (result.error) {
      setLocalError(result.error);
    }
  };

  const describedBy =
    [ariaDescribedByProp, localError ? autoErrorId : undefined]
      .filter(Boolean)
      .join(" ") || undefined;

  const wrapperClass = className
    ? `${DEFAULT_WRAPPER_CLASS} ${className}`
    : DEFAULT_WRAPPER_CLASS;

  return (
    <>
      <div className={wrapperClass}>
        <span className="inline-flex select-none items-center rounded-l-lg border-r border-line bg-surface-2/60 px-3 text-sm font-medium text-muted">
          +62
        </span>
        <input
          ref={inputRef}
          id={id}
          name={name}
          type="tel"
          inputMode="numeric"
          maxLength={15}
          required={required}
          disabled={disabled}
          readOnly={readOnly}
          placeholder={placeholder}
          autoComplete={autoComplete}
          value={display}
          onChange={handleChange}
          onBlur={handleBlur}
          onInvalid={handleInvalid}
          aria-invalid={Boolean(ariaInvalidProp || localError) || undefined}
          aria-describedby={describedBy}
          className="min-w-0 flex-1 rounded-r-lg bg-transparent px-3.5 text-base sm:text-sm text-fg outline-none placeholder:text-muted disabled:cursor-not-allowed disabled:opacity-60"
        />
      </div>
      {localError ? (
        <p
          id={autoErrorId}
          role="alert"
          className="mt-1 text-xs font-normal text-danger-fg"
        >
          {localError}
        </p>
      ) : null}
    </>
  );
}
