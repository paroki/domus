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
  useCreateTenantLingkungan,
  useDeleteTenantLingkungan,
  useUpdateTenantLingkungan,
} from "../api/actions";
import {
  useTenantLingkunganDetail,
  useTenantWilayahList,
} from "../api/queries";
import { slugifyCode } from "../model";

export function meta() {
  return [{ title: "Formulir Lingkungan — Domus" }];
}

const inputClass =
  "min-h-11 w-full rounded-lg border border-line bg-canvas px-3 py-2 text-sm text-fg placeholder:text-muted focus:border-primary focus:outline-none";

export default function LingkunganFormPage() {
  const { id = "" } = useParams();
  const isEdit = Boolean(id);
  const navigate = useNavigate();
  const { data: me } = useMe();
  const hasParoki = Boolean(me?.activeParokiId);

  const detail = useTenantLingkunganDetail(id);
  const wilayahQuery = useTenantWilayahList(
    { filter: { active: true }, limit: 100 },
    hasParoki,
  );
  const wilayahOptions =
    wilayahQuery.data?.pages.flatMap((p) => p.data ?? []) ?? [];

  const createMut = useCreateTenantLingkungan();
  const updateMut = useUpdateTenantLingkungan(id);
  const deleteMut = useDeleteTenantLingkungan();

  const [wilayahId, setWilayahId] = useState("");
  const [nama, setNama] = useState("");
  const [kode, setKode] = useState("");
  const [slug, setSlug] = useState("");
  const [slugTouched, setSlugTouched] = useState(false);
  const [pelindung, setPelindung] = useState("");
  const [ketua, setKetua] = useState("");
  const [teleponKetua, setTeleponKetua] = useState("");
  const [active, setActive] = useState(true);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [confirmDelete, setConfirmDelete] = useState(false);

  useEffect(() => {
    if (!detail.data) return;
    setWilayahId(detail.data.wilayahId ?? "");
    setNama(detail.data.nama ?? "");
    setKode(detail.data.kode != null ? String(detail.data.kode) : "");
    setSlug(detail.data.slug ?? "");
    setPelindung(detail.data.pelindung ?? "");
    setKetua(detail.data.ketua ?? "");
    setTeleponKetua(detail.data.teleponKetua ?? "");
    setActive(detail.data.active ?? true);
  }, [detail.data]);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setErrorMsg(null);
    if (!hasParoki) {
      setErrorMsg("Pilih paroki aktif terlebih dahulu.");
      return;
    }
    if (!wilayahId) {
      setErrorMsg("Pilih wilayah induk terlebih dahulu.");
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
          wilayahId,
          kode: kodeNum,
          slug: slug.trim(),
          nama: nama.trim(),
          pelindung: pelindung.trim(),
          ketua: ketua.trim(),
          teleponKetua: teleponKetua.trim(),
          active,
        });
      } else {
        await createMut.mutateAsync({
          wilayahId,
          kode: kodeNum,
          slug: (slug || slugifyCode(nama)).trim(),
          nama: nama.trim(),
          pelindung: pelindung.trim() || undefined,
          ketua: ketua.trim() || undefined,
          teleponKetua: teleponKetua.trim() || undefined,
        });
      }
      navigate("/tenant/lingkungan", { replace: true });
    } catch (err) {
      setErrorMsg(
        err instanceof ApiError ? err.message : "Gagal menyimpan lingkungan.",
      );
    }
  }

  async function handleDelete() {
    if (!id) return;
    setErrorMsg(null);
    try {
      await deleteMut.mutateAsync(id);
      navigate("/tenant/lingkungan", { replace: true });
    } catch (err) {
      setErrorMsg(
        err instanceof ApiError ? err.message : "Gagal menghapus lingkungan.",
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
          { label: "Lingkungan", to: "/tenant/lingkungan" },
          { label: isEdit ? (detail.data?.nama ?? "Ubah") : "Tambah Baru" },
        ]}
        title={isEdit ? "Ubah Lingkungan" : "Tambah Lingkungan"}
        subtitle="Data lingkungan di bawah wilayah pada paroki aktif."
      />

      {isEdit && detail.isLoading ? (
        <div className="flex items-center justify-center p-8 text-sm text-muted">
          <Loader2 aria-hidden className="mr-2 size-4 animate-spin" />
          Memuat data lingkungan…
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

          <InductiveFormSection title="Informasi Lingkungan">
            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="lingkungan-wilayah"
                className="text-sm font-medium text-fg"
              >
                Wilayah / Stasi *
              </label>
              <select
                id="lingkungan-wilayah"
                required
                value={wilayahId}
                onChange={(e) => setWilayahId(e.target.value)}
                className={inputClass}
              >
                <option value="">Pilih wilayah…</option>
                {wilayahOptions.map((w) => (
                  <option key={w.id} value={w.id}>
                    {w.nama}
                  </option>
                ))}
              </select>
            </div>

            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="lingkungan-nama"
                className="text-sm font-medium text-fg"
              >
                Nama Lingkungan *
              </label>
              <input
                id="lingkungan-nama"
                required
                value={nama}
                onChange={(e) => {
                  const val = e.target.value;
                  setNama(val);
                  if (!isEdit && !slugTouched) {
                    setSlug(slugifyCode(val));
                  }
                }}
                placeholder="Contoh: Lingkungan St. Lukas"
                className={inputClass}
              />
            </div>

            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="lingkungan-kode"
                className="text-sm font-medium text-fg"
              >
                Kode *
              </label>
              <input
                id="lingkungan-kode"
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
                htmlFor="lingkungan-slug"
                className="text-sm font-medium text-fg"
              >
                Slug *
              </label>
              <input
                id="lingkungan-slug"
                required
                value={slug}
                onChange={(e) => {
                  setSlugTouched(true);
                  setSlug(e.target.value);
                }}
                placeholder="lingkungan-st-lukas"
                className={`${inputClass} font-mono`}
              />
            </div>

            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="lingkungan-pelindung"
                className="text-sm font-medium text-fg"
              >
                Santo/Santa Pelindung (Opsional)
              </label>
              <input
                id="lingkungan-pelindung"
                value={pelindung}
                onChange={(e) => setPelindung(e.target.value)}
                className={inputClass}
              />
            </div>

            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <div className="flex flex-col gap-1.5">
                <label
                  htmlFor="lingkungan-ketua"
                  className="text-sm font-medium text-fg"
                >
                  Ketua Lingkungan (Opsional)
                </label>
                <input
                  id="lingkungan-ketua"
                  value={ketua}
                  onChange={(e) => setKetua(e.target.value)}
                  className={inputClass}
                />
              </div>

              <div className="flex flex-col gap-1.5">
                <label
                  htmlFor="lingkungan-telp"
                  className="text-sm font-medium text-fg"
                >
                  Telepon Ketua (Opsional)
                </label>
                <input
                  id="lingkungan-telp"
                  value={teleponKetua}
                  onChange={(e) => setTeleponKetua(e.target.value)}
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
                Lingkungan aktif
              </label>
            ) : null}
          </InductiveFormSection>

          <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
            <Link to="/tenant/lingkungan" className={buttonClass("outline")}>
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
            title="Hapus Lingkungan"
            description="Menghapus lingkungan tidak dapat dibatalkan apabila sudah tidak dipakai data umat."
            action={
              <Button
                variant="danger"
                onClick={() => setConfirmDelete(true)}
                disabled={deleteMut.isPending}
              >
                <Trash2 aria-hidden className="size-4" />
                Hapus Lingkungan
              </Button>
            }
          />
          <ConfirmDialog
            open={confirmDelete}
            title="Hapus Lingkungan?"
            description={`Lingkungan "${detail.data?.nama ?? kode}" akan dihapus secara permanen.`}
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
