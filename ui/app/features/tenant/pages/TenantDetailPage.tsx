import { Building2, Loader2, UserCheck } from "lucide-react";
import { Link, useNavigate, useParams } from "react-router";
import { useMe } from "~/shared/api/session";
import { buttonClass } from "~/shared/ui/Button";
import {
  InductiveEmptyState,
  InductivePageHeader,
  InductiveStepCard,
} from "~/shared/ui/iui";
import { useTenantDetail } from "../api/queries";
import { TenantConfigEditor } from "../components/TenantConfigEditor";
import { canAccessTenantWorkspace, canManageTenantsDirectory } from "../model";

export function meta() {
  return [{ title: "Detail Tenant — Domus" }];
}

export default function TenantDetailPage() {
  const { tenantId = "" } = useParams();
  const navigate = useNavigate();
  const { data: me } = useMe();
  const canAccess = canAccessTenantWorkspace(me?.roles);
  const canManage = canManageTenantsDirectory(me?.roles);

  const detailQuery = useTenantDetail(tenantId);
  const tenant = detailQuery.data;

  if (!canAccess) {
    return (
      <div className="mx-auto flex w-full max-w-4xl flex-col gap-6 p-4 sm:p-6">
        <InductiveEmptyState
          icon={Building2}
          title="Akses Dibatasi"
          description="Anda tidak memiliki izin untuk melihat konfigurasi tenant ini."
          action={
            <Link to="/" className={buttonClass("outline")}>
              Kembali ke Beranda
            </Link>
          }
        />
      </div>
    );
  }

  return (
    <div className="mx-auto flex w-full max-w-4xl flex-col gap-6 p-4 sm:p-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: "Beranda", to: "/" },
          { label: "Tenant", to: "/tenant" },
          { label: tenant?.nama ?? "Detail Tenant" },
        ]}
        title={tenant?.nama ?? "Detail Tenant"}
        subtitle="Konfigurasi operasional, status, dan pengaturan JSON tenant."
      />

      {detailQuery.isLoading ? (
        <div className="flex items-center justify-center p-8 text-sm text-muted">
          <Loader2 aria-hidden className="mr-2 size-4 animate-spin" />
          Memuat detail tenant…
        </div>
      ) : !tenant ? (
        <InductiveEmptyState
          icon={Building2}
          title="Tenant Tidak Ditemukan"
          description="Workspace tenant tidak tersedia atau Anda tidak memiliki akses."
          action={
            <Link to="/tenant" className={buttonClass("outline")}>
              Kembali ke Daftar Tenant
            </Link>
          }
        />
      ) : (
        <>
          <TenantConfigEditor
            tenant={tenant}
            allowDelete={Boolean(tenant.canManage ?? canManage)}
            onDeleted={() => navigate("/tenant", { replace: true })}
          />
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
