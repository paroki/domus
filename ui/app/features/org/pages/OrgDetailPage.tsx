import {
  Building2,
  LogOut,
  Network,
  Ticket,
  Trash2,
  Users,
} from "lucide-react";
import {
  type KeyboardEvent as ReactKeyboardEvent,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import {
  Link,
  useLocation,
  useNavigate,
  useParams,
  useSearchParams,
} from "react-router";
import { useMe, useSessionTenants } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import {
  InductiveDangerZone,
  InductiveEmptyState,
  InductivePageHeader,
} from "~/shared/ui/iui";
import {
  useDeleteOrg,
  useDeleteOrgJabatan,
  useDeleteOrgPeriode,
  useRemoveOrgMember,
  useRevokeOrgInvite,
  useUpdateOrg,
  useUpdateOrgPeriode,
} from "../api/actions";
import { resolveOrgError } from "../api/errors";
import {
  useOrg,
  useOrgInvites,
  useOrgJabatanList,
  useOrgLingkungan,
  useOrgMembers,
  useOrgPeriodeList,
  useOrgs,
  useOrgWilayah,
} from "../api/queries";
import type {
  OrgInviteResponse,
  OrgJabatanResponse,
  OrgPeriodeResponse,
} from "../api/types";
import { OrgInvitesSection } from "../components/OrgInvitesSection";
import { OrgJabatanSection } from "../components/OrgJabatanSection";
import { OrgMembersSection } from "../components/OrgMembersSection";
import { OrgPeriodeSection } from "../components/OrgPeriodeSection";
import { OrgProfileSection } from "../components/OrgProfileSection";
import { OrgWhatsAppSection } from "../components/OrgWhatsAppSection";
import {
  buildJabatanTree,
  getAvailableOrgDetailTabs,
  isParokiAdmin,
  jenisLabel,
  type OrgDetailTab,
  parseOrgDetailTab,
} from "../model";
import type { Route } from "./+types/OrgDetailPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("org.title")} · Domus` }];
}

export default function OrgDetailPage() {
  const { t } = useTranslation();
  const { orgId = "" } = useParams();
  const navigate = useNavigate();
  const location = useLocation();
  const [searchParams, setSearchParams] = useSearchParams();
  const { data: me, isLoading: meLoading } = useMe();
  const hasParoki = Boolean(me?.activeParokiId);
  const parokiAdmin = isParokiAdmin(me?.roles);
  const tenantsQuery = useSessionTenants(
    {
      limit: 20,
    },
    Boolean(me),
  );
  const tabRefs = useRef<
    Partial<Record<OrgDetailTab, HTMLButtonElement | null>>
  >({});

  const orgQuery = useOrg(orgId);
  const parokiName = useMemo(() => {
    const parokiId = orgQuery.data?.parokiId;
    if (!parokiId) return undefined;
    const tenantList =
      tenantsQuery.data?.pages.flatMap((page) => page.data ?? []) ?? [];
    return tenantList.find(
      (item) => item.scopeType === "paroki" && item.parokiId === parokiId,
    )?.nama;
  }, [tenantsQuery.data, orgQuery.data?.parokiId]);
  const org = orgQuery.data;
  const isOrgAdmin = org?.myRole === "admin";
  const isOrgMember = org?.myRole === "member" || isOrgAdmin;
  const canReadOrgInternal = isOrgMember || parokiAdmin;
  const canManageOrg = isOrgAdmin || parokiAdmin;

  const allowedTabs = getAvailableOrgDetailTabs({
    canReadInternal: canReadOrgInternal,
    isMember: isOrgMember,
    isAdmin: isOrgAdmin,
  });
  const activeTab = parseOrgDetailTab(searchParams.get("tab"), allowedTabs);

  function selectTab(tab: OrgDetailTab) {
    setSearchParams(
      (prev) => {
        const next = new URLSearchParams(prev);
        if (tab === allowedTabs[0]) {
          next.delete("tab");
        } else {
          next.set("tab", tab);
        }
        return next;
      },
      { replace: true, state: location.state },
    );
  }

  const [pageError, setPageError] = useState<string | null>(null);
  const [memberQ, setMemberQ] = useState("");
  const [debouncedMemberQ, setDebouncedMemberQ] = useState("");
  const [memberRoleFilter, setMemberRoleFilter] = useState("");
  const [memberStatusFilter, setMemberStatusFilter] = useState("");
  const [selectedPeriodeId, setSelectedPeriodeId] = useState("");

  useEffect(() => {
    const timer = setTimeout(() => setDebouncedMemberQ(memberQ.trim()), 250);
    return () => clearTimeout(timer);
  }, [memberQ]);

  const membersQuery = useOrgMembers(
    orgId,
    {
      q: debouncedMemberQ || undefined,
      filter: {
        role: (memberRoleFilter as "admin" | "member") || undefined,
        status: (memberStatusFilter as "active" | "inactive") || undefined,
      },
    },
    Boolean(org) && isOrgMember,
  );
  const invitesQuery = useOrgInvites(orgId, {}, Boolean(org) && isOrgAdmin);

  const allOrgsQuery = useOrgs({ limit: 100 }, Boolean(org));
  const wilayahQuery = useOrgWilayah(Boolean(org));
  const lingkunganQuery = useOrgLingkungan(Boolean(org));

  const updateOrg = useUpdateOrg(orgId);
  const deleteOrg = useDeleteOrg();
  const removeMember = useRemoveOrgMember(orgId);
  const revokeInvite = useRevokeOrgInvite(orgId);
  const updatePeriode = useUpdateOrgPeriode(orgId);
  const deletePeriode = useDeleteOrgPeriode(orgId);
  const deleteJabatan = useDeleteOrgJabatan(orgId);

  const periodeQuery = useOrgPeriodeList(
    orgId,
    {},
    Boolean(org) && canReadOrgInternal,
  );
  const periods = periodeQuery.data ?? [];
  const effectivePeriodeId = periods.some((p) => p.id === selectedPeriodeId)
    ? selectedPeriodeId
    : ((periods.find((p) => p.isCurrent) ?? periods[0])?.id ?? "");

  const jabatanQuery = useOrgJabatanList(
    orgId,
    { filter: { periodeId: effectivePeriodeId || undefined } },
    Boolean(org) && canReadOrgInternal && Boolean(effectivePeriodeId),
  );
  const jabatanTree = useMemo(
    () => buildJabatanTree(jabatanQuery.data ?? []),
    [jabatanQuery.data],
  );

  const [pendingDeletePeriode, setPendingDeletePeriode] =
    useState<OrgPeriodeResponse | null>(null);
  const [pendingDeleteJabatan, setPendingDeleteJabatan] =
    useState<OrgJabatanResponse | null>(null);
  const [pendingRevokeInvite, setPendingRevokeInvite] =
    useState<OrgInviteResponse | null>(null);
  const [pendingLeaveOrg, setPendingLeaveOrg] = useState(false);
  const [pendingDeleteOrg, setPendingDeleteOrg] = useState(false);

  if (!meLoading && !hasParoki) {
    return (
      <div className="mx-auto max-w-4xl px-4 py-6 sm:px-6 sm:py-8">
        <InductiveEmptyState
          icon={Building2}
          title={t("org.noParishTitle")}
          description={t("org.noParishDescription")}
        />
      </div>
    );
  }

  if (meLoading || orgQuery.isLoading) {
    return (
      <div
        role="status"
        className="mx-auto max-w-5xl px-4 py-6 text-sm text-muted sm:px-6 sm:py-8"
      >
        {t("org.loadingOrg")}
      </div>
    );
  }

  if (orgQuery.isError || !org) {
    return (
      <div className="mx-auto max-w-4xl px-4 py-6 sm:px-6 sm:py-8">
        <InductiveEmptyState
          icon={Building2}
          title={t("org.notFoundTitle")}
          description={
            orgQuery.isError
              ? resolveOrgError(orgQuery.error)
              : t("org.notFoundDescription")
          }
          action={
            <Link to="/org" className={buttonClass("outline")}>
              {t("org.backToDirectory")}
            </Link>
          }
        />
      </div>
    );
  }

  const parentOptions =
    allOrgsQuery.data?.pages.flatMap((p) => p.data ?? []) ?? [];
  const members = membersQuery.data?.pages.flatMap((p) => p.data ?? []) ?? [];
  const invites = invitesQuery.data?.pages.flatMap((p) => p.data ?? []) ?? [];
  const membersTotal = membersQuery.data?.pages[0]?.meta?.total;
  const invitesTotal = invitesQuery.data?.pages[0]?.meta?.total;
  const showDangerZone = (isOrgMember && Boolean(me?.id)) || parokiAdmin;

  const tabs: Array<{
    id: OrgDetailTab;
    label: string;
    icon: typeof Building2;
    count?: number;
  }> = [
    ...(canReadOrgInternal
      ? [
          {
            id: "kepengurusan" as const,
            label: t("org.tabKepengurusan"),
            icon: Network,
            count: periods.length > 0 ? periods.length : undefined,
          },
        ]
      : []),
    ...(isOrgMember
      ? [
          {
            id: "anggota" as const,
            label: t("org.tabAnggota"),
            icon: Users,
            count: typeof membersTotal === "number" ? membersTotal : undefined,
          },
        ]
      : []),
    ...(isOrgAdmin
      ? [
          {
            id: "undangan" as const,
            label: t("org.tabUndangan"),
            icon: Ticket,
            count: typeof invitesTotal === "number" ? invitesTotal : undefined,
          },
        ]
      : []),
    {
      id: "profil",
      label: t("org.tabProfil"),
      icon: Building2,
    },
  ];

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

  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-6 px-4 py-6 sm:px-6 sm:py-8">
      {(org.coverUrl || org.logoUrl) && (
        <div className="relative overflow-hidden rounded-2xl border border-line bg-surface">
          {org.coverUrl ? (
            <img
              src={org.coverUrl}
              alt={`${org.name} cover`}
              className="h-36 w-full object-cover sm:h-48"
            />
          ) : (
            <div className="h-20 w-full bg-canvas" />
          )}
          {org.logoUrl && (
            <div className="flex items-center gap-3 px-4 py-3 sm:px-6">
              <img
                src={org.logoUrl}
                alt={`${org.name} logo`}
                className="size-14 rounded-xl border border-line bg-canvas object-cover shadow-sm"
              />
              <div className="min-w-0">
                <p className="truncate text-sm font-semibold text-fg">
                  {org.name}
                </p>
                <p className="text-xs text-muted">
                  {jenisLabel(org.jenis ?? "")}
                </p>
              </div>
            </div>
          )}
        </div>
      )}
      <InductivePageHeader
        breadcrumbs={[
          { label: t("header.homeLink"), to: "/" },
          { label: t("apps.org.name"), to: "/org" },
          { label: org.name ?? t("org.profileTitle") },
        ]}
        title={org.name ?? ""}
        subtitle={
          org.code != null
            ? `${t("org.fieldCode")}: ${org.code}${org.slug ? ` · ${org.slug}` : ""}`
            : (org.slug ?? "")
        }
        action={
          <div className="flex flex-wrap items-center gap-2">
            <Badge tone={org.active ? "success" : "neutral"}>
              {org.active ? t("org.statusActive") : t("org.statusInactive")}
            </Badge>
            <Badge tone="neutral">{jenisLabel(org.jenis ?? "")}</Badge>
            {org.myRole === "admin" && (
              <Badge tone="warning">{t("org.orgAdminBadge")}</Badge>
            )}
            {org.myRole === "member" && (
              <Badge tone="success">{t("org.orgMemberBadge")}</Badge>
            )}
          </div>
        }
      />

      {pageError && (
        <div
          role="alert"
          className="rounded-lg bg-danger-bg px-3.5 py-2.5 text-sm font-medium text-danger-fg"
        >
          {pageError}
        </div>
      )}

      <div className="relative">
        <div
          role="tablist"
          aria-label={t("org.detailTabsLabel")}
          className="flex gap-1 overflow-x-auto overflow-y-hidden border-b border-line pr-6 [scrollbar-width:none] sm:pr-0 [&::-webkit-scrollbar]:hidden"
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
                id={`org-tab-${tab.id}`}
                tabIndex={selected ? 0 : -1}
                aria-selected={selected}
                aria-controls={`org-tabpanel-${tab.id}`}
                onClick={() => selectTab(tab.id)}
                onKeyDown={(e) => handleTabKeyDown(e, index)}
                className={`inline-flex min-h-11 shrink-0 items-center gap-2 border-b-2 px-3 py-2.5 text-sm font-semibold transition-colors focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-primary sm:px-4 ${
                  selected
                    ? "border-primary text-primary"
                    : "border-transparent text-muted hover:border-line hover:text-fg"
                }`}
              >
                <Icon aria-hidden className="size-4" />
                <span>{tab.label}</span>
                {tab.count !== undefined && (
                  <span
                    className={`rounded-full px-2 py-0.5 text-xs font-semibold tabular-nums ${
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

      <div
        role="tabpanel"
        id={`org-tabpanel-${activeTab}`}
        aria-labelledby={`org-tab-${activeTab}`}
        className="flex flex-col gap-6"
      >
        {activeTab === "kepengurusan" && canReadOrgInternal && (
          <>
            <OrgPeriodeSection
              orgId={orgId}
              periods={periods}
              isLoading={periodeQuery.isLoading}
              canManageOrg={canManageOrg}
              isUpdating={updatePeriode.isPending}
              isDeleting={deletePeriode.isPending}
              onUpdatePeriode={(args) => updatePeriode.mutateAsync(args)}
              onRequestDelete={setPendingDeletePeriode}
              onError={setPageError}
            />

            <OrgJabatanSection
              orgId={orgId}
              periods={periods}
              selectedPeriodeId={effectivePeriodeId}
              onSelectPeriode={setSelectedPeriodeId}
              jabatanTree={jabatanTree}
              isLoading={jabatanQuery.isLoading}
              canManageOrg={canManageOrg}
              isDeleting={deleteJabatan.isPending}
              onRequestDelete={setPendingDeleteJabatan}
            />
          </>
        )}

        {activeTab === "anggota" && isOrgMember && (
          <OrgMembersSection
            memberQ={memberQ}
            onMemberQChange={setMemberQ}
            memberRoleFilter={memberRoleFilter}
            onMemberRoleFilterChange={setMemberRoleFilter}
            memberStatusFilter={memberStatusFilter}
            onMemberStatusFilterChange={setMemberStatusFilter}
            members={members}
            isLoading={membersQuery.isLoading}
            hasNextPage={Boolean(membersQuery.hasNextPage)}
            isFetchingNextPage={membersQuery.isFetchingNextPage}
            onFetchNextPage={() => membersQuery.fetchNextPage()}
          />
        )}

        {activeTab === "undangan" && isOrgAdmin && (
          <OrgInvitesSection
            orgId={orgId}
            invites={invites}
            isLoading={invitesQuery.isLoading}
            isRevoking={revokeInvite.isPending}
            hasNextPage={Boolean(invitesQuery.hasNextPage)}
            isFetchingNextPage={invitesQuery.isFetchingNextPage}
            onFetchNextPage={() => invitesQuery.fetchNextPage()}
            onRequestRevoke={setPendingRevokeInvite}
            onError={setPageError}
          />
        )}

        {activeTab === "profil" && (
          <>
            <OrgProfileSection
              org={org}
              parentOptions={parentOptions}
              wilayahOptions={wilayahQuery.data ?? []}
              lingkunganOptions={lingkunganQuery.data ?? []}
              parokiName={parokiName}
              canManageOrg={canManageOrg}
              isSaving={updateOrg.isPending}
              onSave={(body) => updateOrg.mutateAsync(body)}
              onError={setPageError}
            />

            {canManageOrg && (
              <OrgWhatsAppSection
                org={org}
                canManageOrg={canManageOrg}
                onError={setPageError}
              />
            )}

            {showDangerZone && (
              <InductiveDangerZone
                title={t("org.dangerZoneTitle")}
                description={t("org.dangerZoneDesc")}
                action={
                  <div className="flex flex-col gap-2 sm:flex-row">
                    {isOrgMember && me?.id && (
                      <Button
                        variant="outline"
                        disabled={removeMember.isPending}
                        onClick={() => setPendingLeaveOrg(true)}
                        className="w-full sm:w-auto"
                      >
                        <LogOut aria-hidden className="size-4" />
                        {t("org.leaveOrg")}
                      </Button>
                    )}
                    {parokiAdmin && (
                      <Button
                        variant="danger"
                        disabled={deleteOrg.isPending}
                        onClick={() => setPendingDeleteOrg(true)}
                        className="w-full sm:w-auto"
                      >
                        <Trash2 aria-hidden className="size-4" />
                        {t("org.deleteOrg")}
                      </Button>
                    )}
                  </div>
                }
              />
            )}
          </>
        )}
      </div>

      <ConfirmDialog
        open={Boolean(pendingDeletePeriode)}
        title={t("org.confirmDeletePeriodeTitle")}
        description={
          pendingDeletePeriode
            ? t("org.confirmDeletePeriodeDesc", {
                nama: pendingDeletePeriode.nama ?? "",
              })
            : ""
        }
        pending={deletePeriode.isPending}
        onCancel={() => setPendingDeletePeriode(null)}
        onConfirm={async () => {
          if (!pendingDeletePeriode?.id) return;
          setPageError(null);
          try {
            await deletePeriode.mutateAsync(pendingDeletePeriode.id);
            setPendingDeletePeriode(null);
          } catch (err) {
            setPendingDeletePeriode(null);
            setPageError(resolveOrgError(err));
          }
        }}
      />

      <ConfirmDialog
        open={Boolean(pendingDeleteJabatan)}
        title={t("org.confirmDeleteJabatanTitle")}
        description={
          pendingDeleteJabatan
            ? t("org.confirmDeleteJabatanDesc", {
                jabatan: pendingDeleteJabatan.jabatan ?? "",
              })
            : ""
        }
        pending={deleteJabatan.isPending}
        onCancel={() => setPendingDeleteJabatan(null)}
        onConfirm={async () => {
          if (!pendingDeleteJabatan?.id) return;
          setPageError(null);
          try {
            await deleteJabatan.mutateAsync(pendingDeleteJabatan.id);
            setPendingDeleteJabatan(null);
          } catch (err) {
            setPendingDeleteJabatan(null);
            setPageError(resolveOrgError(err));
          }
        }}
      />

      <ConfirmDialog
        open={Boolean(pendingRevokeInvite)}
        title={t("org.confirmRevokeInviteTitle")}
        description={
          pendingRevokeInvite
            ? t("org.confirmRevokeInviteDesc", {
                code: pendingRevokeInvite.code ?? "",
              })
            : ""
        }
        confirmLabel={t("org.revokeInvite")}
        pending={revokeInvite.isPending}
        onCancel={() => setPendingRevokeInvite(null)}
        onConfirm={async () => {
          if (!pendingRevokeInvite?.id) return;
          setPageError(null);
          try {
            await revokeInvite.mutateAsync(pendingRevokeInvite.id);
            setPendingRevokeInvite(null);
          } catch (err) {
            setPendingRevokeInvite(null);
            setPageError(resolveOrgError(err));
          }
        }}
      />

      <ConfirmDialog
        open={pendingLeaveOrg}
        title={t("org.leaveOrg")}
        description={t("org.confirmLeaveOrg")}
        confirmLabel={t("org.leaveOrg")}
        pending={removeMember.isPending}
        onCancel={() => setPendingLeaveOrg(false)}
        onConfirm={async () => {
          if (!me?.id) return;
          setPageError(null);
          try {
            await removeMember.mutateAsync(me.id);
            setPendingLeaveOrg(false);
            navigate("/org", { replace: true });
          } catch (err) {
            setPendingLeaveOrg(false);
            setPageError(resolveOrgError(err));
          }
        }}
      />

      <ConfirmDialog
        open={pendingDeleteOrg}
        title={t("org.deleteOrg")}
        description={t("org.confirmDeleteOrg")}
        confirmLabel={t("org.deleteOrg")}
        pending={deleteOrg.isPending}
        onCancel={() => setPendingDeleteOrg(false)}
        onConfirm={async () => {
          setPageError(null);
          try {
            await deleteOrg.mutateAsync(orgId);
            setPendingDeleteOrg(false);
            navigate("/org", { replace: true });
          } catch (err) {
            setPendingDeleteOrg(false);
            setPageError(resolveOrgError(err));
          }
        }}
      />
    </div>
  );
}
