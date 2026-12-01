import type { HTMLAttributes, Ref } from "react";

export function Card({
  className = "",
  ref,
  ...props
}: HTMLAttributes<HTMLDivElement> & { ref?: Ref<HTMLDivElement> }) {
  return (
    <div
      ref={ref}
      className={`rounded-xl border border-line bg-surface ${className}`}
      {...props}
    />
  );
}
