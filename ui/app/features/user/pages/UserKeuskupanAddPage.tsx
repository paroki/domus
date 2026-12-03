import { ArrowLeft, Plus, ShieldAlert } from "lucide-react";
import { type FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import { ApiError } from "~/shared/api/client";
import i18n from "~/shared/i18n";
import { Button, buttonClass } from "~/shared/ui/Button";
import { InductiveFormSection, InductivePageHeader } from "~/shared/ui/iui";
import { useAddTenantMember } from "../api/actions";
import {
  useMe,
  useUserDetail,
  useUserKeuskupanMemberships,
} from "../api/queries";
import {
  canManageUsers,
  isKeuskupanAdmin,
  isSuperAdmin,
  USER_ROUTES,
} from "../model";
import type { Route } from "./+types/UserKeuskupanAddPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("users.addToKeuskupan")} · Domus` }];
}

export default function UserKeuskupanAddPage() {
  const { id = "" } = useParams();
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { data: me } = useMe();

  const allowed = canManageUsers(me);
  const superAdminCaller = isSuperAdmin(me);
  const keuskupanAdminCaller = isKeuskupanAdmin(me);
  const canAccessKeuskupanDirectory = superAdminCaller || keuskupanAdminCaller;
  const activeKeuskupanId = me?.activeKeuskupanId ?? "";

  const userQuery = useUserDetail(id, Boolean(id && superAdminCaller));
  const user = userQuery.data;

  const {
    keuskupan: allKeuskupan,
    tenants,
    memberships: allMemberships,
    isLoading,
  } = useUserKeuskupanMemberships(
    id,
    user?.email,
    Boolean(
      id &&
        canAccessKeuskupanDirectory &&
        (superAdminCaller ? user?.email : true),
    ),
  );

  const keuskupanList = superAdminCaller
    ? allKeuskupan
    : allKeuskupan.filter((k) => k.id === activeKeuskupanId);
  const memberships = superAdminCaller
    ? allMemberships
    : allMemberships.filter((m) => m.keuskupan.id === activeKeuskupanId);
  const joinedKeuskupanIds = new Set(memberships.map((m) => m.keuskupan.id));
  const availableKeuskupan = keuskupanList.filter(
    (k) => !joinedKeuskupanIds.has(k.id),
  );

  const [selectedKeuskupanId, setSelectedKeuskupanId] = useState("");
  const [role, setRole] = useState<"admin" | "member">("member");
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const addTenantMember = useAddTenantMember();

  useEffect(() => {
    if (!availableKeuskupan.length) {
      setSelectedKeuskupanId("");
      return;
    }
    if (!availableKeuskupan.some((k) => k.id === selectedKeuskupanId)) {
      setSelectedKeuskupanId(availableKeuskupan[0]?.id ?? "");
    }
  }, [availableKeuskupan, selectedKeuskupanId]);

  if (me && (!allowed || !canAccessKeuskupanDirectory)) {
    return (
      <div className="mx-auto flex w-full max-w-2xl flex-col items-center gap-3 px-4 py-16 text-center">
        <span className="flex size-12 items-center justify-center rounded-xl bg-danger-bg text-danger-fg">
          <ShieldAlert aria-hidden className="size-6" />
        </span>
        <h1 className="text-xl font-bold text-fg">
          {t("users.forbiddenTitle")}
        </h1>
        <p className="text-sm text-muted">{t("users.forbiddenDescription")}</p>
        <Link to={USER_ROUTES.index} className={buttonClass("outline")}>
          <ArrowLeft aria-hidden className="size-4" />
          {t("users.backToUsers")}
        </Link>
      </div>
    );
  }

  const detailUrl = `${USER_ROUTES.detail(id)}?tab=keuskupan`;
  const userLabel = user?.name || user?.email || t("users.detailFallbackTitle");

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    if (!id || !selectedKeuskupanId) return;
    setErrorMsg(null);
    const matchingTenant = tenants.find(
      (item) =>
        item.scopeType === "keuskupan" &&
        item.keuskupanId === selectedKeuskupanId,
    );
    try {
      await addTenantMember.mutateAsync({
        tenantId: matchingTenant?.id,
        scopeType: "keuskupan",
        keuskupanId: selectedKeuskupanId,
        body: {
          userId: id,
          role,
        },
      });
      navigate(detailUrl, { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        setErrorMsg(err.details[0]?.message ?? err.message);
      }
    }
  }

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 px-4 py-6 sm:px-6 sm:py-8">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("me.homeBreadcrumb"), to: "/" },
          { label: t("users.title"), to: USER_ROUTES.index },
          { label: userLabel, to: detailUrl },
          { label: t("users.addToKeuskupan") },
        ]}
        title={t("users.addToKeuskupan")}
        subtitle="Tambahkan pengguna sebagai admin atau anggota workspace keuskupan."
      />

      <InductiveFormSection
        title="Keuskupan & Peran"
        description="Jika keuskupan belum memiliki workspace tenant aktif, sistem akan mengaktifkannya otomatis."
      >
        {isLoading ? (
          <p className="text-sm text-muted">Memuat daftar keuskupan…</p>
        ) : availableKeuskupan.length === 0 ? (
          <div className="flex flex-col gap-3">
            <p className="text-sm text-muted">
              Pengguna sudah terdaftar di semua keuskupan yang tersedia.
            </p>
            <div>
              <Link to={detailUrl} className={buttonClass("outline")}>
                <ArrowLeft aria-hidden className="size-4" />
                Kembali ke Detail Pengguna
              </Link>
            </div>
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="flex flex-col gap-4">
            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="keuskupan-select"
                className="text-sm font-medium text-fg"
              >
                {t("users.selectKeuskupan")}
              </label>
              <select
                id="keuskupan-select"
                value={selectedKeuskupanId}
                onChange={(e) => setSelectedKeuskupanId(e.target.value)}
                className="min-h-11 w-full rounded-lg border border-line bg-canvas px-3 py-2 text-base sm:text-sm text-fg focus:border-primary focus:outline-none"
              >
                {availableKeuskupan.map((k) => (
                  <option key={k.id} value={k.id}>
                    {k.nama}
                  </option>
                ))}
              </select>
            </div>

            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="keuskupan-role"
                className="text-sm font-medium text-fg"
              >
                Peran Keuskupan
              </label>
              <select
                id="keuskupan-role"
                value={role}
                onChange={(e) =>
                  setRole(e.target.value === "admin" ? "admin" : "member")
                }
                className="min-h-11 w-full rounded-lg border border-line bg-canvas px-3 py-2 text-base sm:text-sm text-fg focus:border-primary focus:outline-none"
              >
                <option value="member">Anggota Keuskupan</option>
                <option value="admin">Admin Keuskupan</option>
              </select>
            </div>

            {errorMsg ? (
              <p
                role="alert"
                className="rounded-lg border border-danger/30 bg-danger-bg px-3 py-2 text-sm text-danger-fg"
              >
                {errorMsg}
              </p>
            ) : null}

            <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
              <Link to={detailUrl} className={buttonClass("outline")}>
                Batal
              </Link>
              <Button type="submit" disabled={addTenantMember.isPending}>
                <Plus aria-hidden className="size-4" />
                {t("users.saveKeuskupanMember")}
              </Button>
            </div>
          </form>
        )}
      </InductiveFormSection>
    </div>
  );
}
