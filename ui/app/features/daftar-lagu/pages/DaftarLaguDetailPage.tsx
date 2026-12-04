import {
  ExternalLink,
  ListMusic,
  Music,
  Pencil,
  Plus,
  Search,
  Trash2,
  Unlink,
} from "lucide-react";
import { type FormEvent, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { ConfirmDialog } from "~/shared/ui/ConfirmDialog";
import {
  InductiveDangerZone,
  InductiveEmptyState,
  InductivePageHeader,
} from "~/shared/ui/iui";
import { useDebouncedValue } from "~/shared/util/use-debounced-value";
import {
  useCreateDaftarLaguItem,
  useDeleteDaftarLagu,
  useDeleteDaftarLaguItem,
  useUpdateDaftarLaguItem,
} from "../api/actions";
import { resolveDaftarLaguError } from "../api/errors";
import {
  useDaftarLaguCantusSearch,
  useDaftarLaguDetail,
  useDaftarLaguSongPartLookups,
} from "../api/queries";
import type { CantusItem, DaftarLaguItem } from "../api/types";
import {
  defaultSongPartUrutan,
  mergeCantusIntoDaftarLaguItem,
  resolveSongPartOptions,
  songPartLabel,
  sortDaftarLaguItems,
} from "../model";

export function meta() {
  return [{ title: `${i18n.t("daftarLagu.detailMetaTitle")} · Domus` }];
}

const CUSTOM_BAGIAN_VALUE = "__CUSTOM__";

interface ItemFormState {
  bagian: string;
  isCustomBagian: boolean;
  urutan: number;
  cantusId: string;
  sumber: string;
  nomor: string;
  judul: string;
  nadaDasar: string;
  note: string;
}

function createInitialItemForm(
  options: Array<{ value: string; label: string }>,
  itemCount: number,
): ItemFormState {
  const defaultBagian = options[0]?.value ?? "pembuka";
  return {
    bagian: defaultBagian,
    isCustomBagian: false,
    urutan: itemCount + 1,
    cantusId: "",
    sumber: "",
    nomor: "",
    judul: "",
    nadaDasar: "",
    note: "",
  };
}

export default function DaftarLaguDetailPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { daftarLaguId = "" } = useParams();
  const { data: me, isLoading: meLoading } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const detailQuery = useDaftarLaguDetail(daftarLaguId, hasParish);
  const daftarLagu = detailQuery.data;
  const canManage = Boolean(daftarLagu?.canManage);

  const songPartLookupsQuery = useDaftarLaguSongPartLookups(hasParish);
  const songPartLookups = songPartLookupsQuery.data ?? [];
  const songPartOptions = useMemo(
    () => resolveSongPartOptions(songPartLookups),
    [songPartLookups],
  );

  const sortedItems = useMemo(
    () => sortDaftarLaguItems(daftarLagu?.items),
    [daftarLagu?.items],
  );

  const createItem = useCreateDaftarLaguItem(daftarLaguId);
  const updateItem = useUpdateDaftarLaguItem(daftarLaguId);
  const deleteItem = useDeleteDaftarLaguItem(daftarLaguId);
  const deleteDaftarLagu = useDeleteDaftarLagu();

  const [formOpen, setFormOpen] = useState(false);
  const [editingItem, setEditingItem] = useState<DaftarLaguItem | null>(null);
  const [formState, setFormState] = useState<ItemFormState>(() =>
    createInitialItemForm(songPartOptions, 0),
  );
  const [cantusInput, setCantusInput] = useState("");
  const debouncedCantusQ = useDebouncedValue(cantusInput.trim(), 250);
  const cantusSearchQuery = useDaftarLaguCantusSearch(
    debouncedCantusQ,
    hasParish && formOpen,
  );
  const cantusResults = cantusSearchQuery.data ?? [];

  const [feedback, setFeedback] = useState<{
    tone: "success" | "error";
    message: string;
  } | null>(null);
  const [formError, setFormError] = useState<string | null>(null);
  const [pendingDeleteItem, setPendingDeleteItem] =
    useState<DaftarLaguItem | null>(null);
  const [pendingDeleteDaftarLagu, setPendingDeleteDaftarLagu] = useState(false);

  function openAddForm() {
    setEditingItem(null);
    setFormState(createInitialItemForm(songPartOptions, sortedItems.length));
    setCantusInput("");
    setFormError(null);
    setFormOpen(true);
  }

  function openEditForm(item: DaftarLaguItem) {
    const nextBagian = item.bagian ?? songPartOptions[0]?.value ?? "pembuka";
    const isCustom =
      Boolean(nextBagian) &&
      !songPartOptions.some(
        (opt) => opt.value.toLowerCase() === nextBagian.toLowerCase(),
      );
    setEditingItem(item);
    setFormState({
      bagian: nextBagian,
      isCustomBagian: isCustom,
      urutan: item.urutan ?? 1,
      cantusId: item.cantusId ?? "",
      sumber: item.sumber ?? "",
      nomor: item.nomor ?? "",
      judul: item.judul ?? "",
      nadaDasar: item.nadaDasar ?? "",
      note: item.note ?? "",
    });
    setCantusInput("");
    setFormError(null);
    setFormOpen(true);
  }

  function closeForm() {
    setFormOpen(false);
    setEditingItem(null);
    setFormError(null);
    setCantusInput("");
  }

  function handleSelectCantus(cantus: CantusItem) {
    setFormState((prev) => mergeCantusIntoDaftarLaguItem(prev, cantus));
    setCantusInput("");
  }

  async function handleSaveItem(e: FormEvent) {
    e.preventDefault();
    setFormError(null);
    setFeedback(null);

    const trimmedBagian = formState.bagian.trim();
    if (!trimmedBagian) {
      setFormError(t("daftarLagu.validationBagianRequired"));
      return;
    }
    const trimmedJudul = formState.judul.trim();
    if (!trimmedJudul && !formState.cantusId) {
      setFormError(t("daftarLagu.validationJudulRequired"));
      return;
    }

    try {
      if (editingItem?.id) {
        const hadCantus = Boolean(editingItem.cantusId);
        const clearedCantus = hadCantus && !formState.cantusId;
        await updateItem.mutateAsync({
          itemId: editingItem.id,
          body: {
            bagian: trimmedBagian,
            urutan: formState.urutan,
            cantusId: formState.cantusId || undefined,
            clearCantusId: clearedCantus ? true : undefined,
            sumber: formState.sumber.trim(),
            nomor: formState.nomor.trim(),
            judul: trimmedJudul,
            nadaDasar: formState.nadaDasar.trim(),
            note: formState.note.trim(),
          },
        });
      } else {
        await createItem.mutateAsync({
          bagian: trimmedBagian,
          urutan: formState.urutan,
          cantusId: formState.cantusId || undefined,
          sumber: formState.sumber.trim() || undefined,
          nomor: formState.nomor.trim() || undefined,
          judul: trimmedJudul || undefined,
          nadaDasar: formState.nadaDasar.trim() || undefined,
          note: formState.note.trim() || undefined,
        });
      }
      setFeedback({
        tone: "success",
        message: t("daftarLagu.statusItemSaved"),
      });
      closeForm();
    } catch (err) {
      setFormError(resolveDaftarLaguError(err));
    }
  }

  async function handleConfirmDeleteItem() {
    if (!pendingDeleteItem?.id) return;
    setFeedback(null);
    try {
      await deleteItem.mutateAsync(pendingDeleteItem.id);
      setPendingDeleteItem(null);
      setFeedback({
        tone: "success",
        message: t("daftarLagu.statusItemDeleted"),
      });
    } catch (err) {
      setPendingDeleteItem(null);
      setFeedback({
        tone: "error",
        message: resolveDaftarLaguError(err),
      });
    }
  }

  async function handleConfirmDeleteDaftarLagu() {
    if (!daftarLaguId) return;
    try {
      await deleteDaftarLagu.mutateAsync(daftarLaguId);
      navigate("/daftar-lagu", { replace: true });
    } catch (err) {
      setPendingDeleteDaftarLagu(false);
      setFeedback({
        tone: "error",
        message: resolveDaftarLaguError(err),
      });
    }
  }

  if (!meLoading && !hasParish) {
    return (
      <div className="mx-auto max-w-4xl px-4 py-8 sm:px-6">
        <InductiveEmptyState
          icon={ListMusic}
          title={t("daftarLagu.noParishTitle")}
          description={t("daftarLagu.noParishDescription")}
        />
      </div>
    );
  }

  if (detailQuery.isLoading) {
    return (
      <div
        role="status"
        aria-label={t("daftarLagu.loadingDetail")}
        className="mx-auto max-w-4xl space-y-4 px-4 py-8 sm:px-6"
      >
        <div className="h-8 w-56 animate-pulse rounded bg-surface-2 motion-reduce:animate-none" />
        <div className="h-32 animate-pulse rounded-xl border border-line bg-surface motion-reduce:animate-none" />
        <div className="h-48 animate-pulse rounded-xl border border-line bg-surface motion-reduce:animate-none" />
      </div>
    );
  }

  if (detailQuery.isError || !daftarLagu) {
    return (
      <div className="mx-auto max-w-4xl px-4 py-8 sm:px-6">
        <Card className="border-danger/30 bg-danger-bg p-4 text-sm text-danger-fg">
          {detailQuery.isError
            ? resolveDaftarLaguError(detailQuery.error)
            : t("daftarLagu.notFound")}
        </Card>
      </div>
    );
  }

  const itemMutationPending = createItem.isPending || updateItem.isPending;

  return (
    <div className="mx-auto flex w-full max-w-4xl flex-col gap-6 px-4 py-8 sm:px-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("daftarLagu.breadcrumbHome"), to: "/" },
          { label: t("daftarLagu.title"), to: "/daftar-lagu" },
          { label: daftarLagu.title ?? "" },
        ]}
        title={daftarLagu.title ?? ""}
        subtitle={daftarLagu.description ?? ""}
        action={
          canManage ? (
            <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row">
              <Link
                to={`/daftar-lagu/${daftarLaguId}/edit`}
                className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
              >
                <Pencil aria-hidden className="size-4" />
                {t("daftarLagu.editMetaCta")}
              </Link>
              <Button
                type="button"
                onClick={openAddForm}
                className="h-11 w-full sm:w-auto"
              >
                <Plus aria-hidden className="size-4" />
                {t("daftarLagu.addItemCta")}
              </Button>
            </div>
          ) : undefined
        }
      />

      <div className="flex flex-wrap items-center gap-2">
        <Badge tone={daftarLagu.orgId ? "warning" : "neutral"}>
          {daftarLagu.orgName || t("daftarLagu.parishOwnerBadge")}
        </Badge>
        <Badge tone="success">
          <span className="tabular-nums">{sortedItems.length}</span>{" "}
          {t("daftarLagu.songUnit")}
        </Badge>
      </div>

      {feedback && (
        <div
          role="status"
          aria-live="polite"
          className={`rounded-lg border px-4 py-3 text-sm font-medium ${
            feedback.tone === "success"
              ? "border-success-fg/30 bg-success-bg text-success-fg"
              : "border-danger/30 bg-danger-bg text-danger-fg"
          }`}
        >
          {feedback.message}
        </div>
      )}

      {canManage && formOpen && (
        <Card className="space-y-4 p-4 sm:p-6">
          <div className="flex items-center justify-between gap-2 border-b border-line pb-3">
            <h2 className="text-base font-semibold text-fg">
              {editingItem
                ? t("daftarLagu.itemFormEditTitle")
                : t("daftarLagu.itemFormAddTitle")}
            </h2>
            <Button
              type="button"
              variant="outline"
              onClick={closeForm}
              className="h-11"
            >
              {t("daftarLagu.cancelCta")}
            </Button>
          </div>

          {formError && (
            <div
              role="alert"
              className="rounded-lg border border-danger/30 bg-danger-bg px-3.5 py-2.5 text-sm text-danger-fg"
            >
              {formError}
            </div>
          )}

          <div className="space-y-2 rounded-lg border border-line bg-surface-2 p-3.5">
            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("daftarLagu.cantusSearchLabel")}
              <div className="relative">
                <Search
                  aria-hidden
                  className="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-muted"
                />
                <input
                  type="search"
                  value={cantusInput}
                  onChange={(e) => setCantusInput(e.target.value)}
                  placeholder={t("daftarLagu.cantusSearchPlaceholder")}
                  className="h-11 w-full rounded-lg border border-line bg-canvas pr-3.5 pl-10 text-base text-fg placeholder:text-muted sm:text-sm"
                />
              </div>
            </label>

            {formState.cantusId && (
              <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-line bg-surface px-3 py-2 text-xs">
                <span className="font-medium text-fg">
                  {t("daftarLagu.cantusLinkedLabel")}{" "}
                  <span className="text-primary">{formState.judul}</span>
                </span>
                <button
                  type="button"
                  onClick={() =>
                    setFormState((prev) => ({ ...prev, cantusId: "" }))
                  }
                  className="inline-flex min-h-11 items-center gap-1 font-medium text-muted hover:text-fg sm:min-h-0"
                >
                  <Unlink aria-hidden className="size-3.5" />
                  {t("daftarLagu.cantusUnlinkCta")}
                </button>
              </div>
            )}

            {debouncedCantusQ.length >= 2 && (
              <div className="max-h-48 overflow-y-auto rounded-lg border border-line bg-surface">
                {cantusSearchQuery.isLoading ? (
                  <p className="p-3 text-xs text-muted">
                    {t("daftarLagu.cantusSearching")}
                  </p>
                ) : cantusResults.length === 0 ? (
                  <p className="p-3 text-xs text-muted">
                    {t("daftarLagu.cantusNoResults")}
                  </p>
                ) : (
                  <ul className="divide-y divide-line">
                    {cantusResults.map((c) => (
                      <li key={c.id}>
                        <button
                          type="button"
                          onClick={() => handleSelectCantus(c)}
                          className="flex min-h-11 w-full items-center justify-between gap-2 px-3 py-2 text-left text-sm hover:bg-surface-2"
                        >
                          <span className="min-w-0 flex-1 truncate font-medium text-fg">
                            {c.judul}
                          </span>
                          <span className="shrink-0 text-xs text-muted">
                            {[c.sumber, c.nomor].filter(Boolean).join(" ")}
                            {c.nadaDasar ? ` · ${c.nadaDasar}` : ""}
                          </span>
                        </button>
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            )}
          </div>

          <form onSubmit={handleSaveItem} className="space-y-4">
            <div className="grid gap-4 sm:grid-cols-2">
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("daftarLagu.bagianLabel")}
                <select
                  value={
                    formState.isCustomBagian
                      ? CUSTOM_BAGIAN_VALUE
                      : formState.bagian
                  }
                  onChange={(e) => {
                    const val = e.target.value;
                    if (val === CUSTOM_BAGIAN_VALUE) {
                      setFormState((prev) => ({
                        ...prev,
                        isCustomBagian: true,
                        bagian: "",
                      }));
                    } else {
                      setFormState((prev) => ({
                        ...prev,
                        isCustomBagian: false,
                        bagian: val,
                        urutan: editingItem
                          ? prev.urutan
                          : defaultSongPartUrutan(
                              val,
                              songPartOptions,
                              prev.urutan,
                            ),
                      }));
                    }
                  }}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3 text-base text-fg sm:text-sm"
                >
                  {songPartOptions.map((opt) => (
                    <option key={opt.value} value={opt.value}>
                      {opt.label}
                    </option>
                  ))}
                  <option value={CUSTOM_BAGIAN_VALUE}>
                    {t("daftarLagu.bagianCustomOption")}
                  </option>
                </select>
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("daftarLagu.urutanLabel")}
                <input
                  type="number"
                  min={0}
                  value={formState.urutan}
                  onChange={(e) =>
                    setFormState((prev) => ({
                      ...prev,
                      urutan: Number(e.target.value) || 0,
                    }))
                  }
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg tabular-nums sm:text-sm"
                />
              </label>
            </div>

            {formState.isCustomBagian && (
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("daftarLagu.bagianCustomLabel")}
                <input
                  type="text"
                  value={formState.bagian}
                  onChange={(e) =>
                    setFormState((prev) => ({
                      ...prev,
                      bagian: e.target.value,
                    }))
                  }
                  placeholder={t("daftarLagu.bagianCustomPlaceholder")}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
                  required
                />
              </label>
            )}

            <div className="grid gap-4 sm:grid-cols-3">
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("daftarLagu.sumberLabel")}
                <input
                  type="text"
                  value={formState.sumber}
                  onChange={(e) =>
                    setFormState((prev) => ({
                      ...prev,
                      sumber: e.target.value,
                    }))
                  }
                  placeholder="PS / MB / KA"
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
                />
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("daftarLagu.nomorLabel")}
                <input
                  type="text"
                  value={formState.nomor}
                  onChange={(e) =>
                    setFormState((prev) => ({ ...prev, nomor: e.target.value }))
                  }
                  placeholder="320"
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
                />
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("daftarLagu.nadaDasarLabel")}
                <input
                  type="text"
                  value={formState.nadaDasar}
                  onChange={(e) =>
                    setFormState((prev) => ({
                      ...prev,
                      nadaDasar: e.target.value,
                    }))
                  }
                  placeholder="Do = D"
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
                />
              </label>
            </div>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("daftarLagu.judulLabel")}
              <input
                type="text"
                value={formState.judul}
                onChange={(e) =>
                  setFormState((prev) => ({ ...prev, judul: e.target.value }))
                }
                placeholder={t("daftarLagu.judulPlaceholder")}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
                required={!formState.cantusId}
              />
            </label>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("daftarLagu.noteLabel")}
              <input
                type="text"
                value={formState.note}
                onChange={(e) =>
                  setFormState((prev) => ({ ...prev, note: e.target.value }))
                }
                placeholder={t("daftarLagu.notePlaceholder")}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg placeholder:text-muted sm:text-sm"
              />
            </label>

            <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
              <Button
                type="button"
                variant="outline"
                onClick={closeForm}
                className="h-11 w-full sm:w-auto"
              >
                {t("daftarLagu.cancelCta")}
              </Button>
              <Button
                type="submit"
                disabled={itemMutationPending}
                className="h-11 w-full sm:w-auto"
              >
                {itemMutationPending
                  ? t("daftarLagu.savingCta")
                  : t("daftarLagu.saveItemCta")}
              </Button>
            </div>
          </form>
        </Card>
      )}

      <Card className="space-y-4 p-4 sm:p-6">
        <div className="flex items-center gap-2">
          <Music aria-hidden className="size-5 text-muted" />
          <h2 className="text-base font-semibold text-fg">
            {t("daftarLagu.itemsCardTitle")}
          </h2>
        </div>

        {sortedItems.length === 0 ? (
          <p className="text-sm text-muted">{t("daftarLagu.itemsEmpty")}</p>
        ) : (
          <ul className="divide-y divide-line/70">
            {sortedItems.map((item, idx) => {
              const partLabel = songPartLabel(item.bagian, songPartLookups);
              const orderNumber =
                item.urutan && item.urutan > 0 ? item.urutan : idx + 1;
              const codeLabel = [item.sumber, item.nomor]
                .filter(Boolean)
                .join(" ");

              return (
                <li
                  key={item.id}
                  className="flex flex-col gap-3 py-3 first:pt-0 last:pb-0 sm:flex-row sm:items-center sm:justify-between"
                >
                  <div className="min-w-0 flex-1 space-y-1">
                    <p className="text-xs font-medium text-muted">
                      <span className="tabular-nums">{orderNumber}.</span>{" "}
                      {partLabel && <span>{partLabel}</span>}
                      {codeLabel && <span> · {codeLabel}</span>}
                      {item.nadaDasar && <span> · {item.nadaDasar}</span>}
                    </p>
                    <div>
                      {item.cantusId ? (
                        <Link
                          to={`/cantus/${item.cantusId}`}
                          className="inline-flex min-h-11 items-center gap-1.5 py-0.5 text-base font-semibold text-primary hover:underline sm:min-h-0"
                        >
                          <span>{item.judul}</span>
                          <ExternalLink
                            aria-hidden
                            className="size-3.5 shrink-0"
                          />
                        </Link>
                      ) : (
                        <span className="text-base font-semibold text-fg">
                          {item.judul}
                        </span>
                      )}
                    </div>
                    {item.note && (
                      <p className="text-sm text-muted">{item.note}</p>
                    )}
                  </div>

                  {canManage && item.id && (
                    <div className="grid grid-cols-2 gap-2 sm:flex sm:flex-row">
                      <Button
                        type="button"
                        variant="outline"
                        onClick={() => openEditForm(item)}
                        className="h-11 w-full sm:w-auto"
                      >
                        <Pencil aria-hidden className="size-4" />
                        {t("daftarLagu.editItemCta")}
                      </Button>
                      <Button
                        type="button"
                        variant="danger"
                        onClick={() => setPendingDeleteItem(item)}
                        className="h-11 w-full sm:w-auto"
                      >
                        <Trash2 aria-hidden className="size-4" />
                        {t("daftarLagu.deleteItemCta")}
                      </Button>
                    </div>
                  )}
                </li>
              );
            })}
          </ul>
        )}
      </Card>

      {canManage && (
        <InductiveDangerZone
          title={t("daftarLagu.dangerZoneTitle")}
          description={t("daftarLagu.dangerZoneDescription")}
          action={
            <Button
              type="button"
              variant="danger"
              onClick={() => setPendingDeleteDaftarLagu(true)}
              className="h-11 w-full sm:w-auto"
            >
              <Trash2 aria-hidden className="size-4" />
              {t("daftarLagu.deleteDaftarLaguCta")}
            </Button>
          }
        />
      )}

      <ConfirmDialog
        open={pendingDeleteItem !== null}
        title={t("daftarLagu.itemDeleteTitle")}
        description={t("daftarLagu.itemDeleteDescription", {
          title: pendingDeleteItem?.judul ?? "",
        })}
        confirmLabel={t("daftarLagu.deleteItemCta")}
        confirmVariant="danger"
        pending={deleteItem.isPending}
        onConfirm={handleConfirmDeleteItem}
        onCancel={() => setPendingDeleteItem(null)}
      />

      <ConfirmDialog
        open={pendingDeleteDaftarLagu}
        title={t("daftarLagu.deleteTitle")}
        description={t("daftarLagu.deleteDescription", {
          title: daftarLagu.title ?? "",
        })}
        confirmLabel={t("daftarLagu.deleteDaftarLaguCta")}
        confirmVariant="danger"
        pending={deleteDaftarLagu.isPending}
        onConfirm={handleConfirmDeleteDaftarLagu}
        onCancel={() => setPendingDeleteDaftarLagu(false)}
      />
    </div>
  );
}
