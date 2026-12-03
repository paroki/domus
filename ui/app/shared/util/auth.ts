export const INVITE_OTP_CHANNEL_PRIORITY = ["whatsapp", "email"] as const;
export type InviteOtpChannel = (typeof INVITE_OTP_CHANNEL_PRIORITY)[number];

export function resolveInviteOtpChannels(
  raw?: string[] | null,
): InviteOtpChannel[] {
  if (!raw?.length) return [];
  const enabled = new Set(raw.map((ch) => ch.trim().toLowerCase()));
  return INVITE_OTP_CHANNEL_PRIORITY.filter((ch) => enabled.has(ch));
}

export function isPlaceholderEmail(email?: string | null): boolean {
  return Boolean(email?.trim().toLowerCase().endsWith("@pending.domus.local"));
}

export function isPlaceholderName(
  name?: string | null,
  phone?: string | null,
): boolean {
  const trimmedName = name?.trim();
  const trimmedPhone = phone?.trim();
  return Boolean(trimmedName && trimmedPhone && trimmedName === trimmedPhone);
}
