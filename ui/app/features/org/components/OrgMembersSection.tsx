import { Search } from "lucide-react";
import { useId } from "react";
import { useTranslation } from "react-i18next";
import { Badge } from "~/shared/ui/Badge";
import { Button } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import type { OrgMemberResponse } from "../api/types";

interface OrgMembersSectionProps {
  memberQ: string;
  onMemberQChange: (val: string) => void;
  memberRoleFilter: string;
  onMemberRoleFilterChange: (val: string) => void;
  memberStatusFilter: string;
  onMemberStatusFilterChange: (val: string) => void;
  members: OrgMemberResponse[];
  isLoading: boolean;
  hasNextPage: boolean;
  isFetchingNextPage: boolean;
  onFetchNextPage: () => void;
}

export function OrgMembersSection({
  memberQ,
  onMemberQChange,
  memberRoleFilter,
  onMemberRoleFilterChange,
  memberStatusFilter,
  onMemberStatusFilterChange,
  members,
  isLoading,
  hasNextPage,
  isFetchingNextPage,
  onFetchNextPage,
}: OrgMembersSectionProps) {
  const { t } = useTranslation();
  const headingId = useId();

  return (
    <section aria-labelledby={headingId}>
      <Card className="flex flex-col gap-4 p-4 sm:p-6">
        <h2 id={headingId} className="text-lg font-semibold text-fg">
          {t("org.rosterTitle")}
        </h2>

        <div className="flex flex-col gap-2 sm:flex-row sm:flex-wrap">
          <div className="relative min-w-0 flex-1">
            <Search
              aria-hidden
              className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted"
            />
            <input
              type="search"
              aria-label={t("org.searchMembersAria")}
              value={memberQ}
              onChange={(e) => onMemberQChange(e.target.value)}
              placeholder={t("org.searchMembersPlaceholder")}
              className="h-11 w-full rounded-lg border border-line bg-canvas pl-9 pr-3 text-base text-fg sm:text-sm"
            />
          </div>
          <select
            aria-label={t("org.filterRoleAria")}
            value={memberRoleFilter}
            onChange={(e) => onMemberRoleFilterChange(e.target.value)}
            className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:w-auto sm:text-sm"
          >
            <option value="">{t("org.allRoles")}</option>
            <option value="admin">{t("org.roleAdmin")}</option>
            <option value="member">{t("org.roleMember")}</option>
          </select>
          <select
            aria-label={t("org.filterStatusAria")}
            value={memberStatusFilter}
            onChange={(e) => onMemberStatusFilterChange(e.target.value)}
            className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:w-auto sm:text-sm"
          >
            <option value="">{t("org.allStatuses")}</option>
            <option value="active">{t("org.statusActive")}</option>
            <option value="inactive">{t("org.statusInactive")}</option>
          </select>
        </div>

        {isLoading ? (
          <p role="status" className="text-sm text-muted">
            {t("org.loadingMembers")}
          </p>
        ) : members.length === 0 ? (
          <p className="text-sm text-muted">{t("org.noMembers")}</p>
        ) : (
          <ul className="divide-y divide-line">
            {members.map((m) => (
              <li key={m.id} className="flex flex-col gap-3 py-3">
                <div className="flex flex-wrap items-center justify-between gap-3">
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-medium text-fg">{m.name}</span>
                      <Badge tone={m.role === "admin" ? "warning" : "neutral"}>
                        {m.role === "admin"
                          ? t("org.orgAdminBadge")
                          : t("org.orgMemberBadge")}
                      </Badge>
                      <Badge
                        tone={m.status === "active" ? "success" : "danger"}
                      >
                        {m.status === "active"
                          ? t("org.statusActive")
                          : t("org.statusInactive")}
                      </Badge>
                    </div>
                    <p className="break-all text-xs text-muted">{m.email}</p>
                  </div>
                </div>
              </li>
            ))}
          </ul>
        )}

        {hasNextPage && (
          <div className="flex justify-center pt-2">
            <Button
              variant="outline"
              disabled={isFetchingNextPage}
              onClick={onFetchNextPage}
              className="w-full sm:w-auto"
            >
              {t("org.loadMore")}
            </Button>
          </div>
        )}
      </Card>
    </section>
  );
}
