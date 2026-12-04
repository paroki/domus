import { BookOpen, ListMusic } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";

export function CantusSubNav({ active }: { active: "catalog" | "setlist" }) {
  const { t } = useTranslation();

  return (
    <nav
      aria-label={t("cantusSetlist.breadcrumbCantus")}
      className="flex items-center gap-2 border-b border-line pb-1"
    >
      <Link
        to="/cantus"
        aria-current={active === "catalog" ? "page" : undefined}
        className={`inline-flex min-h-11 items-center gap-2 border-b-2 px-4 text-sm font-semibold no-underline transition-colors ${
          active === "catalog"
            ? "border-primary text-primary"
            : "border-transparent text-muted hover:text-fg"
        }`}
      >
        <BookOpen aria-hidden className="size-4" />
        {t("cantusSetlist.tabCatalog")}
      </Link>
      <Link
        to="/cantus/setlists"
        aria-current={active === "setlist" ? "page" : undefined}
        className={`inline-flex min-h-11 items-center gap-2 border-b-2 px-4 text-sm font-semibold no-underline transition-colors ${
          active === "setlist"
            ? "border-primary text-primary"
            : "border-transparent text-muted hover:text-fg"
        }`}
      >
        <ListMusic aria-hidden className="size-4" />
        {t("cantusSetlist.tabSetlist")}
      </Link>
    </nav>
  );
}
