import {
  AlertTriangle,
  Crosshair,
  ExternalLink,
  Link2,
  Loader2,
  Trash2,
} from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Badge } from "~/shared/ui/Badge";
import { Button } from "~/shared/ui/Button";
import { useResolveMapURL } from "../api/actions";
import { resolvePlaceError } from "../api/errors";
import {
  buildGoogleMapsSearchUrl,
  DEFAULT_PLACE_RADIUS_METERS,
  MAX_PLACE_RADIUS_METERS,
  MIN_PLACE_RADIUS_METERS,
} from "../model";

export interface PlaceCoordinatesValue {
  latitude: string;
  longitude: string;
  radiusMeters: string;
  mapUrl: string;
}

function parseFiniteNumber(raw: string): number | null {
  const trimmed = raw.trim();
  if (!trimmed) return null;
  const n = Number(trimmed);
  return Number.isFinite(n) ? n : null;
}

export function PlaceCoordinatesInput({
  value,
  onChange,
  disabled = false,
  showClearCoordinates = false,
  onClearCoordinates,
}: {
  value: PlaceCoordinatesValue;
  onChange: (next: PlaceCoordinatesValue) => void;
  disabled?: boolean;
  showClearCoordinates?: boolean;
  onClearCoordinates?: () => void;
}) {
  const { t } = useTranslation();
  const resolveMapUrl = useResolveMapURL();

  const [locating, setLocating] = useState(false);
  const [gpsAccuracy, setGpsAccuracy] = useState<number | null>(null);
  const [gpsNotice, setGpsNotice] = useState<string | null>(null);
  const [mapResolveError, setMapResolveError] = useState<string | null>(null);
  const [mapResolvedNotice, setMapResolvedNotice] = useState(false);

  const parsedLat = parseFiniteNumber(value.latitude);
  const parsedLng = parseFiniteNumber(value.longitude);
  const hasValidCoords =
    parsedLat !== null &&
    parsedLng !== null &&
    parsedLat >= -90 &&
    parsedLat <= 90 &&
    parsedLng >= -180 &&
    parsedLng <= 180;

  const parsedRadius =
    parseFiniteNumber(value.radiusMeters) ?? DEFAULT_PLACE_RADIUS_METERS;
  const accuracyExceedsRadius =
    gpsAccuracy !== null && gpsAccuracy > parsedRadius;

  function handleUseMyLocation() {
    setGpsNotice(null);
    setMapResolvedNotice(false);
    if (typeof navigator === "undefined" || !navigator.geolocation) {
      setGpsNotice(t("place.gpsUnavailable"));
      return;
    }
    setLocating(true);
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        setLocating(false);
        const accuracy = Math.round(pos.coords.accuracy);
        setGpsAccuracy(accuracy);
        onChange({
          ...value,
          latitude: pos.coords.latitude.toFixed(6),
          longitude: pos.coords.longitude.toFixed(6),
        });
      },
      (err) => {
        setLocating(false);
        if (err.code === err.PERMISSION_DENIED) {
          setGpsNotice(t("place.gpsDenied"));
        } else if (err.code === err.POSITION_UNAVAILABLE) {
          setGpsNotice(t("place.gpsUnavailable"));
        } else {
          setGpsNotice(t("place.gpsError"));
        }
      },
      { enableHighAccuracy: true, timeout: 10000, maximumAge: 0 },
    );
  }

  async function handleResolveMapUrl() {
    const trimmed = value.mapUrl.trim();
    if (!trimmed) return;
    setMapResolveError(null);
    setMapResolvedNotice(false);
    setGpsNotice(null);
    try {
      const res = await resolveMapUrl.mutateAsync({ url: trimmed });
      setGpsAccuracy(null);
      onChange({
        ...value,
        mapUrl: res.resolvedUrl,
        latitude: res.latitude.toFixed(6),
        longitude: res.longitude.toFixed(6),
      });
      setMapResolvedNotice(true);
    } catch (err) {
      setMapResolveError(resolvePlaceError(err));
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center gap-2">
        <Button
          type="button"
          variant="outline"
          onClick={handleUseMyLocation}
          disabled={disabled || locating}
        >
          {locating ? (
            <Loader2 aria-hidden className="size-4 animate-spin" />
          ) : (
            <Crosshair aria-hidden className="size-4" />
          )}
          {locating ? t("place.locatingGps") : t("place.useMyLocation")}
        </Button>

        {gpsAccuracy !== null && (
          <Badge tone={accuracyExceedsRadius ? "warning" : "success"}>
            {t("place.gpsAccuracyBadge", { meters: gpsAccuracy })}
          </Badge>
        )}

        {hasValidCoords && (
          <a
            href={buildGoogleMapsSearchUrl(parsedLat, parsedLng)}
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex min-h-10 items-center gap-1.5 rounded-lg border border-line bg-canvas px-3 text-xs font-medium text-accent hover:bg-surface-2"
          >
            <ExternalLink aria-hidden className="size-3.5" />
            {t("place.openGoogleMaps")}
          </a>
        )}

        {showClearCoordinates &&
          onClearCoordinates &&
          (value.latitude.trim() || value.longitude.trim()) && (
            <Button
              type="button"
              variant="ghost"
              disabled={disabled}
              onClick={() => {
                setGpsAccuracy(null);
                setGpsNotice(null);
                onClearCoordinates();
              }}
            >
              <Trash2 aria-hidden className="size-4" />
              {t("place.clearCoordinates")}
            </Button>
          )}
      </div>

      {accuracyExceedsRadius && gpsAccuracy !== null && (
        <div
          role="status"
          className="flex items-start gap-2 rounded-lg border border-warning-fg/30 bg-warning-bg px-3.5 py-2.5 text-xs text-warning-fg"
        >
          <AlertTriangle aria-hidden className="mt-0.5 size-4 shrink-0" />
          <span>
            {t("place.gpsAccuracyWarning", {
              accuracy: gpsAccuracy,
              radius: parsedRadius,
            })}
          </span>
        </div>
      )}

      {gpsNotice && (
        <p
          role="alert"
          className="rounded-lg border border-warning-fg/30 bg-warning-bg px-3.5 py-2 text-xs text-warning-fg"
        >
          {gpsNotice}
        </p>
      )}

      <div className="space-y-1.5">
        <label
          htmlFor="place-map-url"
          className="block text-sm font-medium text-fg"
        >
          {t("place.mapUrlLabel")}
        </label>
        <div className="flex flex-col gap-2 sm:flex-row">
          <input
            id="place-map-url"
            type="url"
            value={value.mapUrl}
            disabled={disabled}
            onChange={(e) => {
              setMapResolveError(null);
              setMapResolvedNotice(false);
              onChange({ ...value, mapUrl: e.target.value });
            }}
            placeholder={t("place.mapUrlPlaceholder")}
            className="h-11 min-w-0 flex-1 rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted disabled:opacity-60 sm:text-sm"
          />
          <Button
            type="button"
            variant="outline"
            disabled={
              disabled || !value.mapUrl.trim() || resolveMapUrl.isPending
            }
            onClick={handleResolveMapUrl}
            className="shrink-0"
          >
            {resolveMapUrl.isPending ? (
              <Loader2 aria-hidden className="size-4 animate-spin" />
            ) : (
              <Link2 aria-hidden className="size-4" />
            )}
            {resolveMapUrl.isPending
              ? t("place.resolvingMapUrl")
              : t("place.resolveMapUrlAction")}
          </Button>
        </div>
        {mapResolveError && (
          <p role="alert" className="text-xs text-danger-fg">
            {mapResolveError}
          </p>
        )}
        {mapResolvedNotice && !mapResolveError && (
          <p role="status" className="text-xs text-success-fg">
            {t("place.mapUrlResolved")}
          </p>
        )}
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
          {t("place.latitudeLabel")}
          <input
            type="number"
            step="any"
            min={-90}
            max={90}
            value={value.latitude}
            disabled={disabled}
            onChange={(e) => {
              setGpsAccuracy(null);
              onChange({ ...value, latitude: e.target.value });
            }}
            placeholder="-6.200000"
            className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted disabled:opacity-60 sm:text-sm"
          />
        </label>

        <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
          {t("place.longitudeLabel")}
          <input
            type="number"
            step="any"
            min={-180}
            max={180}
            value={value.longitude}
            disabled={disabled}
            onChange={(e) => {
              setGpsAccuracy(null);
              onChange({ ...value, longitude: e.target.value });
            }}
            placeholder="106.816666"
            className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted disabled:opacity-60 sm:text-sm"
          />
        </label>

        <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
          {t("place.radiusLabel")}
          <input
            type="number"
            min={MIN_PLACE_RADIUS_METERS}
            max={MAX_PLACE_RADIUS_METERS}
            step={1}
            value={value.radiusMeters}
            disabled={disabled}
            onChange={(e) =>
              onChange({ ...value, radiusMeters: e.target.value })
            }
            placeholder={String(DEFAULT_PLACE_RADIUS_METERS)}
            className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted disabled:opacity-60 sm:text-sm"
          />
        </label>
      </div>
    </div>
  );
}
