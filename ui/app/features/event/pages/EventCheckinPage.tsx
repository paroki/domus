import {
  Camera,
  CameraOff,
  Check,
  Download,
  QrCode,
  Search,
  UserPlus,
  Users,
  X,
} from "lucide-react";
import { type FormEvent, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams } from "react-router";
import { getActiveParokiId, getNativeAuthHeaders } from "~/shared/api/client";
import { resolveApiUrl } from "~/shared/api/serverUrl";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { InductiveEmptyState, InductivePageHeader } from "~/shared/ui/iui";
import {
  useApproveGuest,
  useRejectGuest,
  useScanCheckin,
  useWalkInCheckin,
} from "../api/actions";
import { resolveEventError } from "../api/errors";
import {
  useActiveParoki,
  useEvent,
  useEventCheckinSummary,
  useEventCheckins,
  useEventGuests,
} from "../api/queries";
import { DEFAULT_PAROKI_TIMEZONE, formatEventRange } from "../model";
import type { Route } from "./+types/EventCheckinPage";

type CheckinTab = "scan" | "guests" | "walk-in" | "attendance";

interface BarcodeDetectorResult {
  rawValue?: string;
}

interface BarcodeDetectorLike {
  detect(source: HTMLVideoElement): Promise<BarcodeDetectorResult[]>;
}

interface BarcodeDetectorCtor {
  new (options?: { formats?: string[] }): BarcodeDetectorLike;
}

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("event.checkinPageTitle")} · Domus` }];
}

export default function EventCheckinPage() {
  const { t } = useTranslation();
  const { eventId = "" } = useParams();
  const { data: me } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const activeParokiQuery = useActiveParoki(hasParish);
  const parokiTimezone =
    activeParokiQuery.data?.timezone || DEFAULT_PAROKI_TIMEZONE;

  const eventQuery = useEvent(eventId, hasParish);
  const ev = eventQuery.data;
  const summaryQuery = useEventCheckinSummary(eventId, hasParish);
  const summary = summaryQuery.data;

  const [activeTab, setActiveTab] = useState<CheckinTab>("scan");

  // CSV export state
  const [exportingCsv, setExportingCsv] = useState(false);
  const [exportError, setExportError] = useState<string | null>(null);

  // Scan tab state
  const [codeInput, setCodeInput] = useState("");
  const [scanFeedback, setScanFeedback] = useState<{
    tone: "success" | "warning" | "error";
    message: string;
  } | null>(null);
  const [cameraActive, setCameraActive] = useState(false);
  const [cameraUnsupported, setCameraUnsupported] = useState(false);
  const videoRef = useRef<HTMLVideoElement | null>(null);
  const streamRef = useRef<MediaStream | null>(null);
  const lastScannedRef = useRef<{ value: string; at: number } | null>(null);

  // Guests tab state
  const [guestSearch, setGuestSearch] = useState("");
  const [guestStatus, setGuestStatus] = useState<
    "" | "pending" | "approved" | "rejected"
  >("");
  const [rejectingGuestId, setRejectingGuestId] = useState<string | null>(null);
  const [rejectReason, setRejectReason] = useState("");
  const [guestError, setGuestError] = useState<string | null>(null);

  // Walk-in tab state
  const [walkInName, setWalkInName] = useState("");
  const [walkInPhone, setWalkInPhone] = useState("");
  const [walkInEmail, setWalkInEmail] = useState("");
  const [walkInFeedback, setWalkInFeedback] = useState<{
    tone: "success" | "error";
    message: string;
  } | null>(null);

  // Attendance tab state
  const [attendanceSearch, setAttendanceSearch] = useState("");

  const scanCheckin = useScanCheckin(eventId);
  const approveGuest = useApproveGuest(eventId);
  const rejectGuest = useRejectGuest(eventId);
  const walkInCheckin = useWalkInCheckin(eventId);

  const guestsQuery = useEventGuests(
    eventId,
    {
      q: guestSearch.trim() || undefined,
      filter: guestStatus ? { status: guestStatus } : undefined,
    },
    hasParish && activeTab === "guests",
  );

  const checkinsQuery = useEventCheckins(
    eventId,
    {
      q: attendanceSearch.trim() || undefined,
    },
    hasParish && activeTab === "attendance",
  );

  function stopCamera() {
    if (streamRef.current) {
      for (const track of streamRef.current.getTracks()) {
        track.stop();
      }
      streamRef.current = null;
    }
    if (videoRef.current) {
      videoRef.current.srcObject = null;
    }
    setCameraActive(false);
  }

  useEffect(() => {
    if (activeTab !== "scan") {
      stopCamera();
    }
  }, [activeTab]);

  useEffect(() => {
    return () => {
      stopCamera();
    };
  }, []);

  async function processScanValue(raw: string) {
    const trimmed = raw.trim();
    if (!trimmed || scanCheckin.isPending) return;
    const isShortTicketCode = /^[A-Za-z0-9]{6}$/.test(trimmed);
    try {
      const res = await scanCheckin.mutateAsync(
        isShortTicketCode
          ? { ticketCode: trimmed.toUpperCase() }
          : { qrPayload: trimmed },
      );
      const name = res?.checkin?.name || trimmed;
      if (res?.alreadyCheckedIn) {
        setScanFeedback({
          tone: "warning",
          message: t("event.checkinAlreadyCheckedIn", { name }),
        });
      } else {
        setScanFeedback({
          tone: "success",
          message: t("event.checkinScanSuccess", { name }),
        });
      }
      setCodeInput("");
    } catch (err) {
      setScanFeedback({
        tone: "error",
        message: resolveEventError(err),
      });
    }
  }

  async function startCamera() {
    setScanFeedback(null);
    const Detector = (
      window as unknown as { BarcodeDetector?: BarcodeDetectorCtor }
    ).BarcodeDetector;
    if (!Detector || !navigator.mediaDevices?.getUserMedia) {
      // ponytail: defer jsqr fallback until browser telemetry shows demand
      setCameraUnsupported(true);
      setScanFeedback({
        tone: "warning",
        message: t("event.checkinCameraUnsupported"),
      });
      return;
    }

    try {
      const stream = await navigator.mediaDevices.getUserMedia({
        video: { facingMode: "environment" },
        audio: false,
      });
      streamRef.current = stream;
      setCameraActive(true);
      setCameraUnsupported(false);
      if (videoRef.current) {
        videoRef.current.srcObject = stream;
        await videoRef.current.play();
      }
    } catch {
      stopCamera();
      setScanFeedback({
        tone: "error",
        message: t("event.checkinCameraPermissionDenied"),
      });
    }
  }

  useEffect(() => {
    if (!cameraActive) return;
    const Detector = (
      window as unknown as { BarcodeDetector?: BarcodeDetectorCtor }
    ).BarcodeDetector;
    if (!Detector || !videoRef.current) return;

    const detector = new Detector({ formats: ["qr_code"] });
    let cancelled = false;
    const timer = window.setInterval(async () => {
      if (cancelled || !videoRef.current || videoRef.current.readyState < 2) {
        return;
      }
      try {
        const codes = await detector.detect(videoRef.current);
        const value = codes[0]?.rawValue?.trim();
        if (!value) return;
        const now = Date.now();
        if (
          lastScannedRef.current &&
          lastScannedRef.current.value === value &&
          now - lastScannedRef.current.at < 3000
        ) {
          return;
        }
        lastScannedRef.current = { value, at: now };
        void processScanValue(value);
      } catch {
        // ignore transient frame decode errors
      }
    }, 400);

    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, [cameraActive]);

  async function handleExportCsv() {
    setExportError(null);
    setExportingCsv(true);
    try {
      const headers: Record<string, string> = {
        ...getNativeAuthHeaders(),
      };
      const parokiId = getActiveParokiId();
      if (parokiId) {
        headers["X-Paroki-Id"] = parokiId;
      }
      const res = await fetch(
        resolveApiUrl(`/api/events/${eventId}/checkins/export.csv`),
        {
          method: "GET",
          headers,
          credentials: "include",
        },
      );
      if (!res.ok) {
        throw new Error(`HTTP ${res.status}`);
      }
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `checkins-${eventId}.csv`;
      document.body.appendChild(a);
      a.click();
      a.remove();
      URL.revokeObjectURL(url);
    } catch {
      setExportError(t("event.checkinExportError"));
    } finally {
      setExportingCsv(false);
    }
  }

  async function handleManualScanSubmit(e: FormEvent) {
    e.preventDefault();
    await processScanValue(codeInput);
  }

  async function handleWalkInSubmit(e: FormEvent) {
    e.preventDefault();
    setWalkInFeedback(null);
    if (!walkInName.trim()) return;
    try {
      const res = await walkInCheckin.mutateAsync({
        name: walkInName.trim(),
        phone: walkInPhone.trim() || undefined,
        email: walkInEmail.trim() || undefined,
      });
      setWalkInFeedback({
        tone: "success",
        message: t("event.checkinWalkInSuccess", {
          name: res?.checkin?.name || res?.guest?.name || walkInName.trim(),
        }),
      });
      setWalkInName("");
      setWalkInPhone("");
      setWalkInEmail("");
    } catch (err) {
      setWalkInFeedback({
        tone: "error",
        message: resolveEventError(err),
      });
    }
  }

  if (!hasParish) {
    return (
      <div className="mx-auto max-w-4xl px-4 py-6 sm:px-6 sm:py-8">
        <InductiveEmptyState
          icon={QrCode}
          title={t("event.noParishTitle")}
          description={t("event.noParishDescription")}
        />
      </div>
    );
  }

  if (eventQuery.isLoading) {
    return (
      <div className="mx-auto max-w-4xl px-4 py-6 sm:px-6 sm:py-8">
        <p className="text-sm text-muted">{t("event.loadingDetail")}</p>
      </div>
    );
  }

  if (eventQuery.isError || !ev) {
    return (
      <div className="mx-auto max-w-4xl px-4 py-6 sm:px-6 sm:py-8">
        <InductiveEmptyState
          icon={QrCode}
          title={t("event.detailFallbackTitle")}
          description={
            eventQuery.error
              ? resolveEventError(eventQuery.error)
              : t("event.emptyTitle")
          }
          action={
            <Link to="/event" className={buttonClass("outline")}>
              {t("event.backToList")}
            </Link>
          }
        />
      </div>
    );
  }

  const guests = guestsQuery.data?.pages.flatMap((p) => p.data ?? []) ?? [];
  const checkins = checkinsQuery.data?.pages.flatMap((p) => p.data ?? []) ?? [];

  const tabs: { id: CheckinTab; label: string }[] = [
    { id: "scan", label: t("event.checkinTabScan") },
    { id: "guests", label: t("event.checkinTabGuests") },
    { id: "walk-in", label: t("event.checkinTabWalkIn") },
    { id: "attendance", label: t("event.checkinTabAttendance") },
  ];

  return (
    <div className="mx-auto flex max-w-4xl flex-col gap-6 px-4 py-6 sm:px-6 sm:py-8">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("event.breadcrumbHome"), to: "/" },
          { label: t("event.title"), to: "/event" },
          {
            label: ev.title ?? t("event.detailFallbackTitle"),
            to: `/event/${eventId}`,
          },
          { label: t("event.checkinPageTitle") },
        ]}
        title={ev.title ?? t("event.checkinPageTitle")}
        subtitle={formatEventRange(ev.startAt, ev.endAt, parokiTimezone)}
        action={
          <div className="flex flex-wrap items-center gap-2">
            {ev.scope !== "organisasi" && (
              <Link
                to={`/event/${eventId}/checkin/poster`}
                className={buttonClass("outline")}
              >
                <QrCode aria-hidden className="size-4" />
                {t("event.checkinPosterAction")}
              </Link>
            )}
            {ev.canManage && (
              <Button
                type="button"
                variant="outline"
                disabled={exportingCsv}
                onClick={handleExportCsv}
                className="min-h-11"
              >
                <Download aria-hidden className="size-4" />
                {exportingCsv
                  ? t("event.checkinExportingCsv")
                  : t("event.checkinExportCsvAction")}
              </Button>
            )}
          </div>
        }
      />

      {exportError && (
        <Card
          role="alert"
          className="border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
        >
          {exportError}
        </Card>
      )}

      {/* Attendance summary bar */}
      <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        <Card className="p-3.5">
          <p className="text-xs font-medium text-muted">
            {t("event.checkinSummaryCheckedIn")}
          </p>
          <p className="mt-1 text-2xl font-bold text-fg">
            {summary?.totalCheckedIn ?? ev.checkedInCount ?? 0}
          </p>
        </Card>
        <Card className="p-3.5">
          <p className="text-xs font-medium text-muted">
            {t("event.checkinSummaryCommitted")}
          </p>
          <p className="mt-1 text-2xl font-bold text-fg">
            {summary?.totalCommitted ?? ev.committedCount ?? 0}
          </p>
        </Card>
        <Card className="p-3.5">
          <p className="text-xs font-medium text-muted">
            {t("event.checkinSummaryPending")}
          </p>
          <p className="mt-1 text-2xl font-bold text-fg">
            {summary?.pendingGuests ?? 0}
          </p>
        </Card>
        <Card className="p-3.5">
          <p className="text-xs font-medium text-muted">
            {t("event.checkinSummaryRemaining")}
          </p>
          <p className="mt-1 text-2xl font-bold text-fg">
            {summary?.maxCapacity
              ? (summary.remainingSlots ?? 0)
              : t("event.checkinSummaryUnlimited")}
          </p>
        </Card>
      </div>

      {/* Tabs */}
      <div
        role="tablist"
        aria-label={t("event.checkinPageTitle")}
        className="flex flex-wrap gap-2 border-b border-line pb-2"
      >
        {tabs.map((tab) => {
          const active = activeTab === tab.id;
          return (
            <button
              key={tab.id}
              type="button"
              role="tab"
              aria-selected={active}
              onClick={() => setActiveTab(tab.id)}
              className={`min-h-11 min-w-11 rounded-lg px-4 text-sm font-semibold transition-colors ${
                active
                  ? "bg-primary text-white"
                  : "bg-surface-2 text-fg hover:bg-surface-3"
              }`}
            >
              {tab.label}
            </button>
          );
        })}
      </div>

      {/* Tab: Scan */}
      {activeTab === "scan" && (
        <Card className="space-y-4 p-4 sm:p-6">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h2 className="text-base font-semibold text-fg">
              {t("event.checkinScannerTitle")}
            </h2>
            {!cameraUnsupported && (
              <Button
                type="button"
                variant={cameraActive ? "outline" : "primary"}
                onClick={() => (cameraActive ? stopCamera() : startCamera())}
                className="min-h-11"
              >
                {cameraActive ? (
                  <>
                    <CameraOff aria-hidden className="size-4" />
                    {t("event.checkinCameraStop")}
                  </>
                ) : (
                  <>
                    <Camera aria-hidden className="size-4" />
                    {t("event.checkinCameraStart")}
                  </>
                )}
              </Button>
            )}
          </div>

          {cameraActive && (
            <div className="overflow-hidden rounded-xl border border-line bg-black">
              <video
                ref={videoRef}
                muted
                playsInline
                className="mx-auto max-h-72 w-full object-contain"
              />
            </div>
          )}

          <form
            onSubmit={handleManualScanSubmit}
            className="flex flex-col gap-3 sm:flex-row sm:items-end"
          >
            <label className="flex flex-1 flex-col gap-1.5 text-sm font-medium text-fg">
              {t("event.checkinTicketCodeLabel")}
              <input
                type="text"
                value={codeInput}
                onChange={(e) => setCodeInput(e.target.value)}
                placeholder={t("event.checkinTicketCodePlaceholder")}
                autoComplete="off"
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
              />
            </label>
            <Button
              type="submit"
              variant="primary"
              disabled={!codeInput.trim() || scanCheckin.isPending}
              className="min-h-11 shrink-0"
            >
              {scanCheckin.isPending
                ? t("event.checkinScanning")
                : t("event.checkinSubmitScan")}
            </Button>
          </form>

          {scanFeedback && (
            <div
              role={scanFeedback.tone === "error" ? "alert" : "status"}
              className={`rounded-lg border px-4 py-3 text-sm font-medium ${
                scanFeedback.tone === "error"
                  ? "border-danger/30 bg-danger-bg text-danger-fg"
                  : scanFeedback.tone === "warning"
                    ? "border-warning-fg/30 bg-warning-bg text-warning-fg"
                    : "border-success/30 bg-success-bg text-success-fg"
              }`}
            >
              {scanFeedback.message}
            </div>
          )}
        </Card>
      )}

      {/* Tab: Tamu (Guests) */}
      {activeTab === "guests" && (
        <div className="space-y-4">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
            <div className="relative flex-1">
              <Search
                aria-hidden
                className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted"
              />
              <input
                type="search"
                value={guestSearch}
                onChange={(e) => setGuestSearch(e.target.value)}
                placeholder={t("event.checkinGuestSearchPlaceholder")}
                className="h-11 w-full rounded-lg border border-line bg-canvas pl-9 pr-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
              />
            </div>
            <div className="flex flex-wrap gap-1.5">
              {(
                [
                  ["", t("event.checkinGuestStatusAll")],
                  ["pending", t("event.checkinGuestStatusPending")],
                  ["approved", t("event.checkinGuestStatusApproved")],
                  ["rejected", t("event.checkinGuestStatusRejected")],
                ] as const
              ).map(([val, label]) => (
                <button
                  key={val || "all"}
                  type="button"
                  onClick={() => setGuestStatus(val)}
                  className={`min-h-11 rounded-lg px-3 text-xs font-semibold ${
                    guestStatus === val
                      ? "bg-primary text-white"
                      : "border border-line bg-surface text-fg hover:bg-surface-2"
                  }`}
                >
                  {label}
                </button>
              ))}
            </div>
          </div>

          {guestError && (
            <Card
              role="alert"
              className="border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
            >
              {guestError}
            </Card>
          )}

          {guestsQuery.isLoading ? (
            <p className="text-sm text-muted">{t("event.loading")}</p>
          ) : guests.length === 0 ? (
            <InductiveEmptyState
              icon={Users}
              title={t("event.checkinGuestEmpty")}
              description=""
            />
          ) : (
            <div className="space-y-3">
              {guests.map((g) => {
                const isRejecting = rejectingGuestId === g.id;
                return (
                  <Card key={g.id} className="space-y-3 p-4">
                    <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                      <div className="min-w-0 space-y-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="font-semibold text-fg">
                            {g.name}
                          </span>
                          <Badge
                            tone={
                              g.status === "approved"
                                ? "success"
                                : g.status === "rejected"
                                  ? "danger"
                                  : "warning"
                            }
                          >
                            {g.status === "approved"
                              ? t("event.checkinGuestStatusApproved")
                              : g.status === "rejected"
                                ? t("event.checkinGuestStatusRejected")
                                : t("event.checkinGuestStatusPending")}
                          </Badge>
                          {g.ticketCode && (
                            <code className="rounded bg-surface-2 px-1.5 py-0.5 text-xs text-fg">
                              {g.ticketCode}
                            </code>
                          )}
                        </div>
                        <p className="text-xs text-muted">
                          {[g.phone, g.email].filter(Boolean).join(" · ") ||
                            "—"}
                        </p>
                        {g.rejectionReason && (
                          <p className="text-xs text-danger-fg">
                            {g.rejectionReason}
                          </p>
                        )}
                      </div>

                      {ev.canManage &&
                        g.id &&
                        (() => {
                          const guestId = g.id;
                          return (
                            <div className="flex flex-wrap items-center gap-2">
                              {g.status !== "approved" && (
                                <Button
                                  type="button"
                                  variant="primary"
                                  disabled={approveGuest.isPending}
                                  onClick={async () => {
                                    setGuestError(null);
                                    try {
                                      await approveGuest.mutateAsync(guestId);
                                    } catch (err) {
                                      setGuestError(resolveEventError(err));
                                    }
                                  }}
                                  className="min-h-11"
                                >
                                  <Check aria-hidden className="size-4" />
                                  {t("event.checkinGuestApprove")}
                                </Button>
                              )}
                              {g.status !== "rejected" && !g.checkedInAt && (
                                <Button
                                  type="button"
                                  variant="outline"
                                  onClick={() => {
                                    setRejectingGuestId(
                                      isRejecting ? null : guestId,
                                    );
                                    setRejectReason("");
                                  }}
                                  className="min-h-11"
                                >
                                  <X aria-hidden className="size-4" />
                                  {t("event.checkinGuestReject")}
                                </Button>
                              )}
                            </div>
                          );
                        })()}
                    </div>

                    {isRejecting &&
                      g.id &&
                      (() => {
                        const guestId = g.id;
                        return (
                          <div className="flex flex-col gap-2 border-t border-line pt-3 sm:flex-row sm:items-center">
                            <input
                              type="text"
                              value={rejectReason}
                              onChange={(e) => setRejectReason(e.target.value)}
                              placeholder={t(
                                "event.checkinGuestRejectReasonPlaceholder",
                              )}
                              className="h-11 flex-1 rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
                            />
                            <div className="flex gap-2">
                              <Button
                                type="button"
                                variant="danger"
                                disabled={rejectGuest.isPending}
                                onClick={async () => {
                                  setGuestError(null);
                                  try {
                                    await rejectGuest.mutateAsync({
                                      guestId,
                                      body: {
                                        reason:
                                          rejectReason.trim() || undefined,
                                      },
                                    });
                                    setRejectingGuestId(null);
                                    setRejectReason("");
                                  } catch (err) {
                                    setGuestError(resolveEventError(err));
                                  }
                                }}
                                className="min-h-11"
                              >
                                {t("event.checkinGuestConfirmReject")}
                              </Button>
                              <Button
                                type="button"
                                variant="outline"
                                onClick={() => {
                                  setRejectingGuestId(null);
                                  setRejectReason("");
                                }}
                                className="min-h-11"
                              >
                                {t("event.cancelAction")}
                              </Button>
                            </div>
                          </div>
                        );
                      })()}
                  </Card>
                );
              })}
              {guestsQuery.hasNextPage && (
                <Button
                  type="button"
                  variant="outline"
                  disabled={guestsQuery.isFetchingNextPage}
                  onClick={() => guestsQuery.fetchNextPage()}
                  className="min-h-11 w-full"
                >
                  {t("event.checkinAttendanceLoadMore")}
                </Button>
              )}
            </div>
          )}
        </div>
      )}

      {/* Tab: Walk-In */}
      {activeTab === "walk-in" && (
        <Card className="space-y-4 p-4 sm:p-6">
          <h2 className="text-base font-semibold text-fg">
            {t("event.checkinWalkInTitle")}
          </h2>
          <form onSubmit={handleWalkInSubmit} className="space-y-4">
            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("event.checkinWalkInNameLabel")}
              <input
                type="text"
                required
                value={walkInName}
                onChange={(e) => setWalkInName(e.target.value)}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
              />
            </label>
            <div className="grid gap-4 sm:grid-cols-2">
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("event.checkinWalkInPhoneLabel")}
                <input
                  type="tel"
                  value={walkInPhone}
                  onChange={(e) => setWalkInPhone(e.target.value)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                />
              </label>
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("event.checkinWalkInEmailLabel")}
                <input
                  type="email"
                  value={walkInEmail}
                  onChange={(e) => setWalkInEmail(e.target.value)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                />
              </label>
            </div>
            {walkInFeedback && (
              <div
                role={walkInFeedback.tone === "error" ? "alert" : "status"}
                className={`rounded-lg border px-4 py-3 text-sm font-medium ${
                  walkInFeedback.tone === "error"
                    ? "border-danger/30 bg-danger-bg text-danger-fg"
                    : "border-success/30 bg-success-bg text-success-fg"
                }`}
              >
                {walkInFeedback.message}
              </div>
            )}
            <Button
              type="submit"
              variant="primary"
              disabled={!walkInName.trim() || walkInCheckin.isPending}
              className="min-h-11"
            >
              <UserPlus aria-hidden className="size-4" />
              {t("event.checkinWalkInSubmit")}
            </Button>
          </form>
        </Card>
      )}

      {/* Tab: Kehadiran (Attendance) */}
      {activeTab === "attendance" && (
        <div className="space-y-4">
          <div className="relative">
            <Search
              aria-hidden
              className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted"
            />
            <input
              type="search"
              value={attendanceSearch}
              onChange={(e) => setAttendanceSearch(e.target.value)}
              placeholder={t("event.checkinAttendanceSearchPlaceholder")}
              className="h-11 w-full rounded-lg border border-line bg-canvas pl-9 pr-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
            />
          </div>

          {checkinsQuery.isLoading ? (
            <p className="text-sm text-muted">{t("event.loading")}</p>
          ) : checkins.length === 0 ? (
            <InductiveEmptyState
              icon={Users}
              title={t("event.checkinAttendanceEmpty")}
              description=""
            />
          ) : (
            <div className="space-y-2.5">
              {checkins.map((c) => (
                <Card
                  key={c.id}
                  className="flex flex-col gap-1 p-3.5 sm:flex-row sm:items-center sm:justify-between"
                >
                  <div className="min-w-0 space-y-0.5">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-semibold text-fg">{c.name}</span>
                      {c.attendeeType && (
                        <Badge tone="neutral">{c.attendeeType}</Badge>
                      )}
                      {c.method && <Badge tone="info">{c.method}</Badge>}
                      {c.ticketCode && (
                        <code className="rounded bg-surface-2 px-1.5 py-0.5 text-xs text-fg">
                          {c.ticketCode}
                        </code>
                      )}
                    </div>
                    {(c.phone || c.email) && (
                      <p className="text-xs text-muted">
                        {[c.phone, c.email].filter(Boolean).join(" · ")}
                      </p>
                    )}
                  </div>
                  {c.checkedInAt && (
                    <span className="shrink-0 text-xs text-muted">
                      {formatEventRange(
                        c.checkedInAt,
                        undefined,
                        parokiTimezone,
                      )}
                    </span>
                  )}
                </Card>
              ))}
              {checkinsQuery.hasNextPage && (
                <Button
                  type="button"
                  variant="outline"
                  disabled={checkinsQuery.isFetchingNextPage}
                  onClick={() => checkinsQuery.fetchNextPage()}
                  className="min-h-11 w-full"
                >
                  {t("event.checkinAttendanceLoadMore")}
                </Button>
              )}
            </div>
          )}
        </div>
      )}
    </div>
  );
}
