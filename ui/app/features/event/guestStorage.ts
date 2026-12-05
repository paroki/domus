export interface SavedPublicGuest {
  statusToken: string;
  ticketCode: string;
  name: string;
}

export function guestStorageKey(shareToken: string): string {
  return `domus:event:guest:${shareToken}`;
}

export function loadSavedGuest(shareToken: string): SavedPublicGuest | null {
  if (typeof window === "undefined" || !shareToken) return null;
  try {
    const raw = window.localStorage.getItem(guestStorageKey(shareToken));
    if (!raw) return null;
    const parsed = JSON.parse(raw) as Partial<SavedPublicGuest>;
    if (
      typeof parsed.statusToken === "string" &&
      typeof parsed.ticketCode === "string" &&
      typeof parsed.name === "string"
    ) {
      return {
        statusToken: parsed.statusToken,
        ticketCode: parsed.ticketCode,
        name: parsed.name,
      };
    }
    return null;
  } catch {
    return null;
  }
}

export function saveGuestToStorage(
  shareToken: string,
  guest: SavedPublicGuest,
): void {
  if (typeof window === "undefined" || !shareToken) return;
  try {
    window.localStorage.setItem(
      guestStorageKey(shareToken),
      JSON.stringify(guest),
    );
  } catch {
    // ignore storage quota / private mode errors
  }
}

export function clearGuestFromStorage(shareToken: string): void {
  if (typeof window === "undefined" || !shareToken) return;
  try {
    window.localStorage.removeItem(guestStorageKey(shareToken));
  } catch {
    // ignore storage errors
  }
}
