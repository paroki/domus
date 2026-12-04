import { MapPin } from "lucide-react";
import { type FormEvent, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Button, buttonClass } from "~/shared/ui/Button";
import {
  InductiveEmptyState,
  InductiveFormSection,
  InductivePageHeader,
} from "~/shared/ui/iui";
import { useCreatePlace } from "../api/actions";
import { resolvePlaceError } from "../api/errors";
import { usePlaceOrgs } from "../api/queries";
import {
  PlaceCoordinatesInput,
  type PlaceCoordinatesValue,
} from "../components/PlaceCoordinatesInput";
import {
  canCreateParishPlace,
  DEFAULT_PLACE_RADIUS_METERS,
  MAX_PLACE_RADIUS_METERS,
  MIN_PLACE_RADIUS_METERS,
  type PlaceVisibility,
} from "../model";
import type { Route } from "./+types/PlaceCreatePage";

const PAROKI_OPTION = "__PAROKI__";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("place.createPlace")} · Domus` }];
}

export default function PlaceCreatePage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { data: me, isLoading: meLoading } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const isParokiAdmin = canCreateParishPlace(me?.roles);
  const orgsQuery = usePlaceOrgs(hasParish);
  const adminOrgs = (orgsQuery.data ?? []).filter((o) => o.myRole === "admin");
  const canCreate = isParokiAdmin || adminOrgs.length > 0;

  const [orgId, setOrgId] = useState("");
  const [visibility, setVisibility] = useState<PlaceVisibility>("public");
  const [name, setName] = useState("");
  const [address, setAddress] = useState("");
  const [notes, setNotes] = useState("");
  const [coords, setCoords] = useState<PlaceCoordinatesValue>({
    latitude: "",
    longitude: "",
    radiusMeters: String(DEFAULT_PLACE_RADIUS_METERS),
    mapUrl: "",
  });
  const [formError, setFormError] = useState<string | null>(null);

  const createPlace = useCreatePlace();

  const selectedOrgId =
    orgId || (isParokiAdmin ? PAROKI_OPTION : adminOrgs[0]?.id || "");
  const isParokiWide = selectedOrgId === PAROKI_OPTION;

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setFormError(null);

    if (!selectedOrgId) {
      setFormError(t("place.selectOwnerError"));
      return;
    }

    const latTrimmed = coords.latitude.trim();
    const lngTrimmed = coords.longitude.trim();
    if (Boolean(latTrimmed) !== Boolean(lngTrimmed)) {
      setFormError(t("place.invalidCoordinatesError"));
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
        setFormError(t("place.invalidCoordinatesError"));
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
      setFormError(t("place.invalidRadiusError"));
      return;
    }

    try {
      const created = await createPlace.mutateAsync({
        orgId: isParokiWide ? undefined : selectedOrgId,
        visibility: isParokiWide ? "public" : visibility,
        name: name.trim(),
        address: address.trim() || undefined,
        latitude,
        longitude,
        radiusMeters: radiusNum,
        mapUrl: coords.mapUrl.trim() || undefined,
        notes: notes.trim() || undefined,
      });
      navigate(`/place/${created.id}`);
    } catch (err) {
      setFormError(resolvePlaceError(err));
    }
  }

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("place.breadcrumbHome"), to: "/" },
          { label: t("place.title"), to: "/place" },
          { label: t("place.createPlace") },
        ]}
        title={t("place.createPlace")}
        subtitle={t("place.createSubtitle")}
        action={
          <Link to="/place" className={buttonClass("outline")}>
            {t("place.backToList")}
          </Link>
        }
      />

      {!hasParish ? (
        <InductiveEmptyState
          icon={MapPin}
          title={t("place.noParishTitle")}
          description={t("place.noParishDescription")}
        />
      ) : !meLoading && !orgsQuery.isLoading && !canCreate ? (
        <InductiveEmptyState
          icon={MapPin}
          title={t("place.noManagePermissionTitle")}
          description={t("place.noManagePermissionDescription")}
          action={
            <Link to="/place" className={buttonClass("outline")}>
              {t("place.backToList")}
            </Link>
          }
        />
      ) : (
        <form onSubmit={handleSubmit} className="space-y-6">
          {formError && (
            <p
              role="alert"
              className="rounded-lg border border-danger-fg/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
            >
              {formError}
            </p>
          )}

          <InductiveFormSection
            title={t("place.sectionBasicTitle")}
            description={t("place.sectionBasicDescription")}
          >
            <div className="grid gap-4 sm:grid-cols-2">
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("place.ownerLabel")}
                <select
                  value={selectedOrgId}
                  onChange={(e) => {
                    const next = e.target.value;
                    setOrgId(next);
                    if (next === PAROKI_OPTION) {
                      setVisibility("public");
                    }
                  }}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
                  required
                >
                  {isParokiAdmin && (
                    <option value={PAROKI_OPTION}>
                      {t("place.parishWideOption")}
                    </option>
                  )}
                  {adminOrgs.map((org) => (
                    <option key={org.id} value={org.id}>
                      {org.name}
                    </option>
                  ))}
                </select>
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("place.visibilityLabel")}
                <select
                  value={isParokiWide ? "public" : visibility}
                  disabled={isParokiWide}
                  onChange={(e) =>
                    setVisibility(e.target.value as PlaceVisibility)
                  }
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg disabled:opacity-60 sm:text-sm"
                >
                  <option value="public">{t("place.visibilityPublic")}</option>
                  <option value="private" disabled={isParokiWide}>
                    {t("place.visibilityPrivate")}
                  </option>
                </select>
              </label>
            </div>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("place.nameLabel")}
              <input
                type="text"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder={t("place.namePlaceholder")}
                maxLength={160}
                required
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
              />
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("place.addressLabel")}
              <textarea
                rows={2}
                value={address}
                onChange={(e) => setAddress(e.target.value)}
                placeholder={t("place.addressPlaceholder")}
                maxLength={500}
                className="w-full rounded-lg border border-line bg-canvas px-3.5 py-2.5 text-base text-fg placeholder:text-muted sm:text-sm"
              />
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("place.notesLabel")}
              <textarea
                rows={3}
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                placeholder={t("place.notesPlaceholder")}
                maxLength={5000}
                className="w-full rounded-lg border border-line bg-canvas px-3.5 py-2.5 text-base text-fg placeholder:text-muted sm:text-sm"
              />
            </label>
          </InductiveFormSection>

          <InductiveFormSection
            title={t("place.sectionCoordinatesTitle")}
            description={t("place.sectionCoordinatesDescription")}
          >
            <PlaceCoordinatesInput
              value={coords}
              onChange={setCoords}
              disabled={createPlace.isPending}
            />
          </InductiveFormSection>

          <div className="flex flex-wrap items-center justify-end gap-3">
            <Link to="/place" className={buttonClass("outline")}>
              {t("place.cancelAction")}
            </Link>
            <Button type="submit" disabled={createPlace.isPending}>
              {createPlace.isPending
                ? t("place.creatingAction")
                : t("place.createSubmit")}
            </Button>
          </div>
        </form>
      )}
    </div>
  );
}
