import { Pencil, Trash2 } from "lucide-react";
import { type FormEvent, useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Badge } from "~/shared/ui/Badge";
import { Button } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { resolveOrgError } from "../api/errors";
import type {
  LingkunganResponse,
  OrganizationResponse,
  UpdateOrganizationRequest,
  WilayahResponse,
} from "../api/types";
import { jenisLabel, ORG_JENIS, type OrgJenis } from "../model";
import { OrgMediaUploadButton } from "./OrgMediaUploadButton";

const UUID_NIL = "00000000-0000-0000-0000-000000000000";

function formatOrgTimestamp(iso?: string): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return new Intl.DateTimeFormat("id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(d);
}

interface OrgProfileSectionProps {
  org: OrganizationResponse;
  parentOptions?: OrganizationResponse[];
  wilayahOptions?: WilayahResponse[];
  lingkunganOptions?: LingkunganResponse[];
  parokiName?: string;
  canManageOrg: boolean;
  isSaving: boolean;
  onSave: (body: UpdateOrganizationRequest) => Promise<unknown>;
  onError: (msg: string | null) => void;
}

export function OrgProfileSection({
  org,
  parentOptions = [],
  wilayahOptions = [],
  lingkunganOptions = [],
  parokiName,
  canManageOrg,
  isSaving,
  onSave,
  onError,
}: OrgProfileSectionProps) {
  const { t } = useTranslation();
  const headingId = useId();

  const [editing, setEditing] = useState(false);
  const [editCode, setEditCode] = useState("");
  const [editSlug, setEditSlug] = useState("");
  const [editName, setEditName] = useState("");
  const [editJenis, setEditJenis] = useState<OrgJenis>("komunitas");
  const [editParentId, setEditParentId] = useState("");
  const [editWilayahId, setEditWilayahId] = useState("");
  const [editLingkunganId, setEditLingkunganId] = useState("");
  const [editDesc, setEditDesc] = useState("");
  const [editActive, setEditActive] = useState(true);
  const [editLogoS3Key, setEditLogoS3Key] = useState("");
  const [editLogoPreviewUrl, setEditLogoPreviewUrl] = useState("");
  const [editCoverS3Key, setEditCoverS3Key] = useState("");
  const [editCoverPreviewUrl, setEditCoverPreviewUrl] = useState("");

  const selectableParents = useMemo(
    () => parentOptions.filter((o) => o.id && o.id !== org.id),
    [parentOptions, org.id],
  );

  const resolvedParent = useMemo(
    () => parentOptions.find((o) => o.id === org.parentId),
    [parentOptions, org.parentId],
  );
  const resolvedWilayah = useMemo(
    () => wilayahOptions.find((w) => w.id === org.wilayahId),
    [wilayahOptions, org.wilayahId],
  );
  const resolvedLingkungan = useMemo(
    () => lingkunganOptions.find((l) => l.id === org.lingkunganId),
    [lingkunganOptions, org.lingkunganId],
  );

  function startEdit() {
    setEditCode(org.code != null ? String(org.code) : "");
    setEditSlug(org.slug ?? "");
    setEditName(org.name ?? "");
    setEditJenis((org.jenis as OrgJenis) || "komunitas");
    setEditParentId(org.parentId ?? "");
    setEditWilayahId(org.wilayahId ?? "");
    setEditLingkunganId(org.lingkunganId ?? "");
    setEditDesc(org.description ?? "");
    setEditActive(org.active ?? true);
    setEditLogoS3Key(org.logoS3Key ?? "");
    setEditLogoPreviewUrl(org.logoUrl ?? "");
    setEditCoverS3Key(org.coverS3Key ?? "");
    setEditCoverPreviewUrl(org.coverUrl ?? "");
    setEditing(true);
  }

  async function handleSaveOrg(e: FormEvent) {
    e.preventDefault();
    onError(null);
    const codeNum = Number(editCode);
    if (!Number.isInteger(codeNum) || codeNum <= 0) {
      onError(t("org.invalidCodeError"));
      return;
    }

    const body: UpdateOrganizationRequest = {
      code: codeNum,
      slug: editSlug.trim(),
      name: editName.trim(),
      jenis: editJenis,
      description: editDesc.trim(),
      active: editActive,
    };

    if (editParentId !== (org.parentId ?? "")) {
      body.parentId = editParentId || UUID_NIL;
    }
    if (editWilayahId !== (org.wilayahId ?? "")) {
      body.wilayahId = editWilayahId || UUID_NIL;
    }
    if (editLingkunganId !== (org.lingkunganId ?? "")) {
      body.lingkunganId = editLingkunganId || UUID_NIL;
    }
    if (editLogoS3Key !== (org.logoS3Key ?? "")) {
      body.logoS3Key = editLogoS3Key;
    }
    if (editCoverS3Key !== (org.coverS3Key ?? "")) {
      body.coverS3Key = editCoverS3Key;
    }

    try {
      await onSave(body);
      setEditing(false);
    } catch (err) {
      onError(resolveOrgError(err));
    }
  }

  return (
    <section aria-labelledby={headingId}>
      <Card className="p-4 sm:p-6">
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-line pb-4">
          <h2 id={headingId} className="text-lg font-semibold text-fg">
            {t("org.profileTitle")}
          </h2>

          {canManageOrg && !editing && (
            <Button
              variant="outline"
              onClick={startEdit}
              aria-label={`${t("org.editAction")} ${org.name ?? ""}`}
              className="min-h-11 w-full sm:min-h-10 sm:w-auto"
            >
              <Pencil aria-hidden className="size-4" />
              {t("org.editAction")}
            </Button>
          )}
        </div>

        {!editing ? (
          <div className="mt-4 flex flex-col gap-5">
            <div>
              <h3 className="mb-3 text-sm font-semibold text-fg">
                {t("org.sectionIdentity")}
              </h3>
              <dl className="grid gap-3.5 sm:grid-cols-2">
                <div className="sm:col-span-2">
                  <dt className="text-xs font-medium text-muted">
                    {t("org.fieldName")}
                  </dt>
                  <dd className="mt-1 text-sm font-medium text-fg">
                    {org.name}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs font-medium text-muted">
                    {t("org.fieldCode")}
                  </dt>
                  <dd className="mt-1 font-mono text-sm tabular-nums text-fg">
                    {org.code}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs font-medium text-muted">
                    {t("org.fieldSlug")}
                  </dt>
                  <dd className="mt-1 break-all font-mono text-sm text-fg">
                    {org.slug}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs font-medium text-muted">
                    {t("org.fieldKind")}
                  </dt>
                  <dd className="mt-1 text-sm text-fg">
                    {jenisLabel(org.jenis ?? "")}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs font-medium text-muted">
                    {t("org.fieldStatus")}
                  </dt>
                  <dd className="mt-1">
                    <Badge tone={org.active ? "success" : "neutral"}>
                      {org.active
                        ? t("org.statusActive")
                        : t("org.statusInactive")}
                    </Badge>
                  </dd>
                </div>
                <div className="sm:col-span-2">
                  <dt className="text-xs font-medium text-muted">
                    {t("org.fieldDescription")}
                  </dt>
                  <dd className="mt-1 whitespace-pre-line text-sm text-fg">
                    {org.description || "—"}
                  </dd>
                </div>
                {(org.logoUrl || org.coverUrl) && (
                  <>
                    <div>
                      <dt className="text-xs font-medium text-muted">
                        {t("org.fieldLogo")}
                      </dt>
                      <dd className="mt-1.5">
                        {org.logoUrl ? (
                          <img
                            src={org.logoUrl}
                            alt={`${org.name} logo`}
                            className="size-16 rounded-lg border border-line object-cover"
                          />
                        ) : (
                          "—"
                        )}
                      </dd>
                    </div>
                    <div>
                      <dt className="text-xs font-medium text-muted">
                        {t("org.fieldCover")}
                      </dt>
                      <dd className="mt-1.5">
                        {org.coverUrl ? (
                          <img
                            src={org.coverUrl}
                            alt={`${org.name} cover`}
                            className="h-16 w-32 rounded-lg border border-line object-cover"
                          />
                        ) : (
                          "—"
                        )}
                      </dd>
                    </div>
                  </>
                )}
              </dl>
            </div>

            <div className="border-t border-line pt-4">
              <h3 className="mb-3 text-sm font-semibold text-fg">
                {t("org.sectionHierarchy")}
              </h3>
              <dl className="grid gap-3.5 sm:grid-cols-2">
                <div className="sm:col-span-2">
                  <dt className="text-xs font-medium text-muted">
                    {t("org.fieldParentOrg")}
                  </dt>
                  <dd className="mt-1 text-sm text-fg">
                    {org.parentId ? (
                      <Link
                        to={`/org/${org.parentId}`}
                        className="font-medium text-primary underline-offset-4 hover:underline"
                      >
                        {resolvedParent
                          ? `${resolvedParent.name} (${resolvedParent.code})`
                          : org.parentId}
                      </Link>
                    ) : (
                      "—"
                    )}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs font-medium text-muted">
                    {t("org.fieldWilayah")}
                  </dt>
                  <dd className="mt-1 text-sm text-fg">
                    {org.wilayahId
                      ? resolvedWilayah
                        ? `${resolvedWilayah.nama} (${resolvedWilayah.kode})`
                        : org.wilayahId
                      : "—"}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs font-medium text-muted">
                    {t("org.fieldLingkungan")}
                  </dt>
                  <dd className="mt-1 text-sm text-fg">
                    {org.lingkunganId
                      ? resolvedLingkungan
                        ? `${resolvedLingkungan.nama} (${resolvedLingkungan.kode})`
                        : org.lingkunganId
                      : "—"}
                  </dd>
                </div>
              </dl>
            </div>

            <div className="border-t border-line pt-4">
              <h3 className="mb-3 text-sm font-semibold text-fg">
                {t("org.sectionMetadata")}
              </h3>
              <dl className="grid gap-3.5 sm:grid-cols-2">
                <div>
                  <dt className="text-xs font-medium text-muted">
                    {t("org.fieldMyRole")}
                  </dt>
                  <dd className="mt-1">
                    {org.myRole === "admin" ? (
                      <Badge tone="warning">{t("org.orgAdminBadge")}</Badge>
                    ) : org.myRole === "member" ? (
                      <Badge tone="success">{t("org.orgMemberBadge")}</Badge>
                    ) : (
                      <span className="text-sm text-muted">
                        {t("org.notMember")}
                      </span>
                    )}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs font-medium text-muted">
                    {t("org.fieldParoki")}
                  </dt>
                  <dd className="mt-1 text-sm text-fg">
                    {parokiName ? (
                      <span>{parokiName}</span>
                    ) : (
                      <span className="break-all font-mono text-xs">
                        {org.parokiId}
                      </span>
                    )}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs font-medium text-muted">
                    {t("org.fieldCreatedAt")}
                  </dt>
                  <dd className="mt-1 text-xs tabular-nums text-fg">
                    {formatOrgTimestamp(org.createdAt)}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs font-medium text-muted">
                    {t("org.fieldUpdatedAt")}
                  </dt>
                  <dd className="mt-1 text-xs tabular-nums text-fg">
                    {formatOrgTimestamp(org.updatedAt)}
                  </dd>
                </div>
                <div className="sm:col-span-2">
                  <dt className="text-xs font-medium text-muted">
                    {t("org.fieldOrgId")}
                  </dt>
                  <dd className="mt-1 break-all font-mono text-xs tabular-nums text-muted">
                    {org.id}
                  </dd>
                </div>
              </dl>
            </div>
          </div>
        ) : (
          <form
            onSubmit={handleSaveOrg}
            className="mt-4 grid gap-4 sm:grid-cols-2"
          >
            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg sm:col-span-2">
              {t("org.fieldName")}
              <input
                type="text"
                required
                value={editName}
                onChange={(e) => setEditName(e.target.value)}
                className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
              />
            </label>
            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("org.fieldCode")}
              <input
                type="number"
                min={1}
                required
                value={editCode}
                onChange={(e) => setEditCode(e.target.value)}
                className="h-11 rounded-lg border border-line bg-canvas px-3.5 font-mono text-base tabular-nums text-fg sm:text-sm"
              />
            </label>
            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("org.fieldSlug")}
              <input
                type="text"
                required
                value={editSlug}
                onChange={(e) => setEditSlug(e.target.value)}
                className="h-11 rounded-lg border border-line bg-canvas px-3.5 font-mono text-base text-fg sm:text-sm"
              />
            </label>
            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg sm:col-span-2">
              {t("org.fieldKind")}
              <select
                value={editJenis}
                onChange={(e) => setEditJenis(e.target.value as OrgJenis)}
                className="h-11 rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
              >
                {ORG_JENIS.map((j) => (
                  <option key={j.value} value={j.value}>
                    {j.label}
                  </option>
                ))}
              </select>
            </label>
            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg sm:col-span-2">
              {t("org.fieldParentOrg")}
              <select
                value={editParentId}
                onChange={(e) => setEditParentId(e.target.value)}
                className="h-11 rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
              >
                <option value="">{t("org.noParentOrg")}</option>
                {selectableParents.map((o) => (
                  <option key={o.id} value={o.id}>
                    {o.name} ({o.code})
                  </option>
                ))}
              </select>
            </label>
            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("org.fieldWilayah")}
              <select
                value={editWilayahId}
                onChange={(e) => setEditWilayahId(e.target.value)}
                className="h-11 rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
              >
                <option value="">{t("org.noWilayah")}</option>
                {wilayahOptions.map((w) => (
                  <option key={w.id} value={w.id}>
                    {w.nama} ({w.kode})
                  </option>
                ))}
              </select>
            </label>
            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("org.fieldLingkungan")}
              <select
                value={editLingkunganId}
                onChange={(e) => setEditLingkunganId(e.target.value)}
                className="h-11 rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
              >
                <option value="">{t("org.noLingkungan")}</option>
                {lingkunganOptions.map((l) => (
                  <option key={l.id} value={l.id}>
                    {l.nama} ({l.kode})
                  </option>
                ))}
              </select>
            </label>
            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg sm:col-span-2">
              {t("org.fieldDescription")}
              <textarea
                rows={3}
                value={editDesc}
                onChange={(e) => setEditDesc(e.target.value)}
                className="min-h-22 rounded-lg border border-line bg-canvas px-3.5 py-2.5 text-base text-fg sm:text-sm"
              />
            </label>
            <div className="flex flex-col gap-2">
              <span className="text-sm font-medium text-fg">
                {t("org.fieldLogo")}
              </span>
              {editLogoPreviewUrl && (
                <div className="flex items-center gap-3">
                  <img
                    src={editLogoPreviewUrl}
                    alt={`${org.name} logo`}
                    className="size-16 rounded-lg border border-line object-cover"
                  />
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => {
                      setEditLogoS3Key("");
                      setEditLogoPreviewUrl("");
                    }}
                  >
                    <Trash2 aria-hidden className="size-4" />
                    {t("org.removeImage")}
                  </Button>
                </div>
              )}
              <OrgMediaUploadButton
                orgId={org.id ?? ""}
                kind="logo"
                label={t("org.uploadLogo")}
                disabled={isSaving || !org.id}
                onUploaded={(res) => {
                  setEditLogoS3Key(res.s3Key ?? "");
                  setEditLogoPreviewUrl(res.viewUrl ?? "");
                  onError(null);
                }}
                onError={(msg) => onError(msg)}
              />
              <span className="text-xs text-muted">{t("org.imageHint")}</span>
            </div>
            <div className="flex flex-col gap-2">
              <span className="text-sm font-medium text-fg">
                {t("org.fieldCover")}
              </span>
              {editCoverPreviewUrl && (
                <div className="flex items-center gap-3">
                  <img
                    src={editCoverPreviewUrl}
                    alt={`${org.name} cover`}
                    className="h-16 w-32 rounded-lg border border-line object-cover"
                  />
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => {
                      setEditCoverS3Key("");
                      setEditCoverPreviewUrl("");
                    }}
                  >
                    <Trash2 aria-hidden className="size-4" />
                    {t("org.removeImage")}
                  </Button>
                </div>
              )}
              <OrgMediaUploadButton
                orgId={org.id ?? ""}
                kind="cover"
                label={t("org.uploadCover")}
                disabled={isSaving || !org.id}
                onUploaded={(res) => {
                  setEditCoverS3Key(res.s3Key ?? "");
                  setEditCoverPreviewUrl(res.viewUrl ?? "");
                  onError(null);
                }}
                onError={(msg) => onError(msg)}
              />
              <span className="text-xs text-muted">{t("org.imageHint")}</span>
            </div>
            <label className="flex min-h-11 cursor-pointer items-center gap-2.5 text-sm font-medium text-fg sm:col-span-2">
              <input
                type="checkbox"
                checked={editActive}
                onChange={(e) => setEditActive(e.target.checked)}
                className="size-4 accent-primary"
              />
              {t("org.fieldActiveOrg")}
            </label>
            <div className="flex flex-col-reverse gap-2 sm:col-span-2 sm:flex-row sm:justify-end">
              <Button
                variant="outline"
                onClick={() => setEditing(false)}
                className="w-full sm:w-auto"
              >
                {t("org.cancelAction")}
              </Button>
              <Button
                type="submit"
                disabled={isSaving}
                className="w-full sm:w-auto"
              >
                {t("org.saveChanges")}
              </Button>
            </div>
          </form>
        )}
      </Card>
    </section>
  );
}
