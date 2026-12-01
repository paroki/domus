import { ArrowLeft, Save, Trash2 } from "lucide-react";
import { type FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import { getActiveKeuskupanId, useMe } from "~/shared/api/session";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import {
  InductiveDangerZone,
  InductiveFormSection,
  InductivePageHeader,
} from "~/shared/ui/iui";
import {
  useCreateKlerusPenugasan,
  useDeleteKlerusPenugasan,
  useUpdateKlerusPenugasan,
} from "../api/actions";
import { resolveKlerusErrorMessage } from "../api/errors";
import {
  useKeuskupanOptions,
  useKevikepanOptions,
  useKlerusDetail,
  useParokiOptions,
} from "../api/queries";
import {
  allowedPenugasanScopes,
  jabatanOptionsForScope,
  KLERUS_SCOPE_OPTIONS,
  type KlerusJabatan,
  type KlerusScopeType,
  toDateInputValue,
  toRfc3339Date,
  validatePenugasanInput,
} from "../model";
import type { Route } from "./+types/KlerusPenugasanFormPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: "Penugasan Klerus — Domus" }];
}

const inputCls =
  "min-h-11 w-full rounded-lg border border-line bg-canvas px-3 py-2 text-base text-fg focus:border-primary focus:outline-none sm:text-sm";

export default function KlerusPenugasanFormPage() {
  const { t } = useTranslation();
  const { klerusId, penugasanId } = useParams();
  const isEdit = Boolean(penugasanId);
  const navigate = useNavigate();
  const { data: me } = useMe();

  const scopes = allowedPenugasanScopes(me?.roles);
  const defaultScope: KlerusScopeType = scopes[0] ?? "paroki";
  const activeKeuskupanId = getActiveKeuskupanId() ?? "";
  const activeParokiId = me?.activeParokiId ?? "";

  const detailQuery = useKlerusDetail(klerusId);
  const klerus = detailQuery.data;
  const existing = isEdit
    ? klerus?.penugasan?.find((p) => p.id === penugasanId)
    : undefined;

  const [initialized, setInitialized] = useState(false);
  const [scopeType, setScopeType] = useState<KlerusScopeType>(defaultScope);
  const [keuskupanId, setKeuskupanId] = useState(activeKeuskupanId);
  const [kevikepanId, setKevikepanId] = useState("");
  const [parokiId, setParokiId] = useState(activeParokiId);
  const [jabatan, setJabatan] = useState<KlerusJabatan>("pastor_kepala");
  const [keteranganJabatan, setKeteranganJabatan] = useState("");
  const [nomorSk, setNomorSk] = useState("");
  const [tanggalMulai, setTanggalMulai] = useState(() =>
    new Date().toISOString().slice(0, 10),
  );
  const [tanggalSelesai, setTanggalSelesai] = useState("");
  const [aktif, setAktif] = useState(true);
  const [catatan, setCatatan] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const [confirmDeleteOpen, setConfirmDeleteOpen] = useState(false);

  useEffect(() => {
    if (isEdit && existing && !initialized) {
      setScopeType((existing.scopeType as KlerusScopeType) || defaultScope);
      setKeuskupanId(existing.keuskupanId ?? "");
      setKevikepanId(existing.kevikepanId ?? "");
      setParokiId(existing.parokiId ?? "");
      setJabatan((existing.jabatan as KlerusJabatan) || "pastor_kepala");
      setKeteranganJabatan(existing.keteranganJabatan ?? "");
      setNomorSk(existing.nomorSk ?? "");
      setTanggalMulai(toDateInputValue(existing.tanggalMulai));
      setTanggalSelesai(toDateInputValue(existing.tanggalSelesai));
      setAktif(Boolean(existing.aktif));
      setCatatan(existing.catatan ?? "");
      setInitialized(true);
    }
  }, [isEdit, existing, initialized, defaultScope]);

  useEffect(() => {
    const validJabatans = jabatanOptionsForScope(scopeType);
    if (!validJabatans.some((j) => j.value === jabatan)) {
      setJabatan(validJabatans[0]?.value ?? "lainnya");
    }
  }, [scopeType, jabatan]);

  const { data: keuskupanOptions = [] } = useKeuskupanOptions(
    scopeType === "keuskupan",
  );
  const { data: kevikepanOptions = [] } = useKevikepanOptions(
    undefined,
    scopeType === "kevikepan",
  );
  const { data: parokiOptions = [] } = useParokiOptions(
    undefined,
    scopeType === "paroki",
  );

  const createPenugasan = useCreateKlerusPenugasan();
  const updatePenugasan = useUpdateKlerusPenugasan();
  const deletePenugasan = useDeleteKlerusPenugasan();

  const pending =
    createPenugasan.isPending ||
    updatePenugasan.isPending ||
    deletePenugasan.isPending;

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    if (!klerusId) return;
    setFormError(null);

    const err = validatePenugasanInput({
      scopeType,
      keuskupanId,
      kevikepanId,
      parokiId,
      jabatan,
      tanggalMulai,
    });
    if (err) {
      setFormError(err);
      return;
    }

    const payload = {
      scopeType,
      keuskupanId: scopeType === "keuskupan" ? keuskupanId : undefined,
      kevikepanId: scopeType === "kevikepan" ? kevikepanId : undefined,
      parokiId: scopeType === "paroki" ? parokiId : undefined,
      jabatan,
      keteranganJabatan: keteranganJabatan.trim() || undefined,
      nomorSk: nomorSk.trim() || undefined,
      tanggalMulai: toRfc3339Date(tanggalMulai) ?? tanggalMulai,
      tanggalSelesai: toRfc3339Date(tanggalSelesai),
      aktif,
      catatan: catatan.trim() || undefined,
    };

    try {
      if (isEdit && penugasanId) {
        await updatePenugasan.mutateAsync({
          klerusId,
          penugasanId,
          body: payload,
        });
      } else {
        await createPenugasan.mutateAsync({
          klerusId,
          body: payload,
        });
      }
      navigate(`/klerus/${klerusId}`);
    } catch (e2) {
      setFormError(resolveKlerusErrorMessage(e2));
    }
  }

  async function handleDelete() {
    if (!klerusId || !penugasanId) return;
    setFormError(null);
    try {
      await deletePenugasan.mutateAsync({ klerusId, penugasanId });
      setConfirmDeleteOpen(false);
      navigate(`/klerus/${klerusId}`);
    } catch (e2) {
      setConfirmDeleteOpen(false);
      setFormError(resolveKlerusErrorMessage(e2));
    }
  }

  const klerusLabel = klerus?.namaTampilan || klerus?.nama || "Klerus";

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("header.homeLink"), to: "/" },
          { label: t("apps.klerus.name"), to: "/klerus" },
          { label: klerusLabel, to: `/klerus/${klerusId}` },
          {
            label: isEdit
              ? t("klerus.penugasanEditTitle")
              : t("klerus.penugasanNewTitle"),
          },
        ]}
        title={
          isEdit
            ? t("klerus.penugasanEditTitle")
            : t("klerus.penugasanNewTitle")
        }
        subtitle={`Penugasan pelayanan untuk ${klerusLabel}.`}
        action={
          <Link to={`/klerus/${klerusId}`} className={buttonClass("outline")}>
            <ArrowLeft aria-hidden className="size-4" />
            <span>Kembali</span>
          </Link>
        }
      />

      <form onSubmit={handleSubmit} className="flex flex-col gap-6">
        {formError ? (
          <Card className="border-danger/30 bg-danger-bg/40 p-4 text-sm text-danger-fg">
            {formError}
          </Card>
        ) : null}

        <InductiveFormSection
          title="Unit & Jabatan Penugasan"
          description="Menetapkan pemimpin tunggal baru (mis. Pastor Kepala Paroki, Vikep, atau Uskup) otomatis mengakhiri penugasan aktif sebelumnya di unit yang sama."
        >
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label
                htmlFor="penugasan-scope"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Lingkup Penugasan *
              </label>
              <select
                id="penugasan-scope"
                value={scopeType}
                onChange={(e) =>
                  setScopeType(e.target.value as KlerusScopeType)
                }
                className={inputCls}
              >
                {KLERUS_SCOPE_OPTIONS.filter(
                  (opt) => scopes.length === 0 || scopes.includes(opt.value),
                ).map((opt) => (
                  <option key={opt.value} value={opt.value}>
                    {opt.label}
                  </option>
                ))}
              </select>
            </div>

            {scopeType === "paroki" ? (
              <div>
                <label
                  htmlFor="penugasan-paroki"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Paroki Tujuan *
                </label>
                <select
                  id="penugasan-paroki"
                  required
                  value={parokiId}
                  onChange={(e) => setParokiId(e.target.value)}
                  className={inputCls}
                >
                  <option value="">Pilih paroki…</option>
                  {parokiOptions.map((p) => (
                    <option key={p.id} value={p.id ?? ""}>
                      {p.nama}
                    </option>
                  ))}
                </select>
              </div>
            ) : null}

            {scopeType === "kevikepan" ? (
              <div>
                <label
                  htmlFor="penugasan-kevikepan"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Kevikepan Tujuan *
                </label>
                <select
                  id="penugasan-kevikepan"
                  required
                  value={kevikepanId}
                  onChange={(e) => setKevikepanId(e.target.value)}
                  className={inputCls}
                >
                  <option value="">Pilih kevikepan…</option>
                  {kevikepanOptions.map((k) => (
                    <option key={k.id} value={k.id ?? ""}>
                      {k.nama}
                    </option>
                  ))}
                </select>
              </div>
            ) : null}

            {scopeType === "keuskupan" ? (
              <div>
                <label
                  htmlFor="penugasan-keuskupan"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Keuskupan Tujuan *
                </label>
                <select
                  id="penugasan-keuskupan"
                  required
                  value={keuskupanId}
                  onChange={(e) => setKeuskupanId(e.target.value)}
                  className={inputCls}
                >
                  <option value="">Pilih keuskupan…</option>
                  {keuskupanOptions.map((k) => (
                    <option key={k.id} value={k.id ?? ""}>
                      {k.nama}
                    </option>
                  ))}
                </select>
              </div>
            ) : null}

            <div>
              <label
                htmlFor="penugasan-jabatan"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Jabatan *
              </label>
              <select
                id="penugasan-jabatan"
                value={jabatan}
                onChange={(e) => setJabatan(e.target.value as KlerusJabatan)}
                className={inputCls}
              >
                {jabatanOptionsForScope(scopeType).map((opt) => (
                  <option key={opt.value} value={opt.value}>
                    {opt.label}
                  </option>
                ))}
              </select>
            </div>

            <div>
              <label
                htmlFor="penugasan-keterangan"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Keterangan Jabatan
              </label>
              <input
                id="penugasan-keterangan"
                type="text"
                value={keteranganJabatan}
                onChange={(e) => setKeteranganJabatan(e.target.value)}
                placeholder="Mis. Pastor Mahasiswa"
                className={inputCls}
              />
            </div>

            <div>
              <label
                htmlFor="penugasan-nomor-sk"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Nomor SK
              </label>
              <input
                id="penugasan-nomor-sk"
                type="text"
                value={nomorSk}
                onChange={(e) => setNomorSk(e.target.value)}
                className={inputCls}
              />
            </div>

            <div>
              <label
                htmlFor="penugasan-mulai"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Tanggal Mulai *
              </label>
              <input
                id="penugasan-mulai"
                type="date"
                required
                value={tanggalMulai}
                onChange={(e) => setTanggalMulai(e.target.value)}
                className={inputCls}
              />
            </div>

            <div>
              <label
                htmlFor="penugasan-selesai"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Tanggal Selesai
              </label>
              <input
                id="penugasan-selesai"
                type="date"
                value={tanggalSelesai}
                onChange={(e) => setTanggalSelesai(e.target.value)}
                className={inputCls}
              />
            </div>

            <div className="flex items-end">
              <label className="flex min-h-11 cursor-pointer items-center gap-2">
                <input
                  type="checkbox"
                  checked={aktif}
                  onChange={(e) => setAktif(e.target.checked)}
                  className="size-4 accent-primary"
                />
                <span className="text-sm text-fg">Penugasan aktif</span>
              </label>
            </div>

            <div className="sm:col-span-2">
              <label
                htmlFor="penugasan-catatan"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Catatan
              </label>
              <textarea
                id="penugasan-catatan"
                rows={3}
                value={catatan}
                onChange={(e) => setCatatan(e.target.value)}
                className={inputCls}
              />
            </div>
          </div>
        </InductiveFormSection>

        <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
          <Link to={`/klerus/${klerusId}`} className={buttonClass("outline")}>
            Batal
          </Link>
          <Button type="submit" disabled={pending}>
            <Save aria-hidden className="size-4" />
            <span>{pending ? "Menyimpan…" : "Simpan Penugasan"}</span>
          </Button>
        </div>
      </form>

      {isEdit ? (
        <InductiveDangerZone
          title="Hapus Penugasan"
          description="Menghapus penugasan ini akan memperbarui nama pemimpin pada data referensi bila relevan."
          action={
            <Button
              variant="danger"
              onClick={() => setConfirmDeleteOpen(true)}
              disabled={pending}
            >
              <Trash2 aria-hidden className="size-4" />
              <span>Hapus Penugasan</span>
            </Button>
          }
        />
      ) : null}

      <ConfirmDialog
        open={confirmDeleteOpen}
        title="Hapus Penugasan Ini?"
        description="Data penugasan ini akan dihapus permanen."
        confirmLabel="Ya, Hapus"
        pending={deletePenugasan.isPending}
        onConfirm={handleDelete}
        onCancel={() => setConfirmDeleteOpen(false)}
      />
    </div>
  );
}
