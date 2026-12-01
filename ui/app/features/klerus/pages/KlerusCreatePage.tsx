import { ArrowLeft, Save } from "lucide-react";
import { type FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate } from "react-router";
import { getActiveKeuskupanId, useMe } from "~/shared/api/session";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { InductiveFormSection, InductivePageHeader } from "~/shared/ui/iui";
import { useCreateKlerus, useCreateKlerusPenugasan } from "../api/actions";
import { resolveKlerusErrorMessage } from "../api/errors";
import {
  useKeuskupanOptions,
  useKevikepanOptions,
  useKongregasiLookups,
  useParokiOptions,
} from "../api/queries";
import {
  allowedPenugasanScopes,
  jabatanOptionsForScope,
  KLERUS_JENIS_OPTIONS,
  KLERUS_SCOPE_OPTIONS,
  KLERUS_STATUS_OPTIONS,
  KLERUS_TAHBISAN_OPTIONS,
  type KlerusJabatan,
  type KlerusJenis,
  type KlerusScopeType,
  type KlerusStatus,
  type KlerusTahbisan,
  toRfc3339Date,
  validateKlerusCore,
  validatePenugasanInput,
} from "../model";
import type { Route } from "./+types/KlerusCreatePage";

export function meta({}: Route.MetaArgs) {
  return [{ title: "Tambah Klerus — Domus" }];
}

const inputCls =
  "min-h-11 w-full rounded-lg border border-line bg-canvas px-3 py-2 text-base text-fg focus:border-primary focus:outline-none sm:text-sm";

export default function KlerusCreatePage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { data: me } = useMe();

  const scopes = allowedPenugasanScopes(me?.roles);
  const defaultScope: KlerusScopeType = scopes[0] ?? "paroki";
  const activeKeuskupanId = getActiveKeuskupanId() ?? "";
  const activeParokiId = me?.activeParokiId ?? "";

  const [nama, setNama] = useState("");
  const [tahbisan, setTahbisan] = useState<KlerusTahbisan>("imam");
  const [jenis, setJenis] = useState<KlerusJenis>("diosesan");
  const [kongregasi, setKongregasi] = useState("");
  const [status, setStatus] = useState<KlerusStatus>("aktif");
  const [kode, setKode] = useState("");
  const [keuskupanId, setKeuskupanId] = useState(activeKeuskupanId);
  const [tempatLahir, setTempatLahir] = useState("");
  const [tanggalLahir, setTanggalLahir] = useState("");
  const [tanggalTahbisan, setTanggalTahbisan] = useState("");
  const [email, setEmail] = useState("");
  const [telepon, setTelepon] = useState("");
  const [catatan, setCatatan] = useState("");

  // Optional initial assignment ("Penugasan Awal")
  const [withInitialPenugasan, setWithInitialPenugasan] = useState(false);
  const [scopeType, setScopeType] = useState<KlerusScopeType>(defaultScope);
  const [targetKeuskupanId, setTargetKeuskupanId] = useState(activeKeuskupanId);
  const [targetKevikepanId, setTargetKevikepanId] = useState("");
  const [targetParokiId, setTargetParokiId] = useState(activeParokiId);
  const [jabatan, setJabatan] = useState<KlerusJabatan>("pastor_kepala");
  const [keteranganJabatan, setKeteranganJabatan] = useState("");
  const [nomorSk, setNomorSk] = useState("");
  const [tanggalMulai, setTanggalMulai] = useState(() =>
    new Date().toISOString().slice(0, 10),
  );
  const [tanggalSelesai, setTanggalSelesai] = useState("");
  const [penugasanAktif, setPenugasanAktif] = useState(true);
  const [penugasanCatatan, setPenugasanCatatan] = useState("");

  const [formError, setFormError] = useState<string | null>(null);

  useEffect(() => {
    if (activeParokiId && !targetParokiId) {
      setTargetParokiId(activeParokiId);
    }
  }, [activeParokiId, targetParokiId]);

  useEffect(() => {
    const validJabatans = jabatanOptionsForScope(scopeType);
    if (!validJabatans.some((j) => j.value === jabatan)) {
      setJabatan(validJabatans[0]?.value ?? "lainnya");
    }
  }, [scopeType, jabatan]);

  const { data: kongregasiOptions = [] } = useKongregasiLookups(
    jenis === "religius",
  );
  const { data: keuskupanOptions = [] } = useKeuskupanOptions();
  const { data: kevikepanOptions = [] } = useKevikepanOptions(
    keuskupanId || undefined,
    withInitialPenugasan && scopeType === "kevikepan",
  );
  const { data: parokiOptions = [] } = useParokiOptions(
    keuskupanId || undefined,
    withInitialPenugasan && scopeType === "paroki",
  );

  const createKlerus = useCreateKlerus();
  const createPenugasan = useCreateKlerusPenugasan();
  const pending = createKlerus.isPending || createPenugasan.isPending;

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setFormError(null);

    const coreErr = validateKlerusCore({ nama, jenis, kongregasi });
    if (coreErr) {
      setFormError(coreErr);
      return;
    }

    if (withInitialPenugasan) {
      const penugasanErr = validatePenugasanInput({
        scopeType,
        keuskupanId: targetKeuskupanId,
        kevikepanId: targetKevikepanId,
        parokiId: targetParokiId,
        jabatan,
        tanggalMulai,
      });
      if (penugasanErr) {
        setFormError(penugasanErr);
        return;
      }
    }

    try {
      const created = await createKlerus.mutateAsync({
        nama: nama.trim(),
        tahbisan,
        jenis,
        kongregasi: jenis === "religius" ? kongregasi.trim() : undefined,
        status,
        kode: kode.trim() || undefined,
        keuskupanId: keuskupanId || undefined,
        tempatLahir: tempatLahir.trim() || undefined,
        tanggalLahir: toRfc3339Date(tanggalLahir),
        tanggalTahbisan: toRfc3339Date(tanggalTahbisan),
        email: email.trim() || undefined,
        telepon: telepon.trim() || undefined,
        catatan: catatan.trim() || undefined,
      });

      if (!created?.id) {
        navigate("/klerus");
        return;
      }

      if (withInitialPenugasan) {
        await createPenugasan.mutateAsync({
          klerusId: created.id,
          body: {
            scopeType,
            keuskupanId:
              scopeType === "keuskupan" ? targetKeuskupanId : undefined,
            kevikepanId:
              scopeType === "kevikepan" ? targetKevikepanId : undefined,
            parokiId: scopeType === "paroki" ? targetParokiId : undefined,
            jabatan,
            keteranganJabatan: keteranganJabatan.trim() || undefined,
            nomorSk: nomorSk.trim() || undefined,
            tanggalMulai: toRfc3339Date(tanggalMulai) ?? tanggalMulai,
            tanggalSelesai: toRfc3339Date(tanggalSelesai),
            aktif: penugasanAktif,
            catatan: penugasanCatatan.trim() || undefined,
          },
        });
      }

      navigate(`/klerus/${created.id}`);
    } catch (err) {
      setFormError(resolveKlerusErrorMessage(err));
    }
  }

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("header.homeLink"), to: "/" },
          { label: t("apps.klerus.name"), to: "/klerus" },
          { label: t("klerus.createTitle") },
        ]}
        title={t("klerus.createTitle")}
        subtitle={t("klerus.createSubtitle")}
        action={
          <Link to="/klerus" className={buttonClass("outline")}>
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
          title="Profil & Tahbisan"
          description="Isi nama murni tanpa gelar (seperti Rm., P., Mgr.) — gelar tampilan disusun otomatis."
        >
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div className="sm:col-span-2">
              <label
                htmlFor="klerus-nama"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Nama Lengkap (tanpa gelar) *
              </label>
              <input
                id="klerus-nama"
                type="text"
                required
                value={nama}
                onChange={(e) => setNama(e.target.value)}
                placeholder="Contoh: Yohanes Budi Santoso"
                className={inputCls}
              />
            </div>

            <div>
              <label
                htmlFor="klerus-tahbisan"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Tahbisan *
              </label>
              <select
                id="klerus-tahbisan"
                value={tahbisan}
                onChange={(e) => setTahbisan(e.target.value as KlerusTahbisan)}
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
                htmlFor="klerus-jenis"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Jenis Klerus *
              </label>
              <select
                id="klerus-jenis"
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
                  htmlFor="klerus-kongregasi"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Kongregasi / Tarekat *
                </label>
                <select
                  id="klerus-kongregasi"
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
                {kongregasiOptions.length === 0 ? (
                  <p className="mt-1 text-xs text-muted">
                    Belum ada referensi kongregasi. Tambahkan di{" "}
                    <Link
                      to="/settings/referensi?category=kongregasi"
                      className="text-primary underline"
                    >
                      Kamus Referensi
                    </Link>
                    .
                  </p>
                ) : null}
              </div>
            ) : null}

            <div>
              <label
                htmlFor="klerus-status"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Status
              </label>
              <select
                id="klerus-status"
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
                htmlFor="klerus-keuskupan"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Keuskupan Asal / Inkardinasi
              </label>
              <select
                id="klerus-keuskupan"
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
                htmlFor="klerus-kode"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Kode Klerus (opsional)
              </label>
              <input
                id="klerus-kode"
                type="text"
                value={kode}
                onChange={(e) => setKode(e.target.value)}
                placeholder="Otomatis jika dikosongkan"
                className={inputCls}
              />
            </div>

            <div>
              <label
                htmlFor="klerus-tanggal-tahbisan"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Tanggal Tahbisan
              </label>
              <input
                id="klerus-tanggal-tahbisan"
                type="date"
                value={tanggalTahbisan}
                onChange={(e) => setTanggalTahbisan(e.target.value)}
                className={inputCls}
              />
            </div>

            <div>
              <label
                htmlFor="klerus-tempat-lahir"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Tempat Lahir
              </label>
              <input
                id="klerus-tempat-lahir"
                type="text"
                value={tempatLahir}
                onChange={(e) => setTempatLahir(e.target.value)}
                className={inputCls}
              />
            </div>

            <div>
              <label
                htmlFor="klerus-tanggal-lahir"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Tanggal Lahir
              </label>
              <input
                id="klerus-tanggal-lahir"
                type="date"
                value={tanggalLahir}
                onChange={(e) => setTanggalLahir(e.target.value)}
                className={inputCls}
              />
            </div>
          </div>
        </InductiveFormSection>

        <InductiveFormSection title="Kontak & Catatan">
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label
                htmlFor="klerus-email"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Email
              </label>
              <input
                id="klerus-email"
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="romo@paroki.org"
                className={inputCls}
              />
            </div>

            <div>
              <label
                htmlFor="klerus-telepon"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Nomor Telepon / WhatsApp
              </label>
              <input
                id="klerus-telepon"
                type="tel"
                value={telepon}
                onChange={(e) => setTelepon(e.target.value)}
                placeholder="0812..."
                className={inputCls}
              />
            </div>

            <div className="sm:col-span-2">
              <label
                htmlFor="klerus-catatan"
                className="mb-1 block text-sm font-medium text-fg"
              >
                Catatan
              </label>
              <textarea
                id="klerus-catatan"
                rows={3}
                value={catatan}
                onChange={(e) => setCatatan(e.target.value)}
                className={inputCls}
              />
            </div>
          </div>
        </InductiveFormSection>

        <InductiveFormSection
          title="Penugasan Awal (Opsional)"
          description="Daftarkan penugasan awal di paroki, kevikepan, atau keuskupan sekaligus dalam satu simpan."
        >
          <label className="flex min-h-11 cursor-pointer items-center gap-3">
            <input
              type="checkbox"
              checked={withInitialPenugasan}
              onChange={(e) => setWithInitialPenugasan(e.target.checked)}
              className="size-4 accent-primary"
            />
            <span className="text-sm font-medium text-fg">
              Tambahkan penugasan awal sekarang
            </span>
          </label>

          {withInitialPenugasan ? (
            <div className="grid grid-cols-1 gap-4 border-t border-line pt-4 sm:grid-cols-2">
              <div>
                <label
                  htmlFor="awal-scope"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Lingkup Penugasan *
                </label>
                <select
                  id="awal-scope"
                  value={scopeType}
                  onChange={(e) =>
                    setScopeType(e.target.value as KlerusScopeType)
                  }
                  className={inputCls}
                >
                  {KLERUS_SCOPE_OPTIONS.filter((opt) =>
                    scopes.includes(opt.value),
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
                    htmlFor="awal-paroki"
                    className="mb-1 block text-sm font-medium text-fg"
                  >
                    Paroki Tujuan *
                  </label>
                  <select
                    id="awal-paroki"
                    value={targetParokiId}
                    onChange={(e) => setTargetParokiId(e.target.value)}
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
                    htmlFor="awal-kevikepan"
                    className="mb-1 block text-sm font-medium text-fg"
                  >
                    Kevikepan Tujuan *
                  </label>
                  <select
                    id="awal-kevikepan"
                    value={targetKevikepanId}
                    onChange={(e) => setTargetKevikepanId(e.target.value)}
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
                    htmlFor="awal-keuskupan"
                    className="mb-1 block text-sm font-medium text-fg"
                  >
                    Keuskupan Tujuan *
                  </label>
                  <select
                    id="awal-keuskupan"
                    value={targetKeuskupanId}
                    onChange={(e) => setTargetKeuskupanId(e.target.value)}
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
                  htmlFor="awal-jabatan"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Jabatan *
                </label>
                <select
                  id="awal-jabatan"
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
                  htmlFor="awal-keterangan-jabatan"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Keterangan Jabatan
                </label>
                <input
                  id="awal-keterangan-jabatan"
                  type="text"
                  value={keteranganJabatan}
                  onChange={(e) => setKeteranganJabatan(e.target.value)}
                  placeholder="Mis. Pastor Mahasiswa"
                  className={inputCls}
                />
              </div>

              <div>
                <label
                  htmlFor="awal-nomor-sk"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Nomor SK
                </label>
                <input
                  id="awal-nomor-sk"
                  type="text"
                  value={nomorSk}
                  onChange={(e) => setNomorSk(e.target.value)}
                  placeholder="SK/001/2025"
                  className={inputCls}
                />
              </div>

              <div>
                <label
                  htmlFor="awal-tanggal-mulai"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Tanggal Mulai *
                </label>
                <input
                  id="awal-tanggal-mulai"
                  type="date"
                  required={withInitialPenugasan}
                  value={tanggalMulai}
                  onChange={(e) => setTanggalMulai(e.target.value)}
                  className={inputCls}
                />
              </div>

              <div>
                <label
                  htmlFor="awal-tanggal-selesai"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Tanggal Selesai
                </label>
                <input
                  id="awal-tanggal-selesai"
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
                    checked={penugasanAktif}
                    onChange={(e) => setPenugasanAktif(e.target.checked)}
                    className="size-4 accent-primary"
                  />
                  <span className="text-sm text-fg">Penugasan aktif</span>
                </label>
              </div>

              <div className="sm:col-span-2">
                <label
                  htmlFor="awal-catatan"
                  className="mb-1 block text-sm font-medium text-fg"
                >
                  Catatan Penugasan
                </label>
                <input
                  id="awal-catatan"
                  type="text"
                  value={penugasanCatatan}
                  onChange={(e) => setPenugasanCatatan(e.target.value)}
                  className={inputCls}
                />
              </div>
            </div>
          ) : null}
        </InductiveFormSection>

        <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
          <Link to="/klerus" className={buttonClass("outline")}>
            Batal
          </Link>
          <Button type="submit" disabled={pending}>
            <Save aria-hidden className="size-4" />
            <span>{pending ? "Menyimpan…" : "Simpan Klerus"}</span>
          </Button>
        </div>
      </form>
    </div>
  );
}
