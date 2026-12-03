import { ArrowLeft, ListMusic } from "lucide-react";
import { type FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams, useSearchParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import {
  InductiveEmptyState,
  InductiveFormSection,
  InductivePageHeader,
} from "~/shared/ui/iui";
import {
  useCreateSetlist,
  useUpdateEventSetlist,
  useUpdateSetlist,
} from "../api/actions";
import { resolveSetlistError } from "../api/errors";
import { useSetlistDetail, useSetlistOrgs } from "../api/queries";
import { canCreateParishSetlist } from "../model";

const PAROKI_OPTION = "__PAROKI__";

export function meta() {
  return [{ title: `${i18n.t("setlist.formMetaTitle")} · Domus` }];
}

export default function SetlistFormPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { setlistId } = useParams();
  const [searchParams] = useSearchParams();
  const isEdit = Boolean(setlistId);
  const linkedEventId = searchParams.get("eventId")?.trim() ?? "";

  const { data: me, isLoading: meLoading } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const detailQuery = useSetlistDetail(setlistId, isEdit && hasParish);
  const existing = detailQuery.data;

  const orgsQuery = useSetlistOrgs(hasParish);
  const adminOrgs = (orgsQuery.data ?? []).filter((o) => o.myRole === "admin");
  const canParish = canCreateParishSetlist(me?.roles);
  const canCreate = canParish || adminOrgs.length > 0;

  const [orgId, setOrgId] = useState("");
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [linkToEvent, setLinkToEvent] = useState(Boolean(linkedEventId));
  const [formError, setFormError] = useState<string | null>(null);

  const createSetlist = useCreateSetlist();
  const updateSetlist = useUpdateSetlist(setlistId ?? "");
  const attachToEvent = useUpdateEventSetlist(linkedEventId);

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
      setFormError(t("setlist.validationTitleRequired"));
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
        navigate(`/setlist/${setlistId}`, { replace: true });
        return;
      }

      if (!selectedOrgId) {
        setFormError(t("setlist.validationOwnerRequired"));
        return;
      }

      const created = await createSetlist.mutateAsync({
        orgId: isParishOwner ? undefined : selectedOrgId,
        title: trimmedTitle,
        description: description.trim() || undefined,
      });

      if (created?.id && linkedEventId && linkToEvent) {
        await attachToEvent.mutateAsync({ setlistId: created.id });
        navigate(`/event/${linkedEventId}?tab=setlist`, { replace: true });
        return;
      }

      navigate(created?.id ? `/setlist/${created.id}` : "/setlist", {
        replace: true,
      });
    } catch (err) {
      setFormError(resolveSetlistError(err));
    }
  }

  if (!meLoading && !hasParish) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-8 sm:px-6">
        <InductiveEmptyState
          icon={ListMusic}
          title={t("setlist.noParishTitle")}
          description={t("setlist.noParishDescription")}
        />
      </div>
    );
  }

  if (isEdit && detailQuery.isLoading) {
    return (
      <div
        role="status"
        aria-label={t("setlist.loadingDetail")}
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
            ? resolveSetlistError(detailQuery.error)
            : t("setlist.notFound")}
        </Card>
      </div>
    );
  }

  if (!isEdit && !orgsQuery.isLoading && !canCreate) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-8 sm:px-6">
        <InductiveEmptyState
          icon={ListMusic}
          title={t("setlist.forbiddenTitle")}
          description={t("setlist.forbiddenDescription")}
          action={
            <Link to="/setlist" className={buttonClass("outline")}>
              {t("setlist.backToList")}
            </Link>
          }
        />
      </div>
    );
  }

  const pending =
    createSetlist.isPending ||
    updateSetlist.isPending ||
    attachToEvent.isPending;

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 px-4 py-8 sm:px-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("setlist.breadcrumbHome"), to: "/" },
          { label: t("setlist.title"), to: "/setlist" },
          ...(isEdit && setlistId
            ? [{ label: existing?.title ?? "...", to: `/setlist/${setlistId}` }]
            : []),
          {
            label: isEdit ? t("setlist.editTitle") : t("setlist.createTitle"),
          },
        ]}
        title={isEdit ? t("setlist.editTitle") : t("setlist.createTitle")}
        subtitle={
          isEdit ? t("setlist.editSubtitle") : t("setlist.createSubtitle")
        }
        action={
          <Link
            to={
              isEdit && setlistId
                ? `/setlist/${setlistId}`
                : linkedEventId
                  ? `/event/${linkedEventId}?tab=setlist`
                  : "/setlist"
            }
            className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
          >
            <ArrowLeft aria-hidden className="size-4" />
            {t("setlist.cancelCta")}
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
          title={t("setlist.formSectionTitle")}
          description={t("setlist.formSectionDescription")}
        >
          <div className="space-y-4">
            {!isEdit && (
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("setlist.ownerLabel")}
                <select
                  value={selectedOrgId}
                  onChange={(e) => setOrgId(e.target.value)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
                >
                  {canParish && (
                    <option value={PAROKI_OPTION}>
                      {t("setlist.parishOwnerOption")}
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
              {t("setlist.titleLabel")}
              <input
                type="text"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder={t("setlist.titlePlaceholder")}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
                required
              />
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("setlist.descriptionLabel")}
              <textarea
                rows={3}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                placeholder={t("setlist.descriptionPlaceholder")}
                className="w-full rounded-lg border border-line bg-canvas px-3.5 py-2.5 text-base text-fg placeholder:text-muted sm:text-sm"
              />
            </label>

            {!isEdit && linkedEventId && (
              <label className="flex min-h-11 cursor-pointer items-center gap-3 text-sm text-fg">
                <input
                  type="checkbox"
                  checked={linkToEvent}
                  onChange={(e) => setLinkToEvent(e.target.checked)}
                  className="size-4 rounded border-line"
                />
                {t("setlist.linkToEventCheckbox")}
              </label>
            )}
          </div>
        </InductiveFormSection>

        <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
          <Link
            to={
              isEdit && setlistId
                ? `/setlist/${setlistId}`
                : linkedEventId
                  ? `/event/${linkedEventId}?tab=setlist`
                  : "/setlist"
            }
            className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
          >
            {t("setlist.cancelCta")}
          </Link>
          <Button
            type="submit"
            disabled={pending}
            className="h-11 w-full sm:w-auto"
          >
            {pending
              ? t("setlist.savingCta")
              : isEdit
                ? t("setlist.saveChangesCta")
                : t("setlist.createSubmitCta")}
          </Button>
        </div>
      </form>
    </div>
  );
}
