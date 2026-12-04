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
  useCreateDaftarLagu,
  useUpdateDaftarLagu,
  useUpdateEventDaftarLagu,
} from "../api/actions";
import { resolveDaftarLaguError } from "../api/errors";
import { useDaftarLaguDetail, useDaftarLaguOrgs } from "../api/queries";
import { canCreateParishDaftarLagu } from "../model";

const PAROKI_OPTION = "__PAROKI__";

export function meta() {
  return [{ title: `${i18n.t("daftarLagu.formMetaTitle")} · Domus` }];
}

export default function DaftarLaguFormPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { daftarLaguId } = useParams();
  const [searchParams] = useSearchParams();
  const isEdit = Boolean(daftarLaguId);
  const linkedEventId = searchParams.get("eventId")?.trim() ?? "";

  const { data: me, isLoading: meLoading } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const detailQuery = useDaftarLaguDetail(daftarLaguId, isEdit && hasParish);
  const existing = detailQuery.data;

  const orgsQuery = useDaftarLaguOrgs(hasParish);
  const adminOrgs = (orgsQuery.data ?? []).filter((o) => o.myRole === "admin");
  const canParish = canCreateParishDaftarLagu(me?.roles);
  const canCreate = canParish || adminOrgs.length > 0;

  const [orgId, setOrgId] = useState("");
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [linkToEvent, setLinkToEvent] = useState(Boolean(linkedEventId));
  const [formError, setFormError] = useState<string | null>(null);

  const createDaftarLagu = useCreateDaftarLagu();
  const updateDaftarLagu = useUpdateDaftarLagu(daftarLaguId ?? "");
  const attachToEvent = useUpdateEventDaftarLagu(linkedEventId);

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
      setFormError(t("daftarLagu.validationTitleRequired"));
      return;
    }

    try {
      if (isEdit && daftarLaguId) {
        const trimmedDesc = description.trim();
        await updateDaftarLagu.mutateAsync({
          title: trimmedTitle,
          description: trimmedDesc || undefined,
          clearDescription:
            !trimmedDesc && existing?.description ? true : undefined,
        });
        navigate(`/daftar-lagu/${daftarLaguId}`, { replace: true });
        return;
      }

      if (!selectedOrgId) {
        setFormError(t("daftarLagu.validationOwnerRequired"));
        return;
      }

      const created = await createDaftarLagu.mutateAsync({
        orgId: isParishOwner ? undefined : selectedOrgId,
        title: trimmedTitle,
        description: description.trim() || undefined,
      });

      if (created?.id && linkedEventId && linkToEvent) {
        await attachToEvent.mutateAsync({ daftarLaguId: created.id });
        navigate(`/event/${linkedEventId}?tab=daftar-lagu`, { replace: true });
        return;
      }

      navigate(created?.id ? `/daftar-lagu/${created.id}` : "/daftar-lagu", {
        replace: true,
      });
    } catch (err) {
      setFormError(resolveDaftarLaguError(err));
    }
  }

  if (!meLoading && !hasParish) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-8 sm:px-6">
        <InductiveEmptyState
          icon={ListMusic}
          title={t("daftarLagu.noParishTitle")}
          description={t("daftarLagu.noParishDescription")}
        />
      </div>
    );
  }

  if (isEdit && detailQuery.isLoading) {
    return (
      <div
        role="status"
        aria-label={t("daftarLagu.loadingDetail")}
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
            ? resolveDaftarLaguError(detailQuery.error)
            : t("daftarLagu.notFound")}
        </Card>
      </div>
    );
  }

  if (!isEdit && !orgsQuery.isLoading && !canCreate) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-8 sm:px-6">
        <InductiveEmptyState
          icon={ListMusic}
          title={t("daftarLagu.forbiddenTitle")}
          description={t("daftarLagu.forbiddenDescription")}
          action={
            <Link to="/daftar-lagu" className={buttonClass("outline")}>
              {t("daftarLagu.backToList")}
            </Link>
          }
        />
      </div>
    );
  }

  const pending =
    createDaftarLagu.isPending ||
    updateDaftarLagu.isPending ||
    attachToEvent.isPending;

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 px-4 py-8 sm:px-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("daftarLagu.breadcrumbHome"), to: "/" },
          { label: t("daftarLagu.title"), to: "/daftar-lagu" },
          ...(isEdit && daftarLaguId
            ? [
                {
                  label: existing?.title ?? "...",
                  to: `/daftar-lagu/${daftarLaguId}`,
                },
              ]
            : []),
          {
            label: isEdit
              ? t("daftarLagu.editTitle")
              : t("daftarLagu.createTitle"),
          },
        ]}
        title={isEdit ? t("daftarLagu.editTitle") : t("daftarLagu.createTitle")}
        subtitle={
          isEdit ? t("daftarLagu.editSubtitle") : t("daftarLagu.createSubtitle")
        }
        action={
          <Link
            to={
              isEdit && daftarLaguId
                ? `/daftar-lagu/${daftarLaguId}`
                : linkedEventId
                  ? `/event/${linkedEventId}?tab=daftar-lagu`
                  : "/daftar-lagu"
            }
            className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
          >
            <ArrowLeft aria-hidden className="size-4" />
            {t("daftarLagu.cancelCta")}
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
          title={t("daftarLagu.formSectionTitle")}
          description={t("daftarLagu.formSectionDescription")}
        >
          <div className="space-y-4">
            {!isEdit && (
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("daftarLagu.ownerLabel")}
                <select
                  value={selectedOrgId}
                  onChange={(e) => setOrgId(e.target.value)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
                >
                  {canParish && (
                    <option value={PAROKI_OPTION}>
                      {t("daftarLagu.parishOwnerOption")}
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
              {t("daftarLagu.titleLabel")}
              <input
                type="text"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder={t("daftarLagu.titlePlaceholder")}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
                required
              />
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("daftarLagu.descriptionLabel")}
              <textarea
                rows={3}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                placeholder={t("daftarLagu.descriptionPlaceholder")}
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
                {t("daftarLagu.linkToEventCheckbox")}
              </label>
            )}
          </div>
        </InductiveFormSection>

        <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
          <Link
            to={
              isEdit && daftarLaguId
                ? `/daftar-lagu/${daftarLaguId}`
                : linkedEventId
                  ? `/event/${linkedEventId}?tab=daftar-lagu`
                  : "/daftar-lagu"
            }
            className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
          >
            {t("daftarLagu.cancelCta")}
          </Link>
          <Button
            type="submit"
            disabled={pending}
            className="h-11 w-full sm:w-auto"
          >
            {pending
              ? t("daftarLagu.savingCta")
              : isEdit
                ? t("daftarLagu.saveChangesCta")
                : t("daftarLagu.createSubmitCta")}
          </Button>
        </div>
      </form>
    </div>
  );
}
