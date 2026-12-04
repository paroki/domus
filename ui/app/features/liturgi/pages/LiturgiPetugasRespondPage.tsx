import { ArrowLeft } from "lucide-react";
import { type FormEvent, useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams, useSearchParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { Combobox, type ComboboxOption } from "~/shared/ui/Combobox";
import { InductiveFormSection, InductivePageHeader } from "~/shared/ui/iui";
import { resolveReturnTo } from "~/shared/util/return-to";
import {
  useRespondLiturgiPetugas,
  useRespondLiturgiPetugasMember,
  useSyncLiturgiAutoRsvp,
} from "../api/actions";
import { resolveLiturgiError } from "../api/errors";
import {
  useActiveParoki,
  useLiturgiJadwal,
  useLiturgiOrgs,
  useLiturgiParokiMembers,
} from "../api/queries";
import { LiturgiScheduleContextCard } from "../components/LiturgiScheduleContextCard";
import { DEFAULT_PAROKI_TIMEZONE, deriveAutoRsvpStatus } from "../model";
import type { Route } from "./+types/LiturgiPetugasRespondPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("liturgi.petugasRespondTitle")} · Domus` }];
}

type RespondStatus = "confirmed" | "declined";
type SubstituteMode = "none" | "user" | "org" | "manual";

export default function LiturgiPetugasRespondPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { eventId = "", petugasId = "" } = useParams();
  const [searchParams] = useSearchParams();
  const returnTo = resolveReturnTo(
    searchParams.get("returnTo"),
    `/event/${eventId}?tab=petugas`,
  );
  const { data: me } = useMe();
  const parokiId = me?.activeParokiId ?? "";

  const activeParokiQuery = useActiveParoki();
  const parokiTimezone =
    activeParokiQuery.data?.timezone || DEFAULT_PAROKI_TIMEZONE;

  const scheduleQuery = useLiturgiJadwal(eventId, Boolean(parokiId));
  const schedule = scheduleQuery.data;
  const petugas = useMemo(
    () => schedule?.petugas?.find((p) => p.id === petugasId),
    [schedule?.petugas, petugasId],
  );

  const [memberSearch, setMemberSearch] = useState("");
  const membersQuery = useLiturgiParokiMembers(
    parokiId,
    memberSearch,
    Boolean(parokiId),
  );
  const orgsQuery = useLiturgiOrgs(Boolean(parokiId));
  const respondMutation = useRespondLiturgiPetugas(eventId);
  const respondMemberMutation = useRespondLiturgiPetugasMember(eventId);
  const syncAutoRsvp = useSyncLiturgiAutoRsvp(eventId);

  const isMemberOnlyMode = Boolean(
    petugas && !petugas.canRespond && petugas.canConfirmMember,
  );

  const [status, setStatus] = useState<RespondStatus>("confirmed");
  const [note, setNote] = useState("");
  const [subMode, setSubMode] = useState<SubstituteMode>("none");
  const [substituteUserId, setSubstituteUserId] = useState("");
  const [substituteOrgId, setSubstituteOrgId] = useState("");
  const [substituteName, setSubstituteName] = useState("");
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  useEffect(() => {
    if (!petugas) return;
    if (!petugas.canRespond && petugas.canConfirmMember) {
      setStatus(
        petugas.myMemberConfirmation?.status === "declined"
          ? "declined"
          : "confirmed",
      );
      setNote(petugas.myMemberConfirmation?.note ?? "");
      setSubMode("none");
      return;
    }
    setStatus(petugas.status === "declined" ? "declined" : "confirmed");
    setNote(petugas.note ?? "");
    if (petugas.substituteUserId) {
      setSubMode("user");
      setSubstituteUserId(petugas.substituteUserId);
    } else if (petugas.substituteOrgId) {
      setSubMode("org");
      setSubstituteOrgId(petugas.substituteOrgId);
    } else if (petugas.substituteName) {
      setSubMode("manual");
      setSubstituteName(petugas.substituteName);
    } else {
      setSubMode("none");
    }
  }, [petugas]);

  const members = membersQuery.data ?? [];
  const orgs = orgsQuery.data ?? [];
  const memberOptions: ComboboxOption[] = useMemo(() => {
    const base: ComboboxOption[] = members
      .filter((m) => Boolean(m.userId))
      .map((m) => ({
        value: m.userId as string,
        label: m.email ? `${m.name} (${m.email})` : (m.name ?? ""),
        keywords: m.email ?? undefined,
      }));
    if (
      petugas?.substituteUserId &&
      !base.some((o) => o.value === petugas.substituteUserId)
    ) {
      base.unshift({
        value: petugas.substituteUserId,
        label: petugas.substituteName || petugas.substituteUserId,
      });
    }
    return base;
  }, [members, petugas]);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setErrorMsg(null);

    if (!isMemberOnlyMode && status === "declined") {
      if (subMode === "user" && !substituteUserId) {
        setErrorMsg(t("liturgi.validationMemberRequired"));
        return;
      }
      if (subMode === "org" && !substituteOrgId) {
        setErrorMsg(t("liturgi.validationOrgRequired"));
        return;
      }
      if (subMode === "manual" && !substituteName.trim()) {
        setErrorMsg(t("liturgi.validationNameRequired"));
        return;
      }
    }

    try {
      if (isMemberOnlyMode) {
        await respondMemberMutation.mutateAsync({
          petugasId,
          body: {
            status,
            note: status === "declined" ? note.trim() || undefined : undefined,
          },
        });
      } else {
        await respondMutation.mutateAsync({
          petugasId,
          body: {
            status,
            note: status === "declined" ? note.trim() || undefined : undefined,
            substituteUserId:
              status === "declined" && subMode === "user"
                ? substituteUserId
                : undefined,
            substituteOrgId:
              status === "declined" && subMode === "org"
                ? substituteOrgId
                : undefined,
            substituteName:
              status === "declined" && subMode === "manual"
                ? substituteName.trim()
                : undefined,
          },
        });
      }
      if (schedule) {
        const autoRsvpStatus = deriveAutoRsvpStatus(schedule, status);
        if (autoRsvpStatus) {
          try {
            await syncAutoRsvp.mutateAsync({ status: autoRsvpStatus });
          } catch {
            setErrorMsg(t("liturgi.statusAutoRsvpFailed"));
            return;
          }
        }
      }
      navigate(returnTo, {
        state: {
          feedback: {
            tone: "success",
            message: t("liturgi.statusRespondSaved"),
          },
        },
      });
    } catch (err) {
      setErrorMsg(resolveLiturgiError(err));
    }
  }

  if (scheduleQuery.isLoading) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-8">
        <Card role="status" className="p-6">
          <p className="text-sm text-muted">{t("liturgi.loadingDetail")}</p>
        </Card>
      </div>
    );
  }

  if (scheduleQuery.isError || !schedule || !petugas) {
    return (
      <div className="mx-auto max-w-3xl space-y-4 px-4 py-8">
        <Link to={returnTo} className={`${buttonClass("outline")} h-11 w-fit`}>
          <ArrowLeft aria-hidden className="size-4" />
          {t("liturgi.backToDetail")}
        </Link>
        <Card
          role="alert"
          className="flex flex-col items-start gap-3 border-danger/30 bg-danger-bg p-4 text-sm text-danger-fg sm:flex-row sm:items-center sm:justify-between"
        >
          <span>{resolveLiturgiError(scheduleQuery.error)}</span>
          <Button
            type="button"
            variant="outline"
            onClick={() => scheduleQuery.refetch()}
            className="h-11 shrink-0 bg-surface text-fg"
          >
            {t("liturgi.retryCta")}
          </Button>
        </Card>
      </div>
    );
  }

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 px-4 py-8 sm:px-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("liturgi.breadcrumbHome"), to: "/" },
          { label: t("liturgi.breadcrumbLiturgi"), to: "/liturgi" },
          {
            label: schedule?.title ?? t("liturgi.detailTitle"),
            to: `/event/${eventId}?tab=petugas`,
          },
          { label: t("liturgi.petugasRespondTitle") },
        ]}
        title={t("liturgi.petugasRespondTitle")}
        subtitle={
          isMemberOnlyMode
            ? t("liturgi.petugasMemberRespondSubtitle")
            : t("liturgi.petugasRespondSubtitle")
        }
        action={
          <Link
            to={returnTo}
            className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
          >
            <ArrowLeft aria-hidden className="size-4" />
            {t("liturgi.backToDetail")}
          </Link>
        }
      />

      <LiturgiScheduleContextCard
        schedule={schedule}
        parokiTimezone={parokiTimezone}
        petugas={petugas}
        memberListTitle={t("liturgi.petugasMemberListTitle")}
      />

      <form onSubmit={handleSubmit} className="max-w-2xl space-y-5">
        {errorMsg && (
          <Card
            role="alert"
            className="border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
          >
            {errorMsg}
          </Card>
        )}

        <InductiveFormSection title={t("liturgi.petugasRespondStatusLabel")}>
          <div className="space-y-4">
            <div className="flex flex-col gap-2 sm:flex-row">
              <Button
                type="button"
                aria-pressed={status === "confirmed"}
                variant={status === "confirmed" ? "primary" : "outline"}
                onClick={() => setStatus("confirmed")}
                className="h-11 w-full sm:w-auto"
              >
                {isMemberOnlyMode
                  ? t("liturgi.petugasMemberConfirmCta")
                  : t("liturgi.petugasRespondReadyOption")}
              </Button>
              <Button
                type="button"
                aria-pressed={status === "declined"}
                variant={status === "declined" ? "danger" : "outline"}
                onClick={() => setStatus("declined")}
                className="h-11 w-full sm:w-auto"
              >
                {isMemberOnlyMode
                  ? t("liturgi.petugasMemberDeclineCta")
                  : t("liturgi.petugasRespondDeclineOption")}
              </Button>
            </div>

            {status === "declined" && (
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("liturgi.petugasRespondNoteLabel")}
                <textarea
                  rows={3}
                  value={note}
                  onChange={(e) => setNote(e.target.value)}
                  placeholder={t("liturgi.petugasRespondNotePlaceholder")}
                  className="w-full rounded-lg border border-line bg-canvas px-3.5 py-2.5 text-base text-fg placeholder:text-muted sm:text-sm"
                />
              </label>
            )}
          </div>
        </InductiveFormSection>

        {!isMemberOnlyMode && status === "declined" && (
          <InductiveFormSection
            title={t("liturgi.petugasSubstituteSectionTitle")}
          >
            <div className="space-y-4">
              <div className="flex flex-col gap-2 sm:flex-row sm:flex-wrap">
                {(
                  [
                    { key: "none", label: t("liturgi.petugasSubstituteNone") },
                    { key: "user", label: t("liturgi.petugasModeUser") },
                    { key: "org", label: t("liturgi.petugasModeOrg") },
                    { key: "manual", label: t("liturgi.petugasModeManual") },
                  ] as const
                ).map((item) => (
                  <Button
                    key={item.key}
                    type="button"
                    aria-pressed={subMode === item.key}
                    variant={subMode === item.key ? "primary" : "outline"}
                    onClick={() => setSubMode(item.key)}
                    className="h-11 w-full sm:w-auto"
                  >
                    {item.label}
                  </Button>
                ))}
              </div>

              {subMode === "user" && (
                <div className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                  <label htmlFor="respond-substitute-combobox">
                    {t("liturgi.petugasModeUser")}
                  </label>
                  <Combobox
                    id="respond-substitute-combobox"
                    value={substituteUserId}
                    options={memberOptions}
                    onChange={setSubstituteUserId}
                    onQueryChange={setMemberSearch}
                    placeholder={t("liturgi.petugasSelectMember")}
                    loading={membersQuery.isFetching}
                  />
                </div>
              )}

              {subMode === "org" && (
                <select
                  value={substituteOrgId}
                  onChange={(e) => setSubstituteOrgId(e.target.value)}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                >
                  <option value="">{t("liturgi.petugasSelectOrg")}</option>
                  {orgs.map((o) => (
                    <option key={o.id} value={o.id}>
                      {o.name}
                    </option>
                  ))}
                </select>
              )}

              {subMode === "manual" && (
                <input
                  type="text"
                  value={substituteName}
                  onChange={(e) => setSubstituteName(e.target.value)}
                  placeholder={t("liturgi.petugasFieldManualPlaceholder")}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
                />
              )}
            </div>
          </InductiveFormSection>
        )}

        <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
          <Link
            to={returnTo}
            className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
          >
            {t("liturgi.ministriesCancel")}
          </Link>
          <Button
            type="submit"
            disabled={
              respondMutation.isPending || respondMemberMutation.isPending
            }
            className="h-11 w-full sm:w-auto"
          >
            {respondMutation.isPending || respondMemberMutation.isPending
              ? t("liturgi.creating")
              : t("liturgi.petugasRespondSubmit")}
          </Button>
        </div>
      </form>
    </div>
  );
}
