import {
  CalendarDays,
  CalendarPlus,
  Check,
  Copy,
  Download,
  ExternalLink,
  FileText,
  Info,
  type LucideIcon,
  MapPin,
  MoreHorizontal,
  Pencil,
  QrCode,
  Repeat,
  Trash2,
  X,
} from "lucide-react";
import {
  type FormEvent,
  type KeyboardEvent as ReactKeyboardEvent,
  type ReactNode,
  useEffect,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import {
  Link,
  useBlocker,
  useLocation,
  useNavigate,
  useParams,
  useSearchParams,
} from "react-router";
import { useMe } from "~/shared/api/session";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import { InductiveEmptyState, InductivePageHeader } from "~/shared/ui/iui";
import { MediaViewer } from "~/shared/ui/media-viewer/MediaViewer";
import { useDeleteEvent, useUpdateEvent } from "../api/actions";
import { resolveEventError } from "../api/errors";
import {
  useActiveParoki,
  useEvent,
  useEventSetlistOptions,
  useEventTicket,
  useEventTypeLookups,
} from "../api/queries";
import type { UploadEventMediaResponse } from "../api/types";
import {
  EVENT_ATTACHMENT_ACCEPT,
  EVENT_COVER_ACCEPT,
  EventMediaUploadButton,
} from "../components/EventMediaUploadButton";
import { EventQrSvg } from "../components/EventQrSvg";
import { type EventPlaceSummary, PlacePicker } from "../components/PlacePicker";
import { RecurrenceScopeField } from "../components/RecurrenceScopeField";
import {
  computeEventLifecycle,
  DEFAULT_PAROKI_TIMEZONE,
  type EventApplyTo,
  type EventDetailTab,
  type EventScope,
  eventTypeLabel,
  formatEventRange,
  formatParokiTimezoneShort,
  formatRecurrenceBadge,
  formatRecurrenceSummary,
  fromLocalDatetimeInputValue,
  isParishMassEvent,
  lifecycleMeta,
  mergeEventTypeOptions,
  parseEventDetailTab,
  scopeMeta,
  toLocalDatetimeInputValue,
} from "../model";

export interface EventDetailExtraTab {
  id: "petugas" | "setlist";
  label: string;
  icon: LucideIcon;
  count?: number;
  content: ReactNode;
}

export interface EventDetailExtensionContext {
  eventId: string;
  parokiTimezone: string;
  hasParish: boolean;
  isParishMass: boolean;
  setlistId?: string;
  setlistTitle?: string;
  canManage: boolean;
}

export interface EventDetailExtensionResult {
  tabs: EventDetailExtraTab[];
  feedback?: { tone: "success" | "error"; message: string } | null;
  dialogs?: ReactNode;
}

export interface EventDetailPageProps {
  useExtraTabs?: (
    ctx: EventDetailExtensionContext,
  ) => EventDetailExtensionResult;
}

function useNoopExtraTabs(): EventDetailExtensionResult {
  return { tabs: [] };
}

export default function EventDetailPage({
  useExtraTabs = useNoopExtraTabs,
}: EventDetailPageProps = {}) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const locationRouter = useLocation();
  const [searchParams, setSearchParams] = useSearchParams();
  const { eventId = "" } = useParams();
  const { data: me } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const activeParokiQuery = useActiveParoki(hasParish);
  const activeParoki = activeParokiQuery.data;
  const parokiTimezone = activeParoki?.timezone || DEFAULT_PAROKI_TIMEZONE;
  const tzShort = formatParokiTimezoneShort(parokiTimezone);

  const typeLookupsQuery = useEventTypeLookups(hasParish);
  const typeLookups = typeLookupsQuery.data ?? [];
  const eventTypeOptions = mergeEventTypeOptions(typeLookups);

  const eventQuery = useEvent(eventId, hasParish);
  const ev = eventQuery.data;
  const canManage = Boolean(ev?.canManage);
  const canScanCheckin = Boolean(ev?.canScanCheckin);
  const showTicketCard = Boolean(
    ev?.checkinEnabled &&
      ev.status === "scheduled" &&
      ev.myRsvp?.status === "going",
  );
  const ticketQuery = useEventTicket(eventId, hasParish && showTicketCard);
  const [shareCopied, setShareCopied] = useState(false);
  const isParishMass = isParishMassEvent(ev);
  const isParokiAdmin = Boolean(
    me?.roles?.includes("tenant:paroki-admin") ||
      me?.roles?.includes("user:super-admin"),
  );
  const isLiturgiAdminOnly =
    Boolean(me?.roles?.includes("liturgi:admin")) && !isParokiAdmin;
  const lockJenisToMisa = canManage && isLiturgiAdminOnly && isParishMass;

  const extension = useExtraTabs({
    eventId,
    parokiTimezone,
    hasParish,
    isParishMass,
    setlistId: ev?.setlistId,
    setlistTitle: ev?.setlistTitle,
    canManage,
  });

  const tabRefs = useRef<
    Partial<Record<EventDetailTab, HTMLButtonElement | null>>
  >({});
  const editTriggeredRef = useRef(false);

  const updateEvent = useUpdateEvent(eventId);
  const deleteEvent = useDeleteEvent();

  const [editing, setEditing] = useState(false);
  const setlistQuery = useEventSetlistOptions(hasParish && editing);
  const setlistOptions = setlistQuery.data ?? [];
  const [title, setTitle] = useState("");
  const [jenis, setJenis] = useState("");
  const [setlistId, setSetlistId] = useState("");
  const [startAt, setStartAt] = useState("");
  const [endAt, setEndAt] = useState("");
  const [location, setLocation] = useState("");
  const [locationUrl, setLocationUrl] = useState("");
  const [clearLocationUrl, setClearLocationUrl] = useState(false);
  const [placeId, setPlaceId] = useState<string | null>(null);
  const [selectedPlace, setSelectedPlace] = useState<EventPlaceSummary | null>(
    null,
  );
  const [selectedPlaceVisibility, setSelectedPlaceVisibility] = useState<
    "public" | "private" | null
  >(null);
  const [clearPlaceId, setClearPlaceId] = useState(false);
  const [privatePlaceNotice, setPrivatePlaceNotice] = useState(false);
  const [coverUrl, setCoverUrl] = useState("");
  const [coverS3Key, setCoverS3Key] = useState("");
  const [clearCover, setClearCover] = useState(false);
  const [description, setDescription] = useState("");
  const [editingNote, setEditingNote] = useState(false);
  const [noteDraft, setNoteDraft] = useState("");
  const [eventScope, setEventScope] = useState<EventScope>("paroki");
  const [rsvpEnabled, setRsvpEnabled] = useState(true);
  const [rsvpDeadline, setRsvpDeadline] = useState("");
  const [clearRsvpDeadline, setClearRsvpDeadline] = useState(false);
  const [checkinEnabled, setCheckinEnabled] = useState(false);
  const [requireApproval, setRequireApproval] = useState(false);
  const [maxCapacity, setMaxCapacity] = useState("");
  const [clearMaxCapacity, setClearMaxCapacity] = useState(false);

  const [editError, setEditError] = useState<string | null>(null);
  const [editSaved, setEditSaved] = useState(false);
  const [noteError, setNoteError] = useState<string | null>(null);
  const [noteSaved, setNoteSaved] = useState(false);
  const [attachmentsError, setAttachmentsError] = useState<string | null>(null);
  const [dangerError, setDangerError] = useState<string | null>(null);
  const editErrorRef = useRef<HTMLDivElement | null>(null);
  const dangerErrorRef = useRef<HTMLDivElement | null>(null);
  const [pendingCancelToggle, setPendingCancelToggle] = useState(false);
  const [pendingDeleteEvent, setPendingDeleteEvent] = useState(false);
  const [pendingDeleteNote, setPendingDeleteNote] = useState(false);
  const [pendingDiscardEdit, setPendingDiscardEdit] = useState(false);
  const [pendingRemoveAttachmentIndex, setPendingRemoveAttachmentIndex] =
    useState<number | null>(null);
  const [previewAttachmentIndex, setPreviewAttachmentIndex] = useState<
    number | null
  >(null);
  const previewDialogRef = useRef<HTMLDivElement | null>(null);
  const previewCloseBtnRef = useRef<HTMLButtonElement | null>(null);
  const previewTriggerRef = useRef<HTMLElement | null>(null);
  const [moreMenuOpen, setMoreMenuOpen] = useState(false);
  const moreMenuRef = useRef<HTMLDivElement | null>(null);
  const moreMenuBtnRef = useRef<HTMLButtonElement | null>(null);

  useEffect(() => {
    if (previewAttachmentIndex === null) return;
    const prevOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    previewCloseBtnRef.current?.focus();
    function onKeyDown(e: KeyboardEvent) {
      if (e.key === "Escape") {
        setPreviewAttachmentIndex(null);
        previewTriggerRef.current?.focus();
        return;
      }
      if (e.key !== "Tab" || !previewDialogRef.current) return;
      const focusables = Array.from(
        previewDialogRef.current.querySelectorAll<HTMLElement>(
          'button:not(:disabled), [href], input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex]:not([tabindex="-1"])',
        ),
      );
      if (focusables.length === 0) return;
      const first = focusables[0];
      const last = focusables[focusables.length - 1];
      if (e.shiftKey && document.activeElement === first) {
        e.preventDefault();
        last.focus();
      } else if (!e.shiftKey && document.activeElement === last) {
        e.preventDefault();
        first.focus();
      }
    }
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("keydown", onKeyDown);
      document.body.style.overflow = prevOverflow;
    };
  }, [previewAttachmentIndex]);
  const [editScope, setEditScope] = useState<EventApplyTo>("single");
  const [cancelScope, setCancelScope] = useState<EventApplyTo>("single");
  const [deleteScope, setDeleteScope] = useState<EventApplyTo>("single");

  function resetEditFields() {
    if (!ev) return;
    setTitle(ev.title ?? "");
    setJenis(ev.jenis ?? "");
    setSetlistId(ev.setlistId ?? "");
    setStartAt(toLocalDatetimeInputValue(ev.startAt, parokiTimezone));
    setEndAt(toLocalDatetimeInputValue(ev.endAt, parokiTimezone));
    setLocation(ev.location ?? "");
    setLocationUrl(ev.locationUrl ?? "");
    setClearLocationUrl(false);
    setPlaceId(ev.placeId ?? null);
    setSelectedPlace(ev.place ?? null);
    setSelectedPlaceVisibility(null);
    setClearPlaceId(false);
    setPrivatePlaceNotice(false);
    setCoverUrl(ev.coverUrl ?? "");
    setCoverS3Key(ev.coverS3Key ?? "");
    setClearCover(false);
    setDescription(ev.description ?? "");
    setNoteDraft(ev.note ?? "");
    setEditingNote(false);
    setEventScope((ev.scope ?? "paroki") as EventScope);
    setRsvpEnabled(ev.rsvpEnabled ?? true);
    setRsvpDeadline(toLocalDatetimeInputValue(ev.rsvpDeadline, parokiTimezone));
    setClearRsvpDeadline(false);
    setCheckinEnabled(ev.checkinEnabled ?? false);
    setRequireApproval(ev.requireApproval ?? false);
    setMaxCapacity(ev.maxCapacity != null ? String(ev.maxCapacity) : "");
    setClearMaxCapacity(false);
    setEditScope("single");
    setCancelScope("single");
    setDeleteScope("single");
  }

  useEffect(() => {
    if (editing || editingNote) return;
    resetEditFields();
  }, [ev, parokiTimezone, editing, editingNote]);

  const isEditDirty = Boolean(
    editing &&
      ev &&
      (title !== (ev.title ?? "") ||
        jenis !== (ev.jenis ?? "") ||
        setlistId !== (ev.setlistId ?? "") ||
        startAt !== toLocalDatetimeInputValue(ev.startAt, parokiTimezone) ||
        endAt !== toLocalDatetimeInputValue(ev.endAt, parokiTimezone) ||
        location !== (ev.location ?? "") ||
        locationUrl !== (ev.locationUrl ?? "") ||
        clearLocationUrl ||
        placeId !== (ev.placeId ?? null) ||
        clearPlaceId ||
        coverUrl !== (ev.coverUrl ?? "") ||
        coverS3Key !== (ev.coverS3Key ?? "") ||
        clearCover ||
        description !== (ev.description ?? "") ||
        eventScope !== ((ev.scope ?? "paroki") as EventScope) ||
        rsvpEnabled !== (ev.rsvpEnabled ?? true) ||
        rsvpDeadline !==
          toLocalDatetimeInputValue(ev.rsvpDeadline, parokiTimezone) ||
        clearRsvpDeadline ||
        checkinEnabled !== (ev.checkinEnabled ?? false) ||
        requireApproval !== (ev.requireApproval ?? false) ||
        maxCapacity !==
          (ev.maxCapacity != null ? String(ev.maxCapacity) : "") ||
        clearMaxCapacity),
  );

  const blocker = useBlocker(
    ({ currentLocation, nextLocation }) =>
      isEditDirty && currentLocation.pathname !== nextLocation.pathname,
  );

  useEffect(() => {
    if (!isEditDirty) return;
    function handleBeforeUnload(e: BeforeUnloadEvent) {
      e.preventDefault();
      e.returnValue = "";
    }
    window.addEventListener("beforeunload", handleBeforeUnload);
    return () => window.removeEventListener("beforeunload", handleBeforeUnload);
  }, [isEditDirty]);

  useEffect(() => {
    if (!ev?.title) return;
    const prevTitle = document.title;
    document.title = `${ev.title} · Domus`;
    return () => {
      document.title = prevTitle;
    };
  }, [ev?.title]);

  useEffect(() => {
    if (editError) {
      editErrorRef.current?.scrollIntoView({
        behavior: "smooth",
        block: "nearest",
      });
      editErrorRef.current?.focus({ preventScroll: true });
    }
  }, [editError]);

  useEffect(() => {
    if (dangerError) {
      dangerErrorRef.current?.scrollIntoView({
        behavior: "smooth",
        block: "nearest",
      });
      dangerErrorRef.current?.focus({ preventScroll: true });
    }
  }, [dangerError]);

  useEffect(() => {
    if (editTriggeredRef.current) return;
    if (ev && canManage && searchParams.get("edit") === "1") {
      editTriggeredRef.current = true;
      setEditSaved(false);
      setEditError(null);
      setEditing(true);
      setSearchParams(
        (prev) => {
          const next = new URLSearchParams(prev);
          next.delete("edit");
          return next;
        },
        { replace: true, state: locationRouter.state },
      );
    }
  }, [ev, canManage, searchParams, setSearchParams, locationRouter.state]);

  useEffect(() => {
    if (!moreMenuOpen) return;
    function handleOutsideClick(e: MouseEvent) {
      if (
        moreMenuRef.current &&
        !moreMenuRef.current.contains(e.target as Node)
      ) {
        setMoreMenuOpen(false);
      }
    }
    function handleEscape(e: KeyboardEvent) {
      if (e.key === "Escape") {
        setMoreMenuOpen(false);
        moreMenuBtnRef.current?.focus();
      }
    }
    document.addEventListener("mousedown", handleOutsideClick);
    document.addEventListener("keydown", handleEscape);
    return () => {
      document.removeEventListener("mousedown", handleOutsideClick);
      document.removeEventListener("keydown", handleEscape);
    };
  }, [moreMenuOpen]);

  if (!hasParish) {
    return (
      <div className="mx-auto max-w-5xl px-4 py-6 sm:px-6 sm:py-8">
        <InductiveEmptyState
          icon={CalendarDays}
          title={t("event.noParishTitle")}
          description={t("event.noParishDescription")}
        />
      </div>
    );
  }

  if (eventQuery.isLoading) {
    return (
      <div
        role="status"
        aria-label={t("event.loadingDetail")}
        className="mx-auto flex w-full min-w-0 max-w-5xl flex-col gap-6 px-4 py-6 sm:px-6 sm:py-8"
      >
        <div className="space-y-3 rounded-xl border border-line bg-surface p-4 sm:p-6">
          <div className="h-4 w-40 animate-pulse rounded bg-surface-2 motion-reduce:animate-none" />
          <div className="h-7 w-2/3 animate-pulse rounded bg-surface-2 motion-reduce:animate-none" />
          <div className="h-4 w-56 animate-pulse rounded bg-surface-2 motion-reduce:animate-none" />
        </div>
        <div className="space-y-4 rounded-xl border border-line bg-surface p-4 sm:p-6">
          <div className="flex gap-2">
            <div className="h-6 w-24 animate-pulse rounded-full bg-surface-2 motion-reduce:animate-none" />
            <div className="h-6 w-20 animate-pulse rounded-full bg-surface-2 motion-reduce:animate-none" />
          </div>
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="h-12 animate-pulse rounded-lg bg-surface-2 motion-reduce:animate-none" />
            <div className="h-12 animate-pulse rounded-lg bg-surface-2 motion-reduce:animate-none" />
          </div>
        </div>
      </div>
    );
  }

  if (eventQuery.isError || !ev) {
    return (
      <div className="mx-auto flex w-full min-w-0 max-w-5xl flex-col gap-6 px-4 py-6 sm:px-6 sm:py-8">
        <InductivePageHeader
          breadcrumbs={[
            { label: t("event.breadcrumbHome"), to: "/" },
            { label: t("event.title"), to: "/event" },
            { label: t("event.detailFallbackTitle") },
          ]}
          title={t("event.detailFallbackTitle")}
          subtitle=""
        />
        <Card className="space-y-3 p-4 sm:p-6">
          <p role="alert" className="text-sm text-danger-fg">
            {resolveEventError(eventQuery.error)}
          </p>
          <Button
            type="button"
            variant="outline"
            onClick={() => eventQuery.refetch()}
            className="w-full sm:w-auto"
          >
            {t("event.retry")}
          </Button>
        </Card>
      </div>
    );
  }

  const lifecycle = computeEventLifecycle(ev);
  const lcMeta = lifecycleMeta(lifecycle);
  const scMeta = scopeMeta(ev.scope ?? "paroki");
  const isCancelled = ev.status === "cancelled";
  const recurrenceBadge = formatRecurrenceBadge(ev);
  const recurrenceSummary = formatRecurrenceSummary(ev, parokiTimezone);

  const routeState = locationRouter.state as {
    feedback?: { tone: "success" | "error"; message: string };
  } | null;
  const activeFeedback = extension.feedback ?? routeState?.feedback ?? null;

  const extraTabs = extension.tabs;
  const hasNote = Boolean(ev.note);
  const attachmentsCount = ev.attachments?.length ?? 0;
  const showDokumenTab = canManage || hasNote || attachmentsCount > 0;
  const dokumenCount = (hasNote ? 1 : 0) + attachmentsCount;
  const tabs: Array<{
    id: EventDetailTab;
    label: string;
    icon: LucideIcon;
    count?: number;
  }> = [
    {
      id: "info",
      label: t("event.tabInfo"),
      icon: Info,
    },
    ...extraTabs.map(({ id, label, icon, count }) => ({
      id,
      label,
      icon,
      count,
    })),
    ...(showDokumenTab
      ? [
          {
            id: "dokumen" as const,
            label: t("event.tabDokumen"),
            icon: FileText,
            count: dokumenCount > 0 ? dokumenCount : undefined,
          },
        ]
      : []),
  ];

  const activeTab = parseEventDetailTab(
    searchParams.get("tab"),
    tabs.map((tab) => tab.id),
  );
  const activeExtraTab = extraTabs.find((tab) => tab.id === activeTab);

  function selectTab(tab: EventDetailTab) {
    setSearchParams(
      (prev) => {
        const next = new URLSearchParams(prev);
        if (tab === "info") {
          next.delete("tab");
        } else {
          next.set("tab", tab);
        }
        return next;
      },
      { replace: true, state: locationRouter.state },
    );
  }

  function handleTabKeyDown(
    e: ReactKeyboardEvent<HTMLButtonElement>,
    index: number,
  ) {
    let nextIndex: number | null = null;
    if (e.key === "ArrowRight") nextIndex = (index + 1) % tabs.length;
    else if (e.key === "ArrowLeft")
      nextIndex = (index - 1 + tabs.length) % tabs.length;
    else if (e.key === "Home") nextIndex = 0;
    else if (e.key === "End") nextIndex = tabs.length - 1;
    if (nextIndex === null) return;
    e.preventDefault();
    const nextTab = tabs[nextIndex];
    if (!nextTab) return;
    selectTab(nextTab.id);
    tabRefs.current[nextTab.id]?.focus();
  }

  async function handleSaveEdit(e: FormEvent) {
    e.preventDefault();
    setEditError(null);
    const startIso = fromLocalDatetimeInputValue(startAt, parokiTimezone);
    const endIso = fromLocalDatetimeInputValue(endAt, parokiTimezone);
    if (
      startIso &&
      endIso &&
      new Date(endIso).getTime() <= new Date(startIso).getTime()
    ) {
      setEditError(t("event.errorEndBeforeStart"));
      return;
    }
    try {
      const effectiveEditScope: EventScope =
        !ev?.orgId && eventScope === "organisasi" ? "paroki" : eventScope;
      const parsedMaxCapacity = maxCapacity.trim()
        ? Number.parseInt(maxCapacity.trim(), 10)
        : undefined;
      await updateEvent.mutateAsync({
        title: title.trim(),
        jenis,
        setlistId: setlistId || undefined,
        clearSetlistId: !setlistId && ev?.setlistId ? true : undefined,
        startAt: startIso,
        endAt: endIso,
        clearPlaceId: clearPlaceId || undefined,
        placeId: !clearPlaceId && placeId ? placeId : undefined,
        location,
        clearLocationUrl: clearLocationUrl || undefined,
        locationUrl:
          !clearLocationUrl && locationUrl.trim()
            ? locationUrl.trim()
            : undefined,
        clearCover: clearCover || undefined,
        coverUrl: !clearCover && coverUrl.trim() ? coverUrl.trim() : undefined,
        coverS3Key:
          !clearCover && coverS3Key.trim() ? coverS3Key.trim() : undefined,
        description,
        scope: effectiveEditScope,
        rsvpEnabled,
        clearRsvpDeadline: clearRsvpDeadline || undefined,
        rsvpDeadline:
          !clearRsvpDeadline && rsvpDeadline
            ? fromLocalDatetimeInputValue(rsvpDeadline, parokiTimezone)
            : undefined,
        checkinEnabled,
        requireApproval:
          checkinEnabled && effectiveEditScope === "terbuka"
            ? requireApproval
            : undefined,
        clearMaxCapacity: clearMaxCapacity || undefined,
        maxCapacity:
          !clearMaxCapacity &&
          parsedMaxCapacity &&
          !Number.isNaN(parsedMaxCapacity) &&
          parsedMaxCapacity > 0
            ? parsedMaxCapacity
            : undefined,
        applyTo: ev?.seriesId ? editScope : undefined,
      });
      setEditing(false);
      setEditSaved(true);
    } catch (err) {
      setEditError(resolveEventError(err));
    }
  }

  async function confirmToggleCancel() {
    if (!ev) return;
    const nextStatus = ev.status === "cancelled" ? "scheduled" : "cancelled";
    setDangerError(null);
    try {
      await updateEvent.mutateAsync({
        status: nextStatus,
        applyTo: ev.seriesId ? cancelScope : undefined,
      });
      setPendingCancelToggle(false);
    } catch (err) {
      setDangerError(resolveEventError(err));
      setPendingCancelToggle(false);
    }
  }

  async function confirmDeleteEvent() {
    if (!ev) return;
    setDangerError(null);
    try {
      await deleteEvent.mutateAsync({
        eventId,
        applyTo: ev.seriesId ? deleteScope : undefined,
      });
      navigate("/event", { replace: true });
    } catch (err) {
      setDangerError(resolveEventError(err));
      setPendingDeleteEvent(false);
    }
  }

  async function handleSaveNote(e: FormEvent) {
    e.preventDefault();
    setNoteError(null);
    setNoteSaved(false);
    const trimmed = noteDraft.trim();
    if (!trimmed && !ev?.note) return;
    try {
      await updateEvent.mutateAsync(
        trimmed ? { note: trimmed } : { clearNote: true },
      );
      setEditingNote(false);
      setNoteSaved(true);
    } catch (err) {
      setNoteError(resolveEventError(err));
    }
  }

  async function confirmClearNote() {
    setNoteError(null);
    setNoteSaved(false);
    try {
      await updateEvent.mutateAsync({ clearNote: true });
      setNoteDraft("");
      setEditingNote(false);
      setPendingDeleteNote(false);
      setNoteSaved(true);
    } catch (err) {
      setNoteError(resolveEventError(err));
      setPendingDeleteNote(false);
    }
  }

  async function handleUploadAttachment(
    res: UploadEventMediaResponse,
    filename: string,
  ) {
    if (!ev) return;
    setAttachmentsError(null);
    const current = ev.attachments ?? [];
    try {
      await updateEvent.mutateAsync({
        attachments: [
          ...current,
          {
            type: res.type,
            title: res.title || filename,
            s3Key: res.s3Key,
            viewUrl: res.viewUrl,
            downloadUrl: res.downloadUrl,
            mimeType: res.mimeType,
            sizeBytes: res.sizeBytes,
          },
        ],
      });
    } catch (err) {
      setAttachmentsError(resolveEventError(err));
    }
  }

  async function confirmRemoveAttachment() {
    if (!ev || pendingRemoveAttachmentIndex === null) return;
    setAttachmentsError(null);
    const current = ev.attachments ?? [];
    const next = current.filter((_, i) => i !== pendingRemoveAttachmentIndex);
    try {
      await updateEvent.mutateAsync({ attachments: next });
      setPendingRemoveAttachmentIndex(null);
    } catch (err) {
      setAttachmentsError(resolveEventError(err));
      setPendingRemoveAttachmentIndex(null);
    }
  }

  const hasMoreMenuItems = !isCancelled || Boolean(ev.seriesId && canManage);

  return (
    <div className="mx-auto flex w-full min-w-0 max-w-5xl flex-col gap-5 px-4 pt-6 pb-28 sm:gap-6 sm:px-6 sm:pt-8 sm:pb-24">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("event.breadcrumbHome"), to: "/" },
          { label: t("event.title"), to: "/event" },
          { label: ev.title ?? t("event.detailFallbackTitle") },
        ]}
        title={ev.title ?? ""}
        subtitle={formatEventRange(ev.startAt, ev.endAt, parokiTimezone)}
        meta={
          <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1.5 text-xs text-muted">
            {ev.orgId ? (
              <Link
                to={`/org/${ev.orgId}`}
                className="font-semibold text-primary hover:underline"
              >
                {ev.orgName}
              </Link>
            ) : (
              <span className="font-medium text-fg">
                {activeParoki?.nama ?? t("event.parishBadge")}
              </span>
            )}
            {activeTab !== "info" && (ev.location || ev.place?.name) && (
              <span className="inline-flex items-center gap-1 text-fg">
                <MapPin aria-hidden className="size-3.5 text-muted" />
                {ev.location || ev.place?.name}
              </span>
            )}
            <Badge tone={lcMeta.tone}>{lcMeta.label}</Badge>
            {recurrenceBadge && <Badge tone="neutral">{recurrenceBadge}</Badge>}
          </div>
        }
        action={
          !editing && (canManage || canScanCheckin || hasMoreMenuItems) ? (
            <div className="flex flex-wrap items-center gap-2">
              {(canScanCheckin || canManage) && (
                <Link
                  to={`/event/${ev.id}/checkin`}
                  className={buttonClass("outline")}
                >
                  <QrCode aria-hidden className="size-4" />
                  {t("event.checkinDashboardAction")}
                </Link>
              )}
              {canManage && (
                <Button
                  type="button"
                  variant="primary"
                  onClick={() => {
                    setEditSaved(false);
                    setEditError(null);
                    setEditing(true);
                  }}
                  className="flex-1 sm:flex-initial"
                >
                  <Pencil aria-hidden className="size-4" />
                  {t("event.editAction")}
                </Button>
              )}
              {hasMoreMenuItems && (
                <div ref={moreMenuRef} className="relative shrink-0">
                  <Button
                    ref={moreMenuBtnRef}
                    type="button"
                    variant="outline"
                    aria-haspopup="menu"
                    aria-expanded={moreMenuOpen}
                    aria-label={t("event.moreActions")}
                    title={t("event.moreActions")}
                    onClick={() => setMoreMenuOpen((prev) => !prev)}
                    className="min-h-11 min-w-11 px-0 sm:px-3"
                  >
                    <MoreHorizontal aria-hidden className="size-4" />
                  </Button>
                  {moreMenuOpen && (
                    <div
                      role="menu"
                      className="absolute right-0 z-30 mt-1.5 w-56 rounded-xl border border-line bg-surface py-1 shadow-lg"
                    >
                      {!isCancelled && (
                        <a
                          href={`/api/events/${ev.id}/ics`}
                          download={`event-${ev.id}.ics`}
                          role="menuitem"
                          onClick={() => setMoreMenuOpen(false)}
                          className="flex min-h-11 items-center gap-2.5 px-3.5 py-2 text-sm text-fg no-underline hover:bg-surface-2"
                        >
                          <CalendarPlus
                            aria-hidden
                            className="size-4 text-muted"
                          />
                          <span>{t("event.saveToCalendar")}</span>
                        </a>
                      )}
                      {ev.seriesId && canManage && (
                        <Link
                          to={`/event/${ev.id}/extend`}
                          role="menuitem"
                          onClick={() => setMoreMenuOpen(false)}
                          className="flex min-h-11 items-center gap-2.5 px-3.5 py-2 text-sm text-fg no-underline hover:bg-surface-2"
                        >
                          <Repeat aria-hidden className="size-4 text-muted" />
                          <span>{t("event.extendSeries")}</span>
                        </Link>
                      )}
                    </div>
                  )}
                </div>
              )}
            </div>
          ) : undefined
        }
      />

      {activeFeedback && (
        <Card
          role={activeFeedback.tone === "error" ? "alert" : "status"}
          className={`px-4 py-3 text-sm ${
            activeFeedback.tone === "error"
              ? "border-danger/30 bg-danger-bg text-danger-fg"
              : "border-primary/30 bg-primary/10 text-fg"
          }`}
        >
          {activeFeedback.message}
        </Card>
      )}

      {isCancelled && (
        <div
          role="status"
          className="flex flex-col gap-3 rounded-xl border border-warning-fg/30 bg-warning-bg px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between"
        >
          <div className="space-y-0.5">
            <p className="text-sm font-semibold text-warning-fg">
              {t("event.cancelledBannerTitle")}
            </p>
            <p className="text-sm text-fg">
              {t("event.cancelledBannerDescription")}
            </p>
          </div>
          {canManage && (
            <Button
              type="button"
              variant="outline"
              disabled={updateEvent.isPending}
              onClick={() => setPendingCancelToggle(true)}
              className="w-full shrink-0 sm:w-auto"
            >
              {t("event.rescheduleEvent")}
            </Button>
          )}
        </div>
      )}

      {editSaved && !editing && (
        <p
          role="status"
          aria-live="polite"
          className="rounded-lg border border-success-fg/30 bg-success-bg px-3.5 py-2 text-sm font-medium text-success-fg"
        >
          {t("event.editSavedFeedback")}
        </p>
      )}

      {editing && (
        <Card className="p-4 sm:p-6">
          <form onSubmit={handleSaveEdit} className="space-y-6">
            {editError && (
              <div
                ref={editErrorRef}
                tabIndex={-1}
                role="alert"
                className="rounded-lg border border-danger-fg/30 bg-danger-bg px-3.5 py-2.5 text-sm text-danger-fg"
              >
                {editError}
              </div>
            )}

            <fieldset className="space-y-4">
              <legend className="text-sm font-semibold text-fg">
                {t("event.editSectionBasic")}
              </legend>
              <div className="grid gap-4 sm:grid-cols-2">
                <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                  {t("event.titleLabel")}
                  <input
                    type="text"
                    value={title}
                    onChange={(e) => setTitle(e.target.value)}
                    className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                    required
                  />
                </label>
                <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                  {t("event.typeLabel")}
                  <select
                    value={jenis}
                    disabled={lockJenisToMisa}
                    onChange={(e) => setJenis(e.target.value)}
                    className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg disabled:opacity-60 sm:text-sm"
                  >
                    <option value="">{t("event.noTypeOption")}</option>
                    {eventTypeOptions.map((opt) => (
                      <option key={opt.code} value={opt.code}>
                        {opt.label}
                      </option>
                    ))}
                  </select>
                </label>
              </div>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("event.eventScopeLabel")}
                <select
                  value={
                    !ev.orgId && eventScope === "organisasi"
                      ? "paroki"
                      : eventScope
                  }
                  onChange={(e) => {
                    const next = e.target.value as EventScope;
                    if (
                      eventScope === "organisasi" &&
                      next !== "organisasi" &&
                      placeId &&
                      (selectedPlaceVisibility === "private" ||
                        (selectedPlaceVisibility === null &&
                          placeId === ev.placeId))
                    ) {
                      setPlaceId(null);
                      setSelectedPlace(null);
                      setSelectedPlaceVisibility(null);
                      setClearPlaceId(true);
                      setPrivatePlaceNotice(true);
                    }
                    setEventScope(next);
                  }}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
                >
                  <option value="organisasi" disabled={!ev.orgId}>
                    {t("event.eventScopeOrganisasi")}
                  </option>
                  <option value="paroki">{t("event.eventScopeParoki")}</option>
                  <option value="terbuka">
                    {t("event.eventScopeTerbuka")}
                  </option>
                </select>
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("event.setlistLabel")}
                <select
                  value={setlistId}
                  onChange={(e) => setSetlistId(e.target.value)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
                >
                  <option value="">{t("event.noSetlistOption")}</option>
                  {setlistOptions.map((sl) => (
                    <option key={sl.id} value={sl.id}>
                      {sl.title} ({sl.itemCount ?? 0} {t("event.songUnit")})
                    </option>
                  ))}
                </select>
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("event.descriptionLabel")}
                <textarea
                  rows={3}
                  value={description}
                  onChange={(e) => setDescription(e.target.value)}
                  className="w-full rounded-lg border border-line bg-canvas px-3.5 py-2.5 text-base text-fg sm:text-sm"
                />
              </label>
            </fieldset>

            <div className="border-t border-line pt-5">
              <fieldset className="space-y-4">
                <legend className="text-sm font-semibold text-fg">
                  {t("event.editSectionSchedule")}
                </legend>
                <div className="grid gap-4 sm:grid-cols-2">
                  <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                    {t("event.startTimeWithTz", { tz: tzShort })}
                    <input
                      type="datetime-local"
                      value={startAt}
                      onChange={(e) => setStartAt(e.target.value)}
                      className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                      required
                    />
                  </label>
                  <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                    {t("event.endTimeWithTz", { tz: tzShort })}
                    <input
                      type="datetime-local"
                      value={endAt}
                      onChange={(e) => setEndAt(e.target.value)}
                      className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                      required
                    />
                  </label>
                </div>

                <div className="space-y-2">
                  <PlacePicker
                    value={placeId}
                    selectedPlace={selectedPlace}
                    orgId={ev.orgId ?? null}
                    visibility={
                      (!ev.orgId && eventScope === "organisasi"
                        ? "paroki"
                        : eventScope) === "organisasi"
                        ? "private"
                        : "public"
                    }
                    onSelect={(place) => {
                      setPrivatePlaceNotice(false);
                      if (place) {
                        setPlaceId(place.id);
                        setSelectedPlace(place);
                        setSelectedPlaceVisibility(place.visibility);
                        setClearPlaceId(false);
                        if (!location.trim()) {
                          setLocation(place.name);
                        }
                      } else {
                        setPlaceId(null);
                        setSelectedPlace(null);
                        setSelectedPlaceVisibility(null);
                        setClearPlaceId(Boolean(ev.placeId));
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
                  {t("event.locationLabel")}
                  <input
                    type="text"
                    value={location}
                    onChange={(e) => setLocation(e.target.value)}
                    className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                  />
                </label>

                <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                  {t("event.locationUrlLabel")}
                  <div className="relative flex items-center">
                    <input
                      type="url"
                      value={locationUrl}
                      onChange={(e) => {
                        const val = e.target.value;
                        setLocationUrl(val);
                        setClearLocationUrl(
                          !val.trim() && Boolean(ev.locationUrl),
                        );
                      }}
                      placeholder="https://maps.google.com/..."
                      className="h-11 w-full rounded-lg border border-line bg-canvas pl-3.5 pr-11 text-base text-fg sm:text-sm"
                    />
                    {locationUrl && (
                      <button
                        type="button"
                        aria-label={t("event.clearLocationUrl")}
                        onClick={() => {
                          setLocationUrl("");
                          setClearLocationUrl(Boolean(ev.locationUrl));
                        }}
                        className="absolute right-1 flex size-9 items-center justify-center rounded-md text-muted hover:bg-surface-2 hover:text-fg"
                      >
                        <X aria-hidden className="size-4" />
                      </button>
                    )}
                  </div>
                </label>
              </fieldset>
            </div>

            <div className="border-t border-line pt-5">
              <fieldset className="space-y-4">
                <legend className="text-sm font-semibold text-fg">
                  {t("event.editSectionMediaRsvp")}
                </legend>
                <div className="space-y-3 rounded-lg border border-line p-3">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="text-sm font-medium text-fg">
                      {t("event.coverLabel")}
                    </span>
                    <EventMediaUploadButton
                      accept={EVENT_COVER_ACCEPT}
                      label={t("event.coverUploadAction")}
                      onUploaded={(res) => {
                        setCoverUrl(res.viewUrl ?? "");
                        setCoverS3Key(res.s3Key ?? "");
                        setClearCover(false);
                        setEditError(null);
                      }}
                      onError={(msg) => setEditError(msg)}
                    />
                  </div>
                  {coverUrl && (
                    <div className="aspect-[16/9] max-h-40 overflow-hidden rounded-lg bg-surface-2">
                      <img
                        src={coverUrl}
                        alt={title || ev.title || t("event.coverAlt")}
                        decoding="async"
                        className="h-full w-full object-cover"
                      />
                    </div>
                  )}
                  <div className="relative flex items-center">
                    <input
                      type="url"
                      aria-label={t("event.coverUrlLabel")}
                      value={coverUrl}
                      onChange={(e) => {
                        const val = e.target.value;
                        setCoverUrl(val);
                        setCoverS3Key("");
                        setClearCover(!val.trim() && Boolean(ev.coverUrl));
                      }}
                      placeholder="https://..."
                      className="h-11 w-full rounded-lg border border-line bg-canvas pl-3.5 pr-11 text-base text-fg sm:text-sm"
                    />
                    {coverUrl && (
                      <button
                        type="button"
                        aria-label={t("event.clearCover")}
                        onClick={() => {
                          setCoverUrl("");
                          setCoverS3Key("");
                          setClearCover(Boolean(ev.coverUrl));
                        }}
                        className="absolute right-1 flex size-9 items-center justify-center rounded-md text-muted hover:bg-surface-2 hover:text-fg"
                      >
                        <X aria-hidden className="size-4" />
                      </button>
                    )}
                  </div>
                </div>

                <label className="flex min-h-11 cursor-pointer items-center gap-2 text-sm text-fg">
                  <input
                    type="checkbox"
                    checked={rsvpEnabled}
                    onChange={(e) => setRsvpEnabled(e.target.checked)}
                    className="size-4 rounded border-line"
                  />
                  {t("event.enableRsvpLabel")}
                </label>

                <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                  {t("event.rsvpDeadlineWithTz", { tz: tzShort })}
                  <div className="flex items-center gap-2">
                    <input
                      type="datetime-local"
                      value={rsvpDeadline}
                      disabled={!rsvpEnabled}
                      onChange={(e) => {
                        const val = e.target.value;
                        setRsvpDeadline(val);
                        setClearRsvpDeadline(!val && Boolean(ev.rsvpDeadline));
                      }}
                      className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg disabled:opacity-50 sm:text-sm"
                    />
                    {rsvpEnabled && rsvpDeadline && (
                      <Button
                        type="button"
                        variant="outline"
                        aria-label={t("event.clearRsvpDeadline")}
                        onClick={() => {
                          setRsvpDeadline("");
                          setClearRsvpDeadline(Boolean(ev.rsvpDeadline));
                        }}
                        className="shrink-0 px-3"
                      >
                        <X aria-hidden className="size-4" />
                      </Button>
                    )}
                  </div>
                </label>

                <label className="flex min-h-11 cursor-pointer items-center gap-2 text-sm text-fg">
                  <input
                    type="checkbox"
                    checked={checkinEnabled}
                    onChange={(e) => setCheckinEnabled(e.target.checked)}
                    className="size-4 rounded border-line"
                  />
                  {t("event.checkinEnabledLabel")}
                </label>

                {checkinEnabled &&
                  (!ev?.orgId && eventScope === "organisasi"
                    ? "paroki"
                    : eventScope) === "terbuka" && (
                    <label className="flex min-h-11 cursor-pointer items-center gap-2 text-sm text-fg">
                      <input
                        type="checkbox"
                        checked={requireApproval}
                        onChange={(e) => setRequireApproval(e.target.checked)}
                        className="size-4 rounded border-line"
                      />
                      {t("event.requireApprovalLabel")}
                    </label>
                  )}

                <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                  {t("event.maxCapacityLabel")}
                  <div className="flex items-center gap-2">
                    <input
                      type="number"
                      min={1}
                      value={maxCapacity}
                      onChange={(e) => {
                        const val = e.target.value;
                        setMaxCapacity(val);
                        setClearMaxCapacity(!val && Boolean(ev.maxCapacity));
                      }}
                      placeholder={t("event.maxCapacityPlaceholder")}
                      className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
                    />
                    {maxCapacity && (
                      <Button
                        type="button"
                        variant="outline"
                        aria-label={t("event.clearMaxCapacity")}
                        onClick={() => {
                          setMaxCapacity("");
                          setClearMaxCapacity(Boolean(ev.maxCapacity));
                        }}
                        className="shrink-0 px-3"
                      >
                        <X aria-hidden className="size-4" />
                      </Button>
                    )}
                  </div>
                </label>
              </fieldset>
            </div>

            {Boolean(ev.seriesId) && (
              <RecurrenceScopeField
                name="editScope"
                value={editScope}
                onChange={setEditScope}
                inline
              />
            )}

            <div className="sticky bottom-0 z-20 -mx-4 flex flex-wrap items-center justify-end gap-2 border-t border-line bg-surface py-3 pl-16 pr-4 pb-[max(0.75rem,env(safe-area-inset-bottom))] sm:static sm:mx-0 sm:border-0 sm:bg-transparent sm:p-0">
              {isEditDirty && (
                <span className="w-full text-right text-xs font-medium text-muted sm:mr-auto sm:w-auto sm:text-left">
                  {t("event.unsavedChangesBadge")}
                </span>
              )}
              <Button
                type="button"
                variant="outline"
                onClick={() => {
                  if (isEditDirty) {
                    setPendingDiscardEdit(true);
                    return;
                  }
                  resetEditFields();
                  setEditError(null);
                  setEditing(false);
                }}
                className="flex-1 sm:flex-initial"
              >
                {t("event.cancelAction")}
              </Button>
              <Button
                type="submit"
                disabled={updateEvent.isPending}
                className="flex-1 sm:flex-initial"
              >
                {updateEvent.isPending
                  ? t("event.savingAction")
                  : t("event.saveChangesAction")}
              </Button>
            </div>
          </form>
        </Card>
      )}

      {!editing && tabs.length > 1 && (
        <div className="relative">
          <div
            role="tablist"
            aria-label={t("event.detailTabsLabel")}
            className="flex gap-0.5 overflow-x-auto overflow-y-hidden border-b border-line pr-6 [scrollbar-width:none] sm:gap-1 sm:pr-0 [&::-webkit-scrollbar]:hidden"
          >
            {tabs.map((tab, index) => {
              const Icon = tab.icon;
              const selected = activeTab === tab.id;
              return (
                <button
                  key={tab.id}
                  ref={(el) => {
                    tabRefs.current[tab.id] = el;
                  }}
                  type="button"
                  role="tab"
                  id={`event-tab-${tab.id}`}
                  tabIndex={selected ? 0 : -1}
                  aria-selected={selected}
                  aria-controls={`event-tabpanel-${tab.id}`}
                  onClick={() => selectTab(tab.id)}
                  onKeyDown={(e) => handleTabKeyDown(e, index)}
                  className={`inline-flex min-h-11 shrink-0 items-center gap-1 border-b-2 px-2 py-2.5 text-xs font-semibold transition-colors focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-primary sm:gap-2 sm:px-4 sm:text-sm ${
                    selected
                      ? "border-primary text-primary"
                      : "border-transparent text-muted hover:border-line hover:text-fg"
                  }`}
                >
                  <Icon aria-hidden className="size-4" />
                  <span>{tab.label}</span>
                  {tab.count !== undefined && (
                    <span
                      className={`rounded-full px-1.5 py-0.5 text-xs font-semibold tabular-nums sm:px-2 ${
                        selected
                          ? "bg-primary/15 text-primary"
                          : "bg-surface-2 text-muted"
                      }`}
                    >
                      {tab.count}
                    </span>
                  )}
                </button>
              );
            })}
          </div>
          <div
            aria-hidden
            className="pointer-events-none absolute inset-y-0 right-0 w-8 bg-gradient-to-l from-canvas to-transparent sm:hidden"
          />
        </div>
      )}

      {!editing && activeExtraTab && (
        <div
          role="tabpanel"
          id={`event-tabpanel-${activeExtraTab.id}`}
          aria-labelledby={`event-tab-${activeExtraTab.id}`}
          className="flex flex-col gap-6"
        >
          {activeExtraTab.content}
        </div>
      )}

      {!editing && activeTab === "info" && (
        <div
          {...(tabs.length > 1
            ? { role: "tabpanel" as const, "aria-labelledby": "event-tab-info" }
            : {})}
          id="event-tabpanel-info"
          className="flex flex-col gap-6"
        >
          <Card className="overflow-hidden p-4 sm:p-6">
            {ev.coverUrl && (
              <div className="-mx-4 -mt-4 mb-4 aspect-[16/9] max-h-72 overflow-hidden bg-surface-2 sm:-mx-6 sm:-mt-6">
                <img
                  src={ev.coverUrl}
                  alt={ev.title ?? t("event.coverAlt")}
                  decoding="async"
                  className="h-full w-full object-cover"
                />
              </div>
            )}

            <dl className="grid gap-4 sm:grid-cols-2">
              <div>
                <dt className="text-xs font-medium text-muted">
                  {t("event.locationLabel")}
                </dt>
                <dd className="mt-1 space-y-1.5 text-sm text-fg">
                  <p>{ev.location || ev.place?.name || "—"}</p>
                  {ev.place && (
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge tone="success" className="gap-1">
                        <MapPin aria-hidden className="size-3" />
                        {ev.place.name}
                      </Badge>
                      {ev.place.deleted && (
                        <Badge tone="warning">
                          {t("event.placeDeletedBadge")}
                        </Badge>
                      )}
                      {(() => {
                        const hasPlaceCoords =
                          ev.place.latitude != null &&
                          ev.place.longitude != null;
                        const placeMapsHref = hasPlaceCoords
                          ? `https://www.google.com/maps/search/?api=1&query=${ev.place.latitude},${ev.place.longitude}`
                          : ev.place.mapUrl;
                        if (!placeMapsHref) return null;
                        return (
                          <a
                            href={placeMapsHref}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="inline-flex min-h-11 items-center gap-1 text-xs font-medium text-accent hover:underline sm:min-h-0"
                          >
                            <ExternalLink aria-hidden className="size-3.5" />
                            {t("event.placeOpenMaps")}
                          </a>
                        );
                      })()}
                    </div>
                  )}
                  {ev.locationUrl && (
                    <a
                      href={ev.locationUrl}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="inline-flex min-h-11 items-center gap-1 text-xs font-medium text-accent hover:underline sm:min-h-0"
                    >
                      <ExternalLink aria-hidden className="size-3.5" />
                      {t("event.locationUrlLabel")}
                    </a>
                  )}
                </dd>
              </div>
              <div>
                <dt className="text-xs font-medium text-muted">
                  {t("event.rsvpLabel")}
                </dt>
                <dd className="mt-1 text-sm text-fg">
                  {ev.rsvpEnabled
                    ? ev.rsvpDeadline
                      ? t("event.rsvpDeadlinePrefix", {
                          range: formatEventRange(
                            ev.rsvpDeadline,
                            undefined,
                            parokiTimezone,
                          ),
                        })
                      : t("event.rsvpDefaultWindow")
                    : t("event.rsvpDisabled")}
                </dd>
              </div>
              <div>
                <dt className="text-xs font-medium text-muted">
                  {t("event.categoryVisibilityLabel")}
                </dt>
                <dd className="mt-1.5 flex flex-wrap items-center gap-2">
                  {ev.jenis && (
                    <Badge tone="neutral">
                      {eventTypeLabel(ev.jenis, typeLookups)}
                    </Badge>
                  )}
                  <Badge tone={scMeta.tone}>{scMeta.label}</Badge>
                </dd>
              </div>
              {recurrenceSummary && (
                <div>
                  <dt className="text-xs font-medium text-muted">
                    {t("event.recurrencePatternLabel")}
                  </dt>
                  <dd className="mt-1 text-sm text-fg">{recurrenceSummary}</dd>
                </div>
              )}
              {ev.description && (
                <div className="sm:col-span-2">
                  <dt className="text-xs font-medium text-muted">
                    {t("event.descriptionLabel")}
                  </dt>
                  <dd className="mt-1 whitespace-pre-line text-sm text-fg">
                    {ev.description}
                  </dd>
                </div>
              )}
              {ev.shareToken && (
                <div className="sm:col-span-2">
                  <dt className="text-xs font-medium text-muted">
                    {t("event.shareLinkLabel")}
                  </dt>
                  <dd className="mt-1.5 flex flex-wrap items-center gap-2">
                    <code className="min-w-0 flex-1 truncate rounded-lg border border-line bg-surface-2 px-3 py-2 text-xs text-fg">
                      {typeof window !== "undefined"
                        ? `${window.location.origin}/e/${ev.shareToken}`
                        : `/e/${ev.shareToken}`}
                    </code>
                    <Button
                      type="button"
                      variant="outline"
                      onClick={async () => {
                        const url =
                          typeof window !== "undefined"
                            ? `${window.location.origin}/e/${ev.shareToken}`
                            : `/e/${ev.shareToken}`;
                        try {
                          await navigator.clipboard.writeText(url);
                          setShareCopied(true);
                          window.setTimeout(() => setShareCopied(false), 2000);
                        } catch {
                          // fallback ignored if clipboard blocked
                        }
                      }}
                      className="min-h-11 shrink-0"
                    >
                      {shareCopied ? (
                        <Check aria-hidden className="size-4 text-success-fg" />
                      ) : (
                        <Copy aria-hidden className="size-4" />
                      )}
                      {shareCopied
                        ? t("event.shareLinkCopied")
                        : t("event.shareLinkCopyAction")}
                    </Button>
                  </dd>
                </div>
              )}
            </dl>
          </Card>

          {showTicketCard && (
            <Card className="p-4 sm:p-6">
              <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                <div className="space-y-1.5">
                  <div className="flex flex-wrap items-center gap-2">
                    <h2 className="text-base font-semibold text-fg">
                      {t("event.ticketCardTitle")}
                    </h2>
                    {ticketQuery.data && (
                      <Badge
                        tone={ticketQuery.data.checkedInAt ? "success" : "info"}
                      >
                        {ticketQuery.data.checkedInAt
                          ? t("event.ticketStatusCheckedIn")
                          : t("event.ticketStatusReady")}
                      </Badge>
                    )}
                  </div>
                  <p className="text-sm text-muted">
                    {t("event.ticketCardSubtitle")}
                  </p>
                  {ticketQuery.data?.checkedInAt && (
                    <p className="text-xs font-medium text-success-fg">
                      {t("event.ticketCheckedInAt", {
                        time: formatEventRange(
                          ticketQuery.data.checkedInAt,
                          undefined,
                          parokiTimezone,
                        ),
                      })}
                    </p>
                  )}
                </div>
                {ticketQuery.isLoading ? (
                  <p className="text-sm text-muted">{t("event.loading")}</p>
                ) : ticketQuery.isError ? (
                  <p className="text-sm text-danger-fg">
                    {resolveEventError(ticketQuery.error)}
                  </p>
                ) : (
                  ticketQuery.data?.qrPayload && (
                    <div className="shrink-0 self-center rounded-xl border border-line bg-white p-3">
                      <EventQrSvg
                        value={ticketQuery.data.qrPayload}
                        size={168}
                        label={t("event.ticketCardTitle")}
                      />
                    </div>
                  )
                )}
              </div>
            </Card>
          )}

          {canManage && dangerError && (
            <div
              ref={dangerErrorRef}
              tabIndex={-1}
              role="alert"
              className="rounded-lg border border-danger-fg/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
            >
              {dangerError}
            </div>
          )}

          {canManage && (
            <div className="space-y-2.5 border-t border-line pt-4">
              <p className="text-xs font-medium uppercase tracking-wide text-muted">
                {t("event.dangerZoneTitle")}
              </p>
              <div className="flex flex-wrap gap-2">
                {!isCancelled && (
                  <Button
                    type="button"
                    variant="outline"
                    disabled={updateEvent.isPending}
                    onClick={() => setPendingCancelToggle(true)}
                    className="flex-1 sm:flex-initial"
                  >
                    {t("event.cancelEvent")}
                  </Button>
                )}
                <Button
                  type="button"
                  variant="danger-outline"
                  disabled={deleteEvent.isPending}
                  onClick={() => setPendingDeleteEvent(true)}
                  className="flex-1 sm:flex-initial"
                >
                  <Trash2 aria-hidden className="size-4" />
                  {t("event.deleteEvent")}
                </Button>
              </div>
            </div>
          )}
        </div>
      )}

      {!editing && activeTab === "dokumen" && (
        <div
          role="tabpanel"
          id="event-tabpanel-dokumen"
          aria-labelledby="event-tab-dokumen"
          className="flex flex-col gap-6"
        >
          {!hasNote &&
            !editingNote &&
            !noteSaved &&
            !noteError &&
            attachmentsCount === 0 &&
            !attachmentsError && (
              <InductiveEmptyState
                icon={FileText}
                title={t("event.documentsEmptyTitle")}
                description={
                  canManage
                    ? t("event.documentsManagerEmptyDescription")
                    : t("event.documentsEmptyDescription")
                }
                action={
                  canManage ? (
                    <div className="flex flex-wrap justify-center gap-2">
                      <Button
                        type="button"
                        variant="outline"
                        onClick={() => {
                          setNoteDraft("");
                          setNoteError(null);
                          setNoteSaved(false);
                          setEditingNote(true);
                        }}
                        className="w-full sm:w-auto"
                      >
                        <Pencil aria-hidden className="size-4" />
                        {t("event.addNoteAction")}
                      </Button>
                      <EventMediaUploadButton
                        accept={EVENT_ATTACHMENT_ACCEPT}
                        label={t("event.uploadAttachmentAction")}
                        disabled={updateEvent.isPending}
                        onUploaded={handleUploadAttachment}
                        onError={(msg) => setAttachmentsError(msg)}
                      />
                    </div>
                  ) : undefined
                }
              />
            )}

          {canManage &&
            Boolean(ev.note || editingNote || noteSaved || noteError) !==
              Boolean(attachmentsCount > 0 || attachmentsError) && (
              <div className="flex flex-wrap items-center gap-2">
                {!ev.note && !editingNote && !noteSaved && !noteError && (
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => {
                      setNoteDraft("");
                      setNoteError(null);
                      setNoteSaved(false);
                      setEditingNote(true);
                    }}
                    className="w-full sm:w-auto"
                  >
                    <Pencil aria-hidden className="size-4" />
                    {t("event.addNoteAction")}
                  </Button>
                )}
                {attachmentsCount === 0 && !attachmentsError && (
                  <EventMediaUploadButton
                    accept={EVENT_ATTACHMENT_ACCEPT}
                    label={t("event.uploadAttachmentAction")}
                    disabled={updateEvent.isPending}
                    onUploaded={handleUploadAttachment}
                    onError={(msg) => setAttachmentsError(msg)}
                  />
                )}
              </div>
            )}

          {(Boolean(ev.note) ||
            editingNote ||
            noteSaved ||
            Boolean(noteError)) && (
            <Card className="space-y-4 p-4 sm:p-6">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <h2 className="text-lg font-semibold text-fg">
                  {t("event.noteCardTitle")}
                </h2>
                {canManage && !editingNote && (
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => {
                      setNoteDraft(ev.note ?? "");
                      setNoteError(null);
                      setNoteSaved(false);
                      setEditingNote(true);
                    }}
                    className="w-full sm:w-auto"
                  >
                    <Pencil aria-hidden className="size-4" />
                    {t("event.editNoteAction")}
                  </Button>
                )}
              </div>

              {noteSaved && !editingNote && (
                <p
                  role="status"
                  aria-live="polite"
                  className="rounded-lg border border-success-fg/30 bg-success-bg px-3.5 py-2 text-sm font-medium text-success-fg"
                >
                  {t("event.noteSavedFeedback")}
                </p>
              )}

              {noteError && (
                <div
                  role="alert"
                  className="rounded-lg border border-danger-fg/30 bg-danger-bg px-3.5 py-2.5 text-sm text-danger-fg"
                >
                  {noteError}
                </div>
              )}

              {!editingNote ? (
                ev.note ? (
                  <p className="whitespace-pre-line text-sm text-fg">
                    {ev.note}
                  </p>
                ) : (
                  <p className="text-sm text-muted">{t("event.noteEmpty")}</p>
                )
              ) : (
                <form onSubmit={handleSaveNote} className="space-y-3">
                  <textarea
                    rows={5}
                    aria-label={t("event.noteCardTitle")}
                    value={noteDraft}
                    onChange={(e) => setNoteDraft(e.target.value)}
                    placeholder={t("event.notePlaceholder")}
                    className="w-full rounded-lg border border-line bg-canvas px-3.5 py-2.5 text-base text-fg placeholder:text-muted sm:text-sm"
                  />
                  <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-between">
                    {ev.note ? (
                      <Button
                        type="button"
                        variant="outline"
                        disabled={updateEvent.isPending}
                        onClick={() => setPendingDeleteNote(true)}
                        className="w-full sm:w-auto"
                      >
                        {t("event.deleteNoteAction")}
                      </Button>
                    ) : (
                      <span />
                    )}
                    <div className="flex flex-col-reverse gap-2 sm:flex-row">
                      <Button
                        type="button"
                        variant="outline"
                        onClick={() => {
                          setNoteError(null);
                          setEditingNote(false);
                        }}
                        className="w-full sm:w-auto"
                      >
                        {t("event.cancelAction")}
                      </Button>
                      <Button
                        type="submit"
                        disabled={
                          updateEvent.isPending ||
                          (!noteDraft.trim() && !ev.note)
                        }
                        className="w-full sm:w-auto"
                      >
                        {updateEvent.isPending
                          ? t("event.savingAction")
                          : t("event.saveNoteAction")}
                      </Button>
                    </div>
                  </div>
                </form>
              )}
            </Card>
          )}

          {((ev.attachments?.length ?? 0) > 0 || Boolean(attachmentsError)) && (
            <Card className="space-y-4 p-4 sm:p-6">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <h2 className="text-lg font-semibold text-fg">
                  {t("event.attachmentsCardTitle")}
                </h2>
                {canManage && (ev.attachments?.length ?? 0) >= 10 && (
                  <span className="text-xs text-muted">
                    {t("event.attachmentsLimitReached")}
                  </span>
                )}
                {canManage && (ev.attachments?.length ?? 0) < 10 && (
                  <EventMediaUploadButton
                    accept={EVENT_ATTACHMENT_ACCEPT}
                    label={t("event.uploadAttachmentAction")}
                    disabled={updateEvent.isPending}
                    onUploaded={handleUploadAttachment}
                    onError={(msg) => setAttachmentsError(msg)}
                  />
                )}
              </div>

              {attachmentsError && (
                <div
                  role="alert"
                  className="rounded-lg border border-danger-fg/30 bg-danger-bg px-3.5 py-2.5 text-sm text-danger-fg"
                >
                  {attachmentsError}
                </div>
              )}

              {(ev.attachments?.length ?? 0) === 0 ? (
                <p className="text-sm text-muted">
                  {t("event.attachmentsEmpty")}
                </p>
              ) : (
                <ul className="divide-y divide-line rounded-lg border border-line">
                  {(ev.attachments ?? []).map((att, idx) => (
                    <li
                      key={`${att.s3Key || att.viewUrl}-${idx}`}
                      className="flex flex-col gap-2 px-3 py-2.5 sm:flex-row sm:items-center sm:justify-between"
                    >
                      <div className="flex min-w-0 items-center gap-2.5">
                        <FileText
                          aria-hidden
                          className="size-4 shrink-0 text-muted"
                        />
                        <div className="min-w-0">
                          <p className="truncate text-sm font-medium text-fg">
                            {att.title}
                          </p>
                          <p className="text-xs text-muted">
                            {att.type === "image"
                              ? t("event.attachmentTypeImage")
                              : att.type === "pdf"
                                ? t("event.attachmentTypePdf")
                                : t("event.attachmentTypeDocument")}
                            {att.sizeBytes
                              ? ` · ${Math.max(1, Math.round(att.sizeBytes / 1024))} KB`
                              : ""}
                          </p>
                        </div>
                      </div>
                      <div className="flex flex-wrap items-center gap-2">
                        {(att.type === "pdf" || att.type === "image") &&
                        att.viewUrl ? (
                          <Button
                            type="button"
                            variant="outline"
                            onClick={() => {
                              previewTriggerRef.current =
                                document.activeElement instanceof HTMLElement
                                  ? document.activeElement
                                  : null;
                              setPreviewAttachmentIndex(idx);
                            }}
                          >
                            <FileText aria-hidden className="size-3.5" />
                            {t("event.viewAttachmentAction")}
                          </Button>
                        ) : att.viewUrl ? (
                          <a
                            href={att.viewUrl}
                            target="_blank"
                            rel="noopener noreferrer"
                            className={buttonClass("outline")}
                          >
                            <ExternalLink aria-hidden className="size-3.5" />
                            {t("event.viewAttachmentAction")}
                          </a>
                        ) : null}
                        {(att.downloadUrl || att.viewUrl) && (
                          <a
                            href={att.downloadUrl || att.viewUrl}
                            download={att.title}
                            className={buttonClass("outline")}
                          >
                            <Download aria-hidden className="size-3.5" />
                            {t("event.downloadAttachmentAction")}
                          </a>
                        )}
                        {canManage && (
                          <Button
                            type="button"
                            variant="outline"
                            disabled={updateEvent.isPending}
                            onClick={() => setPendingRemoveAttachmentIndex(idx)}
                            aria-label={t("event.removeAttachmentLabel", {
                              title: att.title ?? "",
                            })}
                          >
                            <Trash2 aria-hidden className="size-4" />
                          </Button>
                        )}
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </Card>
          )}
        </div>
      )}

      {extension.dialogs}

      <ConfirmDialog
        open={pendingCancelToggle}
        title={
          isCancelled ? t("event.rescheduleEvent") : t("event.cancelEvent")
        }
        description={
          isCancelled
            ? t("event.confirmRescheduleDescription")
            : t("event.confirmCancelDescription")
        }
        confirmLabel={
          isCancelled ? t("event.rescheduleEvent") : t("event.cancelEvent")
        }
        confirmVariant={isCancelled ? "primary" : "danger"}
        pending={updateEvent.isPending}
        onConfirm={confirmToggleCancel}
        onCancel={() => setPendingCancelToggle(false)}
      >
        {Boolean(ev.seriesId) && (
          <RecurrenceScopeField
            name="cancelScope"
            value={cancelScope}
            onChange={setCancelScope}
          />
        )}
      </ConfirmDialog>

      <ConfirmDialog
        open={pendingDeleteEvent}
        title={t("event.deleteEvent")}
        description={t("event.confirmDeleteDescription")}
        confirmLabel={t("event.deleteEvent")}
        confirmVariant="danger"
        pending={deleteEvent.isPending}
        onConfirm={confirmDeleteEvent}
        onCancel={() => setPendingDeleteEvent(false)}
      >
        {Boolean(ev.seriesId) && (
          <RecurrenceScopeField
            name="deleteScope"
            value={deleteScope}
            onChange={setDeleteScope}
          />
        )}
      </ConfirmDialog>

      <ConfirmDialog
        open={pendingDeleteNote}
        title={t("event.confirmDeleteNoteTitle")}
        description={t("event.confirmDeleteNoteDescription")}
        confirmLabel={t("event.deleteNoteAction")}
        confirmVariant="danger"
        pending={updateEvent.isPending}
        onConfirm={confirmClearNote}
        onCancel={() => setPendingDeleteNote(false)}
      />

      <ConfirmDialog
        open={pendingRemoveAttachmentIndex !== null}
        title={t("event.confirmRemoveAttachmentTitle")}
        description={t("event.confirmRemoveAttachmentDescription", {
          title:
            pendingRemoveAttachmentIndex !== null
              ? (ev.attachments?.[pendingRemoveAttachmentIndex]?.title ?? "")
              : "",
        })}
        confirmLabel={t("event.confirmRemoveAttachmentTitle")}
        confirmVariant="danger"
        pending={updateEvent.isPending}
        onConfirm={confirmRemoveAttachment}
        onCancel={() => setPendingRemoveAttachmentIndex(null)}
      />

      <ConfirmDialog
        open={pendingDiscardEdit || blocker.state === "blocked"}
        title={t("event.unsavedChangesTitle")}
        description={t("event.unsavedChangesDescription")}
        confirmLabel={t("event.discardChangesAction")}
        cancelLabel={t("event.keepEditingAction")}
        confirmVariant="danger"
        onConfirm={() => {
          const wasBlocked = blocker.state === "blocked";
          setPendingDiscardEdit(false);
          resetEditFields();
          setEditError(null);
          setEditing(false);
          if (wasBlocked) blocker.proceed();
        }}
        onCancel={() => {
          setPendingDiscardEdit(false);
          if (blocker.state === "blocked") blocker.reset();
        }}
      />

      {previewAttachmentIndex !== null &&
        ev.attachments?.[previewAttachmentIndex]?.viewUrl && (
          <div
            role="dialog"
            aria-modal="true"
            aria-label={
              ev.attachments[previewAttachmentIndex]?.title ||
              t("event.viewAttachmentAction")
            }
            onClick={(e) => {
              if (e.target === e.currentTarget) {
                setPreviewAttachmentIndex(null);
                previewTriggerRef.current?.focus();
              }
            }}
            onKeyDown={(e) => {
              if (e.key === "Escape") {
                setPreviewAttachmentIndex(null);
                previewTriggerRef.current?.focus();
              }
            }}
            className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-2 sm:p-6"
          >
            <div
              ref={previewDialogRef}
              className="flex max-h-[92vh] w-full max-w-4xl flex-col overflow-hidden rounded-xl border border-line bg-canvas shadow-xl"
            >
              <div className="flex items-center justify-between gap-2 border-b border-line bg-surface px-4 py-2.5">
                <span className="truncate text-sm font-semibold text-fg">
                  {ev.attachments[previewAttachmentIndex]?.title}
                </span>
                <Button
                  ref={previewCloseBtnRef}
                  type="button"
                  variant="ghost"
                  size="sm"
                  className="min-h-11 min-w-11 px-0"
                  onClick={() => {
                    setPreviewAttachmentIndex(null);
                    previewTriggerRef.current?.focus();
                  }}
                  aria-label={t("mediaViewer.exitFullscreen")}
                >
                  <X aria-hidden className="size-4" />
                </Button>
              </div>
              <MediaViewer
                src={ev.attachments[previewAttachmentIndex].viewUrl ?? ""}
                downloadSrc={
                  ev.attachments[previewAttachmentIndex].downloadUrl ||
                  ev.attachments[previewAttachmentIndex].viewUrl
                }
                fileName={ev.attachments[previewAttachmentIndex].title}
                mimeType={ev.attachments[previewAttachmentIndex].mimeType}
                className="min-h-0 flex-1 rounded-none border-0"
              />
            </div>
          </div>
        )}
    </div>
  );
}
