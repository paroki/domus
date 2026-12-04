import { useQuery } from "@tanstack/react-query";
import { Loader2, MapPin, Search, X } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { type ApiEnvelope, api, unwrap } from "~/shared/api/client";
import type { components } from "~/shared/api/schema";
import { Badge } from "~/shared/ui/Badge";
import { Button } from "~/shared/ui/Button";
import { useDebouncedValue } from "~/shared/util/use-debounced-value";

export type EventPlaceSummary =
  components["schemas"]["domain.EventPlaceSummary"];

export interface PlaceSearchItem {
  id: string;
  parokiId: string;
  orgId?: string;
  orgCode?: string;
  orgName?: string;
  orgJenis?: string;
  visibility: "public" | "private";
  name: string;
  address?: string;
  latitude?: number;
  longitude?: number;
  radiusMeters: number;
  mapUrl?: string;
}

interface PlaceSearchFilter {
  orgId?: string;
  parokiWideOnly?: boolean;
  visibility?: "public" | "private";
}

interface PlaceSearchApiClient {
  POST(
    path: "/places/search",
    init: {
      body: {
        q?: string;
        filter?: PlaceSearchFilter;
        limit?: number;
      };
    },
  ): Promise<{
    data?: ApiEnvelope<PlaceSearchItem[]>;
    error?: unknown;
    response: Response;
  }>;
}

const placeSearchApi = api as unknown as PlaceSearchApiClient;

export function PlacePicker({
  value,
  selectedPlace,
  orgId,
  visibility,
  onSelect,
  disabled = false,
}: {
  value: string | null;
  selectedPlace?: EventPlaceSummary | null;
  orgId: string | null;
  visibility: "public" | "private";
  onSelect: (place: PlaceSearchItem | null) => void;
  disabled?: boolean;
}) {
  const { t } = useTranslation();
  const [queryText, setQueryText] = useState("");
  const [open, setOpen] = useState(false);
  const debouncedQ = useDebouncedValue(queryText.trim(), 250);

  const filter: PlaceSearchFilter = !orgId
    ? { parokiWideOnly: true }
    : visibility === "public"
      ? { visibility: "public" }
      : {};

  const searchQuery = useQuery({
    queryKey: [
      "event",
      "place-picker",
      orgId ?? "__PAROKI__",
      visibility,
      debouncedQ,
    ] as const,
    enabled: open && !disabled,
    queryFn: async () => {
      const items = await unwrap(
        placeSearchApi.POST("/places/search", {
          body: {
            q: debouncedQ || undefined,
            filter,
            limit: 25,
          },
        }),
      );
      if (!orgId) {
        return items;
      }
      return items.filter((item) => !item.orgId || item.orgId === orgId);
    },
  });

  const activeName = selectedPlace?.name ?? null;
  const activeAddress = selectedPlace?.address ?? null;
  const scopeHint = !orgId
    ? t("event.placeScopeParishHint")
    : visibility === "public"
      ? t("event.placeScopeOrgPublicHint")
      : t("event.placeScopeOrgPrivateHint");

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="text-sm font-medium text-fg">
          {t("event.placeLabel")}
        </span>
        {value && !disabled && (
          <Button
            type="button"
            variant="ghost"
            onClick={() => {
              onSelect(null);
              setQueryText("");
            }}
            className="h-8 px-2 text-xs"
          >
            <X aria-hidden className="size-3.5" />
            {t("event.placeClear")}
          </Button>
        )}
      </div>

      {value && activeName && (
        <div className="flex items-start justify-between gap-2 rounded-lg border border-primary/30 bg-primary/5 px-3 py-2 text-sm">
          <div className="flex min-w-0 items-start gap-2">
            <MapPin
              aria-hidden
              className="mt-0.5 size-4 shrink-0 text-primary"
            />
            <div className="min-w-0">
              <p className="truncate font-medium text-fg">{activeName}</p>
              {activeAddress && (
                <p className="truncate text-xs text-muted">{activeAddress}</p>
              )}
            </div>
          </div>
          <Badge tone="success" className="shrink-0">
            {t("event.placeSelectedBadge")}
          </Badge>
        </div>
      )}

      <div className="relative">
        <Search
          aria-hidden
          className="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-muted"
        />
        <input
          type="search"
          value={queryText}
          disabled={disabled}
          onFocus={() => setOpen(true)}
          onChange={(e) => {
            setQueryText(e.target.value);
            if (!open) setOpen(true);
          }}
          placeholder={t("event.placeSearchPlaceholder")}
          className="h-11 w-full rounded-lg border border-line bg-canvas pr-3.5 pl-10 text-base text-fg placeholder:text-muted disabled:opacity-50 sm:text-sm"
        />
      </div>

      <p className="text-xs text-muted">{scopeHint}</p>

      {open && !disabled && (
        <div className="max-h-60 overflow-y-auto rounded-lg border border-line bg-surface shadow-sm">
          {searchQuery.isLoading ? (
            <div className="flex items-center gap-2 px-3.5 py-3 text-xs text-muted">
              <Loader2 aria-hidden className="size-3.5 animate-spin" />
              {t("event.placeLoading")}
            </div>
          ) : searchQuery.isError ? (
            <div className="px-3.5 py-3 text-xs text-danger-fg">
              {t("event.placeError")}
            </div>
          ) : (searchQuery.data?.length ?? 0) === 0 ? (
            <div className="px-3.5 py-3 text-xs text-muted">
              {t("event.placeEmpty")}
            </div>
          ) : (
            <ul className="divide-y divide-line">
              {searchQuery.data?.map((item) => {
                const isSelected = item.id === value;
                return (
                  <li key={item.id}>
                    <button
                      type="button"
                      onClick={() => {
                        onSelect(item);
                        setOpen(false);
                      }}
                      className={`flex w-full items-start justify-between gap-2 px-3.5 py-2.5 text-left text-sm transition-colors hover:bg-surface-2 ${
                        isSelected ? "bg-primary/10" : ""
                      }`}
                    >
                      <div className="min-w-0">
                        <p className="truncate font-medium text-fg">
                          {item.name}
                        </p>
                        {item.address && (
                          <p className="truncate text-xs text-muted">
                            {item.address}
                          </p>
                        )}
                      </div>
                      <div className="flex shrink-0 items-center gap-1.5">
                        <Badge tone="neutral">
                          {item.orgName || t("place.parishBadge")}
                        </Badge>
                        {item.visibility === "private" && (
                          <Badge tone="warning">
                            {t("place.visibilityPrivate")}
                          </Badge>
                        )}
                      </div>
                    </button>
                  </li>
                );
              })}
            </ul>
          )}
        </div>
      )}
    </div>
  );
}
