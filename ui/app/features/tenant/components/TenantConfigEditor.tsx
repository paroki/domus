import { ExternalLink, Loader2, Trash2 } from "lucide-react";
import { useEffect, useState } from "react";
import { Link } from "react-router";
import { ApiError } from "~/shared/api/client";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import { InductiveDangerZone, InductiveFormSection } from "~/shared/ui/iui";
import { getTimezoneOptions } from "~/shared/util/timezone";
import { useDeleteTenant, useUpdateTenant } from "../api/actions";
import type { TenantResponse } from "../api/types";
import {
  formatTenantSettingsJson,
  getRefEntitySettingsPath,
  parseTenantSettingsJson,
  TENANT_STATUSES,
  tenantScopeLabel,
  tenantStatusMeta,
} from "../model";

const inputClass =
  "min-h-11 w-full rounded-lg border border-line bg-canvas px-3 py-2 text-sm text-fg placeholder:text-muted focus:border-primary focus:outline-none";

export function TenantConfigEditor({
  tenant,
  allowDelete,
  onDeleted,
}: {
  tenant: TenantResponse;
  allowDelete?: boolean;
  onDeleted?: () => void;
}) {
  const tenantId = tenant.id ?? "";
  const updateMut = useUpdateTenant(tenantId);
  const deleteMut = useDeleteTenant();

  const [timezone, setTimezone] = useState(tenant.timezone ?? "Asia/Makassar");
  const [logoUrl, setLogoUrl] = useState(tenant.logoUrl ?? "");
  const [kopSurat, setKopSurat] = useState(tenant.kopSurat ?? "");
  const [identityMsg, setIdentityMsg] = useState<string | null>(null);
  const [identityErr, setIdentityErr] = useState<string | null>(null);

  const [status, setStatus] = useState<"active" | "suspended">(
    tenant.status === "suspended" ? "suspended" : "active",
  );
  const [settingsJson, setSettingsJson] = useState(
    formatTenantSettingsJson(tenant.settings),
  );
  const [configMsg, setConfigMsg] = useState<string | null>(null);
  const [configErr, setConfigErr] = useState<string | null>(null);

  const [confirmDelete, setConfirmDelete] = useState(false);
  const [deleteErr, setDeleteErr] = useState<string | null>(null);

  useEffect(() => {
    setTimezone(tenant.timezone ?? "Asia/Makassar");
    setLogoUrl(tenant.logoUrl ?? "");
    setKopSurat(tenant.kopSurat ?? "");
    setStatus(tenant.status === "suspended" ? "suspended" : "active");
    setSettingsJson(formatTenantSettingsJson(tenant.settings));
  }, [tenant]);

  const statusMeta = tenantStatusMeta(tenant.status);
  const timezoneOptions = getTimezoneOptions(timezone);
  const refPath = getRefEntitySettingsPath(tenant);

  async function handleSaveIdentity(e: React.FormEvent) {
    e.preventDefault();
    setIdentityMsg(null);
    setIdentityErr(null);
    try {
      await updateMut.mutateAsync({
        timezone: timezone.trim(),
        logoUrl: logoUrl.trim(),
        kopSurat: kopSurat.trim(),
      });
      setIdentityMsg("Identitas operasional tenant berhasil disimpan.");
    } catch (err) {
      setIdentityErr(
        err instanceof ApiError
          ? err.message
          : "Gagal menyimpan identitas operasional tenant.",
      );
    }
  }

  async function handleSaveConfig(e: React.FormEvent) {
    e.preventDefault();
    setConfigMsg(null);
    setConfigErr(null);
    const parsed = parseTenantSettingsJson(settingsJson);
    if (!parsed.ok) {
      setConfigErr(parsed.error);
      return;
    }
    try {
      await updateMut.mutateAsync({
        status,
        settings: parsed.value,
      });
      setConfigMsg("Status dan pengaturan JSON berhasil disimpan.");
    } catch (err) {
      setConfigErr(
        err instanceof ApiError
          ? err.message
          : "Gagal menyimpan pengaturan tenant.",
      );
    }
  }

  async function handleConfirmDelete() {
    if (!tenantId) return;
    setDeleteErr(null);
    try {
      await deleteMut.mutateAsync(tenantId);
      setConfirmDelete(false);
      onDeleted?.();
    } catch (err) {
      setDeleteErr(
        err instanceof ApiError ? err.message : "Gagal menghapus tenant.",
      );
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <InductiveFormSection
        title="Ringkasan Entitas"
        description="Informasi direktori gerejawi yang terhubung dengan workspace tenant ini."
      >
        <dl className="grid grid-cols-1 gap-4 text-sm sm:grid-cols-2 lg:grid-cols-3">
          <div>
            <dt className="text-xs font-medium text-muted">Nama</dt>
            <dd className="mt-1 font-semibold text-fg">{tenant.nama || "—"}</dd>
          </div>
          <div>
            <dt className="text-xs font-medium text-muted">Kode</dt>
            <dd className="mt-1 font-mono text-fg">{tenant.kode || "—"}</dd>
          </div>
          <div>
            <dt className="text-xs font-medium text-muted">Cakupan & Status</dt>
            <dd className="mt-1 flex flex-wrap items-center gap-2">
              <Badge tone="neutral">{tenantScopeLabel(tenant.scopeType)}</Badge>
              <Badge tone={statusMeta.tone}>{statusMeta.label}</Badge>
            </dd>
          </div>
          {tenant.keuskupanNama ? (
            <div>
              <dt className="text-xs font-medium text-muted">Keuskupan</dt>
              <dd className="mt-1 text-fg">{tenant.keuskupanNama}</dd>
            </div>
          ) : null}
          <div>
            <dt className="text-xs font-medium text-muted">Zona Waktu</dt>
            <dd className="mt-1 font-mono text-fg">
              {tenant.timezone || "Asia/Makassar"}
            </dd>
          </div>
          <div>
            <dt className="text-xs font-medium text-muted">Kontak</dt>
            <dd className="mt-1 text-fg">
              {[tenant.telepon, tenant.email].filter(Boolean).join(" · ") ||
                "—"}
            </dd>
          </div>
        </dl>
        <div className="pt-1">
          <Link to={refPath} className={buttonClass("outline")}>
            <ExternalLink aria-hidden className="size-4" />
            Kelola Data Gerejawi di Pengaturan
          </Link>
        </div>
      </InductiveFormSection>

      <InductiveFormSection
        title="Identitas Operasional"
        description="Atur zona waktu, URL logo, dan kop surat untuk dokumen serta jadwal."
      >
        <form onSubmit={handleSaveIdentity} className="flex flex-col gap-4">
          {identityErr ? (
            <p
              role="alert"
              className="rounded-lg border border-danger/30 bg-danger-bg px-3 py-2 text-sm text-danger-fg"
            >
              {identityErr}
            </p>
          ) : null}
          {identityMsg ? (
            <p
              role="status"
              className="rounded-lg border border-primary/30 bg-primary/10 px-3 py-2 text-sm text-fg"
            >
              {identityMsg}
            </p>
          ) : null}

          <div className="flex flex-col gap-1.5">
            <label htmlFor="tenant-tz" className="text-sm font-medium text-fg">
              Zona Waktu
            </label>
            <select
              id="tenant-tz"
              value={timezone}
              onChange={(e) => setTimezone(e.target.value)}
              className={inputClass}
            >
              {timezoneOptions.map((opt) => (
                <option key={opt.value} value={opt.value}>
                  {opt.label}
                </option>
              ))}
            </select>
          </div>

          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="tenant-logo"
              className="text-sm font-medium text-fg"
            >
              URL Logo
            </label>
            <input
              id="tenant-logo"
              type="url"
              value={logoUrl}
              onChange={(e) => setLogoUrl(e.target.value)}
              placeholder="https://contoh.id/logo.png"
              className={inputClass}
            />
          </div>

          <div className="flex flex-col gap-1.5">
            <label htmlFor="tenant-kop" className="text-sm font-medium text-fg">
              Kop Surat
            </label>
            <textarea
              id="tenant-kop"
              rows={3}
              value={kopSurat}
              onChange={(e) => setKopSurat(e.target.value)}
              placeholder="Teks kop surat resmi untuk dokumen paroki atau keuskupan"
              className={inputClass}
            />
          </div>

          <div className="flex justify-end">
            <Button
              type="submit"
              disabled={updateMut.isPending}
              className="w-full sm:w-auto"
            >
              {updateMut.isPending ? (
                <Loader2 aria-hidden className="size-4 animate-spin" />
              ) : null}
              Simpan Identitas Operasional
            </Button>
          </div>
        </form>
      </InductiveFormSection>

      <InductiveFormSection
        title="Status & Pengaturan Lanjutan"
        description="Ubah status operasional tenant dan parameter JSON tambahan."
      >
        <form onSubmit={handleSaveConfig} className="flex flex-col gap-4">
          {configErr ? (
            <p
              role="alert"
              className="rounded-lg border border-danger/30 bg-danger-bg px-3 py-2 text-sm text-danger-fg"
            >
              {configErr}
            </p>
          ) : null}
          {configMsg ? (
            <p
              role="status"
              className="rounded-lg border border-primary/30 bg-primary/10 px-3 py-2 text-sm text-fg"
            >
              {configMsg}
            </p>
          ) : null}

          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="tenant-status"
              className="text-sm font-medium text-fg"
            >
              Status Tenant
            </label>
            <select
              id="tenant-status"
              value={status}
              onChange={(e) =>
                setStatus(
                  e.target.value === "suspended" ? "suspended" : "active",
                )
              }
              className={inputClass}
            >
              {TENANT_STATUSES.map((st) => (
                <option key={st} value={st}>
                  {tenantStatusMeta(st).label}
                </option>
              ))}
            </select>
          </div>

          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="tenant-settings"
              className="text-sm font-medium text-fg"
            >
              Pengaturan JSON
            </label>
            <textarea
              id="tenant-settings"
              rows={5}
              value={settingsJson}
              onChange={(e) => setSettingsJson(e.target.value)}
              className={`${inputClass} font-mono text-base sm:text-xs`}
            />
          </div>

          <div className="flex justify-end">
            <Button
              type="submit"
              disabled={updateMut.isPending}
              className="w-full sm:w-auto"
            >
              {updateMut.isPending ? (
                <Loader2 aria-hidden className="size-4 animate-spin" />
              ) : null}
              Simpan Status & Pengaturan
            </Button>
          </div>
        </form>
      </InductiveFormSection>

      {allowDelete && tenantId ? (
        <>
          {deleteErr ? (
            <p
              role="alert"
              className="rounded-lg border border-danger/30 bg-danger-bg px-3 py-2 text-sm text-danger-fg"
            >
              {deleteErr}
            </p>
          ) : null}
          <InductiveDangerZone
            title="Nonaktifkan & Hapus Tenant"
            description="Menghapus workspace tenant akan menonaktifkan akses operasionalnya (soft-delete). Data referensi gerejawi tetap tersimpan."
            action={
              <Button
                variant="danger"
                onClick={() => setConfirmDelete(true)}
                disabled={deleteMut.isPending}
              >
                <Trash2 aria-hidden className="size-4" />
                Hapus Tenant
              </Button>
            }
          />
          <ConfirmDialog
            open={confirmDelete}
            title="Hapus Tenant Ini?"
            description={`Workspace "${tenant.nama ?? tenant.kode ?? tenantId}" akan dihapus secara lunak (soft-delete). Anda dapat mengaktifkannya kembali nanti dari halaman aktivasi tenant.`}
            confirmLabel="Ya, Hapus Tenant"
            confirmVariant="danger"
            pending={deleteMut.isPending}
            onConfirm={() => void handleConfirmDelete()}
            onCancel={() => setConfirmDelete(false)}
          />
        </>
      ) : null}
    </div>
  );
}
