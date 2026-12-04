import { useQueryClient } from "@tanstack/react-query";
import { Building2, Trash2 } from "lucide-react";
import { type FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { api, unwrap } from "~/shared/api/client";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Button } from "~/shared/ui/Button";
import {
  InductiveEmptyState,
  InductiveFormSection,
  InductivePageHeader,
} from "~/shared/ui/iui";
import { useCreateOrg, useUploadOrgMedia } from "../api/actions";
import { resolveOrgError } from "../api/errors";
import { orgKeys } from "../api/keys";
import { useOrgLingkungan, useOrgs, useOrgWilayah } from "../api/queries";
import { ORG_IMAGE_ACCEPT } from "../components/OrgMediaUploadButton";
import { isParokiAdmin, ORG_JENIS, type OrgJenis, slugifyCode } from "../model";
import type { Route } from "./+types/OrgCreatePage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("org.createOrgTitle")} · Domus` }];
}

export default function OrgCreatePage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { data: me, isLoading: meLoading } = useMe();
  const hasParoki = Boolean(me?.activeParokiId);
  const parokiAdmin = isParokiAdmin(me?.roles);

  const [jenis, setJenis] = useState<OrgJenis>("komunitas");
  const [name, setName] = useState("");
  const [code, setCode] = useState("");
  const [slug, setSlug] = useState("");
  const [slugEdited, setSlugEdited] = useState(false);
  const [description, setDescription] = useState("");
  const [parentId, setParentId] = useState("");
  const [wilayahId, setWilayahId] = useState("");
  const [lingkunganId, setLingkunganId] = useState("");

  const [selfAssign, setSelfAssign] = useState(false);
  const [initialAdminEmail, setInitialAdminEmail] = useState("");
  const [initialAdminName, setInitialAdminName] = useState("");
  const [logoFile, setLogoFile] = useState<File | null>(null);
  const [logoPreview, setLogoPreview] = useState("");
  const [coverFile, setCoverFile] = useState<File | null>(null);
  const [coverPreview, setCoverPreview] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  const qc = useQueryClient();
  const allOrgsForParent = useOrgs({ limit: 100 }, hasParoki && parokiAdmin);
  const wilayahQuery = useOrgWilayah(hasParoki && parokiAdmin);
  const lingkunganQuery = useOrgLingkungan(hasParoki && parokiAdmin);
  const createOrg = useCreateOrg();
  const uploadMedia = useUploadOrgMedia();

  useEffect(() => {
    return () => {
      if (logoPreview) URL.revokeObjectURL(logoPreview);
      if (coverPreview) URL.revokeObjectURL(coverPreview);
    };
  }, [logoPreview, coverPreview]);

  const parentOptions =
    allOrgsForParent.data?.pages.flatMap((p) => p.data ?? []) ?? [];

  function handleNameChange(val: string) {
    setName(val);
    if (!slugEdited) {
      setSlug(slugifyCode(val));
    }
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setFormError(null);
    const codeNum = Number(code);
    if (!Number.isInteger(codeNum) || codeNum <= 0) {
      setFormError("Kode organisasi harus berupa angka bulat positif.");
      return;
    }
    const finalSlug = (slug || slugifyCode(name)).trim();
    if (!name.trim() || !finalSlug) {
      setFormError("Nama dan slug organisasi wajib diisi.");
      return;
    }

    try {
      const created = await createOrg.mutateAsync({
        jenis,
        code: codeNum,
        slug: finalSlug,
        name: name.trim(),
        description: description.trim() || undefined,
        parentId: parentId || undefined,
        wilayahId: wilayahId || undefined,
        lingkunganId: lingkunganId || undefined,
        initialAdminUserId: selfAssign && me?.id ? me.id : undefined,
        initialAdminEmail:
          !selfAssign && initialAdminEmail.trim()
            ? initialAdminEmail.trim()
            : undefined,
        initialAdminName:
          !selfAssign && initialAdminName.trim()
            ? initialAdminName.trim()
            : undefined,
      });
      if (created?.id && (logoFile || coverFile)) {
        const patch: { logoS3Key?: string; coverS3Key?: string } = {};
        if (logoFile) {
          const up = await uploadMedia.mutateAsync({
            orgId: created.id,
            kind: "logo",
            file: logoFile,
          });
          if (up?.s3Key) patch.logoS3Key = up.s3Key;
        }
        if (coverFile) {
          const up = await uploadMedia.mutateAsync({
            orgId: created.id,
            kind: "cover",
            file: coverFile,
          });
          if (up?.s3Key) patch.coverS3Key = up.s3Key;
        }
        if (patch.logoS3Key || patch.coverS3Key) {
          await unwrap(
            api.PATCH("/orgs/{id}", {
              params: { path: { id: created.id } },
              body: patch,
            }),
          );
          await qc.invalidateQueries({ queryKey: orgKeys.all });
        }
      }
      navigate("/org", { replace: true });
    } catch (err) {
      setFormError(resolveOrgError(err));
    }
  }

  if (!meLoading && !hasParoki) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-6 sm:px-6 sm:py-8">
        <InductiveEmptyState
          icon={Building2}
          title={t("org.noParishTitle")}
          description={t("org.noParishDescription")}
        />
      </div>
    );
  }

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-1 flex-col gap-6 px-4 py-6 sm:px-6 sm:py-8">
      <InductivePageHeader
        breadcrumbs={[
          { label: "Beranda", to: "/" },
          { label: "Organisasi", to: "/org" },
          { label: t("org.addOrg") },
        ]}
        title={t("org.createOrgTitle")}
        subtitle="Tambahkan organisasi, seksi, wilayah, atau komunitas baru di paroki."
      />

      {!meLoading && !parokiAdmin ? (
        <InductiveEmptyState
          icon={Building2}
          title="Akses Terbatas"
          description="Hanya Admin Paroki yang dapat menambahkan organisasi baru."
        />
      ) : (
        <form onSubmit={handleSubmit} className="flex flex-col gap-6">
          {formError && (
            <div
              role="alert"
              className="rounded-lg border border-danger-fg/30 bg-danger-bg px-4 py-3 text-sm font-medium text-danger-fg"
            >
              {formError}
            </div>
          )}

          <InductiveFormSection
            title="Informasi Organisasi"
            description="Lengkapi identitas, jenis, serta induk organisasi bila ada."
          >
            <div className="grid gap-4 sm:grid-cols-2">
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                Jenis Organisasi
                <select
                  value={jenis}
                  onChange={(e) => setJenis(e.target.value as OrgJenis)}
                  className="h-11 rounded-lg border border-line bg-canvas px-3 text-base sm:text-sm text-fg"
                >
                  {ORG_JENIS.map((j) => (
                    <option key={j.value} value={j.value}>
                      {j.label}
                    </option>
                  ))}
                </select>
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                Nama Organisasi
                <input
                  type="text"
                  required
                  value={name}
                  onChange={(e) => handleNameChange(e.target.value)}
                  placeholder="mis. Seksi Liturgi"
                  className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm text-fg"
                />
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                Kode
                <input
                  type="number"
                  min={1}
                  required
                  value={code}
                  onChange={(e) => setCode(e.target.value)}
                  placeholder="1"
                  className="h-11 rounded-lg border border-line bg-canvas px-3.5 font-mono text-base sm:text-sm text-fg"
                />
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                Slug
                <input
                  type="text"
                  required
                  value={slug}
                  onChange={(e) => {
                    setSlugEdited(true);
                    setSlug(e.target.value);
                  }}
                  placeholder="mis. sek-liturgi"
                  className="h-11 rounded-lg border border-line bg-canvas px-3.5 font-mono text-base sm:text-sm text-fg"
                />
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                Induk Organisasi (opsional)
                <select
                  value={parentId}
                  onChange={(e) => setParentId(e.target.value)}
                  className="h-11 rounded-lg border border-line bg-canvas px-3 text-base sm:text-sm text-fg"
                >
                  <option value="">Tanpa induk</option>
                  {parentOptions.map((o) => (
                    <option key={o.id} value={o.id}>
                      {o.name} ({o.code})
                    </option>
                  ))}
                </select>
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                Wilayah / Stasi (opsional)
                <select
                  value={wilayahId}
                  onChange={(e) => setWilayahId(e.target.value)}
                  className="h-11 rounded-lg border border-line bg-canvas px-3 text-base sm:text-sm text-fg"
                >
                  <option value="">Pilih wilayah</option>
                  {(wilayahQuery.data ?? []).map((z) => (
                    <option key={z.id} value={z.id}>
                      {z.nama} ({z.kode})
                    </option>
                  ))}
                </select>
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                Lingkungan (opsional)
                <select
                  value={lingkunganId}
                  onChange={(e) => setLingkunganId(e.target.value)}
                  className="h-11 rounded-lg border border-line bg-canvas px-3 text-base sm:text-sm text-fg"
                >
                  <option value="">Pilih lingkungan</option>
                  {(lingkunganQuery.data ?? []).map((w) => (
                    <option key={w.id} value={w.id}>
                      {w.nama} ({w.kode})
                    </option>
                  ))}
                </select>
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg sm:col-span-2">
                Deskripsi (opsional)
                <input
                  type="text"
                  value={description}
                  onChange={(e) => setDescription(e.target.value)}
                  placeholder="Keterangan singkat organisasi"
                  className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm text-fg"
                />
              </label>
            </div>
          </InductiveFormSection>

          <InductiveFormSection
            title="Logo & Sampul (opsional)"
            description={t("org.imageHint")}
          >
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="flex flex-col gap-2">
                <span className="text-sm font-medium text-fg">
                  {t("org.fieldLogo")}
                </span>
                {logoPreview && (
                  <div className="flex items-center gap-3">
                    <img
                      src={logoPreview}
                      alt="Preview logo"
                      className="size-16 rounded-lg border border-line object-cover"
                    />
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() => {
                        setLogoFile(null);
                        setLogoPreview("");
                      }}
                    >
                      <Trash2 aria-hidden className="size-4" />
                      {t("org.removeImage")}
                    </Button>
                  </div>
                )}
                <input
                  type="file"
                  accept={ORG_IMAGE_ACCEPT}
                  onChange={(e) => {
                    const f = e.target.files?.[0] ?? null;
                    setLogoFile(f);
                    setLogoPreview(f ? URL.createObjectURL(f) : "");
                  }}
                  className="text-sm text-fg file:mr-3 file:rounded-lg file:border file:border-line file:bg-canvas file:px-3 file:py-2 file:text-sm file:font-medium"
                />
              </div>
              <div className="flex flex-col gap-2">
                <span className="text-sm font-medium text-fg">
                  {t("org.fieldCover")}
                </span>
                {coverPreview && (
                  <div className="flex items-center gap-3">
                    <img
                      src={coverPreview}
                      alt="Preview sampul"
                      className="h-16 w-32 rounded-lg border border-line object-cover"
                    />
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() => {
                        setCoverFile(null);
                        setCoverPreview("");
                      }}
                    >
                      <Trash2 aria-hidden className="size-4" />
                      {t("org.removeImage")}
                    </Button>
                  </div>
                )}
                <input
                  type="file"
                  accept={ORG_IMAGE_ACCEPT}
                  onChange={(e) => {
                    const f = e.target.files?.[0] ?? null;
                    setCoverFile(f);
                    setCoverPreview(f ? URL.createObjectURL(f) : "");
                  }}
                  className="text-sm text-fg file:mr-3 file:rounded-lg file:border file:border-line file:bg-canvas file:px-3 file:py-2 file:text-sm file:font-medium"
                />
              </div>
            </div>
          </InductiveFormSection>

          <InductiveFormSection
            title="Admin Organisasi Awal (Opsional)"
            description="Anda dapat langsung menunjuk Admin Organisasi saat pembuatan, atau menambahkannya nanti melalui menu Pengguna."
          >
            <div className="grid gap-4 sm:grid-cols-2">
              <label className="flex min-h-11 cursor-pointer items-center gap-2.5 text-sm font-medium text-fg sm:col-span-2">
                <input
                  type="checkbox"
                  checked={selfAssign}
                  onChange={(e) => setSelfAssign(e.target.checked)}
                  className="size-4 accent-primary"
                />
                Jadikan saya Admin Organisasi ini
              </label>

              {!selfAssign && (
                <>
                  <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                    Email Admin Awal (opsional)
                    <input
                      type="email"
                      value={initialAdminEmail}
                      onChange={(e) => setInitialAdminEmail(e.target.value)}
                      placeholder="admin@paroki.id"
                      className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm text-fg"
                    />
                  </label>
                  <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                    Nama Admin Awal (opsional)
                    <input
                      type="text"
                      value={initialAdminName}
                      onChange={(e) => setInitialAdminName(e.target.value)}
                      placeholder="Nama lengkap admin"
                      className="h-11 rounded-lg border border-line bg-canvas px-3.5 text-base sm:text-sm text-fg"
                    />
                  </label>
                </>
              )}
            </div>
          </InductiveFormSection>

          <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
            <Button
              variant="outline"
              onClick={() => navigate("/org")}
              className="w-full sm:w-auto"
            >
              Batal
            </Button>
            <Button
              type="submit"
              disabled={createOrg.isPending}
              className="w-full sm:w-auto"
            >
              {createOrg.isPending ? "Menyimpan…" : "Simpan Organisasi"}
            </Button>
          </div>
        </form>
      )}
    </div>
  );
}
