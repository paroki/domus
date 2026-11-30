import { Monitor, Moon, Palette, Sun } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import { type Mode, type Theme, useTheme } from "~/shared/theme/theme";

const nextMode: Record<Mode, Mode> = {
  system: "light",
  light: "dark",
  dark: "system",
};
const modeIcon = { system: Monitor, light: Sun, dark: Moon } as const;
const nextTheme: Record<Theme, Theme> = {
  green: "terracotta",
  terracotta: "green",
};

export function ThemeToggle() {
  const { t } = useTranslation();
  const { theme, mode, setTheme, setMode } = useTheme();
  const [announcement, setAnnouncement] = useState("");
  const ModeIcon = modeIcon[mode];
  const upcomingMode = nextMode[mode];
  const upcomingTheme = nextTheme[theme];

  return (
    <div className="my-1 border-y border-line py-1">
      <p className="px-3 py-1 text-[11px] font-semibold uppercase tracking-wider text-muted">
        {t("theme.sectionLabel")}
      </p>
      <span role="status" aria-live="polite" className="sr-only">
        {announcement}
      </span>
      <button
        type="button"
        role="menuitem"
        aria-label={t("theme.modeLabel", {
          mode: t(`theme.mode.${mode}`),
          next: t(`theme.mode.${upcomingMode}`),
        })}
        onClick={() => {
          setMode(upcomingMode);
          setAnnouncement(
            t("theme.changed", { value: t(`theme.mode.${upcomingMode}`) }),
          );
        }}
        className="flex min-h-11 w-full items-center justify-between gap-2.5 rounded-lg px-3 py-2 text-left text-sm text-fg hover:bg-fg/8"
      >
        <span className="flex items-center gap-2.5 font-medium">
          <ModeIcon aria-hidden className="size-4 text-muted" />
          {t(`theme.mode.${mode}`)}
        </span>
        <span className="text-xs text-muted">
          {t("theme.nextHint", { next: t(`theme.mode.${upcomingMode}`) })}
        </span>
      </button>
      <button
        type="button"
        role="menuitem"
        aria-label={t("theme.colorLabel", {
          theme: t(`theme.color.${theme}`),
          next: t(`theme.color.${upcomingTheme}`),
        })}
        onClick={() => {
          setTheme(upcomingTheme);
          setAnnouncement(
            t("theme.changed", { value: t(`theme.color.${upcomingTheme}`) }),
          );
        }}
        className="flex min-h-11 w-full items-center justify-between gap-2.5 rounded-lg px-3 py-2 text-left text-sm text-fg hover:bg-fg/8"
      >
        <span className="flex items-center gap-2.5 font-medium">
          <Palette aria-hidden className="size-4 text-muted" />
          {t(`theme.color.${theme}`)}
        </span>
        <span className="text-xs text-muted">
          {t("theme.nextHint", { next: t(`theme.color.${upcomingTheme}`) })}
        </span>
      </button>
    </div>
  );
}
