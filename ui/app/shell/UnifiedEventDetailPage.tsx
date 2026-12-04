import { useCantusSetlistEventExtension } from "~/features/cantus/components/CantusSetlistEventSection";
import EventDetailPage, {
  type EventDetailExtensionContext,
  type EventDetailExtensionResult,
} from "~/features/event/pages/EventDetailPage";
import { useLiturgiEventExtension } from "~/features/liturgi/components/LiturgiEventSections";
import i18n from "~/shared/i18n";
import type { Route } from "./+types/UnifiedEventDetailPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("event.title")} · Domus` }];
}

function useUnifiedEventExtensions(
  ctx: EventDetailExtensionContext,
): EventDetailExtensionResult {
  const liturgi = useLiturgiEventExtension(ctx);
  const setlist = useCantusSetlistEventExtension(ctx);

  return {
    tabs: [...liturgi.tabs, ...setlist.tabs],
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
