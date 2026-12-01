import { Building2, Loader2, UserCheck } from "lucide-react";
import { Link } from "react-router";
import { useMe } from "~/shared/api/session";
import { buttonClass } from "~/shared/ui/Button";
import {
  InductiveEmptyState,
  InductivePageHeader,
  InductiveStepCard,
} from "~/shared/ui/iui";
import { useCurrentTenant } from "../api/queries";
import { TenantConfigEditor } from "../components/TenantConfigEditor";
import { canAccessTenantWorkspace } from "../model";

export function meta() {
  return [{ title: "Profil Operasional Tenant — Domus" }];
}

export default function TenantProfilePage() {
  const { data: me } = useMe();
  const canAccess = canAccessTenantWorkspace(me?.roles);
  const hasContext = Boolean(me?.activeParokiId || me?.activeKeuskupanId);
  const currentQuery = useCurrentTenant(canAccess && hasContext);
  const tenant = currentQuery.data;

  return (
    <div className="mx-auto flex w-full max-w-4xl flex-col gap-6 p-4 sm:p-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: "Beranda", to: "/" },
          { label: "Tenant", to: "/tenant" },
          { label: "Profil Operasional" },
        ]}
        title={tenant?.nama ?? "Profil Operasional Tenant"}
        subtitle="Pengaturan operasional untuk keuskupan atau paroki yang sedang aktif."
      />

      {!canAccess ? (
        <InductiveEmptyState
          icon={Building2}
          title="Akses Dibatasi"
          description="Halaman ini hanya tersedia bagi pengelola tenant."
          action={
            <Link to="/" className={buttonClass("outline")}>
              Kembali ke Beranda
            </Link>
          }
        />
      ) : !hasContext ? (
        <InductiveEmptyState
          icon={Building2}
          title="Belum Ada Tenant Aktif"
          description="Pilih keuskupan atau paroki di header terlebih dahulu."
          action={
            <Link to="/tenant" className={buttonClass("outline")}>
              Kembali ke Tenant
            </Link>
          }
        />
      ) : currentQuery.isLoading ? (
        <div className="flex items-center justify-center p-8 text-sm text-muted">
          <Loader2 aria-hidden className="mr-2 size-4 animate-spin" />
          Memuat profil tenant aktif…
        </div>
      ) : !tenant ? (
        <InductiveEmptyState
          icon={Building2}
          title="Profil Tenant Tidak Tersedia"
          description="Tenant aktif belum dikonfigurasi atau tidak ditemukan."
          action={
            <Link to="/tenant" className={buttonClass("outline")}>
              Kembali ke Tenant
            </Link>
          }
        />
      ) : (
        <>
          <TenantConfigEditor tenant={tenant} allowDelete={false} />
          <InductiveStepCard
            to="/klerus"
            title="Klerus & Pastor Paroki"
            description="Kelola data imam, diakon, dan penugasan pelayanan klerus di direktori Klerus."
            icon={UserCheck}
            plate={2}
          />
        </>
      )}
    </div>
  );
}
