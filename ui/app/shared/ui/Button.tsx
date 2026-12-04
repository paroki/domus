import type { ButtonHTMLAttributes, Ref } from "react";

export type ButtonVariant =
  | "primary"
  | "secondary"
  | "outline"
  | "ghost"
  | "danger"
  | "danger-outline";
export type ButtonSize = "md" | "sm";

const base =
  "inline-flex items-center justify-center rounded-lg font-semibold no-underline transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary disabled:cursor-not-allowed disabled:opacity-50";

const sizes: Record<ButtonSize, string> = {
  md: "h-11 gap-2 px-5 text-sm",
  sm: "min-h-11 gap-1.5 px-3 text-xs sm:h-9 sm:min-h-0",
};

const variants: Record<ButtonVariant, string> = {
  primary: "bg-primary text-on-primary hover:opacity-90",
  secondary: "bg-neutral-bg text-neutral-fg hover:opacity-90",
  outline:
    "border border-primary bg-transparent text-primary hover:bg-primary/10",
  ghost: "bg-transparent text-primary hover:bg-primary/10",
  danger: "bg-danger text-on-danger hover:opacity-90",
  "danger-outline":
    "border border-danger-fg/30 bg-transparent text-danger-fg hover:bg-danger-bg",
};

/** Class names for button styling; use on <Link> or <a> too. */
export function buttonClass(
  variant: ButtonVariant = "primary",
  size: ButtonSize = "md",
) {
  return `${base} ${sizes[size]} ${variants[variant]}`;
}

export function Button({
  variant = "primary",
  size = "md",
  type = "button",
  className = "",
  ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: ButtonVariant;
  size?: ButtonSize;
  ref?: Ref<HTMLButtonElement>;
}) {
  return (
    <button
      type={type}
      className={`${buttonClass(variant, size)} ${className}`}
      {...props}
    />
  );
}
