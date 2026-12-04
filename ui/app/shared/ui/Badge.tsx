import type { HTMLAttributes } from "react";

export type BadgeTone = "success" | "warning" | "danger" | "info" | "neutral";
export type BadgeVariant = "soft" | "solid";

const tones: Record<BadgeVariant, Record<BadgeTone, string>> = {
  soft: {
    success: "bg-success-bg text-success-fg",
    warning: "bg-warning-bg text-warning-fg",
    danger: "bg-danger-bg text-danger-fg",
    info: "bg-blue-100 text-blue-800",
    neutral: "bg-neutral-bg text-neutral-fg",
  },
  solid: {
    success: "bg-green-600 text-white",
    warning: "bg-orange-600 text-white",
    danger: "bg-red-600 text-white",
    info: "bg-blue-600 text-white",
    neutral: "bg-neutral-fg text-canvas",
  },
};

export function Badge({
  tone = "neutral",
  variant = "soft",
  className = "",
  ...props
}: HTMLAttributes<HTMLSpanElement> & {
  tone?: BadgeTone;
  variant?: BadgeVariant;
}) {
  return (
    <span
      className={`inline-flex items-center rounded-full px-3 py-1 text-xs font-semibold ${tones[variant][tone]} ${className}`}
      {...props}
    />
  );
}
