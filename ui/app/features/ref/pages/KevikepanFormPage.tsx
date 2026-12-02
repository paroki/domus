import { useEffect, useState } from "react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router";
import { useMe } from "~/shared/api/session";
import { Button, buttonClass } from "~/shared/ui/Button";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import {
  InductiveDangerZone,
  InductiveFormSection,
  InductivePageHeader,
} from "~/shared/ui/iui";
import {
  useCreateKevikepan,
  useDeleteKevikepan,
  useUpdateKevikepan,
} from "../api/actions";
import { useKeuskupanSearch, useKevikepanDetail } from "../api/queries";
import { canManageGerejawi, slugifyCode } from "../model";

export function meta() {
  return [{ title: "Formulir Kevikepan — Domus" }];
}

export default function KevikepanFormPage() {
  const { id } = useParams();
  const isEdit = Boolean(id);
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();
  const { data: me, isLoading: meLoading } = useMe();
  const canManage = canManageGerejawi(me?.roles);

  const keuskupanQuery = useKeuskupanSearch({}, canManage);
  const keuskupanList =
    keuskupanQuery.data?.pages.flatMap((p) => p.data ?? []) ?? [];
  const detail = useKevikepanDetail(id ?? "", isEdit && canManage);

  const createMut = useCreateKevikepan();
  const updateMut = useUpdateKevikepan();
  const deleteMut = useDeleteKevikepan();

  const [keuskupanId, setKeuskupanId] = useState(
    searchParams.get("keuskupanId") ?? "",
  );
  const [nama, setNama] = useState("");
  const [kode, setKode] = useState("");
  const [slug, setSlug] = useState("");
  const [slugTouched, setSlugTouched] = useState(false);
  const [vikep, setVikep] = useState("");
  const [alamat, setAlamat] = useState("");
  const [telepon, setTelepon] = useState("");
  const [email, setEmail] = useState("");
  const [active, setActive] = useState(true);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [confirmDelete, setConfirmDelete] = useState(false);

  useEffect(() => {
    if (!detail.data) return;
    setKeuskupanId(detail.data.keuskupanId ?? "");
    setNama(detail.data.nama ?? "");
    setKode(detail.data.kode != null ? String(detail.data.kode) : "");
    setSlug(detail.data.slug ?? "");
    setVikep(detail.data.vikep ?? "");
    setAlamat(detail.data.alamat ?? "");
    setTelepon(detail.data.telepon ?? "");
    setEmail(detail.data.email ?? "");
    setActive(detail.data.active ?? true);
  }, [detail.data]);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setErrorMsg(null);
    const kodeNum = Number(kode);
    if (!Number.isInteger(kodeNum) || kodeNum <= 0) {
      setErrorMsg("Kode harus berupa angka bulat positif.");
      return;
    }
    try {
      if (isEdit && id) {
        await updateMut.mutateAsync({
          id,
          body: {
            keuskupanId,
            kode: kodeNum,
            slug: slug.trim(),
            nama: nama.trim(),
            vikep: vikep.trim(),
            alamat: alamat.trim(),
            telepon: telepon.trim(),
            email: email.trim(),
            active,
          },
        });
      } else {
        await createMut.mutateAsync({
          keuskupanId,
          kode: kodeNum,
          slug: (slug || slugifyCode(nama)).trim(),
          nama: nama.trim(),
          vikep: vikep.trim() || undefined,
          alamat: alamat.trim() || undefined,
          telepon: telepon.trim() || undefined,
          email: email.trim() || undefined,
        });
      }
      navigate(
        keuskupanId
          ? `/settings/gerejawi/kevikepan?keuskupanId=${keuskupanId}`
          : "/settings/gerejawi/kevikepan",
      );
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Gagal menyimpan.");
    }
  }

  async function handleDelete() {
    if (!id) return;
    setErrorMsg(null);
    try {
      await deleteMut.mutateAsync(id);
      navigate("/settings/gerejawi/kevikepan");
    } catch (err) {
      setConfirmDelete(false);
      setErrorMsg(err instanceof Error ? err.message : "Gagal menghapus.");
    }
  }

  const pending = createMut.isPending || updateMut.isPending;

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-1 flex-col gap-6 px-4 py-6 sm:px-6 sm:py-8">
      <InductivePageHeader
        breadcrumbs={[
          { label: "Beranda", to: "/" },
          { label: "Pengaturan", to: "/settings" },
          { label: "Struktur Gerejawi", to: "/settings/gerejawi" },
          { label: "Kevikepan", to: "/settings/gerejawi/kevikepan" },
          { label: isEdit ? "Ubah Kevikepan" : "Tambah Kevikepan" },
        ]}
        title={isEdit ? "Ubah Kevikepan" : "Tambah Kevikepan"}
        subtitle={
          isEdit
            ? "Perbarui data kevikepan atau kelola status aktifnya."
            : "Tambahkan kevikepan baru di bawah keuskupan."
        }
      />

      {!meLoading && !canManage ? (
        <div
          role="alert"
          className="rounded-xl border border-warning-fg/30 bg-warning-bg px-4 py-3 text-sm text-warning-fg"
        >
          Hanya Super Admin yang dapat mengelola kevikepan.
        </div>
      ) : null}

      {errorMsg ? (
        <div
          role="alert"
          className="rounded-xl border border-danger-fg/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
        >
          {errorMsg}
        </div>
      ) : null}

      {canManage ? (
        <>
          <form onSubmit={handleSubmit} className="flex flex-col gap-6">
            <InductiveFormSection title="Identitas Kevikepan">
              <div className="flex flex-col gap-1.5">
                <label
                  htmlFor="kevikepan-keuskupan"
                  className="text-xs font-semibold text-muted"
                >
                  Keuskupan Induk
                </label>
                <select
                  id="kevikepan-keuskupan"
                  required
                  value={keuskupanId}
                  onChange={(e) => setKeuskupanId(e.target.value)}
                  className="h-11 rounded-lg border border-line bg-canvas px-3 text-base text-fg focus:border-primary focus:outline-none sm:text-sm"
                >
                  <option value="">Pilih keuskupan…</option>
                  {keuskupanList.map((k) => (
                    <option key={k.id} value={k.id}>
                      {k.nama}
                    </option>
                  ))}
                </select>
              </div>

              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="kevikepan-nama"
                    className="text-xs font-semibold text-muted"
                  >
                    Nama Kevikepan
                  </label>
                  <input
                    id="kevikepan-nama"
                    required
                    value={nama}
                    onChange={(e) => {
                      const next = e.target.value;
                      setNama(next);
                      if (!isEdit && !slugTouched) {
                        setSlug(slugifyCode(next));
                      }
                    }}
                    placeholder="mis. Kevikepan Jakarta Pusat"
                    className="h-11 rounded-lg border border-line bg-canvas px-3 text-base text-fg focus:border-primary focus:outline-none sm:text-sm"
                  />
                </div>
                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="kevikepan-kode"
                    className="text-xs font-semibold text-muted"
                  >
                    Kode Kevikepan
                  </label>
                  <input
                    id="kevikepan-kode"
                    type="number"
                    min={1}
                    required
                    value={kode}
                    onChange={(e) => setKode(e.target.value)}
                    placeholder="mis. 1"
                    className="h-11 rounded-lg border border-line bg-canvas px-3 font-mono text-base text-fg focus:border-primary focus:outline-none sm:text-sm"
                  />
                </div>
                <div className="flex flex-col gap-1.5 sm:col-span-2">
                  <label
                    htmlFor="kevikepan-slug"
                    className="text-xs font-semibold text-muted"
                  >
                    Slug
                  </label>
                  <input
                    id="kevikepan-slug"
                    required
                    value={slug}
                    onChange={(e) => {
                      setSlugTouched(true);
                      setSlug(e.target.value);
                    }}
                    placeholder="mis. pusat"
                    className="h-11 rounded-lg border border-line bg-canvas px-3 font-mono text-base text-fg focus:border-primary focus:outline-none sm:text-sm"
                  />
                </div>
              </div>

              <div className="flex flex-col gap-1.5">
                <label
                  htmlFor="kevikepan-vikep"
                  className="text-xs font-semibold text-muted"
                >
                  Vikaris Episkopal (opsional)
                </label>
                <input
                  id="kevikepan-vikep"
                  value={vikep}
                  onChange={(e) => setVikep(e.target.value)}
                  placeholder="mis. RD. Antonius"
                  className="h-11 rounded-lg border border-line bg-canvas px-3 text-base text-fg focus:border-primary focus:outline-none sm:text-sm"
                />
              </div>

              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="kevikepan-telepon"
                    className="text-xs font-semibold text-muted"
                  >
                    Telepon (opsional)
                  </label>
                  <input
                    id="kevikepan-telepon"
                    value={telepon}
                    onChange={(e) => setTelepon(e.target.value)}
                    placeholder="+6221..."
                    className="h-11 rounded-lg border border-line bg-canvas px-3 text-base text-fg focus:border-primary focus:outline-none sm:text-sm"
                  />
                </div>
                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="kevikepan-email"
                    className="text-xs font-semibold text-muted"
                  >
                    Email (opsional)
                  </label>
                  <input
                    id="kevikepan-email"
                    type="email"
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    placeholder="sekretariat@kevikepan.or.id"
                    className="h-11 rounded-lg border border-line bg-canvas px-3 text-base text-fg focus:border-primary focus:outline-none sm:text-sm"
                  />
                </div>
              </div>

              <div className="flex flex-col gap-1.5">
                <label
                  htmlFor="kevikepan-alamat"
                  className="text-xs font-semibold text-muted"
                >
                  Alamat (opsional)
                </label>
                <textarea
                  id="kevikepan-alamat"
                  rows={2}
                  value={alamat}
                  onChange={(e) => setAlamat(e.target.value)}
                  placeholder="Alamat kantor kevikepan"
                  className="rounded-lg border border-line bg-canvas p-3 text-base text-fg focus:border-primary focus:outline-none sm:text-sm"
                />
              </div>

              {isEdit ? (
                <label className="inline-flex min-h-11 items-center gap-2 text-sm text-fg">
                  <input
                    type="checkbox"
                    checked={active}
                    onChange={(e) => setActive(e.target.checked)}
                    className="size-4 accent-primary"
                  />
                  Kevikepan Aktif
                </label>
              ) : null}

              <div className="flex flex-col-reverse items-stretch justify-end gap-2 pt-2 sm:flex-row sm:items-center">
                <Link
                  to="/settings/gerejawi/kevikepan"
                  className={`${buttonClass("outline")} w-full sm:w-auto`}
                >
                  Batal
                </Link>
                <Button
                  type="submit"
                  disabled={pending}
                  className="w-full sm:w-auto"
                >
                  {pending ? "Menyimpan…" : "Simpan Kevikepan"}
                </Button>
              </div>
            </InductiveFormSection>
          </form>

          {isEdit ? (
            <InductiveDangerZone
              title="Hapus Kevikepan"
              description="Menghapus kevikepan tidak dapat dilakukan jika masih memiliki paroki."
              action={
                <Button
                  variant="danger"
                  disabled={deleteMut.isPending}
                  onClick={() => setConfirmDelete(true)}
                >
                  Hapus Kevikepan
                </Button>
              }
            />
          ) : null}

          <ConfirmDialog
            open={confirmDelete}
            title="Hapus kevikepan ini?"
            description="Pastikan tidak ada paroki yang masih terhubung dengan kevikepan ini."
            confirmLabel="Ya, Hapus"
            pending={deleteMut.isPending}
            onConfirm={handleDelete}
            onCancel={() => setConfirmDelete(false)}
          />
        </>
      ) : null}
    </div>
  );
}
