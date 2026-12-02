import { Check, ChevronDown, Loader2, X } from "lucide-react";
import { useEffect, useId, useMemo, useRef, useState } from "react";

export interface ComboboxOption {
  value: string;
  label: string;
  keywords?: string;
}

export interface ComboboxProps {
  id?: string;
  value: string;
  options: ComboboxOption[];
  onChange: (value: string) => void;
  onQueryChange?: (query: string) => void;
  placeholder?: string;
  emptyText?: string;
  clearLabel?: string;
  loading?: boolean;
  disabled?: boolean;
  allowClear?: boolean;
  className?: string;
}

const inputBaseClass =
  "min-h-11 w-full rounded-lg border border-line bg-canvas py-2 pl-3 pr-16 text-sm text-fg placeholder:text-muted focus:border-primary focus:outline-none disabled:cursor-not-allowed disabled:opacity-50";

export function filterComboboxOptions(
  options: ComboboxOption[],
  query: string,
): ComboboxOption[] {
  const q = query.trim().toLowerCase();
  if (!q) return options;
  return options.filter((opt) => {
    const haystack = opt.keywords
      ? `${opt.label} ${opt.keywords}`.toLowerCase()
      : opt.label.toLowerCase();
    return haystack.includes(q);
  });
}

export function Combobox({
  id,
  value,
  options,
  onChange,
  onQueryChange,
  placeholder = "Ketik untuk mencari…",
  emptyText = "Tidak ada pilihan yang cocok.",
  clearLabel = "Hapus pilihan",
  loading = false,
  disabled = false,
  allowClear = true,
  className = "",
}: ComboboxProps) {
  const listboxId = useId();
  const containerRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [activeIndex, setActiveIndex] = useState(0);
  const [cachedSelected, setCachedSelected] = useState<ComboboxOption | null>(
    null,
  );

  const matchedSelected = useMemo(
    () => options.find((opt) => opt.value === value) ?? null,
    [options, value],
  );

  useEffect(() => {
    if (matchedSelected) {
      setCachedSelected(matchedSelected);
    } else if (!value) {
      setCachedSelected(null);
    }
  }, [matchedSelected, value]);

  const selectedOption =
    matchedSelected ??
    (cachedSelected && cachedSelected.value === value ? cachedSelected : null);

  const filtered = useMemo(
    () => filterComboboxOptions(options, query),
    [options, query],
  );

  useEffect(() => {
    if (disabled) setOpen(false);
  }, [disabled]);

  useEffect(() => {
    setActiveIndex(0);
  }, [query, options.length]);

  function openList() {
    if (disabled) return;
    setOpen(true);
  }

  function closeList() {
    setOpen(false);
    if (query !== "") {
      setQuery("");
      onQueryChange?.("");
    }
  }

  function selectOption(opt: ComboboxOption) {
    setCachedSelected(opt);
    onChange(opt.value);
    setOpen(false);
    setQuery("");
    onQueryChange?.("");
  }

  function handleClear() {
    setCachedSelected(null);
    onChange("");
    setQuery("");
    onQueryChange?.("");
    setOpen(true);
    inputRef.current?.focus();
  }

  function handleKeyDown(e: React.KeyboardEvent<HTMLInputElement>) {
    if (disabled) return;
    if (e.key === "ArrowDown") {
      e.preventDefault();
      if (!open) {
        openList();
        return;
      }
      setActiveIndex((idx) =>
        filtered.length === 0 ? 0 : (idx + 1) % filtered.length,
      );
      return;
    }
    if (e.key === "ArrowUp") {
      e.preventDefault();
      if (!open) {
        openList();
        return;
      }
      setActiveIndex((idx) =>
        filtered.length === 0
          ? 0
          : (idx - 1 + filtered.length) % filtered.length,
      );
      return;
    }
    if (e.key === "Enter" && open) {
      e.preventDefault();
      const target = filtered[activeIndex];
      if (target) selectOption(target);
      return;
    }
    if (e.key === "Escape" && open) {
      e.preventDefault();
      closeList();
    }
  }

  const activeOptionId =
    open && filtered[activeIndex]
      ? `${listboxId}-opt-${activeIndex}`
      : undefined;

  return (
    <div ref={containerRef} className={`relative ${className}`}>
      <input
        ref={inputRef}
        id={id}
        type="text"
        role="combobox"
        aria-expanded={open}
        aria-controls={listboxId}
        aria-autocomplete="list"
        aria-activedescendant={activeOptionId}
        autoComplete="off"
        disabled={disabled}
        value={open ? query : (selectedOption?.label ?? "")}
        placeholder={
          open ? (selectedOption?.label ?? placeholder) : placeholder
        }
        onFocus={() => openList()}
        onClick={() => openList()}
        onBlur={(e) => {
          if (!containerRef.current?.contains(e.relatedTarget as Node | null)) {
            closeList();
          }
        }}
        onChange={(e) => {
          const next = e.target.value;
          setQuery(next);
          if (!open) setOpen(true);
          onQueryChange?.(next);
        }}
        onKeyDown={handleKeyDown}
        className={inputBaseClass}
      />

      <div className="pointer-events-none absolute inset-y-0 right-2 flex items-center gap-1 text-muted">
        {loading ? (
          <Loader2 aria-hidden className="size-4 animate-spin" />
        ) : null}
        {allowClear && value && !disabled ? (
          <button
            type="button"
            aria-label={clearLabel}
            onMouseDown={(e) => e.preventDefault()}
            onClick={handleClear}
            className="pointer-events-auto rounded p-1 text-muted hover:bg-primary/10 hover:text-fg"
          >
            <X aria-hidden className="size-4" />
          </button>
        ) : null}
        <button
          type="button"
          tabIndex={-1}
          aria-label="Tampilkan pilihan"
          disabled={disabled}
          onMouseDown={(e) => e.preventDefault()}
          onClick={() => {
            if (open) {
              closeList();
            } else {
              openList();
              inputRef.current?.focus();
            }
          }}
          className="pointer-events-auto rounded p-1 text-muted hover:text-fg disabled:cursor-not-allowed"
        >
          <ChevronDown
            aria-hidden
            className={`size-4 transition-transform ${open ? "rotate-180" : ""}`}
          />
        </button>
      </div>

      {open ? (
        <div
          id={listboxId}
          role="listbox"
          className="absolute z-30 mt-1 max-h-60 w-full overflow-auto rounded-lg border border-line bg-canvas p-1 shadow-lg"
        >
          {filtered.length === 0 ? (
            <div className="px-3 py-2 text-sm text-muted">
              {loading ? "Memuat pilihan…" : emptyText}
            </div>
          ) : (
            filtered.map((opt, idx) => {
              const selected = opt.value === value;
              const active = idx === activeIndex;
              return (
                <button
                  key={opt.value}
                  id={`${listboxId}-opt-${idx}`}
                  type="button"
                  role="option"
                  aria-selected={selected}
                  onMouseDown={(e) => e.preventDefault()}
                  onMouseEnter={() => setActiveIndex(idx)}
                  onClick={() => selectOption(opt)}
                  className={`flex w-full cursor-pointer items-center justify-between gap-2 rounded-md px-3 py-2 text-left text-sm ${
                    active ? "bg-primary/10 text-primary" : "text-fg"
                  }`}
                >
                  <span className="truncate">{opt.label}</span>
                  {selected ? (
                    <Check
                      aria-hidden
                      className="size-4 shrink-0 text-primary"
                    />
                  ) : null}
                </button>
              );
            })
          )}
        </div>
      ) : null}
    </div>
  );
}
