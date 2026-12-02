/**
 * Validates an internal redirect path from `?returnTo=...` to prevent open redirects.
 * Returns `fallback` when missing, empty, or pointing to an external/protocol-relative URL.
 */
export function resolveReturnTo(
  raw: string | null | undefined,
  fallback: string,
): string {
  if (!raw) return fallback;
  const trimmed = raw.trim();
  if (!trimmed.startsWith("/") || trimmed.startsWith("//")) {
    return fallback;
  }
  return trimmed;
}
