import { ArrowLeft, Pencil, Plus, Save, Trash2 } from "lucide-react";
import { type FormEvent, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import { useMe } from "~/shared/api/session";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import {
  InductiveDangerZone,
  InductiveFormSection,
  InductivePageHeader,
} from "~/shared/ui/iui";
import { useDeleteKlerus, useUpdateKlerus } from "../api/actions";
import { resolveKlerusErrorMessage } from "../api/errors";
import {
  useKeuskupanOptions,
  useKevikepanOptions,
  useKlerusDetail,
  useKongregasiLookups,
  useParokiOptions,
} from "../api/queries";
import {
  canManageKlerus,
  canManageKlerusProfile,
  formatDateId,
  jabatanLabel,
  jenisLabel,
  KLERUS_JENIS_OPTIONS,
  KLERUS_STATUS_OPTIONS,
  KLERUS_TAHBISAN_OPTIONS,
  type KlerusJenis,
  type KlerusStatus,
  type KlerusTahbisan,
  scopeTypeLabel,
  statusLabel,
  statusTone,
  tahbisanLabel,
  toDateInputValue,
  toRfc3339Date,
  validateKlerusCore,
} from "../model";
import type { Route } from "./+types/KlerusDetailPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: "Detail Klerus — Domus" }];
}

const inputCls =
  "min-h-11 w-full rounded-lg border border-line bg-canvas px-3 py-2 text-base text-fg focus:border-primary focus:outline-none sm:text-sm";

export default function KlerusDetailPage() {
  const { t } = useTranslation();
  const { klerusId } = useParams();
  const navigate = useNavigate();
  const { data: me } = useMe();
  const canManageProfile = canManageKlerusProfile(me?.roles);
  const canManagePenugasan = canManageKlerus(me?.roles);

  const detailQuery = useKlerusDetail(klerusId);
  const klerus = detailQuery.data;

  const { data: keuskupanOptions = [] } = useKeuskupanOptions();
  const { data: kevikepanOptions = [] } = useKevikepanOptions();
  const { data: parokiOptions = [] } = useParokiOptions();
  const { data: kongregasiOptions = [] } = useKongregasiLookups();

  const updateKlerus = useUpdateKlerus();
  const deleteKlerus = useDeleteKlerus();

  const [editingSection, setEditingSection] = useState<
    "profile" | "contact" | null
  >(null);
  const [sectionError, setSectionError] = useState<string | null>(null);
  const [confirmDeleteOpen, setConfirmDeleteOpen] = useState(false);

  // Profile form state
  const [nama, setNama] = useState("");
  const [tahbisan, setTahbisan] = useState<KlerusTahbisan>("imam");
  const [jenis, setJenis] = useState<KlerusJenis>("diosesan");
  const [kongregasi, setKongregasi] = useState("");
  const [status, setStatus] = useState<KlerusStatus>("aktif");
  const [kode, setKode] = useState("");
  const [keuskupanId, setKeuskupanId] = useState("");
  const [tempatLahir, setTempatLahir] = useState("");
  const [tanggalLahir, setTanggalLahir] = useState("");
  const [tanggalTahbisan, setTanggalTahbisan] = useState("");

  // Contact form state
  const [email, setEmail] = useState("");
  const [telepon, setTelepon] = useState("");
  const [userId, setUserId] = useState("");
  const [catatan, setCatatan] = useState("");

  const keuskupanNameMap = useMemo(
    () => new Map(keuskupanOptions.map((k) => [k.id, k.nama])),
    [keuskupanOptions],
  );
  const kevikepanNameMap = useMemo(
    () => new Map(kevikepanOptions.map((k) => [k.id, k.nama])),
    [kevikepanOptions],
  );
  const parokiNameMap = useMemo(
    () => new Map(parokiOptions.map((p) => [p.id, p.nama])),
    [parokiOptions],
  );

  const sortedPenugasan = useMemo(() => {
    const list = [...(klerus?.penugasan ?? [])];
    return list.sort((a, b) => {
      if (Boolean(a.aktif) !== Boolean(b.aktif)) {
        return a.aktif ? -1 : 1;
      }
      return (b.tanggalMulai ?? "").localeCompare(a.tanggalMulai ?? "");
    });
  }, [klerus?.penugasan]);

  function startEditProfile() {
    if (!klerus) return;
    setSectionError(null);
    setNama(klerus.nama ?? "");
    setTahbisan((klerus.tahbisan as KlerusTahbisan) || "imam");
    setJenis((klerus.jenis as KlerusJenis) || "diosesan");
    setKongregasi(klerus.kongregasi ?? "");
    setStatus((klerus.status as KlerusStatus) || "aktif");
    setKode(klerus.kode ?? "");
    setKeuskupanId(klerus.keuskupanId ?? "");
    setTempatLahir(klerus.tempatLahir ?? "");
    setTanggalLahir(toDateInputValue(klerus.tanggalLahir));
    setTanggalTahbisan(toDateInputValue(klerus.tanggalTahbisan));
    setEditingSection("profile");
  }

  function startEditContact() {
    if (!klerus) return;
    setSectionError(null);
    setEmail(klerus.email ?? "");
    setTelepon(klerus.telepon ?? "");
    setUserId(klerus.userId ?? "");
    setCatatan(klerus.catatan ?? "");
    setEditingSection("contact");
  }

  async function saveProfile(e: FormEvent) {
    e.preventDefault();
    if (!klerusId) return;
    setSectionError(null);

    const err = validateKlerusCore({ nama, jenis, kongregasi });
    if (err) {
      setSectionError(err);
      return;
    }

    try {
      await updateKlerus.mutateAsync({
        id: klerusId,
        body: {
          nama: nama.trim(),
          tahbisan,
          jenis,
          kongregasi: jenis === "religius" ? kongregasi.trim() : "",
          status,
          kode: kode.trim() || undefined,
          keuskupanId: keuskupanId || undefined,
          tempatLahir: tempatLahir.trim() || undefined,
          tanggalLahir: toRfc3339Date(tanggalLahir),
          tanggalTahbisan: toRfc3339Date(tanggalTahbisan),
        },
      });
      setEditingSection(null);
    } catch (e2) {
      setSectionError(resolveKlerusErrorMessage(e2));
    }
  }

  async function saveContact(e: FormEvent) {
    e.preventDefault();
    if (!klerusId) return;
    setSectionError(null);

    try {
      await updateKlerus.mutateAsync({
        id: klerusId,
        body: {
          email: email.trim(),
          telepon: telepon.trim(),
          userId: userId.trim() || undefined,
          catatan: catatan.trim(),
        },
      });
      setEditingSection(null);
    } catch (e2) {
      setSectionError(resolveKlerusErrorMessage(e2));
    }
  }

  async function handleDelete() {
    if (!klerusId) return;
    setSectionError(null);
    try {
      await deleteKlerus.mutateAsync(klerusId);
      setConfirmDeleteOpen(false);
      navigate("/klerus");
    } catch (e2) {
      setConfirmDeleteOpen(false);
      setSectionError(resolveKlerusErrorMessage(e2));
    }
  }

  if (detailQuery.isLoading) {
    return (
      <div className="mx-auto flex w-full max-w-4xl flex-col gap-4">
        <div className="h-16 animate-pulse rounded-xl bg-surface" />
        <div className="h-48 animate-pulse rounded-xl bg-surface" />
      </div>
    );
  }

  if (detailQuery.isError || !klerus) {
    return (
      <div className="mx-auto flex w-full max-w-4xl flex-col gap-4">
        <Card className="border-danger/30 bg-danger-bg/40 p-4 text-sm text-danger-fg">
          {detailQuery.isError
            ? resolveKlerusErrorMessage(detailQuery.error)
            : "Data klerus tidak ditemukan."}
        </Card>
        <div>
          <Link to="/klerus" className={buttonClass("outline")}>
            <ArrowLeft aria-hidden className="size-4" />
            <span>Kembali ke Direktori</span>
          </Link>
        </div>
      </div>
    );
  }

  const displayName = klerus.namaTampilan || klerus.nama || "Klerus";

  function unitNameForPenugasan(p: (typeof sortedPenugasan)[number]): string {
    if (p.scopeType === "paroki") {
      return parokiNameMap.get(p.parokiId) ?? p.parokiId ?? "-";
    }
    if (p.scopeType === "kevikepan") {
      return kevikepanNameMap.get(p.kevikepanId) ?? p.kevikepanId ?? "-";
    }
    return keuskupanNameMap.get(p.keuskupanId) ?? p.keuskupanId ?? "-";
  }

  return (
    <div className="mx-auto flex w-full max-w-4xl flex-col gap-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("header.homeLink"), to: "/" },
          { label: t("apps.klerus.name"), to: "/klerus" },
          { label: displayName },
        ]}
        title={displayName}
        subtitle={`${tahbisanLabel(klerus.tahbisan)} · ${jenisLabel(klerus.jenis)}${klerus.kongregasi ? ` (${klerus.kongregasi})` : ""}${klerus.kode ? ` · Kode ${klerus.kode}` : ""}`}
        action={
          <div className="flex flex-wrap items-center gap-2">
            <Badge tone={statusTone(klerus.status)}>
              {statusLabel(klerus.status)}
            </Badge>
            <Link to="/klerus" className={buttonClass("outline")}>
              <ArrowLeft aria-hidden className="size-4" />
              <span>Kembali</span>
            </Link>
          </div>
        }
      />

      {sectionError ? (
        <Card className="border-danger/30 bg-danger-bg/40 p-4 text-sm text-danger-fg">
          {sectionError}
        </Card>
      ) : null}

      {/* Section 1: Profil & Tahbisan */}
      <InductiveFormSection
        title="Profil & Tahbisan"
        description="Identitas kanonik, status inkardinasi, dan tanggal tahbisan."
      >
        {editingSection === "profile" ? (
          <form onSubmit={saveProfile} className="flex flex-col gap-4">
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <div className="sm:col-span-2">
                <label
                  htmlFor="edit-nama"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Nama Lengkap (tanpa gelar) *
                </label>
                <input
                  id="edit-nama"
                  type="text"
                  required
                  value={nama}
                  onChange={(e) => setNama(e.target.value)}
                  className={inputCls}
                />
              </div>

              <div>
                <label
                  htmlFor="edit-tahbisan"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Tahbisan *
                </label>
                <select
                  id="edit-tahbisan"
                  value={tahbisan}
                  onChange={(e) =>
                    setTahbisan(e.target.value as KlerusTahbisan)
                  }
                  className={inputCls}
                >
                  {KLERUS_TAHBISAN_OPTIONS.map((opt) => (
                    <option key={opt.value} value={opt.value}>
                      {opt.label}
                    </option>
                  ))}
                </select>
              </div>

              <div>
                <label
                  htmlFor="edit-jenis"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Jenis Klerus *
                </label>
                <select
                  id="edit-jenis"
                  value={jenis}
                  onChange={(e) => {
                    const next = e.target.value as KlerusJenis;
                    setJenis(next);
                    if (next !== "religius") setKongregasi("");
                  }}
                  className={inputCls}
                >
                  {KLERUS_JENIS_OPTIONS.map((opt) => (
                    <option key={opt.value} value={opt.value}>
                      {opt.label}
                    </option>
                  ))}
                </select>
              </div>

              {jenis === "religius" ? (
                <div className="sm:col-span-2">
                  <label
                    htmlFor="edit-kongregasi"
                    className="mb-1 block text-sm font-medium text-fg"
                  >
                    Kongregasi / Tarekat *
                  </label>
                  <select
                    id="edit-kongregasi"
                    required
                    value={kongregasi}
                    onChange={(e) => setKongregasi(e.target.value)}
                    className={inputCls}
                  >
                    <option value="">Pilih kongregasi / tarekat…</option>
                    {kongregasiOptions.map((opt) => (
                      <option key={opt.id ?? opt.code} value={opt.code ?? ""}>
                        {opt.code}
                        {opt.label && opt.label !== opt.code
                          ? ` — ${opt.label}`
                          : ""}
                      </option>
                    ))}
                  </select>
                </div>
              ) : null}

              <div>
                <label
                  htmlFor="edit-status"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Status
                </label>
                <select
                  id="edit-status"
                  value={status}
                  onChange={(e) => setStatus(e.target.value as KlerusStatus)}
                  className={inputCls}
                >
                  {KLERUS_STATUS_OPTIONS.map((opt) => (
                    <option key={opt.value} value={opt.value}>
                      {opt.label}
                    </option>
                  ))}
                </select>
              </div>

              <div>
                <label
                  htmlFor="edit-keuskupan"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Keuskupan Asal
                </label>
                <select
                  id="edit-keuskupan"
                  value={keuskupanId}
                  onChange={(e) => setKeuskupanId(e.target.value)}
                  className={inputCls}
                >
                  <option value="">Tidak ditentukan</option>
                  {keuskupanOptions.map((k) => (
                    <option key={k.id} value={k.id ?? ""}>
                      {k.nama}
                    </option>
                  ))}
                </select>
              </div>

              <div>
                <label
                  htmlFor="edit-kode"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Kode
                </label>
                <input
                  id="edit-kode"
                  type="text"
                  value={kode}
                  onChange={(e) => setKode(e.target.value)}
                  className={inputCls}
                />
              </div>

              <div>
                <label
                  htmlFor="edit-tanggal-tahbisan"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Tanggal Tahbisan
                </label>
                <input
                  id="edit-tanggal-tahbisan"
                  type="date"
                  value={tanggalTahbisan}
                  onChange={(e) => setTanggalTahbisan(e.target.value)}
                  className={inputCls}
                />
              </div>

              <div>
                <label
                  htmlFor="edit-tempat-lahir"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Tempat Lahir
                </label>
                <input
                  id="edit-tempat-lahir"
                  type="text"
                  value={tempatLahir}
                  onChange={(e) => setTempatLahir(e.target.value)}
                  className={inputCls}
                />
              </div>

              <div>
                <label
                  htmlFor="edit-tanggal-lahir"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Tanggal Lahir
                </label>
                <input
                  id="edit-tanggal-lahir"
                  type="date"
                  value={tanggalLahir}
                  onChange={(e) => setTanggalLahir(e.target.value)}
                  className={inputCls}
                />
              </div>
            </div>

            <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
              <Button
                variant="outline"
                onClick={() => setEditingSection(null)}
                disabled={updateKlerus.isPending}
              >
                Batal
              </Button>
              <Button type="submit" disabled={updateKlerus.isPending}>
                <Save aria-hidden className="size-4" />
                <span>Simpan Profil</span>
              </Button>
            </div>
          </form>
        ) : (
          <div className="flex flex-col gap-4">
            <dl className="grid grid-cols-1 gap-4 text-sm sm:grid-cols-2">
              <div>
                <dt className="text-xs font-medium text-muted">Nama Murni</dt>
                <dd className="mt-0.5 font-medium text-fg">
                  {klerus.nama || "-"}
                </dd>
              </div>
              <div>
                <dt className="text-xs font-medium text-muted">
                  Nama Tampilan
                </dt>
                <dd className="mt-0.5 font-medium text-fg">{displayName}</dd>
              </div>
              <div>
                <dt className="text-xs font-medium text-muted">Tahbisan</dt>
                <dd className="mt-0.5 text-fg">
                  {tahbisanLabel(klerus.tahbisan)}
                </dd>
              </div>
              <div>
                <dt className="text-xs font-medium text-muted">
                  Jenis & Kongregasi
                </dt>
                <dd className="mt-0.5 text-fg">
                  {jenisLabel(klerus.jenis)}
                  {klerus.kongregasi ? ` — ${klerus.kongregasi}` : ""}
                </dd>
              </div>
              <div>
                <dt className="text-xs font-medium text-muted">
                  Keuskupan Asal
                </dt>
                <dd className="mt-0.5 text-fg">
                  {klerus.keuskupanId
                    ? (keuskupanNameMap.get(klerus.keuskupanId) ??
                      klerus.keuskupanId)
                    : "-"}
                </dd>
              </div>
              <div>
                <dt className="text-xs font-medium text-muted">
                  Tanggal Tahbisan
                </dt>
                <dd className="mt-0.5 text-fg">
                  {formatDateId(klerus.tanggalTahbisan)}
                </dd>
              </div>
              <div>
                <dt className="text-xs font-medium text-muted">
                  Tempat / Tanggal Lahir
                </dt>
                <dd className="mt-0.5 text-fg">
                  {klerus.tempatLahir || "-"}
                  {klerus.tanggalLahir
                    ? `, ${formatDateId(klerus.tanggalLahir)}`
                    : ""}
                </dd>
              </div>
              <div>
                <dt className="text-xs font-medium text-muted">Kode Klerus</dt>
                <dd className="mt-0.5 font-mono text-xs text-fg">
                  {klerus.kode || "-"}
                </dd>
              </div>
            </dl>
            {canManageProfile ? (
              <div className="flex justify-end">
                <Button variant="outline" onClick={startEditProfile}>
                  <Pencil aria-hidden className="size-4" />
                  <span>Ubah Profil</span>
                </Button>
              </div>
            ) : null}
          </div>
        )}
      </InductiveFormSection>

      {/* Section 2: Kontak & Tautan Akun Domus */}
      <InductiveFormSection
        title="Kontak & Tautan Akun Domus"
        description="Informasi kontak pelayanan dan tautan akun pengguna Domus."
      >
        {editingSection === "contact" ? (
          <form onSubmit={saveContact} className="flex flex-col gap-4">
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <div>
                <label
                  htmlFor="edit-email"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Email
                </label>
                <input
                  id="edit-email"
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  className={inputCls}
                />
              </div>

              <div>
                <label
                  htmlFor="edit-telepon"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Telepon / WhatsApp
                </label>
                <input
                  id="edit-telepon"
                  type="tel"
                  value={telepon}
                  onChange={(e) => setTelepon(e.target.value)}
                  className={inputCls}
                />
              </div>

              <div className="sm:col-span-2">
                <label
                  htmlFor="edit-user-id"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  ID Akun Domus (opsional)
                </label>
                <input
                  id="edit-user-id"
                  type="text"
                  value={userId}
                  onChange={(e) => setUserId(e.target.value)}
                  placeholder="UUID pengguna Domus"
                  className={inputCls}
                />
              </div>

              <div className="sm:col-span-2">
                <label
                  htmlFor="edit-catatan"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Catatan
                </label>
                <textarea
                  id="edit-catatan"
                  rows={3}
                  value={catatan}
                  onChange={(e) => setCatatan(e.target.value)}
                  className={inputCls}
                />
              </div>
            </div>

            <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
              <Button
                variant="outline"
                onClick={() => setEditingSection(null)}
                disabled={updateKlerus.isPending}
              >
                Batal
              </Button>
              <Button type="submit" disabled={updateKlerus.isPending}>
                <Save aria-hidden className="size-4" />
                <span>Simpan Kontak</span>
              </Button>
            </div>
          </form>
        ) : (
          <div className="flex flex-col gap-4">
            <dl className="grid grid-cols-1 gap-4 text-sm sm:grid-cols-2">
              <div>
                <dt className="text-xs font-medium text-muted">Email</dt>
                <dd className="mt-0.5 text-fg">{klerus.email || "-"}</dd>
              </div>
              <div>
                <dt className="text-xs font-medium text-muted">Telepon</dt>
                <dd className="mt-0.5 text-fg">{klerus.telepon || "-"}</dd>
              </div>
              <div className="sm:col-span-2">
                <dt className="text-xs font-medium text-muted">
                  Tautan Akun Domus
                </dt>
                <dd className="mt-0.5 font-mono text-xs text-fg">
                  {klerus.userId || "Belum tertaut"}
                </dd>
              </div>
              <div className="sm:col-span-2">
                <dt className="text-xs font-medium text-muted">Catatan</dt>
                <dd className="mt-0.5 whitespace-pre-line text-fg">
                  {klerus.catatan || "-"}
                </dd>
              </div>
            </dl>
            {canManageProfile ? (
              <div className="flex justify-end">
                <Button variant="outline" onClick={startEditContact}>
                  <Pencil aria-hidden className="size-4" />
                  <span>Ubah Kontak</span>
                </Button>
              </div>
            ) : null}
          </div>
        )}
      </InductiveFormSection>

      {/* Section 3: Penugasan Aktif & Riwayat Pelayanan */}
      <InductiveFormSection
        title="Penugasan Aktif & Riwayat Pelayanan"
        description="Daftar penugasan kanonik di paroki, kevikepan, dan keuskupan."
      >
        {canManagePenugasan ? (
          <div className="flex justify-end">
            <Link
              to={`/klerus/${klerusId}/penugasan/new`}
              className={buttonClass("primary")}
            >
              <Plus aria-hidden className="size-4" />
              <span>Tambah Penugasan</span>
            </Link>
          </div>
        ) : null}

        {sortedPenugasan.length === 0 ? (
          <p className="text-sm text-muted">
            Belum ada riwayat penugasan untuk klerus ini.
          </p>
        ) : (
          <div className="flex flex-col gap-3">
            {sortedPenugasan.map((p) => (
              <div
                key={p.id}
                className="flex flex-col justify-between gap-3 rounded-xl border border-line bg-canvas p-4 sm:flex-row sm:items-center"
              >
                <div className="min-w-0 flex-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="text-base font-semibold text-fg">
                      {jabatanLabel(p.jabatan)}
                    </span>
                    <Badge tone={p.aktif ? "success" : "neutral"}>
                      {p.aktif ? "Aktif" : "Riwayat"}
                    </Badge>
                  </div>
                  <p className="mt-1 text-sm text-fg">
                    {scopeTypeLabel(p.scopeType)} · {unitNameForPenugasan(p)}
                  </p>
                  {p.keteranganJabatan ? (
                    <p className="mt-0.5 text-xs text-muted">
                      {p.keteranganJabatan}
                    </p>
                  ) : null}
                  <p className="mt-1 text-xs text-muted">
                    {formatDateId(p.tanggalMulai)} —{" "}
                    {p.tanggalSelesai
                      ? formatDateId(p.tanggalSelesai)
                      : "Sekarang"}
                    {p.nomorSk ? ` · SK: ${p.nomorSk}` : ""}
                  </p>
                  {p.catatan ? (
                    <p className="mt-1 text-xs text-muted">{p.catatan}</p>
                  ) : null}
                </div>

                {canManagePenugasan && p.id ? (
                  <div className="shrink-0">
                    <Link
                      to={`/klerus/${klerusId}/penugasan/${p.id}/edit`}
                      className={buttonClass("outline")}
                    >
                      <Pencil aria-hidden className="size-4" />
                      <span>Ubah</span>
                    </Link>
                  </div>
                ) : null}
              </div>
            ))}
          </div>
        )}
      </InductiveFormSection>

      {/* Section 4: Danger Zone */}
      {canManageProfile ? (
        <InductiveDangerZone
          title="Hapus Profil Klerus"
          description="Menghapus profil klerus hanya dapat dilakukan jika tidak ada penugasan aktif."
          action={
            <Button
              variant="danger"
              onClick={() => setConfirmDeleteOpen(true)}
              disabled={deleteKlerus.isPending}
            >
              <Trash2 aria-hidden className="size-4" />
              <span>Hapus Klerus</span>
            </Button>
          }
        />
      ) : null}

      <ConfirmDialog
        open={confirmDeleteOpen}
        title="Hapus Profil Klerus?"
        description={`Profil ${displayName} akan dihapus dari direktori aktif. Pastikan seluruh penugasan aktif telah diakhiri terlebih dahulu.`}
        confirmLabel="Ya, Hapus"
        pending={deleteKlerus.isPending}
        onConfirm={handleDelete}
        onCancel={() => setConfirmDeleteOpen(false)}
      />
    </div>
  );
}
