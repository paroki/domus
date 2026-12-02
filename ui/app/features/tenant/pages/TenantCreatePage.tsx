import { Building2, Loader2 } from "lucide-react";
import { useEffect, useState } from "react";
import { Link, useNavigate } from "react-router";
import { ApiError } from "~/shared/api/client";
import { useMe } from "~/shared/api/session";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Combobox } from "~/shared/ui/Combobox";
import {
  InductiveEmptyState,
  InductiveFormSection,
  InductivePageHeader,
} from "~/shared/ui/iui";
import { DEFAULT_TIMEZONE, getTimezoneOptions } from "~/shared/util/timezone";
import { useDebouncedValue } from "~/shared/util/use-debounced-value";
import { useCreateTenant } from "../api/actions";
import { useRefKeuskupanOptions, useRefParokiOptions } from "../api/queries";
import {
  canManageTenantsDirectory,
  isSuperAdmin,
  TENANT_SCOPE_TYPES,
  tenantScopeLabel,
} from "../model";

export function meta() {
  return [{ title: "Aktifkan Tenant Baru — Domus" }];
}

const inputClass =
  "min-h-11 w-full rounded-lg border border-line bg-canvas px-3 py-2 text-sm text-fg placeholder:text-muted focus:border-primary focus:outline-none";

export default function TenantCreatePage() {
  const navigate = useNavigate();
  const { data: me, isLoading: meLoading } = useMe();
  const canManage = canManageTenantsDirectory(me?.roles);
  const superAdmin = isSuperAdmin(me?.roles);

  const createMut = useCreateTenant();

  const [scopeType, setScopeType] = useState<"keuskupan" | "paroki">(
    superAdmin ? "paroki" : "paroki",
  );
  const [keuskupanId, setKeuskupanId] = useState(me?.activeKeuskupanId ?? "");
  const [keuskupanQ, setKeuskupanQ] = useState("");
  const [parokiId, setParokiId] = useState("");
  const [parokiQ, setParokiQ] = useState("");
  const [timezone, setTimezone] = useState(DEFAULT_TIMEZONE);
  const [logoUrl, setLogoUrl] = useState("");
  const [kopSurat, setKopSurat] = useState("");
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const debouncedKeuskupanQ = useDebouncedValue(keuskupanQ.trim(), 250);
  const debouncedParokiQ = useDebouncedValue(parokiQ.trim(), 250);

  useEffect(() => {
    if (!superAdmin && me?.activeKeuskupanId) {
      setKeuskupanId(me.activeKeuskupanId);
      setScopeType("paroki");
    }
  }, [superAdmin, me?.activeKeuskupanId]);

  const keuskupanQuery = useRefKeuskupanOptions(
    {
      q: debouncedKeuskupanQ || undefined,
      filter: { active: true },
      limit: 100,
    },
    canManage && superAdmin,
  );
  const keuskupanOptions =
    keuskupanQuery.data?.pages.flatMap((p) => p.data ?? []) ?? [];

  const parokiQuery = useRefParokiOptions(
    {
      q: debouncedParokiQ || undefined,
      filter: {
        active: true,
        keuskupanId: keuskupanId || undefined,
      },
      limit: 100,
    },
    canManage && scopeType === "paroki",
  );
  const parokiOptions =
    parokiQuery.data?.pages.flatMap((p) => p.data ?? []) ?? [];

  const timezoneOptions = getTimezoneOptions(timezone);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setErrorMsg(null);

    const selectedParoki = parokiOptions.find((p) => p.id === parokiId);
    const resolvedKeuskupanId =
      scopeType === "paroki"
        ? (selectedParoki?.keuskupanId ?? keuskupanId)
        : keuskupanId;

    if (!resolvedKeuskupanId) {
      setErrorMsg("Pilih keuskupan terlebih dahulu.");
      return;
    }
    if (scopeType === "paroki" && !parokiId) {
      setErrorMsg("Pilih paroki yang akan diaktifkan.");
      return;
    }

    try {
      const created = await createMut.mutateAsync({
        scopeType,
        keuskupanId: resolvedKeuskupanId,
        parokiId: scopeType === "paroki" ? parokiId : undefined,
        timezone: timezone.trim() || DEFAULT_TIMEZONE,
        logoUrl: logoUrl.trim() || undefined,
        kopSurat: kopSurat.trim() || undefined,
        status: "active",
      });
      navigate(created.id ? `/tenant/${created.id}` : "/tenant", {
        replace: true,
      });
    } catch (err) {
      setErrorMsg(
        err instanceof ApiError
          ? err.message
          : "Gagal mengaktifkan workspace tenant.",
      );
    }
  }

  if (meLoading) {
    return (
      <div className="mx-auto flex w-full max-w-3xl items-center justify-center p-8 text-sm text-muted">
        <Loader2 aria-hidden className="mr-2 size-4 animate-spin" />
        Memuat formulir…
      </div>
    );
  }

  if (!canManage) {
    return (
      <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 p-4 sm:p-6">
        <InductivePageHeader
          breadcrumbs={[
            { label: "Beranda", to: "/" },
            { label: "Tenant", to: "/tenant" },
            { label: "Aktifkan Baru" },
          ]}
          title="Aktifkan Tenant Baru"
          subtitle="Onboarding workspace keuskupan atau paroki dari direktori gerejawi."
        />
        <InductiveEmptyState
          icon={Building2}
          title="Akses Dibatasi"
          description="Hanya Super Admin atau Admin Keuskupan yang dapat mengaktifkan tenant baru."
          action={
            <Link to="/tenant" className={buttonClass("outline")}>
              Kembali ke Tenant
            </Link>
          }
        />
      </div>
    );
  }

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 p-4 sm:p-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: "Beranda", to: "/" },
          { label: "Tenant", to: "/tenant" },
          { label: "Aktifkan Baru" },
        ]}
        title="Aktifkan Tenant Baru"
        subtitle="Pilih entitas keuskupan atau paroki dari direktori gerejawi dan atur konfigurasi awalnya."
      />

      <form onSubmit={handleSubmit} className="flex flex-col gap-6">
        {errorMsg ? (
          <p
            role="alert"
            className="rounded-lg border border-danger/30 bg-danger-bg px-3 py-2 text-sm text-danger-fg"
          >
            {errorMsg}
          </p>
        ) : null}

        <InductiveFormSection
          title="Entitas Direktori Gerejawi"
          description="Tentukan cakupan dan pilih entitas yang akan diaktifkan sebagai workspace tenant."
        >
          {superAdmin ? (
            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="create-scope"
                className="text-sm font-medium text-fg"
              >
                Cakupan Tenant
              </label>
              <select
                id="create-scope"
                value={scopeType}
                onChange={(e) => {
                  const next =
                    e.target.value === "keuskupan" ? "keuskupan" : "paroki";
                  setScopeType(next);
                  setParokiId("");
                }}
                className={inputClass}
              >
                {TENANT_SCOPE_TYPES.map((s) => (
                  <option key={s} value={s}>
                    {tenantScopeLabel(s)}
                  </option>
                ))}
              </select>
            </div>
          ) : null}

          {superAdmin ? (
            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="create-keuskupan"
                className="text-sm font-medium text-fg"
              >
                Keuskupan{" "}
                {scopeType === "keuskupan" ? "*" : "(Opsional Filter)"}
              </label>
              <Combobox
                id="create-keuskupan"
                value={keuskupanId}
                options={keuskupanOptions.flatMap((k) =>
                  k.id
                    ? [
                        {
                          value: k.id,
                          label: `${k.nama} (${k.kode})`,
                          keywords: [k.kode, k.slug].filter(Boolean).join(" "),
                        },
                      ]
                    : [],
                )}
                onChange={(next) => {
                  setKeuskupanId(next);
                  setParokiId("");
                  setParokiQ("");
                }}
                onQueryChange={setKeuskupanQ}
                loading={keuskupanQuery.isFetching}
                placeholder={
                  scopeType === "keuskupan"
                    ? "Ketik untuk memilih keuskupan…"
                    : "Semua keuskupan (ketik untuk filter)…"
                }
                emptyText="Keuskupan tidak ditemukan."
              />
            </div>
          ) : null}

          {scopeType === "paroki" ? (
            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="create-paroki"
                className="text-sm font-medium text-fg"
              >
                Paroki *
              </label>
              <Combobox
                id="create-paroki"
                value={parokiId}
                options={parokiOptions.flatMap((p) =>
                  p.id
                    ? [
                        {
                          value: p.id,
                          label: `${p.nama} (${p.kode})`,
                          keywords: [p.kode, p.slug].filter(Boolean).join(" "),
                        },
                      ]
                    : [],
                )}
                onChange={setParokiId}
                onQueryChange={setParokiQ}
                loading={parokiQuery.isFetching}
                placeholder="Ketik untuk memilih paroki…"
                emptyText="Paroki tidak ditemukan."
              />
            </div>
          ) : null}
        </InductiveFormSection>

        <InductiveFormSection
          title="Konfigurasi Operasional Awal"
          description="Pengaturan ini dapat diubah kembali setelah workspace aktif."
        >
          <div className="flex flex-col gap-1.5">
            <label htmlFor="create-tz" className="text-sm font-medium text-fg">
              Zona Waktu
            </label>
            <select
              id="create-tz"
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
              htmlFor="create-logo"
              className="text-sm font-medium text-fg"
            >
              URL Logo (Opsional)
            </label>
            <input
              id="create-logo"
              type="url"
              value={logoUrl}
              onChange={(e) => setLogoUrl(e.target.value)}
              placeholder="https://contoh.id/logo.png"
              className={inputClass}
            />
          </div>

          <div className="flex flex-col gap-1.5">
            <label htmlFor="create-kop" className="text-sm font-medium text-fg">
              Kop Surat (Opsional)
            </label>
            <textarea
              id="create-kop"
              rows={3}
              value={kopSurat}
              onChange={(e) => setKopSurat(e.target.value)}
              placeholder="Teks kop surat resmi"
              className={inputClass}
            />
          </div>
        </InductiveFormSection>

        <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
          <Link to="/tenant" className={buttonClass("outline")}>
            Batal
          </Link>
          <Button type="submit" disabled={createMut.isPending}>
            {createMut.isPending ? (
              <Loader2 aria-hidden className="size-4 animate-spin" />
            ) : null}
            Aktifkan Tenant
          </Button>
        </div>
      </form>
    </div>
  );
}
