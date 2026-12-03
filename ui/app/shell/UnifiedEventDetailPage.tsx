import EventDetailPage, {
  type EventDetailExtensionContext,
  type EventDetailExtensionResult,
} from "~/features/event/pages/EventDetailPage";
import { useLiturgiEventExtension } from "~/features/liturgi/components/LiturgiEventSections";
import { useSetlistEventExtension } from "~/features/setlist/components/SetlistEventSection";
import i18n from "~/shared/i18n";
import type { Route } from "./+types/UnifiedEventDetailPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("event.title")} · Domus` }];
}

function useUnifiedEventExtensions(
  ctx: EventDetailExtensionContext,
): EventDetailExtensionResult {
  const liturgi = useLiturgiEventExtension(ctx);
  const setlist = useSetlistEventExtension(ctx);

  const visibleLiturgiTabs = liturgi.tabs.filter((tab) => {
    if (tab.id !== "lagu") return true;
    if (ctx.setlistId) return false;
    return tab.count !== undefined && tab.count > 0;
  });

  const petugasTabs = visibleLiturgiTabs.filter((tab) => tab.id === "petugas");
  const legacyLaguTabs = visibleLiturgiTabs.filter((tab) => tab.id === "lagu");

  return {
    tabs: [...petugasTabs, ...setlist.tabs, ...legacyLaguTabs],
    feedback: setlist.feedback ?? liturgi.feedback,
    dialogs: (
      <>
        {liturgi.dialogs}
        {setlist.dialogs}
      </>
    ),
  };
}

export default function UnifiedEventDetailPage() {
  return <EventDetailPage useExtraTabs={useUnifiedEventExtensions} />;
}
