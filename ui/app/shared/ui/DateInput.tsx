import { useEffect, useId, useRef, useState } from "react";

const ISO_DATE_RE = /^(\d{4})-(\d{2})-(\d{2})$/;
const DISPLAY_DATE_RE = /^(\d{2})\/(\d{2})\/(\d{4})$/;

export function isoToDisplayDate(iso?: string | null): string {
  if (!iso) return "";
  const match = ISO_DATE_RE.exec(iso.trim());
  if (!match) return "";
  return `${match[3]}/${match[2]}/${match[1]}`;
}

export function formatDigitsAsDate(raw: string): string {
  const digits = raw.replace(/\D/g, "").slice(0, 8);
  if (digits.length <= 2) return digits;
  if (digits.length <= 4) return `${digits.slice(0, 2)}/${digits.slice(2)}`;
  return `${digits.slice(0, 2)}/${digits.slice(2, 4)}/${digits.slice(4)}`;
}

export function parseSmartDateInput(raw: string): string {
  const trimmed = raw.trim();
  if (ISO_DATE_RE.test(trimmed)) {
    return isoToDisplayDate(trimmed);
  }
  return formatDigitsAsDate(raw);
}

export interface DateValidationResult {
  iso: string | null;
  error: string | null;
}

export function validateDisplayDate(
  display: string,
  opts?: { min?: string; max?: string },
): DateValidationResult {
  const trimmed = display.trim();
  if (!trimmed) {
    return { iso: "", error: null };
  }

  const match = DISPLAY_DATE_RE.exec(trimmed);
  if (!match) {
    return { iso: null, error: "Format tanggal harus DD/MM/YYYY" };
  }

  const day = Number(match[1]);
  const month = Number(match[2]);
  const year = Number(match[3]);

  if (year < 1000 || month < 1 || month > 12 || day < 1 || day > 31) {
    return { iso: null, error: "Tanggal tidak valid" };
  }

  const probe = new Date(Date.UTC(year, month - 1, day));
  if (
    probe.getUTCFullYear() !== year ||
    probe.getUTCMonth() !== month - 1 ||
    probe.getUTCDate() !== day
  ) {
    return { iso: null, error: "Tanggal tidak valid" };
  }

  const iso = `${match[3]}-${match[2]}-${match[1]}`;
  if (opts?.min && iso < opts.min) {
    return {
      iso: null,
      error: `Tanggal minimal ${isoToDisplayDate(opts.min) || opts.min}`,
    };
  }
  if (opts?.max && iso > opts.max) {
    return {
      iso: null,
      error: `Tanggal maksimal ${isoToDisplayDate(opts.max) || opts.max}`,
    };
  }

  return { iso, error: null };
}

export interface DateInputProps {
  id?: string;
  name?: string;
  value: string;
  onChange: (isoDate: string) => void;
  min?: string;
  max?: string;
  required?: boolean;
  disabled?: boolean;
  placeholder?: string;
  autoComplete?: string;
  className?: string;
  "aria-invalid"?: boolean;
  "aria-describedby"?: string;
}

const DEFAULT_CLASS =
  "h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-sm text-fg";

export function DateInput({
  id,
  name,
  value,
  onChange,
  min,
  max,
  required,
  disabled,
  placeholder = "DD/MM/YYYY",
  autoComplete,
  className = DEFAULT_CLASS,
  "aria-invalid": ariaInvalidProp,
  "aria-describedby": ariaDescribedByProp,
}: DateInputProps) {
  const autoErrorId = useId();
  const inputRef = useRef<HTMLInputElement>(null);
  const lastEmittedIsoRef = useRef<string>(value);
  const [display, setDisplay] = useState<string>(() => isoToDisplayDate(value));
  const [localError, setLocalError] = useState<string | null>(null);

  useEffect(() => {
    if (value !== lastEmittedIsoRef.current) {
      lastEmittedIsoRef.current = value;
      setDisplay(isoToDisplayDate(value));
      setLocalError(null);
      inputRef.current?.setCustomValidity("");
    }
  }, [value]);

  const emit = (iso: string) => {
    if (lastEmittedIsoRef.current !== iso) {
      lastEmittedIsoRef.current = iso;
      onChange(iso);
    }
  };

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const nextDisplay = parseSmartDateInput(e.target.value);
    setDisplay(nextDisplay);

    if (!nextDisplay) {
      setLocalError(null);
      e.target.setCustomValidity("");
      emit("");
      return;
    }

    if (nextDisplay.length === 10) {
      const result = validateDisplayDate(nextDisplay, { min, max });
      setLocalError(result.error);
      e.target.setCustomValidity(result.error ?? "");
      emit(result.iso ?? "");
      return;
    }

    setLocalError(null);
    e.target.setCustomValidity("Format tanggal harus DD/MM/YYYY");
    emit("");
  };

  const handleBlur = () => {
    const result = validateDisplayDate(display, { min, max });
    setLocalError(result.error);
    inputRef.current?.setCustomValidity(result.error ?? "");
  };

  const handleInvalid = () => {
    const result = validateDisplayDate(display, { min, max });
    if (result.error) {
      setLocalError(result.error);
    }
  };

  const describedBy =
    [ariaDescribedByProp, localError ? autoErrorId : undefined]
      .filter(Boolean)
      .join(" ") || undefined;

  return (
    <>
      <input
        ref={inputRef}
        id={id}
        name={name}
        type="text"
        inputMode="numeric"
        maxLength={10}
        required={required}
        disabled={disabled}
        placeholder={placeholder}
        autoComplete={autoComplete}
        value={display}
        onChange={handleChange}
        onBlur={handleBlur}
        onInvalid={handleInvalid}
        aria-invalid={Boolean(ariaInvalidProp || localError) || undefined}
        aria-describedby={describedBy}
        className={className}
      />
      {localError ? (
        <p
          id={autoErrorId}
          role="alert"
          className="text-xs font-normal text-danger-fg"
        >
          {localError}
        </p>
      ) : null}
    </>
  );
}
