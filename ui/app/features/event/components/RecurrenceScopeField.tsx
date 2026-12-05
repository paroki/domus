import { useTranslation } from "react-i18next";
import type { EventApplyTo } from "../model";

/** Radio group selecting whether a change applies to one or future recurring events. */
export function RecurrenceScopeField({
  name,
  value,
  onChange,
  inline = false,
}: {
  name: string;
  value: EventApplyTo;
  onChange: (scope: EventApplyTo) => void;
  inline?: boolean;
}) {
  const { t } = useTranslation();

  return (
    <fieldset
      className={
        inline
          ? "space-y-2 rounded-lg border border-line p-3"
          : "mt-4 space-y-2"
      }
    >
      <legend
        className={
          inline
            ? "px-1 text-xs font-semibold text-muted"
            : "text-xs font-semibold text-muted"
        }
      >
        {t("event.scopeLabel")}
      </legend>
      <div
        className={
          inline
            ? "flex flex-col gap-2 sm:flex-row sm:gap-4"
            : "flex flex-col gap-2"
        }
      >
        <label className="flex min-h-11 cursor-pointer items-center gap-2 text-sm text-fg sm:min-h-0">
          <input
            type="radio"
            name={name}
            value="single"
            checked={value === "single"}
            onChange={() => onChange("single")}
          />
          {t("event.scopeSingle")}
        </label>
        <label className="flex min-h-11 cursor-pointer items-center gap-2 text-sm text-fg sm:min-h-0">
          <input
            type="radio"
            name={name}
            value="future"
            checked={value === "future"}
            onChange={() => onChange("future")}
          />
          {t("event.scopeFuture")}
        </label>
      </div>
    </fieldset>
  );
}
