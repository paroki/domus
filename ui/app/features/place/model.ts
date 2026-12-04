import i18n from "~/shared/i18n";

export const DEFAULT_PLACE_RADIUS_METERS = 100;
export const MIN_PLACE_RADIUS_METERS = 10;
export const MAX_PLACE_RADIUS_METERS = 5000;

export type PlaceVisibility = "public" | "private";
export type PlaceScopeTab = "all" | "parish" | "mine";

export function buildGoogleMapsSearchUrl(
  latitude: number,
  longitude: number,
): string {
  return `https://www.google.com/maps/search/?api=1&query=${latitude},${longitude}`;
}

export function canCreateParishPlace(roles?: string[] | null): boolean {
  return Boolean(roles?.includes("tenant:paroki-admin"));
}

export function placeVisibilityMeta(visibility?: string): {
  label: string;
  tone: "neutral" | "success" | "warning";
} {
  if (visibility === "private") {
    return { label: i18n.t("place.visibilityPrivate"), tone: "warning" };
  }
  return { label: i18n.t("place.visibilityPublic"), tone: "success" };
}
