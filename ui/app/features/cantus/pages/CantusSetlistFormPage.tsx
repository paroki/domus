import { ArrowLeft, ListMusic } from "lucide-react";
import { type FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import {
  InductiveEmptyState,
  InductiveFormSection,
  InductivePageHeader,
} from "~/shared/ui/iui";
import { useCreateCantusSetlist, useUpdateCantusSetlist } from "../api/actions";
import { resolveCantusErrorMessage } from "../api/errors";
import { useCantusSetlistDetail, useCantusSetlistOrgs } from "../api/queries";
import { canCreateParishSetlist } from "../model";

const PAROKI_OPTION = "__PAROKI__";

export function meta() {
  return [{ title: `${i18n.t("cantusSetlist.formMetaTitle")} · Domus` }];
}

export default function CantusSetlistFormPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { setlistId } = useParams();
  const isEdit = Boolean(setlistId);

  const { data: me, isLoading: meLoading } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const detailQuery = useCantusSetlistDetail(setlistId, isEdit && hasParish);
  const existing = detailQuery.data;

  const orgsQuery = useCantusSetlistOrgs(hasParish);
  const adminOrgs = (orgsQuery.data ?? []).filter((o) => o.myRole === "admin");
  const canParish = canCreateParishSetlist(me?.roles);
  const canCreate = canParish || adminOrgs.length > 0;

  const [orgId, setOrgId] = useState("");
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  const createSetlist = useCreateCantusSetlist();
  const updateSetlist = useUpdateCantusSetlist(setlistId ?? "");

  useEffect(() => {
    if (isEdit && existing) {
      setTitle(existing.title ?? "");
      setDescription(existing.description ?? "");
    }
  }, [isEdit, existing]);

  const selectedOrgId =
    orgId || (canParish ? PAROKI_OPTION : adminOrgs[0]?.id || "");
  const isParishOwner = selectedOrgId === PAROKI_OPTION;

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setFormError(null);

    const trimmedTitle = title.trim();
    if (!trimmedTitle) {
      setFormError(t("cantusSetlist.validationTitleRequired"));
      return;
    }

    try {
      if (isEdit && setlistId) {
        const trimmedDesc = description.trim();
        await updateSetlist.mutateAsync({
          title: trimmedTitle,
          description: trimmedDesc || undefined,
          clearDescription:
            !trimmedDesc && existing?.description ? true : undefined,
        });
        navigate(`/cantus/setlists/${setlistId}`, { replace: true });
        return;
      }

      if (!selectedOrgId) {
        setFormError(t("cantusSetlist.validationOwnerRequired"));
        return;
      }

      const created = await createSetlist.mutateAsync({
        orgId: isParishOwner ? undefined : selectedOrgId,
        title: trimmedTitle,
        description: description.trim() || undefined,
      });

      navigate(
        created?.id ? `/cantus/setlists/${created.id}` : "/cantus/setlists",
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

  if (isEdit && detailQuery.isLoading) {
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

  if (isEdit && (detailQuery.isError || !existing)) {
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

  if (!isEdit && !orgsQuery.isLoading && !canCreate) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-8 sm:px-6">
        <InductiveEmptyState
          icon={ListMusic}
          title={t("cantusSetlist.forbiddenTitle")}
          description={t("cantusSetlist.forbiddenDescription")}
          action={
            <Link to="/cantus/setlists" className={buttonClass("outline")}>
              {t("cantusSetlist.backToList")}
            </Link>
          }
        />
      </div>
    );
  }

  const pending = createSetlist.isPending || updateSetlist.isPending;
  const cancelTo =
    isEdit && setlistId ? `/cantus/setlists/${setlistId}` : "/cantus/setlists";

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 px-4 py-8 sm:px-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("cantusSetlist.breadcrumbHome"), to: "/" },
          { label: t("cantusSetlist.breadcrumbCantus"), to: "/cantus" },
          { label: t("cantusSetlist.tabSetlist"), to: "/cantus/setlists" },
          ...(isEdit && setlistId
            ? [
                {
                  label: existing?.title ?? "...",
                  to: `/cantus/setlists/${setlistId}`,
                },
              ]
            : []),
          {
            label: isEdit
              ? t("cantusSetlist.editTitle")
              : t("cantusSetlist.createTitle"),
          },
        ]}
        title={
          isEdit ? t("cantusSetlist.editTitle") : t("cantusSetlist.createTitle")
        }
        subtitle={
          isEdit
            ? t("cantusSetlist.editSubtitle")
            : t("cantusSetlist.createSubtitle")
        }
        action={
          <Link
            to={cancelTo}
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

      <form onSubmit={handleSubmit} className="space-y-6">
        <InductiveFormSection
          title={t("cantusSetlist.formSectionTitle")}
          description={t("cantusSetlist.formSectionDescription")}
        >
          <div className="space-y-4">
            {!isEdit && (
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("cantusSetlist.ownerLabel")}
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
            )}

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("cantusSetlist.titleLabel")}
              <input
                type="text"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder={t("cantusSetlist.titlePlaceholder")}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
                required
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
            to={cancelTo}
            className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
          >
            {t("cantusSetlist.cancelCta")}
          </Link>
          <Button
            type="submit"
            disabled={pending}
            className="h-11 w-full sm:w-auto"
          >
            {pending
              ? t("cantusSetlist.savingCta")
              : isEdit
                ? t("cantusSetlist.saveChangesCta")
                : t("cantusSetlist.createSubmitCta")}
          </Button>
        </div>
      </form>
    </div>
  );
}
