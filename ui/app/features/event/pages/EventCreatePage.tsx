import { CalendarDays, Trash2 } from "lucide-react";
import { type FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useSearchParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Button, buttonClass } from "~/shared/ui/Button";
import {
  InductiveEmptyState,
  InductiveFormSection,
  InductivePageHeader,
} from "~/shared/ui/iui";
import { useCreateEvent } from "../api/actions";
import { resolveEventError } from "../api/errors";
import {
  useActiveParoki,
  useEventOrgs,
  useEventSetlistOptions,
  useEventTypeLookups,
} from "../api/queries";
import type { EventAttachment } from "../api/types";
import {
  EVENT_ATTACHMENT_ACCEPT,
  EVENT_COVER_ACCEPT,
  EventMediaUploadButton,
} from "../components/EventMediaUploadButton";
import { PlacePicker, type PlaceSearchItem } from "../components/PlacePicker";
import {
  canCreateParishMisa,
  DEFAULT_PAROKI_TIMEZONE,
  deriveRecurrenceDefaultsFromLocalDatetime,
  type EventScope,
  formatParokiTimezoneShort,
  fromLocalDatetimeInputValue,
  MAX_RECURRENCE_OCCURRENCES,
  mergeEventTypeOptions,
  type RecurrenceFreq,
  WEEK_OF_MONTH_LABELS,
  WEEK_OF_MONTH_OPTIONS,
  WEEKDAY_CODES,
  WEEKDAY_LABELS,
  WEEKDAY_SHORT_LABELS,
  type WeekdayCode,
  type WeekOfMonth,
} from "../model";
import type { Route } from "./+types/EventCreatePage";

const PAROKI_OPTION = "__PAROKI__";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("event.createEvent")} · Domus` }];
}

export default function EventCreatePage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const { data: me, isLoading: meLoading } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const activeParokiQuery = useActiveParoki(hasParish);
  const activeParoki = activeParokiQuery.data;
  const parokiTimezone = activeParoki?.timezone || DEFAULT_PAROKI_TIMEZONE;
  const tzShort = formatParokiTimezoneShort(parokiTimezone);
  const isParokiAdmin = Boolean(
    me?.roles?.includes("tenant:paroki-admin") ||
      me?.roles?.includes("user:super-admin"),
  );
  const isLiturgiAdmin = Boolean(me?.roles?.includes("liturgi:admin"));
  const canCreateParishEvent = canCreateParishMisa(me?.roles);

  const orgsQuery = useEventOrgs(hasParish);
  const orgs = orgsQuery.data ?? [];
  const adminOrgs = orgs.filter((o) => o.myRole === "admin");
  const canCreateEvent = canCreateParishEvent || adminOrgs.length > 0;

  const typeLookupsQuery = useEventTypeLookups(hasParish);
  const eventTypeOptions = mergeEventTypeOptions(typeLookupsQuery.data ?? []);
  const setlistQuery = useEventSetlistOptions(hasParish);
  const setlistList = setlistQuery.data ?? [];

  const initialJenis = searchParams.get("jenis")?.trim().toLowerCase() ?? "";
  const [orgId, setOrgId] = useState("");
  const [title, setTitle] = useState("");
  const [jenis, setJenis] = useState(initialJenis);
  const [setlistId, setSetlistId] = useState("");
  const [startAt, setStartAt] = useState("");
  const [endAt, setEndAt] = useState("");
  const [location, setLocation] = useState("");
  const [locationUrl, setLocationUrl] = useState("");
  const [placeId, setPlaceId] = useState<string | null>(null);
  const [selectedPlace, setSelectedPlace] = useState<PlaceSearchItem | null>(
    null,
  );
  const [privatePlaceNotice, setPrivatePlaceNotice] = useState(false);
  const [description, setDescription] = useState("");
  const [note, setNote] = useState("");
  const [coverUrl, setCoverUrl] = useState("");
  const [coverS3Key, setCoverS3Key] = useState("");
  const [attachments, setAttachments] = useState<EventAttachment[]>([]);
  const [scope, setScope] = useState<EventScope>("paroki");
  const [rsvpEnabled, setRsvpEnabled] = useState(true);
  const [rsvpDeadline, setRsvpDeadline] = useState("");
  const [checkinEnabled, setCheckinEnabled] = useState(false);
  const [requireApproval, setRequireApproval] = useState(false);
  const [maxCapacity, setMaxCapacity] = useState("");
  const [isRecurring, setIsRecurring] = useState(false);
  const [recFreq, setRecFreq] = useState<RecurrenceFreq>("weekly");
  const [recInterval, setRecInterval] = useState(1);
  const [recByWeekday, setRecByWeekday] = useState<WeekdayCode[]>([]);
  const [monthlyMode, setMonthlyMode] = useState<
    "day-of-month" | "nth-weekday"
  >("day-of-month");
  const [recMonthlyWeekday, setRecMonthlyWeekday] =
    useState<WeekdayCode | null>(null);
  const [recWeekOfMonth, setRecWeekOfMonth] = useState<WeekOfMonth | null>(
    null,
  );
  const [recEndMode, setRecEndMode] = useState<"count" | "until">("count");
  const [recCount, setRecCount] = useState(4);
  const [recUntil, setRecUntil] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  useEffect(() => {
    const defaults = deriveRecurrenceDefaultsFromLocalDatetime(startAt);
    if (!defaults) return;
    setRecByWeekday((prev) => (prev.length === 0 ? [defaults.weekday] : prev));
    if (monthlyMode === "nth-weekday") {
      setRecMonthlyWeekday((prev) => prev ?? defaults.weekday);
      setRecWeekOfMonth((prev) => prev ?? defaults.weekOfMonth);
    }
  }, [startAt, monthlyMode]);

  const createEvent = useCreateEvent();

  const selectedOrgId =
    orgId || (canCreateParishEvent ? PAROKI_OPTION : adminOrgs[0]?.id || "");
  const isCreatingParokiEvent = selectedOrgId === PAROKI_OPTION;
  const lockJenisToMisa =
    isCreatingParokiEvent && isLiturgiAdmin && !isParokiAdmin;
  const effectiveJenis = lockJenisToMisa ? "misa" : jenis;
  const effectiveScope: EventScope =
    isCreatingParokiEvent && scope === "organisasi" ? "paroki" : scope;

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setFormError(null);
    if (!selectedOrgId) {
      setFormError("Pilih penyelenggara kegiatan.");
      return;
    }
    try {
      const parsedMaxCapacity = maxCapacity.trim()
        ? Number.parseInt(maxCapacity.trim(), 10)
        : undefined;
      const created = await createEvent.mutateAsync({
        orgId: isCreatingParokiEvent ? undefined : selectedOrgId,
        title: title.trim(),
        jenis: effectiveJenis || undefined,
        setlistId: setlistId || undefined,
        startAt: fromLocalDatetimeInputValue(startAt, parokiTimezone),
        endAt: fromLocalDatetimeInputValue(endAt, parokiTimezone),
        placeId: placeId || undefined,
        location: location.trim() || undefined,
        locationUrl: locationUrl.trim() || undefined,
        description: description.trim() || undefined,
        note: note.trim() || undefined,
        coverUrl: coverUrl.trim() || undefined,
        coverS3Key: coverS3Key.trim() || undefined,
        attachments: attachments.length > 0 ? attachments : undefined,
        scope: effectiveScope,
        rsvpEnabled,
        rsvpDeadline: rsvpDeadline
          ? fromLocalDatetimeInputValue(rsvpDeadline, parokiTimezone)
          : undefined,
        checkinEnabled,
        requireApproval:
          checkinEnabled && effectiveScope === "terbuka"
            ? requireApproval
            : undefined,
        maxCapacity:
          parsedMaxCapacity &&
          !Number.isNaN(parsedMaxCapacity) &&
          parsedMaxCapacity > 0
            ? parsedMaxCapacity
            : undefined,
        recurrence: isRecurring
          ? {
              freq: recFreq,
              interval: recInterval,
              byWeekday:
                recFreq === "weekly" && recByWeekday.length > 0
                  ? recByWeekday
                  : recFreq === "monthly" &&
                      monthlyMode === "nth-weekday" &&
                      recMonthlyWeekday
                    ? [recMonthlyWeekday]
                    : undefined,
              weekOfMonth:
                recFreq === "monthly" &&
                monthlyMode === "nth-weekday" &&
                recWeekOfMonth != null
                  ? recWeekOfMonth
                  : undefined,
              count: recEndMode === "count" ? recCount : undefined,
              until:
                recEndMode === "until" && recUntil
                  ? fromLocalDatetimeInputValue(recUntil, parokiTimezone)
                  : undefined,
            }
          : undefined,
      });
      const detailUrl = created?.id
        ? isCreatingParokiEvent && effectiveJenis === "misa"
          ? `/event/${created.id}?tab=petugas`
          : `/event/${created.id}`
        : "/event";
      navigate(detailUrl, {
        replace: true,
      });
    } catch (err) {
      setFormError(resolveEventError(err));
    }
  }

  if (!meLoading && !hasParish) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-6 sm:px-6 sm:py-8">
        <InductiveEmptyState
          icon={CalendarDays}
          title={t("event.noParishTitle")}
          description={t("event.noParishDescription")}
        />
      </div>
    );
  }

  if (!meLoading && !orgsQuery.isLoading && !canCreateEvent) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-6 sm:px-6 sm:py-8">
        <InductiveEmptyState
          icon={CalendarDays}
          title="Akses Terbatas"
          description="Hanya Admin Paroki atau Admin Organisasi yang dapat membuat kegiatan baru."
          action={
            <Link to="/event" className={buttonClass("outline")}>
              Kembali ke Daftar Kegiatan
            </Link>
          }
        />
      </div>
    );
  }

  return (
    <div className="mx-auto flex w-full min-w-0 max-w-3xl flex-col gap-6 px-4 py-6 sm:px-6 sm:py-8">
      <InductivePageHeader
        breadcrumbs={[
          { label: "Beranda", to: "/" },
          { label: t("event.title"), to: "/event" },
          { label: t("event.createEvent") },
        ]}
        title={t("event.createEvent")}
        subtitle="Jadwalkan kegiatan paroki atau organisasi dengan waktu lokal paroki dan opsi RSVP."
      />

      {formError && (
        <div
          role="alert"
          className="rounded-lg border border-danger-fg/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
        >
          {formError}
        </div>
      )}

      <form onSubmit={handleSubmit} className="flex flex-col gap-6">
        <InductiveFormSection
          title="Informasi Dasar"
          description="Tentukan penyelenggara, jangkauan, judul, dan jenis kegiatan."
        >
          <div className="grid gap-4 sm:grid-cols-2">
            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              Penyelenggara
              <select
                value={selectedOrgId}
                onChange={(e) => {
                  const next = e.target.value;
                  setOrgId(next);
                  if (next === PAROKI_OPTION && scope === "organisasi") {
                    setScope("paroki");
                  }
                }}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base sm:text-sm text-fg"
                required
              >
                {canCreateParishEvent && (
                  <option value={PAROKI_OPTION}>Paroki (Tingkat Paroki)</option>
                )}
                {adminOrgs.map((o) => (
                  <option key={o.id} value={o.id}>
                    {o.name} ({o.code})
                  </option>
                ))}
              </select>
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("event.eventScopeLabel")}
              <select
                value={effectiveScope}
                onChange={(e) => {
                  const next = e.target.value as EventScope;
                  if (
                    scope === "organisasi" &&
                    next !== "organisasi" &&
                    selectedPlace?.visibility === "private"
                  ) {
                    setPlaceId(null);
                    setSelectedPlace(null);
                    setPrivatePlaceNotice(true);
                  }
                  setScope(next);
                }}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base sm:text-sm text-fg"
              >
                <option value="organisasi" disabled={isCreatingParokiEvent}>
                  {t("event.eventScopeOrganisasi")}
                </option>
                <option value="paroki">{t("event.eventScopeParoki")}</option>
                <option value="terbuka">{t("event.eventScopeTerbuka")}</option>
              </select>
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              Judul Kegiatan
              <input
                type="text"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder="Contoh: Rapat Pleno DPP"
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm text-fg placeholder:text-muted"
                required
              />
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              Jenis Kegiatan
              <select
                value={effectiveJenis}
                onChange={(e) => setJenis(e.target.value)}
                disabled={lockJenisToMisa}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base sm:text-sm text-fg disabled:opacity-60"
              >
                <option value="">Tanpa Jenis / Umum</option>
                {eventTypeOptions.map((opt) => (
                  <option key={opt.code} value={opt.code}>
                    {opt.label}
                  </option>
                ))}
              </select>
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg sm:col-span-2">
              {t("event.setlistLabel")}
              <select
                value={setlistId}
                onChange={(e) => setSetlistId(e.target.value)}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base sm:text-sm text-fg"
              >
                <option value="">{t("event.noSetlistOption")}</option>
                {setlistList.map((sl) => (
                  <option key={sl.id} value={sl.id}>
                    {sl.title} ({sl.itemCount ?? 0} {t("event.songUnit")})
                  </option>
                ))}
              </select>
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg sm:col-span-2">
              Deskripsi (opsional)
              <textarea
                rows={3}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                className="w-full rounded-lg border border-line bg-canvas px-3.5 py-2.5 text-base sm:text-sm text-fg"
              />
            </label>
          </div>
        </InductiveFormSection>

        <InductiveFormSection
          title="Waktu, Lokasi & RSVP"
          description={`Seluruh jadwal menggunakan zona waktu paroki aktif (${tzShort}).`}
        >
          <div className="grid gap-4 sm:grid-cols-2">
            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              Waktu Mulai ({tzShort})
              <input
                type="datetime-local"
                value={startAt}
                onChange={(e) => setStartAt(e.target.value)}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm text-fg"
                required
              />
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              Waktu Selesai ({tzShort})
              <input
                type="datetime-local"
                value={endAt}
                onChange={(e) => setEndAt(e.target.value)}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm text-fg"
                required
              />
            </label>

            <div className="sm:col-span-2 space-y-2">
              <PlacePicker
                value={placeId}
                selectedPlace={selectedPlace}
                orgId={isCreatingParokiEvent ? null : selectedOrgId || null}
                visibility={
                  effectiveScope === "organisasi" ? "private" : "public"
                }
                onSelect={(place) => {
                  setPrivatePlaceNotice(false);
                  setPlaceId(place?.id ?? null);
                  setSelectedPlace(place);
                  if (place && !location.trim()) {
                    setLocation(place.name);
                  }
                }}
              />
              {privatePlaceNotice && (
                <p
                  role="status"
                  className="rounded-lg border border-warning-fg/30 bg-warning-bg px-3 py-2 text-xs text-warning-fg"
                >
                  {t("event.placePrivateClearedNotice")}
                </p>
              )}
            </div>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              Lokasi (opsional)
              <input
                type="text"
                value={location}
                onChange={(e) => setLocation(e.target.value)}
                placeholder="Aula Paroki / Gereja"
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm text-fg placeholder:text-muted"
              />
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("event.locationUrlLabel")} (opsional)
              <input
                type="url"
                value={locationUrl}
                onChange={(e) => setLocationUrl(e.target.value)}
                placeholder="https://maps.google.com/... atau https://meet.google.com/..."
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm text-fg placeholder:text-muted"
              />
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg sm:col-span-2">
              Batas Waktu RSVP (opsional · {tzShort})
              <input
                type="datetime-local"
                value={rsvpDeadline}
                onChange={(e) => setRsvpDeadline(e.target.value)}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm text-fg"
              />
            </label>
          </div>

          <label className="flex min-h-11 cursor-pointer items-center gap-3 text-sm text-fg">
            <input
              type="checkbox"
              checked={rsvpEnabled}
              onChange={(e) => setRsvpEnabled(e.target.checked)}
              className="size-4 rounded border-line"
            />
            {isCreatingParokiEvent
              ? "Aktifkan konfirmasi kehadiran (RSVP) umat paroki"
              : "Aktifkan konfirmasi kehadiran (RSVP) anggota organisasi"}
          </label>

          <label className="flex min-h-11 cursor-pointer items-center gap-3 text-sm text-fg">
            <input
              type="checkbox"
              checked={checkinEnabled}
              onChange={(e) => setCheckinEnabled(e.target.checked)}
              className="size-4 rounded border-line"
            />
            {t("event.checkinEnabledLabel")}
          </label>

          {checkinEnabled && effectiveScope === "terbuka" && (
            <label className="flex min-h-11 cursor-pointer items-center gap-3 text-sm text-fg">
              <input
                type="checkbox"
                checked={requireApproval}
                onChange={(e) => setRequireApproval(e.target.checked)}
                className="size-4 rounded border-line"
              />
              {t("event.requireApprovalLabel")}
            </label>
          )}

          <label className="flex flex-col gap-1.5 text-sm font-medium text-fg sm:max-w-xs">
            {t("event.maxCapacityLabel")}
            <input
              type="number"
              min={1}
              value={maxCapacity}
              onChange={(e) => setMaxCapacity(e.target.value)}
              placeholder={t("event.maxCapacityPlaceholder")}
              className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm text-fg placeholder:text-muted"
            />
          </label>
        </InductiveFormSection>

        <InductiveFormSection
          title="Sampul, Catatan & Lampiran"
          description="Tambahkan gambar sampul, catatan awal, dan lampiran berkas kegiatan (maksimal 10 berkas)."
        >
          <div className="space-y-4">
            <div className="space-y-2">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="text-sm font-medium text-fg">
                  {t("event.coverLabel")} (opsional)
                </span>
                <div className="flex flex-wrap gap-2">
                  <EventMediaUploadButton
                    accept={EVENT_COVER_ACCEPT}
                    label="Unggah Sampul"
                    onUploaded={(res) => {
                      setCoverUrl(res.viewUrl ?? "");
                      setCoverS3Key(res.s3Key ?? "");
                      setFormError(null);
                    }}
                    onError={(msg) => setFormError(msg)}
                  />
                  {coverUrl && (
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() => {
                        setCoverUrl("");
                        setCoverS3Key("");
                      }}
                    >
                      Hapus Sampul
                    </Button>
                  )}
                </div>
              </div>
              <input
                type="url"
                value={coverUrl}
                onChange={(e) => {
                  setCoverUrl(e.target.value);
                  setCoverS3Key("");
                }}
                placeholder="https://... (atau unggah gambar di atas)"
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm text-fg placeholder:text-muted"
              />
              {coverUrl && (
                <img
                  src={coverUrl}
                  alt="Pratinjau sampul"
                  className="max-h-48 w-full rounded-lg border border-line object-cover"
                />
              )}
            </div>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("event.noteCardTitle")} (opsional)
              <textarea
                rows={3}
                value={note}
                onChange={(e) => setNote(e.target.value)}
                placeholder="Agenda rapat, catatan persiapan, atau notulensi awal…"
                className="w-full rounded-lg border border-line bg-canvas px-3.5 py-2.5 text-base sm:text-sm text-fg placeholder:text-muted"
              />
            </label>

            <div className="space-y-2">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="text-sm font-medium text-fg">
                  {t("event.attachmentsCardTitle")} ({attachments.length}/10)
                </span>
                <EventMediaUploadButton
                  accept={EVENT_ATTACHMENT_ACCEPT}
                  label="Unggah Lampiran"
                  disabled={attachments.length >= 10}
                  onUploaded={(res, filename) => {
                    setAttachments((prev) => [
                      ...prev,
                      {
                        type: res.type,
                        title: res.title || filename,
                        s3Key: res.s3Key,
                        viewUrl: res.viewUrl,
                        downloadUrl: res.downloadUrl,
                        mimeType: res.mimeType,
                        sizeBytes: res.sizeBytes,
                      },
                    ]);
                    setFormError(null);
                  }}
                  onError={(msg) => setFormError(msg)}
                />
              </div>
              {attachments.length > 0 && (
                <ul className="divide-y divide-line rounded-lg border border-line">
                  {attachments.map((att, idx) => (
                    <li
                      key={`${att.s3Key || att.viewUrl}-${idx}`}
                      className="flex items-center justify-between gap-2 px-3 py-2 text-sm"
                    >
                      <span className="min-w-0 truncate font-medium text-fg">
                        {att.title}
                      </span>
                      <Button
                        type="button"
                        variant="outline"
                        onClick={() =>
                          setAttachments((prev) =>
                            prev.filter((_, i) => i !== idx),
                          )
                        }
                      >
                        <Trash2 aria-hidden className="size-4" />
                      </Button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </div>
        </InductiveFormSection>

        <InductiveFormSection
          title={t("event.recurrenceTitle")}
          description="Buat rangkaian jadwal berulang otomatis (maksimal 52 pertemuan)."
        >
          <label className="flex min-h-11 cursor-pointer items-center gap-3 text-sm font-medium text-fg">
            <input
              type="checkbox"
              checked={isRecurring}
              onChange={(e) => setIsRecurring(e.target.checked)}
              className="size-4 rounded border-line"
            />
            {t("event.recurrenceToggle")}
          </label>

          {isRecurring && (
            <div className="grid gap-4 pt-2 sm:grid-cols-2">
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("event.recurrenceFreqLabel")}
                <select
                  value={recFreq}
                  onChange={(e) => setRecFreq(e.target.value as RecurrenceFreq)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base sm:text-sm text-fg"
                >
                  <option value="daily">Harian</option>
                  <option value="weekly">Mingguan</option>
                  <option value="monthly">Bulanan</option>
                </select>
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("event.recurrenceIntervalLabel")}
                <input
                  type="number"
                  min={1}
                  max={12}
                  value={recInterval}
                  onChange={(e) =>
                    setRecInterval(
                      Math.max(1, Math.min(12, Number(e.target.value) || 1)),
                    )
                  }
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm text-fg"
                />
              </label>

              {recFreq === "weekly" && (
                <div className="flex flex-col gap-2 sm:col-span-2">
                  <span className="text-sm font-medium text-fg">
                    Hari Pengulangan
                  </span>
                  <div className="flex flex-wrap gap-2">
                    {WEEKDAY_CODES.map((code) => {
                      const selected = recByWeekday.includes(code);
                      return (
                        <button
                          key={code}
                          type="button"
                          aria-pressed={selected}
                          onClick={() => {
                            if (selected) {
                              if (recByWeekday.length <= 1) return;
                              setRecByWeekday((prev) =>
                                prev.filter((c) => c !== code),
                              );
                            } else {
                              setRecByWeekday((prev) =>
                                WEEKDAY_CODES.filter(
                                  (c) => c === code || prev.includes(c),
                                ),
                              );
                            }
                          }}
                          className={`min-h-11 rounded-lg border px-3 py-1.5 text-sm font-medium transition-colors sm:min-h-9 ${
                            selected
                              ? "border-accent bg-accent text-accent-fg"
                              : "border-line bg-canvas text-fg hover:bg-surface-2"
                          }`}
                        >
                          {WEEKDAY_SHORT_LABELS[code]}
                        </button>
                      );
                    })}
                  </div>
                </div>
              )}

              {recFreq === "monthly" && (
                <div className="flex flex-col gap-3 sm:col-span-2">
                  <div className="flex flex-wrap gap-4">
                    <label className="flex cursor-pointer items-center gap-2 text-sm text-fg">
                      <input
                        type="radio"
                        name="monthlyMode"
                        checked={monthlyMode === "day-of-month"}
                        onChange={() => setMonthlyMode("day-of-month")}
                      />
                      Tanggal sama setiap bulan
                    </label>
                    <label className="flex cursor-pointer items-center gap-2 text-sm text-fg">
                      <input
                        type="radio"
                        name="monthlyMode"
                        checked={monthlyMode === "nth-weekday"}
                        onChange={() => setMonthlyMode("nth-weekday")}
                      />
                      Hari tertentu setiap bulan
                    </label>
                  </div>

                  {monthlyMode === "nth-weekday" && (
                    <div className="grid gap-3 sm:grid-cols-2">
                      <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                        Minggu ke-
                        <select
                          value={recWeekOfMonth ?? ""}
                          onChange={(e) => {
                            const val = Number(e.target.value);
                            setRecWeekOfMonth(
                              e.target.value ? (val as WeekOfMonth) : null,
                            );
                          }}
                          required
                          className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
                        >
                          <option value="">Pilih minggu…</option>
                          {WEEK_OF_MONTH_OPTIONS.map((wom) => (
                            <option key={wom} value={wom}>
                              {WEEK_OF_MONTH_LABELS[wom]}
                            </option>
                          ))}
                        </select>
                      </label>
                      <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                        Hari
                        <select
                          value={recMonthlyWeekday ?? ""}
                          onChange={(e) =>
                            setRecMonthlyWeekday(
                              (e.target.value || null) as WeekdayCode | null,
                            )
                          }
                          required
                          className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
                        >
                          <option value="">Pilih hari…</option>
                          {WEEKDAY_CODES.map((code) => (
                            <option key={code} value={code}>
                              {WEEKDAY_LABELS[code]}
                            </option>
                          ))}
                        </select>
                      </label>
                    </div>
                  )}
                </div>
              )}

              <div className="flex flex-col gap-2 sm:col-span-2">
                <div className="flex flex-wrap gap-4">
                  <label className="flex cursor-pointer items-center gap-2 text-sm text-fg">
                    <input
                      type="radio"
                      name="recEndMode"
                      checked={recEndMode === "count"}
                      onChange={() => setRecEndMode("count")}
                    />
                    {t("event.recurrenceEndModeCount")}
                  </label>
                  <label className="flex cursor-pointer items-center gap-2 text-sm text-fg">
                    <input
                      type="radio"
                      name="recEndMode"
                      checked={recEndMode === "until"}
                      onChange={() => setRecEndMode("until")}
                    />
                    {t("event.recurrenceEndModeUntil")}
                  </label>
                </div>

                {recEndMode === "count" ? (
                  <label className="flex flex-col gap-1.5 text-sm font-medium text-fg sm:max-w-xs">
                    {t("event.recurrenceCountLabel")}
                    <input
                      type="number"
                      min={2}
                      max={MAX_RECURRENCE_OCCURRENCES}
                      value={recCount}
                      onChange={(e) =>
                        setRecCount(
                          Math.max(
                            2,
                            Math.min(
                              MAX_RECURRENCE_OCCURRENCES,
                              Number(e.target.value) || 2,
                            ),
                          ),
                        )
                      }
                      className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm text-fg"
                      required
                    />
                  </label>
                ) : (
                  <label className="flex flex-col gap-1.5 text-sm font-medium text-fg sm:max-w-xs">
                    {t("event.recurrenceUntilLabel")} ({tzShort})
                    <input
                      type="datetime-local"
                      value={recUntil}
                      onChange={(e) => setRecUntil(e.target.value)}
                      className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm text-fg"
                      required
                    />
                  </label>
                )}
              </div>
            </div>
          )}
        </InductiveFormSection>

        <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
          <Link
            to="/event"
            className={`${buttonClass("outline")} w-full sm:w-auto`}
          >
            Batal
          </Link>
          <Button
            type="submit"
            disabled={createEvent.isPending}
            className="w-full sm:w-auto"
          >
            {createEvent.isPending ? "Menyimpan…" : "Simpan Kegiatan"}
          </Button>
        </div>
      </form>
    </div>
  );
}
