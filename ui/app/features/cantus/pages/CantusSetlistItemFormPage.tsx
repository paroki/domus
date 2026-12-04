import { ArrowLeft, ListMusic, Music, Search, Unlink } from "lucide-react";
import { type FormEvent, useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useParams } from "react-router";
import { useMe } from "~/shared/api/session";
import i18n from "~/shared/i18n";
import { Button, buttonClass } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import {
  InductiveEmptyState,
  InductiveFormSection,
  InductivePageHeader,
} from "~/shared/ui/iui";
import { useDebouncedValue } from "~/shared/util/use-debounced-value";
import {
  useCreateCantusSetlistItem,
  useUpdateCantusSetlistItem,
} from "../api/actions";
import { resolveCantusErrorMessage } from "../api/errors";
import {
  useCantusSetlistCatalogSearch,
  useCantusSetlistDetail,
  useCantusSetlistSongPartLookups,
} from "../api/queries";
import type { Cantus } from "../api/types";
import {
  defaultSongPartUrutan,
  mergeCantusIntoLaguForm,
  resolveSongPartOptions,
  sortSetlistItems,
} from "../model";

const CUSTOM_BAGIAN_VALUE = "__CUSTOM__";

export function meta() {
  return [{ title: `${i18n.t("cantusSetlist.itemFormMetaTitle")} · Domus` }];
}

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

export default function CantusSetlistItemFormPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { setlistId = "", itemId } = useParams();
  const isEdit = Boolean(itemId);

  const { data: me, isLoading: meLoading } = useMe();
  const hasParish = Boolean(me?.activeParokiId);

  const detailQuery = useCantusSetlistDetail(setlistId, hasParish);
  const setlist = detailQuery.data;
  const sortedItems = useMemo(
    () => sortSetlistItems(setlist?.items),
    [setlist?.items],
  );
  const existingItem = useMemo(
    () => (isEdit ? sortedItems.find((i) => i.id === itemId) : undefined),
    [isEdit, sortedItems, itemId],
  );

  const songPartLookupsQuery = useCantusSetlistSongPartLookups(hasParish);
  const songPartOptions = useMemo(
    () => resolveSongPartOptions(songPartLookupsQuery.data ?? []),
    [songPartLookupsQuery.data],
  );

  const [initialized, setInitialized] = useState(false);
  const [formState, setFormState] = useState<ItemFormState>(() => ({
    bagian: songPartOptions[0]?.value ?? "pembuka",
    isCustomBagian: false,
    urutan: 1,
    cantusId: "",
    sumber: "",
    nomor: "",
    judul: "",
    nadaDasar: "",
    note: "",
  }));

  useEffect(() => {
    if (initialized || !setlist) return;
    if (isEdit) {
      if (!existingItem) return;
      const nextBagian =
        existingItem.bagian ?? songPartOptions[0]?.value ?? "pembuka";
      const isCustom =
        Boolean(nextBagian) &&
        !songPartOptions.some(
          (opt) => opt.value.toLowerCase() === nextBagian.toLowerCase(),
        );
      setFormState({
        bagian: nextBagian,
        isCustomBagian: isCustom,
        urutan: existingItem.urutan ?? 1,
        cantusId: existingItem.cantusId ?? "",
        sumber: existingItem.sumber ?? "",
        nomor: existingItem.nomor ?? "",
        judul: existingItem.judul ?? "",
        nadaDasar: existingItem.nadaDasar ?? "",
        note: existingItem.note ?? "",
      });
      setInitialized(true);
    } else {
      setFormState((prev) => ({
        ...prev,
        urutan: sortedItems.length + 1,
      }));
      setInitialized(true);
    }
  }, [
    initialized,
    setlist,
    isEdit,
    existingItem,
    songPartOptions,
    sortedItems.length,
  ]);

  const [cantusInput, setCantusInput] = useState("");
  const debouncedCantusQ = useDebouncedValue(cantusInput.trim(), 250);
  const cantusSearchQuery = useCantusSetlistCatalogSearch(
    debouncedCantusQ,
    hasParish,
  );
  const cantusResults = cantusSearchQuery.data ?? [];

  const createItem = useCreateCantusSetlistItem(setlistId);
  const updateItem = useUpdateCantusSetlistItem(setlistId);
  const [formError, setFormError] = useState<string | null>(null);

  function handleSelectCantus(cantus: Cantus) {
    setFormState((prev) => mergeCantusIntoLaguForm(prev, cantus));
    setCantusInput("");
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setFormError(null);

    const trimmedBagian = formState.bagian.trim();
    if (!trimmedBagian) {
      setFormError(t("cantusSetlist.validationBagianRequired"));
      return;
    }
    const trimmedJudul = formState.judul.trim();
    if (!trimmedJudul && !formState.cantusId) {
      setFormError(t("cantusSetlist.validationJudulRequired"));
      return;
    }

    try {
      if (isEdit && existingItem?.id) {
        const hadCantus = Boolean(existingItem.cantusId);
        const clearedCantus = hadCantus && !formState.cantusId;
        await updateItem.mutateAsync({
          itemId: existingItem.id,
          body: {
            bagian: trimmedBagian,
            urutan: Number.isFinite(formState.urutan)
              ? formState.urutan
              : undefined,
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
          urutan: Number.isFinite(formState.urutan)
            ? formState.urutan
            : undefined,
          cantusId: formState.cantusId || undefined,
          sumber: formState.sumber.trim() || undefined,
          nomor: formState.nomor.trim() || undefined,
          judul: trimmedJudul || undefined,
          nadaDasar: formState.nadaDasar.trim() || undefined,
          note: formState.note.trim() || undefined,
        });
      }
      navigate(`/cantus/setlists/${setlistId}`, { replace: true });
    } catch (err) {
      setFormError(resolveCantusErrorMessage(err));
    }
  }

  if (!meLoading && !hasParish) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-8 sm:px-6">
        <InductiveEmptyState
          icon={ListMusic}
          title={t("cantusSetlist.noParishTitle")}
          description={t("cantusSetlist.noParishDescription")}
        />
      </div>
    );
  }

  if (detailQuery.isLoading) {
    return (
      <div
        role="status"
        aria-label={t("cantusSetlist.loadingDetail")}
        className="mx-auto max-w-3xl space-y-4 px-4 py-8 sm:px-6"
      >
        <div className="h-8 w-48 animate-pulse rounded bg-surface-2 motion-reduce:animate-none" />
        <div className="h-64 animate-pulse rounded-xl border border-line bg-surface motion-reduce:animate-none" />
      </div>
    );
  }

  if (detailQuery.isError || !setlist) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-8 sm:px-6">
        <Card className="border-danger/30 bg-danger-bg p-4 text-sm text-danger-fg">
          {detailQuery.isError
            ? resolveCantusErrorMessage(detailQuery.error)
            : t("cantusSetlist.notFound")}
        </Card>
      </div>
    );
  }

  if (isEdit && !existingItem) {
    return (
      <div className="mx-auto max-w-3xl space-y-4 px-4 py-8 sm:px-6">
        <Card className="border-danger/30 bg-danger-bg p-4 text-sm text-danger-fg">
          {t("cantusSetlist.itemNotFound")}
        </Card>
        <Link
          to={`/cantus/setlists/${setlistId}`}
          className={buttonClass("outline")}
        >
          {t("cantusSetlist.backToDetail")}
        </Link>
      </div>
    );
  }

  if (!setlist.canManage) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-8 sm:px-6">
        <InductiveEmptyState
          icon={ListMusic}
          title={t("cantusSetlist.forbiddenTitle")}
          description={t("cantusSetlist.forbiddenDescription")}
          action={
            <Link
              to={`/cantus/setlists/${setlistId}`}
              className={buttonClass("outline")}
            >
              {t("cantusSetlist.backToDetail")}
            </Link>
          }
        />
      </div>
    );
  }

  const pending = createItem.isPending || updateItem.isPending;
  const cancelTo = `/cantus/setlists/${setlistId}`;

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 px-4 py-8 sm:px-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: t("cantusSetlist.breadcrumbHome"), to: "/" },
          { label: t("cantusSetlist.breadcrumbCantus"), to: "/cantus" },
          { label: t("cantusSetlist.tabSetlist"), to: "/cantus/setlists" },
          { label: setlist.title ?? "...", to: cancelTo },
          {
            label: isEdit
              ? t("cantusSetlist.itemFormEditTitle")
              : t("cantusSetlist.itemFormAddTitle"),
          },
        ]}
        title={
          isEdit
            ? t("cantusSetlist.itemFormEditTitle")
            : t("cantusSetlist.itemFormAddTitle")
        }
        subtitle={
          isEdit
            ? t("cantusSetlist.itemFormEditSubtitle")
            : t("cantusSetlist.itemFormAddSubtitle")
        }
        action={
          <Link
            to={cancelTo}
            className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
          >
            <ArrowLeft aria-hidden className="size-4" />
            {t("cantusSetlist.cancelCta")}
          </Link>
        }
      />

      {formError && (
        <div
          role="alert"
          className="rounded-lg border border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger-fg"
        >
          {formError}
        </div>
      )}

      <form onSubmit={handleSubmit} className="space-y-6">
        <InductiveFormSection
          title={t("cantusSetlist.cantusSearchLabel")}
          description={t("cantusSetlist.itemFormAddSubtitle")}
        >
          <div className="space-y-3">
            <div className="relative">
              <Search
                aria-hidden
                className="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-muted"
              />
              <input
                type="search"
                value={cantusInput}
                onChange={(e) => setCantusInput(e.target.value)}
                placeholder={t("cantusSetlist.cantusSearchPlaceholder")}
                className="h-11 w-full rounded-lg border border-line bg-canvas pr-3.5 pl-10 text-base text-fg placeholder:text-muted sm:text-sm"
              />
            </div>

            {formState.cantusId && (
              <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-primary/30 bg-primary/5 px-3 py-2 text-xs">
                <span className="font-medium text-fg">
                  {t("cantusSetlist.cantusLinkedLabel")}{" "}
                  <strong>{formState.judul || formState.cantusId}</strong>
                </span>
                <button
                  type="button"
                  onClick={() =>
                    setFormState((prev) => ({ ...prev, cantusId: "" }))
                  }
                  className="inline-flex min-h-9 items-center gap-1 rounded px-2 font-semibold text-danger hover:bg-danger/10"
                >
                  <Unlink aria-hidden className="size-3.5" />
                  {t("cantusSetlist.cantusUnlinkCta")}
                </button>
              </div>
            )}

            {debouncedCantusQ.length >= 2 && (
              <div className="max-h-56 overflow-y-auto rounded-lg border border-line bg-canvas">
                {cantusSearchQuery.isLoading ? (
                  <p className="p-3 text-xs text-muted">
                    {t("cantusSetlist.cantusSearching")}
                  </p>
                ) : cantusResults.length === 0 ? (
                  <p className="p-3 text-xs text-muted">
                    {t("cantusSetlist.cantusNoResults")}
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
                            {[c.sumber, c.nomor, c.nadaDasar]
                              .filter(Boolean)
                              .join(" · ")}
                          </span>
                        </button>
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            )}
          </div>
        </InductiveFormSection>

        <InductiveFormSection
          title={t("cantusSetlist.itemsCardTitle")}
          description={t("cantusSetlist.itemFormEditSubtitle")}
        >
          <div className="space-y-4">
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("cantusSetlist.bagianLabel")}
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
                        urutan: isEdit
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
                    {t("cantusSetlist.bagianCustomOption")}
                  </option>
                </select>
              </label>

              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("cantusSetlist.urutanLabel")}
                <input
                  type="number"
                  min={1}
                  value={formState.urutan}
                  onChange={(e) =>
                    setFormState((prev) => ({
                      ...prev,
                      urutan: Number(e.target.value) || 1,
                    }))
                  }
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                />
              </label>
            </div>

            {formState.isCustomBagian && (
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("cantusSetlist.bagianCustomLabel")}
                <input
                  type="text"
                  value={formState.bagian}
                  onChange={(e) =>
                    setFormState((prev) => ({
                      ...prev,
                      bagian: e.target.value,
                    }))
                  }
                  placeholder={t("cantusSetlist.bagianCustomPlaceholder")}
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                  required
                />
              </label>
            )}

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("cantusSetlist.judulLabel")}
              <input
                type="text"
                value={formState.judul}
                onChange={(e) =>
                  setFormState((prev) => ({ ...prev, judul: e.target.value }))
                }
                placeholder={t("cantusSetlist.judulPlaceholder")}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                required={!formState.cantusId}
              />
            </label>

            <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("cantusSetlist.sumberLabel")}
                <input
                  type="text"
                  value={formState.sumber}
                  onChange={(e) =>
                    setFormState((prev) => ({
                      ...prev,
                      sumber: e.target.value,
                    }))
                  }
                  placeholder="PS / MB"
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                />
              </label>
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("cantusSetlist.nomorLabel")}
                <input
                  type="text"
                  value={formState.nomor}
                  onChange={(e) =>
                    setFormState((prev) => ({ ...prev, nomor: e.target.value }))
                  }
                  placeholder="320"
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                />
              </label>
              <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
                {t("cantusSetlist.nadaDasarLabel")}
                <input
                  type="text"
                  value={formState.nadaDasar}
                  onChange={(e) =>
                    setFormState((prev) => ({
                      ...prev,
                      nadaDasar: e.target.value,
                    }))
                  }
                  placeholder="Do = F"
                  className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
                />
              </label>
            </div>

            <label className="flex flex-col gap-1.5 text-sm font-medium text-fg">
              {t("cantusSetlist.noteLabel")}
              <input
                type="text"
                value={formState.note}
                onChange={(e) =>
                  setFormState((prev) => ({ ...prev, note: e.target.value }))
                }
                placeholder={t("cantusSetlist.notePlaceholder")}
                className="h-11 w-full rounded-lg border border-line bg-canvas px-3.5 text-base text-fg sm:text-sm"
              />
            </label>
          </div>
        </InductiveFormSection>

        <div className="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
          <Link
            to={cancelTo}
            className={`${buttonClass("outline")} h-11 w-full sm:w-auto`}
          >
            {t("cantusSetlist.cancelCta")}
          </Link>
          <Button
            type="submit"
            disabled={pending}
            className="h-11 w-full sm:w-auto"
          >
            <Music aria-hidden className="size-4" />
            {pending
              ? t("cantusSetlist.savingCta")
              : t("cantusSetlist.saveItemCta")}
          </Button>
        </div>
      </form>
    </div>
  );
}
