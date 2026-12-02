import { Loader2, Trash2 } from "lucide-react";
import { useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { ApiError } from "~/shared/api/client";
import { useMe } from "~/shared/api/session";
import { Button, buttonClass } from "~/shared/ui/Button";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import {
  InductiveDangerZone,
  InductiveFormSection,
  InductivePageHeader,
} from "~/shared/ui/iui";
import {
  useCreateTenantWilayah,
  useDeleteTenantWilayah,
  useUpdateTenantWilayah,
} from "../api/actions";
import { useTenantWilayahDetail } from "../api/queries";
import { slugifyCode, WILAYAH_JENIS, wilayahJenisLabel } from "../model";

export function meta() {
  return [{ title: "Formulir Wilayah — Domus" }];
}

const inputClass =
  "min-h-11 w-full rounded-lg border border-line bg-canvas px-3 py-2 text-sm text-fg placeholder:text-muted focus:border-primary focus:outline-none";

export default function WilayahFormPage() {
  const { id = "" } = useParams();
  const isEdit = Boolean(id);
  const navigate = useNavigate();
  const { data: me } = useMe();
  const hasParoki = Boolean(me?.activeParokiId);

  const detail = useTenantWilayahDetail(id);
  const createMut = useCreateTenantWilayah();
  const updateMut = useUpdateTenantWilayah(id);
  const deleteMut = useDeleteTenantWilayah();

  const [jenis, setJenis] = useState<"wilayah" | "stasi">("wilayah");
  const [nama, setNama] = useState("");
  const [kode, setKode] = useState("");
  const [slug, setSlug] = useState("");
  const [slugTouched, setSlugTouched] = useState(false);
  const [koordinator, setKoordinator] = useState("");
  const [teleponKoordinator, setTeleponKoordinator] = useState("");
  const [active, setActive] = useState(true);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [confirmDelete, setConfirmDelete] = useState(false);

  useEffect(() => {
    if (!detail.data) return;
    setJenis(detail.data.jenis === "stasi" ? "stasi" : "wilayah");
    setNama(detail.data.nama ?? "");
    setKode(detail.data.kode != null ? String(detail.data.kode) : "");
    setSlug(detail.data.slug ?? "");
    setKoordinator(detail.data.koordinator ?? "");
    setTeleponKoordinator(detail.data.teleponKoordinator ?? "");
    setActive(detail.data.active ?? true);
  }, [detail.data]);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setErrorMsg(null);
    if (!hasParoki) {
      setErrorMsg("Pilih paroki aktif terlebih dahulu.");
      return;
    }
    const kodeNum = Number(kode);
    if (!Number.isInteger(kodeNum) || kodeNum <= 0) {
      setErrorMsg("Kode harus berupa angka bulat positif.");
      return;
    }
    try {
      if (isEdit) {
        await updateMut.mutateAsync({
          jenis,
          kode: kodeNum,
          slug: slug.trim(),
          nama: nama.trim(),
          koordinator: koordinator.trim(),
          teleponKoordinator: teleponKoordinator.trim(),
          active,
        });
      } else {
        await createMut.mutateAsync({
          jenis,
          kode: kodeNum,
          slug: (slug || slugifyCode(nama)).trim(),
          nama: nama.trim(),
          koordinator: koordinator.trim() || undefined,
          teleponKoordinator: teleponKoordinator.trim() || undefined,
        });
      }
      navigate("/tenant/wilayah", { replace: true });
    } catch (err) {
      setErrorMsg(
        err instanceof ApiError ? err.message : "Gagal menyimpan wilayah.",
      );
    }
  }

  async function handleDelete() {
    if (!id) return;
    setErrorMsg(null);
    try {
      await deleteMut.mutateAsync(id);
      navigate("/tenant/wilayah", { replace: true });
    } catch (err) {
      setErrorMsg(
        err instanceof ApiError ? err.message : "Gagal menghapus wilayah.",
      );
      setConfirmDelete(false);
    }
  }

  const pending = createMut.isPending || updateMut.isPending;

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 p-4 sm:p-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: "Beranda", to: "/" },
          { label: "Tenant", to: "/tenant" },
          { label: "Wilayah & Stasi", to: "/tenant/wilayah" },
          { label: isEdit ? (detail.data?.nama ?? "Ubah") : "Tambah Baru" },
        ]}
        title={isEdit ? "Ubah Wilayah / Stasi" : "Tambah Wilayah / Stasi"}
        subtitle="Data wilayah atau stasi untuk paroki aktif."
      />

      {isEdit && detail.isLoading ? (
        <div className="flex items-center justify-center p-8 text-sm text-muted">
          <Loader2 aria-hidden className="mr-2 size-4 animate-spin" />
          Memuat data wilayah…
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="flex flex-col gap-6">
          {errorMsg ? (
            <p
              role="alert"
              className="rounded-lg border border-danger/30 bg-danger-bg px-3 py-2 text-sm text-danger-fg"
            >
              {errorMsg}
            </p>
          ) : null}

          <InductiveFormSection title="Informasi Wilayah / Stasi">
            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="wilayah-jenis"
                className="text-sm font-medium text-fg"
              >
                Jenis
              </label>
              <select
                id="wilayah-jenis"
                value={jenis}
                onChange={(e) =>
                  setJenis(e.target.value === "stasi" ? "stasi" : "wilayah")
                }
                className={inputClass}
              >
                {WILAYAH_JENIS.map((j) => (
                  <option key={j} value={j}>
                    {wilayahJenisLabel(j)}
                  </option>
                ))}
              </select>
            </div>

            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="wilayah-nama"
                className="text-sm font-medium text-fg"
              >
                Nama *
              </label>
              <input
                id="wilayah-nama"
                required
                value={nama}
                onChange={(e) => {
                  const val = e.target.value;
                  setNama(val);
                  if (!isEdit && !slugTouched) {
                    setSlug(slugifyCode(val));
                  }
                }}
                placeholder="Contoh: Wilayah St. Petrus"
                className={inputClass}
              />
            </div>

            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="wilayah-kode"
                className="text-sm font-medium text-fg"
              >
                Kode *
              </label>
              <input
                id="wilayah-kode"
                type="number"
                min={1}
                required
                value={kode}
                onChange={(e) => setKode(e.target.value)}
                placeholder="1"
                className={`${inputClass} font-mono`}
              />
            </div>

            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="wilayah-slug"
                className="text-sm font-medium text-fg"
              >
                Slug *
              </label>
              <input
                id="wilayah-slug"
                required
                value={slug}
                onChange={(e) => {
                  setSlugTouched(true);
                  setSlug(e.target.value);
                }}
                placeholder="wilayah-st-petrus"
                className={`${inputClass} font-mono`}
              />
            </div>

            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <div className="flex flex-col gap-1.5">
                <label
                  htmlFor="wilayah-koordinator"
                  className="text-sm font-medium text-fg"
                >
                  Koordinator (Opsional)
                </label>
                <input
                  id="wilayah-koordinator"
                  value={koordinator}
                  onChange={(e) => setKoordinator(e.target.value)}
                  className={inputClass}
                />
              </div>

              <div className="flex flex-col gap-1.5">
                <label
                  htmlFor="wilayah-telp"
                  className="text-sm font-medium text-fg"
                >
                  Telepon Koordinator (Opsional)
                </label>
                <input
                  id="wilayah-telp"
                  value={teleponKoordinator}
                  onChange={(e) => setTeleponKoordinator(e.target.value)}
                  className={inputClass}
                />
              </div>
            </div>

            {isEdit ? (
              <label className="flex min-h-11 items-center gap-2.5 text-sm font-medium text-fg">
                <input
                  type="checkbox"
                  checked={active}
                  onChange={(e) => setActive(e.target.checked)}
                  className="size-4 accent-primary"
                />
                Wilayah aktif
              </label>
            ) : null}
          </InductiveFormSection>

          <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
            <Link to="/tenant/wilayah" className={buttonClass("outline")}>
              Batal
            </Link>
            <Button type="submit" disabled={pending}>
              {pending ? (
                <Loader2 aria-hidden className="size-4 animate-spin" />
              ) : null}
              Simpan
            </Button>
          </div>
        </form>
      )}

      {isEdit ? (
        <>
          <InductiveDangerZone
            title="Hapus Wilayah"
            description="Menghapus wilayah tidak dapat dibatalkan apabila sudah tidak dipakai lingkungan atau data umat."
            action={
              <Button
                variant="danger"
                onClick={() => setConfirmDelete(true)}
                disabled={deleteMut.isPending}
              >
                <Trash2 aria-hidden className="size-4" />
                Hapus Wilayah
              </Button>
            }
          />
          <ConfirmDialog
            open={confirmDelete}
            title="Hapus Wilayah?"
            description={`Wilayah "${detail.data?.nama ?? kode}" akan dihapus secara permanen.`}
            confirmLabel="Ya, Hapus"
            confirmVariant="danger"
            pending={deleteMut.isPending}
            onConfirm={() => void handleDelete()}
            onCancel={() => setConfirmDelete(false)}
          />
        </>
      ) : null}
    </div>
  );
}
