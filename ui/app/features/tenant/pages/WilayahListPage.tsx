import { ChevronRight, Loader2, MapPin, Plus, Search } from "lucide-react";
import { useState } from "react";
import { Link } from "react-router";
import { useMe } from "~/shared/api/session";
import { Badge } from "~/shared/ui/Badge";
import { Button, buttonClass } from "~/shared/ui/Button";
import {
  InductiveEmptyState,
  InductiveFilterBar,
  InductivePageHeader,
} from "~/shared/ui/iui";
import { formatPhone } from "~/shared/ui/PhoneInput";
import { useTenantWilayahList } from "../api/queries";
import {
  canAccessTenantWorkspace,
  WILAYAH_JENIS,
  wilayahJenisLabel,
} from "../model";

export function meta() {
  return [{ title: "Wilayah & Stasi — Domus" }];
}

export default function WilayahListPage() {
  const { data: me } = useMe();
  const canAccess = canAccessTenantWorkspace(me?.roles);
  const hasParoki = Boolean(me?.activeParokiId);

  const [q, setQ] = useState("");
  const [jenis, setJenis] = useState<"" | "wilayah" | "stasi">("");
  const [activeFilter, setActiveFilter] = useState<"" | "true" | "false">(
    "true",
  );

  const wilayahQuery = useTenantWilayahList(
    {
      q: q.trim() || undefined,
      filter: {
        jenis: jenis || undefined,
        active: activeFilter === "" ? undefined : activeFilter === "true",
      },
      limit: 50,
    },
    canAccess && hasParoki,
  );
  const rows =
    wilayahQuery.data?.pages.flatMap((page) => page.data ?? []) ?? [];

  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-6 p-4 sm:p-6">
      <InductivePageHeader
        breadcrumbs={[
          { label: "Beranda", to: "/" },
          { label: "Tenant", to: "/tenant" },
          { label: "Wilayah & Stasi" },
        ]}
        title="Wilayah & Stasi"
        subtitle="Daftar wilayah dan stasi pada paroki aktif."
        action={
          canAccess && hasParoki ? (
            <Link to="/tenant/wilayah/new" className={buttonClass("primary")}>
              <Plus aria-hidden className="size-4" />
              Tambah Wilayah
            </Link>
          ) : undefined
        }
      />

      {!hasParoki ? (
        <InductiveEmptyState
          icon={MapPin}
          title="Pilih Paroki Aktif"
          description="Pilih paroki di header terlebih dahulu untuk mengelola wilayah dan stasi."
          action={
            <Link to="/tenant" className={buttonClass("outline")}>
              Kembali ke Tenant
            </Link>
          }
        />
      ) : (
        <>
          <InductiveFilterBar>
            <div className="relative min-w-52 flex-1">
              <Search
                aria-hidden
                className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted"
              />
              <input
                type="search"
                value={q}
                onChange={(e) => setQ(e.target.value)}
                placeholder="Cari nama atau kode wilayah…"
                aria-label="Cari wilayah"
                className="min-h-11 w-full rounded-lg border border-line bg-canvas py-2 pr-3 pl-9 text-base sm:text-sm text-fg placeholder:text-muted focus:border-primary focus:outline-none"
              />
            </div>

            <select
              value={jenis}
              onChange={(e) =>
                setJenis(e.target.value as "" | "wilayah" | "stasi")
              }
              aria-label="Filter jenis"
              className="min-h-11 rounded-lg border border-line bg-canvas px-3 py-2 text-base sm:text-sm text-fg focus:border-primary focus:outline-none"
            >
              <option value="">Semua Jenis</option>
              {WILAYAH_JENIS.map((j) => (
                <option key={j} value={j}>
                  {wilayahJenisLabel(j)}
                </option>
              ))}
            </select>

            <select
              value={activeFilter}
              onChange={(e) =>
                setActiveFilter(e.target.value as "" | "true" | "false")
              }
              aria-label="Filter status aktif"
              className="min-h-11 rounded-lg border border-line bg-canvas px-3 py-2 text-base sm:text-sm text-fg focus:border-primary focus:outline-none"
            >
              <option value="true">Aktif</option>
              <option value="false">Nonaktif</option>
              <option value="">Semua Status</option>
            </select>
          </InductiveFilterBar>

          {wilayahQuery.isLoading ? (
            <div className="flex items-center justify-center p-8 text-sm text-muted">
              <Loader2 aria-hidden className="mr-2 size-4 animate-spin" />
              Memuat daftar wilayah…
            </div>
          ) : rows.length === 0 ? (
            <InductiveEmptyState
              icon={MapPin}
              title="Belum Ada Wilayah"
              description="Tambahkan wilayah atau stasi untuk mengorganisir lingkungan di paroki ini."
              action={
                <Link
                  to="/tenant/wilayah/new"
                  className={buttonClass("primary")}
                >
                  <Plus aria-hidden className="size-4" />
                  Tambah Wilayah
                </Link>
              }
            />
          ) : (
            <div className="flex flex-col gap-2">
              {rows.map((item) => (
                <Link
                  key={item.id}
                  to={`/tenant/wilayah/${item.id}`}
                  className="flex min-h-14 items-center justify-between gap-3 rounded-xl border border-line bg-surface p-4 text-fg no-underline transition-colors hover:border-primary/40 hover:bg-surface-2/40"
                >
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="truncate text-sm font-semibold text-fg">
                        {item.nama}
                      </span>
                      <Badge tone="neutral">
                        {wilayahJenisLabel(item.jenis)}
                      </Badge>
                      <Badge tone={item.active ? "success" : "warning"}>
                        {item.active ? "Aktif" : "Nonaktif"}
                      </Badge>
                    </div>
                    <p className="mt-0.5 truncate text-xs text-muted">
                      <span className="font-mono">{item.kode}</span>
                      {item.koordinator
                        ? ` · Koordinator: ${item.koordinator}`
                        : ""}
                      {item.teleponKoordinator
                        ? ` (${formatPhone(item.teleponKoordinator)})`
                        : ""}
                    </p>
                  </div>
                  <ChevronRight
                    aria-hidden
                    className="size-4 shrink-0 text-muted"
                  />
                </Link>
              ))}

              {wilayahQuery.hasNextPage ? (
                <Button
                  variant="outline"
                  onClick={() => void wilayahQuery.fetchNextPage()}
                  disabled={wilayahQuery.isFetchingNextPage}
                  className="mt-2 w-full sm:w-auto sm:self-center"
                >
                  {wilayahQuery.isFetchingNextPage ? (
                    <Loader2 aria-hidden className="size-4 animate-spin" />
                  ) : null}
                  Muat Lebih Banyak
                </Button>
              ) : null}
            </div>
          )}
        </>
      )}
    </div>
  );
}
