import {
  ExternalLink,
  Loader2,
  MapPin,
  Pencil,
  RotateCcw,
  Trash2,
} from "lucide-react";
import { type FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { InductiveEmptyState, InductivePageHeader } from "~/shared/ui/iui";
import { useDeletePlace, useUpdatePlace } from "../api/actions";
import { resolvePlaceError } from "../api/errors";
import { usePlace } from "../api/queries";
import {
  PlaceCoordinatesInput,
  type PlaceCoordinatesValue,
} from "../components/PlaceCoordinatesInput";
import {
  buildGoogleMapsSearchUrl,
  DEFAULT_PLACE_RADIUS_METERS,
  MAX_PLACE_RADIUS_METERS,
  MIN_PLACE_RADIUS_METERS,
  type PlaceVisibility,
  placeVisibilityMeta,
} from "../model";
import type { Route } from "./+types/PlaceDetailPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("place.detailFallbackTitle")} · Domus` }];
}

export default function PlaceDetailPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { placeId = "" } = useParams();
  const { data: me } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const placeQuery = usePlace(placeId, hasParish);
  const place = placeQuery.data;

  const updatePlace = useUpdatePlace(placeId);
  const deletePlace = useDeletePlace();

  // Section 1: Basic info inline edit
  const [editingBasic, setEditingBasic] = useState(false);
  const [name, setName] = useState("");
  const [visibility, setVisibility] = useState<PlaceVisibility>("public");
  const [address, setAddress] = useState("");
  const [notes, setNotes] = useState("");
  const [basicError, setBasicError] = useState<string | null>(null);
  const [basicSaved, setBasicSaved] = useState(false);

  // Section 2: Coordinates inline edit
  const [editingCoords, setEditingCoords] = useState(false);
  const [coords, setCoords] = useState<PlaceCoordinatesValue>({
    latitude: "",
    longitude: "",
    radiusMeters: String(DEFAULT_PLACE_RADIUS_METERS),
    mapUrl: "",
  });
  const [clearCoordsRequested, setClearCoordsRequested] = useState(false);
  const [coordsError, setCoordsError] = useState<string | null>(null);
  const [coordsSaved, setCoordsSaved] = useState(false);

  // Danger zone inline delete confirmation
  const [pendingDelete, setPendingDelete] = useState(false);
  const [deleteError, setDeleteError] = useState<string | null>(null);

  useEffect(() => {
    if (!place || editingBasic) return;
    setName(place.name ?? "");
    setVisibility(place.visibility ?? "public");
    setAddress(place.address ?? "");
    setNotes(place.notes ?? "");
  }, [place, editingBasic]);

  useEffect(() => {
    if (!place || editingCoords) return;
    setCoords({
      latitude: place.latitude != null ? String(place.latitude) : "",
      longitude: place.longitude != null ? String(place.longitude) : "",
      radiusMeters: String(place.radiusMeters ?? DEFAULT_PLACE_RADIUS_METERS),
      mapUrl: place.mapUrl ?? "",
    });
    setClearCoordsRequested(false);
  }, [place, editingCoords]);

  async function handleSaveBasic(e: FormEvent) {
    e.preventDefault();
    if (!place) return;
    setBasicError(null);
    setBasicSaved(false);
    const trimmedAddress = address.trim();
    const trimmedNotes = notes.trim();
    try {
      await updatePlace.mutateAsync({
        name: name.trim(),
        visibility: place.orgId ? visibility : undefined,
        address: trimmedAddress || undefined,
        clearAddress: !trimmedAddress && Boolean(place.address),
        notes: trimmedNotes || undefined,
        clearNotes: !trimmedNotes && Boolean(place.notes),
      });
      setEditingBasic(false);
      setBasicSaved(true);
    } catch (err) {
      setBasicError(resolvePlaceError(err));
    }
  }

  async function handleSaveCoords(e: FormEvent) {
    e.preventDefault();
    if (!place) return;
    setCoordsError(null);
    setCoordsSaved(false);

    const latTrimmed = coords.latitude.trim();
    const lngTrimmed = coords.longitude.trim();
    if (Boolean(latTrimmed) !== Boolean(lngTrimmed)) {
      setCoordsError(t("place.invalidCoordinatesError"));
      return;
    }

    let latitude: number | undefined;
    let longitude: number | undefined;
    if (latTrimmed && lngTrimmed) {
      const latNum = Number(latTrimmed);
      const lngNum = Number(lngTrimmed);
      if (
        !Number.isFinite(latNum) ||
        !Number.isFinite(lngNum) ||
        latNum < -90 ||
        latNum > 90 ||
        lngNum < -180 ||
        lngNum > 180
      ) {
        setCoordsError(t("place.invalidCoordinatesError"));
        return;
      }
      latitude = latNum;
      longitude = lngNum;
    }

    const radiusTrimmed = coords.radiusMeters.trim();
    const radiusNum = radiusTrimmed
      ? Number(radiusTrimmed)
      : DEFAULT_PLACE_RADIUS_METERS;
    if (
      !Number.isInteger(radiusNum) ||
      radiusNum < MIN_PLACE_RADIUS_METERS ||
      radiusNum > MAX_PLACE_RADIUS_METERS
    ) {
      setCoordsError(t("place.invalidRadiusError"));
      return;
    }

    const trimmedMapUrl = coords.mapUrl.trim();
    const shouldClearCoords =
      (clearCoordsRequested || (!latTrimmed && !lngTrimmed)) &&
      place.latitude != null;

    try {
      await updatePlace.mutateAsync({
        latitude,
        longitude,
        clearCoordinates: shouldClearCoords || undefined,
        radiusMeters: radiusNum,
        mapUrl: trimmedMapUrl || undefined,
        clearMapUrl: !trimmedMapUrl && Boolean(place.mapUrl),
      });
      setEditingCoords(false);
      setClearCoordsRequested(false);
      setCoordsSaved(true);
    } catch (err) {
      setCoordsError(resolvePlaceError(err));
    }
  }

  async function handleConfirmDelete() {
    if (!place) return;
    setDeleteError(null);
    try {
      await deletePlace.mutateAsync(place.id);
      navigate("/place");
    } catch (err) {
      setDeleteError(resolvePlaceError(err));
    }
  }

  if (!hasParish) {
    return (
      <div className="mx-auto flex w-full max-w-4xl flex-col gap-6">
        <InductiveEmptyState
          icon={MapPin}
          title={t("place.noParishTitle")}
          description={t("place.noParishDescription")}
        />
      </div>
    );
  }

  if (placeQuery.isLoading) {
    return (
      <div className="mx-auto flex w-full max-w-4xl flex-col gap-6">
        <Card className="flex items-center justify-center gap-2 py-12 text-sm text-muted">
          <Loader2 aria-hidden className="size-4 animate-spin" />
          {t("place.loadingDetail")}
        </Card>
      </div>
    );
  }

  if (placeQuery.isError || !place) {
    return (
      <div className="mx-auto flex w-full max-w-4xl flex-col gap-6">
        <Card className="flex flex-col items-center gap-3 py-10 text-center">
          <p className="text-sm text-danger-fg">
            {resolvePlaceError(placeQuery.error)}
          </p>
          <div className="flex items-center gap-2">
            <Button
              type="button"
              variant="outline"
              onClick={() => placeQuery.refetch()}
            >
              <RotateCcw aria-hidden className="size-4" />
              {t("place.retry")}
            </Button>
            <Link to="/place" className={buttonClass("outline")}>
              {t("place.backToList")}
            </Link>
          </div>
        </Card>
      </div>
    );
  }

  const vis = placeVisibilityMeta(place.visibility);
  const hasCoords = place.latitude != null && place.longitude != null;
  const mapsHref = hasCoords
    ? buildGoogleMapsSearchUrl(
        place.latitude as number,
        place.longitude as number,
      )
    : place.mapUrl;

  return (
    <div className="mx-auto flex w-full max-w-4xl flex-col gap-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("place.breadcrumbHome"), to: "/" },
          { label: t("place.title"), to: "/place" },
          { label: place.name },
        ]}
        title={place.name}
        subtitle={place.orgName || t("place.parishWideOption")}
        meta={
          <div className="flex flex-wrap items-center gap-2 pt-1">
            <Badge tone="neutral">
              {place.orgName || t("place.parishBadge")}
            </Badge>
            <Badge tone={vis.tone}>{vis.label}</Badge>
            <Badge tone="neutral">
              {t("place.radiusUnit", { meters: place.radiusMeters })}
            </Badge>
          </div>
        }
        action={
          <Link to="/place" className={buttonClass("outline")}>
            {t("place.backToList")}
          </Link>
        }
      />

      {/* Section 1: Basic Info */}
      <Card className="p-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 className="text-base font-semibold text-fg">
              {t("place.sectionBasicTitle")}
            </h2>
            <p className="text-xs text-muted">
              {t("place.sectionBasicDescription")}
            </p>
          </div>
          {place.canManage && !editingBasic && (
            <Button
              type="button"
              variant="outline"
              onClick={() => {
                setBasicError(null);
                setBasicSaved(false);
                setEditingBasic(true);
              }}
            >
              <Pencil aria-hidden className="size-4" />
              {t("place.editAction")}
            </Button>
          )}
        </div>

        {basicSaved && !editingBasic && (
          <p
            role="status"
            aria-live="polite"
            className="mt-4 rounded-lg border border-success-fg/30 bg-success-bg px-3.5 py-2 text-sm font-medium text-success-fg"
          >
            {t("place.savedFeedback")}
          </p>
        )}

        {!editingBasic ? (
          <dl className="mt-4 grid gap-4 sm:grid-cols-2">
            <div>
              <dt className="text-xs font-medium text-muted">
                {t("place.ownerLabel")}
              </dt>
              <dd className="mt-1 text-sm text-fg">
                {place.orgName || t("place.parishWideOption")}
              </dd>
            </div>
            <div>
              <dt className="text-xs font-medium text-muted">
                {t("place.visibilityLabel")}
              </dt>
              <dd className="mt-1 text-sm text-fg">{vis.label}</dd>
            </div>
            <div className="sm:col-span-2">
              <dt className="text-xs font-medium text-muted">
                {t("place.addressLabel")}
              </dt>
              <dd className="mt-1 whitespace-pre-line text-sm text-fg">
                {place.address || "—"}
              </dd>
            </div>
            <div className="sm:col-span-2">
              <dt className="text-xs font-medium text-muted">
                {t("place.notesLabel")}
              </dt>
              <dd className="mt-1 whitespace-pre-line text-sm text-fg">
                {place.notes || "—"}
              </dd>
            </div>
          </dl>
        ) : (
          <form onSubmit={handleSaveBasic} className="mt-4 space-y-4">
            {basicError && (
              <p
                role="alert"
                className="rounded-lg border border-danger-fg/30 bg-danger-bg px-3.5 py-2 text-sm text-danger-fg"
              >
                {basicError}
              </p>
            )}

            <div className="grid gap-4 sm:grid-cols-2">
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("place.nameLabel")}
                <input
                  type="text"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  maxLength={160}
                  required
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                />
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("place.visibilityLabel")}
                <select
                  value={place.orgId ? visibility : "public"}
                  disabled={!place.orgId}
                  onChange={(e) =>
                    setVisibility(e.target.value as PlaceVisibility)
                  }
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg disabled:opacity-60 sm:text-sm"
                >
                  <option value="public">{t("place.visibilityPublic")}</option>
                  <option value="private" disabled={!place.orgId}>
                    {t("place.visibilityPrivate")}
                  </option>
                </select>
              </label>
            </div>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("place.addressLabel")}
              <textarea
                rows={2}
                value={address}
                onChange={(e) => setAddress(e.target.value)}
                maxLength={500}
                className="w-full rounded-lg border border-line bg-canvas px-3.5 py-2.5 text-base text-fg sm:text-sm"
              />
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("place.notesLabel")}
              <textarea
                rows={3}
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                maxLength={5000}
                className="w-full rounded-lg border border-line bg-canvas px-3.5 py-2.5 text-base text-fg sm:text-sm"
              />
            </label>

            <div className="flex flex-wrap items-center justify-end gap-2">
              <Button
                type="button"
                variant="outline"
                disabled={updatePlace.isPending}
                onClick={() => setEditingBasic(false)}
              >
                {t("place.cancelAction")}
              </Button>
              <Button type="submit" disabled={updatePlace.isPending}>
                {updatePlace.isPending
                  ? t("place.savingAction")
                  : t("place.saveChangesAction")}
              </Button>
            </div>
          </form>
        )}
      </Card>

      {/* Section 2: Coordinates & Radius */}
      <Card className="p-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 className="text-base font-semibold text-fg">
              {t("place.sectionCoordinatesTitle")}
            </h2>
            <p className="text-xs text-muted">
              {t("place.sectionCoordinatesDescription")}
            </p>
          </div>
          {place.canManage && !editingCoords && (
            <Button
              type="button"
              variant="outline"
              onClick={() => {
                setCoordsError(null);
                setCoordsSaved(false);
                setEditingCoords(true);
              }}
            >
              <Pencil aria-hidden className="size-4" />
              {t("place.editAction")}
            </Button>
          )}
        </div>

        {coordsSaved && !editingCoords && (
          <p
            role="status"
            aria-live="polite"
            className="mt-4 rounded-lg border border-success-fg/30 bg-success-bg px-3.5 py-2 text-sm font-medium text-success-fg"
          >
            {t("place.savedFeedback")}
          </p>
        )}

        {!editingCoords ? (
          <dl className="mt-4 grid gap-4 sm:grid-cols-3">
            <div>
              <dt className="text-xs font-medium text-muted">
                {t("place.latitudeLabel")}
              </dt>
              <dd className="mt-1 text-sm text-fg">
                {place.latitude != null ? place.latitude.toFixed(6) : "—"}
              </dd>
            </div>
            <div>
              <dt className="text-xs font-medium text-muted">
                {t("place.longitudeLabel")}
              </dt>
              <dd className="mt-1 text-sm text-fg">
                {place.longitude != null ? place.longitude.toFixed(6) : "—"}
              </dd>
            </div>
            <div>
              <dt className="text-xs font-medium text-muted">
                {t("place.radiusLabel")}
              </dt>
              <dd className="mt-1 text-sm text-fg">
                {t("place.radiusUnit", { meters: place.radiusMeters })}
              </dd>
            </div>
            {mapsHref && (
              <div className="sm:col-span-3">
                <a
                  href={mapsHref}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex min-h-10 items-center gap-1.5 rounded-lg border border-line bg-canvas px-3 text-xs font-medium text-accent hover:bg-surface-2"
                >
                  <ExternalLink aria-hidden className="size-3.5" />
                  {t("place.openGoogleMaps")}
                </a>
              </div>
            )}
          </dl>
        ) : (
          <form onSubmit={handleSaveCoords} className="mt-4 space-y-4">
            {coordsError && (
              <p
                role="alert"
                className="rounded-lg border border-danger-fg/30 bg-danger-bg px-3.5 py-2 text-sm text-danger-fg"
              >
                {coordsError}
              </p>
            )}

            <PlaceCoordinatesInput
              value={coords}
              onChange={(next) => {
                setClearCoordsRequested(false);
                setCoords(next);
              }}
              disabled={updatePlace.isPending}
              showClearCoordinates
              onClearCoordinates={() => {
                setClearCoordsRequested(true);
                setCoords((prev) => ({
                  ...prev,
                  latitude: "",
                  longitude: "",
                }));
              }}
            />

            <div className="flex flex-wrap items-center justify-end gap-2">
              <Button
                type="button"
                variant="outline"
                disabled={updatePlace.isPending}
                onClick={() => setEditingCoords(false)}
              >
                {t("place.cancelAction")}
              </Button>
              <Button type="submit" disabled={updatePlace.isPending}>
                {updatePlace.isPending
                  ? t("place.savingAction")
                  : t("place.saveChangesAction")}
              </Button>
            </div>
          </form>
        )}
      </Card>

      {/* Danger Zone */}
      {place.canManage && (
        <Card className="border-danger-fg/30 p-5">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div>
              <h2 className="text-base font-semibold text-danger-fg">
                {t("place.deletePlace")}
              </h2>
              <p className="text-xs text-muted">
                {t("place.confirmDeleteDescription")}
              </p>
            </div>
            {!pendingDelete ? (
              <Button
                type="button"
                variant="outline"
                onClick={() => {
                  setDeleteError(null);
                  setPendingDelete(true);
                }}
              >
                <Trash2 aria-hidden className="size-4" />
                {t("place.deletePlace")}
              </Button>
            ) : (
              <div className="flex flex-wrap items-center gap-2">
                <Button
                  type="button"
                  variant="outline"
                  disabled={deletePlace.isPending}
                  onClick={() => setPendingDelete(false)}
                >
                  {t("place.cancelAction")}
                </Button>
                <Button
                  type="button"
                  variant="danger"
                  disabled={deletePlace.isPending}
                  onClick={handleConfirmDelete}
                >
                  {deletePlace.isPending
                    ? t("place.deletingAction")
                    : t("place.confirmDeleteAction")}
                </Button>
              </div>
            )}
          </div>
          {deleteError && (
            <p role="alert" className="mt-3 text-sm text-danger-fg">
              {deleteError}
            </p>
          )}
        </Card>
      )}
    </div>
  );
}
