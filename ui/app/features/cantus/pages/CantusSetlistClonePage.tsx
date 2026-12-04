import { ArrowLeft, Copy, ListMusic } from "lucide-react";
import { type FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import {
  InductiveEmptyState,
  InductiveFormSection,
  InductivePageHeader,
} from "~/shared/ui/iui";
import { useCloneCantusSetlist } from "../api/actions";
import { resolveCantusErrorMessage } from "../api/errors";
import { useCantusSetlistDetail, useCantusSetlistOrgs } from "../api/queries";
import { canCreateParishSetlist } from "../model";

const PAROKI_OPTION = "__PAROKI__";

export function meta() {
  return [{ title: `${i18n.t("cantusSetlist.cloneMetaTitle")} · Domus` }];
}

export default function CantusSetlistClonePage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { setlistId = "" } = useParams();

  const { data: me, isLoading: meLoading } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const detailQuery = useCantusSetlistDetail(setlistId, hasParish);
  const source = detailQuery.data;

  const orgsQuery = useCantusSetlistOrgs(hasParish);
  const adminOrgs = (orgsQuery.data ?? []).filter((o) => o.myRole === "admin");
  const canParish = canCreateParishSetlist(me?.roles);
  const canClone = canParish || adminOrgs.length > 0;

  const [orgId, setOrgId] = useState("");
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  const cloneSetlist = useCloneCantusSetlist(setlistId);

  useEffect(() => {
    if (!source) return;
    setTitle(
      source.title
        ? `${source.title} ${t("cantusSetlist.cloneDefaultSuffix")}`
        : "",
    );
    setDescription(source.description ?? "");
    if (source.orgId && adminOrgs.some((o) => o.id === source.orgId)) {
      setOrgId(source.orgId);
    } else if (canParish) {
      setOrgId(PAROKI_OPTION);
    } else if (adminOrgs[0]?.id) {
      setOrgId(adminOrgs[0].id);
    }
  }, [source, canParish, adminOrgs, t]);

  const selectedOrgId =
    orgId || (canParish ? PAROKI_OPTION : adminOrgs[0]?.id || "");
  const isParishDestination = selectedOrgId === PAROKI_OPTION;

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setFormError(null);

    if (!selectedOrgId) {
      setFormError(t("cantusSetlist.validationOwnerRequired"));
      return;
    }

    try {
      const cloned = await cloneSetlist.mutateAsync({
        title: title.trim() || undefined,
        description: description.trim(),
        ...(isParishDestination
          ? { clearOrgId: true }
          : { orgId: selectedOrgId }),
      });

      navigate(
        cloned?.id
          ? `/cantus/setlists/${cloned.id}`
          : `/cantus/setlists/${setlistId}`,
        { replace: true },
      );
    } catch (err) {
      setFormError(resolveCantusErrorMessage(err));
    }
  }

  if (!meLoading && !hasParish) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-8 sm:px-6">
        <InductiveEmptyState
          icon={ListMusic}
          title={t("cantusSetlist.noParishTitle")}
          description={t("cantusSetlist.noParishDescription")}
        />
      </div>
    );
  }

  if (detailQuery.isLoading) {
    return (
      <div
        role="status"
        aria-label={t("cantusSetlist.loadingDetail")}
        className="mx-auto max-w-3xl space-y-4 px-4 py-8 sm:px-6"
      >
        <div className="h-8 w-48 animate-pulse rounded bg-surface-2 motion-reduce:animate-none" />
        <div className="h-48 animate-pulse rounded-xl border border-line bg-surface motion-reduce:animate-none" />
      </div>
    );
  }

  if (detailQuery.isError || !source) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-8 sm:px-6">
        <Card className="border-danger/30 bg-danger-bg p-4 text-sm text-danger-fg">
          {detailQuery.isError
            ? resolveCantusErrorMessage(detailQuery.error)
            : t("cantusSetlist.notFound")}
        </Card>
      </div>
    );
  }

  if (!orgsQuery.isLoading && !canClone) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-8 sm:px-6">
        <InductiveEmptyState
          icon={ListMusic}
          title={t("cantusSetlist.forbiddenTitle")}
          description={t("cantusSetlist.forbiddenDescription")}
          action={
            <Link
              to={`/cantus/setlists/${setlistId}`}
              className={buttonClass("outline")}
            >
              {t("cantusSetlist.backToDetail")}
            </Link>
          }
        />
      </div>
    );
  }

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 px-4 py-8 sm:px-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("cantusSetlist.breadcrumbHome"), to: "/" },
          { label: t("cantusSetlist.breadcrumbCantus"), to: "/cantus" },
          { label: t("cantusSetlist.tabSetlist"), to: "/cantus/setlists" },
          {
            label: source.title ?? "...",
            to: `/cantus/setlists/${setlistId}`,
          },
          { label: t("cantusSetlist.cloneTitle") },
        ]}
        title={t("cantusSetlist.cloneTitle")}
        subtitle={t("cantusSetlist.cloneSubtitle")}
        action={
          <Link
            to={`/cantus/setlists/${setlistId}`}
            className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
          >
            <ArrowLeft aria-hidden className="size-4" />
            {t("cantusSetlist.cancelCta")}
          </Link>
        }
      />

      {formError && (
        <div
          role="alert"
          className="rounded-lg border border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
        >
          {formError}
        </div>
      )}

      <Card className="flex flex-wrap items-center justify-between gap-3 p-4">
        <div className="space-y-1">
          <p className="text-xs font-medium text-muted">
            {t("cantusSetlist.cloneSourceLabel")}
          </p>
          <p className="text-sm font-semibold text-fg">{source.title}</p>
        </div>
        <div className="flex items-center gap-2">
          <Badge tone={source.orgId ? "warning" : "neutral"}>
            {source.orgName || t("cantusSetlist.parishOwnerBadge")}
          </Badge>
          <Badge tone="success">
            <span className="tabular-nums">{source.itemCount ?? 0}</span>{" "}
            {t("cantusSetlist.songUnit")}
          </Badge>
        </div>
      </Card>

      <form onSubmit={handleSubmit} className="space-y-6">
        <InductiveFormSection
          title={t("cantusSetlist.cloneSectionTitle")}
          description={t("cantusSetlist.cloneSectionDescription")}
        >
          <div className="space-y-4">
            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("cantusSetlist.cloneScopeLabel")}
              <select
                value={selectedOrgId}
                onChange={(e) => setOrgId(e.target.value)}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
              >
                {canParish && (
                  <option value={PAROKI_OPTION}>
                    {t("cantusSetlist.parishOwnerOption")}
                  </option>
                )}
                {adminOrgs.map((org) => (
                  <option key={org.id} value={org.id}>
                    {org.name}
                  </option>
                ))}
              </select>
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("cantusSetlist.titleLabel")}
              <input
                type="text"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder={t("cantusSetlist.titlePlaceholder")}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
              />
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("cantusSetlist.descriptionLabel")}
              <textarea
                rows={3}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                placeholder={t("cantusSetlist.descriptionPlaceholder")}
                className="w-full rounded-lg border border-line bg-canvas px-3.5 py-2.5 text-base text-fg placeholder:text-muted sm:text-sm"
              />
            </label>
          </div>
        </InductiveFormSection>

        <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
          <Link
            to={`/cantus/setlists/${setlistId}`}
            className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
          >
            {t("cantusSetlist.cancelCta")}
          </Link>
          <Button
            type="submit"
            disabled={cloneSetlist.isPending}
            className="h-11 w-full sm:w-auto"
          >
            <Copy aria-hidden className="size-4" />
            {cloneSetlist.isPending
              ? t("cantusSetlist.cloningCta")
              : t("cantusSetlist.cloneSubmitCta")}
          </Button>
        </div>
      </form>
    </div>
  );
}
