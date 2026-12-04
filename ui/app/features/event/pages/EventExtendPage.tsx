import { ArrowLeft, CalendarDays, Repeat } from "lucide-react";
import { type FormEvent, useState } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { useMe } from "~/shared/api/session";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import {
  InductiveEmptyState,
  InductiveFormSection,
  InductivePageHeader,
} from "~/shared/ui/iui";
import { useExtendEventSeries } from "../api/actions";
import { resolveEventError } from "../api/errors";
import { useActiveParoki, useEvent } from "../api/queries";
import {
  DEFAULT_PAROKI_TIMEZONE,
  EXTEND_COUNT_PRESETS,
  formatEventRange,
  formatParokiTimezoneShort,
  formatRecurrenceBadge,
  formatRecurrenceSummary,
  fromLocalDatetimeInputValue,
  MAX_RECURRENCE_OCCURRENCES,
} from "../model";
import type { Route } from "./+types/EventExtendPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: "Perpanjang Seri Kegiatan · Domus" }];
}

export default function EventExtendPage() {
  const navigate = useNavigate();
  const { eventId = "" } = useParams();
  const { data: me, isLoading: meLoading } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const activeParokiQuery = useActiveParoki(hasParish);
  const parokiTimezone =
    activeParokiQuery.data?.timezone || DEFAULT_PAROKI_TIMEZONE;
  const tzShort = formatParokiTimezoneShort(parokiTimezone);

  const eventQuery = useEvent(eventId, hasParish);
  const ev = eventQuery.data;

  const extendSeries = useExtendEventSeries(eventId);

  const [endMode, setEndMode] = useState<"count" | "until">("count");
  const [count, setCount] = useState<number>(EXTEND_COUNT_PRESETS[0]);
  const [untilDate, setUntilDate] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    if (!ev) return;
    setFormError(null);

    if (endMode === "until" && !untilDate) {
      setFormError("Pilih tanggal batas akhir perpanjangan.");
      return;
    }

    const untilIso =
      endMode === "until"
        ? fromLocalDatetimeInputValue(`${untilDate}T23:59:59`, parokiTimezone)
        : undefined;

    if (endMode === "until" && !untilIso) {
      setFormError("Tanggal batas akhir tidak valid.");
      return;
    }

    try {
      await extendSeries.mutateAsync({
        count: endMode === "count" ? count : undefined,
        until: untilIso,
        expectedSeriesCount: ev.seriesCount,
      });
      navigate(`/event/${eventId}`, { replace: true });
    } catch (err) {
      setFormError(resolveEventError(err));
    }
  }

  if (!meLoading && !hasParish) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-6 sm:px-6 sm:py-8">
        <InductiveEmptyState
          icon={CalendarDays}
          title="Paroki Belum Dipilih"
          description="Pilih paroki aktif terlebih dahulu untuk mengelola kegiatan."
        />
      </div>
    );
  }

  if (eventQuery.isLoading) {
    return (
      <div
        role="status"
        aria-label="Memuat detail seri kegiatan"
        className="mx-auto flex w-full min-w-0 max-w-3xl flex-col gap-6 px-4 py-6 sm:px-6 sm:py-8"
      >
        <div className="space-y-3 rounded-xl border border-line bg-surface p-4 sm:p-6">
          <div className="h-4 w-40 animate-pulse rounded bg-surface-2 motion-reduce:animate-none" />
          <div className="h-7 w-2/3 animate-pulse rounded bg-surface-2 motion-reduce:animate-none" />
          <div className="h-4 w-56 animate-pulse rounded bg-surface-2 motion-reduce:animate-none" />
        </div>
      </div>
    );
  }

  if (eventQuery.isError || !ev) {
    return (
      <div className="mx-auto flex w-full min-w-0 max-w-3xl flex-col gap-6 px-4 py-6 sm:px-6 sm:py-8">
        <InductivePageHeader
          breadcrumbs={[
            { label: "Beranda", to: "/" },
            { label: "Kegiatan", to: "/event" },
            { label: "Perpanjang Seri" },
          ]}
          title="Perpanjang Seri Kegiatan"
          subtitle=""
        />
        <Card className="space-y-3 p-4 sm:p-6">
          <p role="alert" className="text-sm text-danger-fg">
            {resolveEventError(eventQuery.error)}
          </p>
          <div className="flex flex-wrap gap-2">
            <Button
              type="button"
              variant="outline"
              onClick={() => eventQuery.refetch()}
            >
              Coba Lagi
            </Button>
            <Link to="/event" className={buttonClass("outline")}>
              Kembali ke Daftar Kegiatan
            </Link>
          </div>
        </Card>
      </div>
    );
  }

  if (!ev.seriesId) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-6 sm:px-6 sm:py-8">
        <InductiveEmptyState
          icon={Repeat}
          title="Bukan Seri Berulang"
          description="Kegiatan ini bukan bagian dari seri berulang sehingga tidak dapat diperpanjang."
          action={
            <Link to={`/event/${eventId}`} className={buttonClass("outline")}>
              <ArrowLeft aria-hidden className="size-4" />
              Kembali ke Detail Kegiatan
            </Link>
          }
        />
      </div>
    );
  }

  if (!ev.canManage) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-6 sm:px-6 sm:py-8">
        <InductiveEmptyState
          icon={CalendarDays}
          title="Akses Terbatas"
          description="Anda tidak memiliki izin untuk memperpanjang seri kegiatan ini."
          action={
            <Link to={`/event/${eventId}`} className={buttonClass("outline")}>
              <ArrowLeft aria-hidden className="size-4" />
              Kembali ke Detail Kegiatan
            </Link>
          }
        />
      </div>
    );
  }

  const recurrenceBadge = formatRecurrenceBadge(ev);
  const recurrenceSummary = formatRecurrenceSummary(ev, parokiTimezone);

  return (
    <div className="mx-auto flex w-full min-w-0 max-w-3xl flex-col gap-6 px-4 py-6 sm:px-6 sm:py-8">
      <InductivePageHeader
        breadcrumbs={[
          { label: "Beranda", to: "/" },
          { label: "Kegiatan", to: "/event" },
          { label: ev.title ?? "Detail", to: `/event/${eventId}` },
          { label: "Perpanjang Seri" },
        ]}
        title="Perpanjang Seri Kegiatan"
        subtitle={ev.title ?? ""}
      />

      <Card className="space-y-2 p-4 sm:p-6">
        <div className="flex flex-wrap items-center gap-2">
          {recurrenceBadge && <Badge tone="neutral">{recurrenceBadge}</Badge>}
          {ev.seriesCount != null && (
            <span className="text-xs text-muted">
              Total aktif saat ini: {ev.seriesCount} pertemuan
            </span>
          )}
        </div>
        {recurrenceSummary && (
          <p className="text-sm font-medium text-fg">{recurrenceSummary}</p>
        )}
        {ev.startAt && (
          <p className="text-xs text-muted">
            Pertemuan ini:{" "}
            {formatEventRange(ev.startAt, ev.endAt, parokiTimezone)}
          </p>
        )}
      </Card>

      <form onSubmit={handleSubmit} className="space-y-6">
        {formError && (
          <div
            role="alert"
            className="rounded-lg border border-danger-fg/30 bg-danger-bg px-3.5 py-2.5 text-sm text-danger-fg"
          >
            {formError}
          </div>
        )}

        <InductiveFormSection
          title="Tambah Pertemuan Baru"
          description="Pilih jumlah pertemuan tambahan (maksimal 52 per perpanjangan) atau tanggal batas akhir."
        >
          <div className="flex flex-wrap gap-4">
            <label className="flex cursor-pointer items-center gap-2 text-sm text-fg">
              <input
                type="radio"
                name="extendEndMode"
                checked={endMode === "count"}
                onChange={() => setEndMode("count")}
              />
              Berdasarkan jumlah pertemuan
            </label>
            <label className="flex cursor-pointer items-center gap-2 text-sm text-fg">
              <input
                type="radio"
                name="extendEndMode"
                checked={endMode === "until"}
                onChange={() => setEndMode("until")}
              />
              Sampai tanggal tertentu
            </label>
          </div>

          {endMode === "count" ? (
            <div className="space-y-4 pt-2">
              <div className="flex flex-wrap gap-2">
                {EXTEND_COUNT_PRESETS.map((preset) => {
                  const active = count === preset;
                  return (
                    <Button
                      key={preset}
                      type="button"
                      variant={active ? "primary" : "outline"}
                      onClick={() => setCount(preset)}
                    >
                      +{preset} pertemuan
                    </Button>
                  );
                })}
              </div>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg sm:max-w-xs">
                Jumlah Pertemuan (1–{MAX_RECURRENCE_OCCURRENCES})
                <input
                  type="number"
                  min={1}
                  max={MAX_RECURRENCE_OCCURRENCES}
                  value={count}
                  onChange={(e) =>
                    setCount(
                      Math.max(
                        1,
                        Math.min(
                          MAX_RECURRENCE_OCCURRENCES,
                          Number(e.target.value) || 1,
                        ),
                      ),
                    )
                  }
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                  required
                />
              </label>
            </div>
          ) : (
            <div className="pt-2">
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg sm:max-w-xs">
                Sampai Tanggal (akhir hari {tzShort})
                <input
                  type="date"
                  value={untilDate}
                  onChange={(e) => setUntilDate(e.target.value)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                  required
                />
              </label>
            </div>
          )}
        </InductiveFormSection>

        <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
          <Link
            to={`/event/${eventId}`}
            className={`${buttonClass("outline")} w-full sm:w-auto`}
          >
            Batal
          </Link>
          <Button
            type="submit"
            disabled={extendSeries.isPending}
            className="w-full sm:w-auto"
          >
            {extendSeries.isPending ? "Memperpanjang…" : "Perpanjang Seri"}
          </Button>
        </div>
      </form>
    </div>
  );
}
