import { Database, FileArchive, RefreshCw, Upload, X } from "lucide-react";
import { type ChangeEvent, useRef, useState } from "react";
import { ApiError } from "~/shared/api/client";
import { useMe } from "~/shared/api/session";
import { Button } from "~/shared/ui/Button";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import { useRunSeed } from "../api/actions";
import { useSeedStatus } from "../api/queries";
import type { SeedRunResponse, SeedSnapshotCounts } from "../api/types";
import { SettingsSubpageShell } from "../components/SettingsSubpageShell";
import { isSuperAdmin } from "../model";

export function meta() {
  return [{ title: "Seed Data Master — Domus" }];
}

const SEED_TABLES: Array<{
  key: keyof Omit<SeedSnapshotCounts, "total">;
  label: string;
  group: string;
}> = [
  { key: "kota", label: "Kota / Kabupaten", group: "Wilayah Sipil" },
  { key: "kecamatan", label: "Kecamatan", group: "Wilayah Sipil" },
  { key: "kelurahan", label: "Kelurahan / Desa", group: "Wilayah Sipil" },
  { key: "lookups", label: "Kamus Referensi Global", group: "Referensi" },
  { key: "keuskupan", label: "Keuskupan", group: "Struktur Gerejawi" },
  { key: "kevikepan", label: "Kevikepan", group: "Struktur Gerejawi" },
  { key: "paroki", label: "Paroki", group: "Struktur Gerejawi" },
  { key: "wilayah", label: "Wilayah Paroki", group: "Teritori Paroki" },
  { key: "lingkungan", label: "Lingkungan", group: "Teritori Paroki" },
  { key: "umat_referensi", label: "Referensi Umat", group: "Referensi" },
];

const TABLE_LABELS: Record<string, string> = Object.fromEntries(
  SEED_TABLES.map((t) => [t.key, t.label]),
);

const nf = new Intl.NumberFormat("id-ID");

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

export default function MasterSeedPage() {
  const { data: me, isLoading: meLoading } = useMe();
  const canManage = isSuperAdmin(me?.roles);
  const runSeed = useRunSeed();
  const { data: status, isLoading: statusLoading } = useSeedStatus(
    canManage,
    runSeed.isPending,
  );

  const fileInputRef = useRef<HTMLInputElement>(null);
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [updateExisting, setUpdateExisting] = useState(false);
  const [confirmOverwriteOpen, setConfirmOverwriteOpen] = useState(false);
  const [lastRun, setLastRun] = useState<SeedRunResponse | null>(null);
  const [savedMsg, setSavedMsg] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const isBusy = runSeed.isPending || Boolean(status?.running);
  const progress = status?.progress;
  const progressPct =
    progress && (progress.total_steps ?? 0) > 0
      ? Math.round(((progress.step ?? 0) / (progress.total_steps ?? 1)) * 100)
      : 0;

  function handleFileChange(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0] ?? null;
    setSelectedFile(file);
    setErrorMsg(null);
  }

  function clearFile() {
    setSelectedFile(null);
    if (fileInputRef.current) {
      fileInputRef.current.value = "";
    }
  }

  async function executeSeed(update: boolean) {
    if (!selectedFile) return;
    setSavedMsg(null);
    setErrorMsg(null);
    try {
      const res = await runSeed.mutateAsync({ file: selectedFile, update });
      setLastRun(res);
      setConfirmOverwriteOpen(false);
      const affected = res.affected?.total ?? 0;
      const ms = res.duration_ms ?? 0;
      const modeLabel = update ? "timpa existing" : "insert-only";
      setSavedMsg(
        `Seed selesai (${modeLabel}): ${nf.format(affected)} baris diproses dalam ${nf.format(ms)} ms.`,
      );
    } catch (err) {
      setConfirmOverwriteOpen(false);
      setErrorMsg(
        err instanceof ApiError || err instanceof Error
          ? err.message
          : "Gagal menjalankan seed data master.",
      );
    }
  }

  function handleTriggerClick() {
    if (!selectedFile) return;
    if (updateExisting) {
      setConfirmOverwriteOpen(true);
      return;
    }
    void executeSeed(false);
  }

  const current = status?.current;

  return (
    <SettingsSubpageShell
      title="Seed Data Master"
      subtitle="Unggah file snapshot (.json.gz atau .json) untuk mengimpor struktur gerejawi, wilayah sipil, teritori paroki, dan referensi umat."
      meLoading={meLoading}
      canManage={canManage}
      settingsLoading={statusLoading}
      isEmpty={!status}
      errorMsg={errorMsg}
      savedMsg={savedMsg}
    >
      <div className="rounded-xl border border-line bg-surface p-5 shadow-xs">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
          <div className="flex items-start gap-3">
            <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-accent/10 text-accent">
              <Database className="h-5 w-5" />
            </div>
            <div>
              <h2 className="text-base font-semibold text-ink">
                Unggah Snapshot Data Master
              </h2>
              <p className="mt-0.5 text-sm text-muted">
                Default hanya menyisipkan data yang belum ada (aman untuk data
                yang sudah diubah admin).
              </p>
            </div>
          </div>

          <Button
            type="button"
            variant={updateExisting ? "danger" : "primary"}
            disabled={!selectedFile || isBusy}
            onClick={handleTriggerClick}
            className="w-full shrink-0 sm:w-auto"
          >
            <RefreshCw className={`h-4 w-4 ${isBusy ? "animate-spin" : ""}`} />
            {isBusy ? "Menjalankan Seed…" : "Jalankan Seed"}
          </Button>
        </div>

        <div className="mt-4">
          <input
            ref={fileInputRef}
            type="file"
            accept=".gz,.json,application/gzip,application/json"
            disabled={isBusy}
            onChange={handleFileChange}
            className="hidden"
          />

          {selectedFile ? (
            <div className="flex items-center justify-between gap-3 rounded-lg border border-accent/40 bg-accent/5 px-3.5 py-2.5 text-sm">
              <div className="flex min-w-0 items-center gap-2.5">
                <FileArchive className="h-4 w-4 shrink-0 text-accent" />
                <span className="truncate font-medium text-ink">
                  {selectedFile.name}
                </span>
                <span className="shrink-0 text-xs text-muted">
                  ({formatBytes(selectedFile.size)})
                </span>
              </div>
              <button
                type="button"
                disabled={isBusy}
                onClick={clearFile}
                aria-label="Hapus file terpilih"
                className="rounded p-1 text-muted hover:bg-canvas hover:text-ink disabled:opacity-50"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
          ) : (
            <button
              type="button"
              disabled={isBusy}
              onClick={() => fileInputRef.current?.click()}
              className="flex w-full items-center justify-center gap-2 rounded-lg border border-dashed border-line bg-canvas/50 px-4 py-5 text-sm text-muted transition hover:border-accent/60 hover:text-ink disabled:opacity-50"
            >
              <Upload className="h-4 w-4" />
              <span>Pilih file snapshot (.json.gz atau .json, maks 20 MB)</span>
            </button>
          )}
        </div>

        <label className="mt-3 flex cursor-pointer items-start gap-2.5 rounded-lg border border-line/80 bg-canvas/60 px-3.5 py-2.5 text-sm">
          <input
            type="checkbox"
            checked={updateExisting}
            disabled={isBusy}
            onChange={(e) => setUpdateExisting(e.target.checked)}
            className="mt-0.5 h-4 w-4 rounded border-line text-accent focus:ring-accent"
          />
          <span>
            <span className="font-medium text-ink">
              Timpa data yang sudah ada (update)
            </span>
            <span className="block text-xs text-muted">
              Jika dicentang, kolom nama/atribut pada baris dengan kode sama
              akan ditimpa mengikuti file snapshot.
            </span>
          </span>
        </label>

        {isBusy ? (
          <div
            role="status"
            aria-live="polite"
            className="mt-4 rounded-lg border border-accent/30 bg-accent/5 p-3.5"
          >
            <div className="flex items-center justify-between gap-2 text-xs font-medium text-ink">
              <span>
                {progress
                  ? `Langkah ${progress.step}/${progress.total_steps} — ${TABLE_LABELS[progress.table ?? ""] ?? progress.table} (${nf.format(progress.rows ?? 0)} baris)`
                  : "Mengunggah dan mendekode file snapshot…"}
              </span>
              {progress ? (
                <span className="tabular-nums text-accent">{progressPct}%</span>
              ) : null}
            </div>
            <div className="mt-2 h-2 w-full overflow-hidden rounded-full bg-line/60">
              <div
                className={`h-full rounded-full bg-accent transition-all duration-200 ${
                  progress ? "" : "w-1/3 animate-pulse"
                }`}
                style={progress ? { width: `${progressPct}%` } : undefined}
              />
            </div>
          </div>
        ) : null}

        <div className="mt-5 overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead>
              <tr className="border-b border-line text-xs uppercase tracking-wider text-muted">
                <th className="py-2 pr-3 font-medium">Entitas</th>
                <th className="py-2 pr-3 font-medium">Kelompok</th>
                {lastRun ? (
                  <th className="py-2 pl-3 text-right font-medium">File</th>
                ) : null}
                <th className="py-2 pl-3 text-right font-medium">Database</th>
                {lastRun ? (
                  <th className="py-2 pl-3 text-right font-medium">Diproses</th>
                ) : null}
              </tr>
            </thead>
            <tbody className="divide-y divide-line/60">
              {SEED_TABLES.map((row) => (
                <tr key={row.key}>
                  <td className="py-2 pr-3 font-medium text-ink">
                    {row.label}
                  </td>
                  <td className="py-2 pr-3 text-muted">{row.group}</td>
                  {lastRun ? (
                    <td className="py-2 pl-3 text-right tabular-nums text-muted">
                      {nf.format(lastRun.snapshot?.[row.key] ?? 0)}
                    </td>
                  ) : null}
                  <td className="py-2 pl-3 text-right tabular-nums font-medium text-ink">
                    {nf.format(current?.[row.key] ?? 0)}
                  </td>
                  {lastRun ? (
                    <td className="py-2 pl-3 text-right tabular-nums text-accent">
                      +{nf.format(lastRun.affected?.[row.key] ?? 0)}
                    </td>
                  ) : null}
                </tr>
              ))}
            </tbody>
            <tfoot>
              <tr className="border-t-2 border-line font-semibold">
                <td className="pt-2.5 pr-3 text-ink" colSpan={2}>
                  Total
                </td>
                {lastRun ? (
                  <td className="pt-2.5 pl-3 text-right tabular-nums text-muted">
                    {nf.format(lastRun.snapshot?.total ?? 0)}
                  </td>
                ) : null}
                <td className="pt-2.5 pl-3 text-right tabular-nums text-ink">
                  {nf.format(current?.total ?? 0)}
                </td>
                {lastRun ? (
                  <td className="pt-2.5 pl-3 text-right tabular-nums text-accent">
                    +{nf.format(lastRun.affected?.total ?? 0)}
                  </td>
                ) : null}
              </tr>
            </tfoot>
          </table>
        </div>
      </div>

      <ConfirmDialog
        open={confirmOverwriteOpen}
        title="Timpa data master yang sudah ada?"
        description="Mode update akan menimpa nama dan atribut baris master yang kodenya cocok dengan file snapshot. Perubahan manual admin pada baris tersebut bisa tertimpa."
        confirmLabel="Ya, Jalankan dengan Timpa"
        pending={runSeed.isPending}
        onConfirm={() => void executeSeed(true)}
        onCancel={() => setConfirmOverwriteOpen(false)}
      />
    </SettingsSubpageShell>
  );
}
