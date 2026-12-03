import EventDetailPage from "~/features/event/pages/EventDetailPage";
import { useLiturgiEventExtension } from "~/features/liturgi/components/LiturgiEventSections";
import i18n from "~/shared/i18n";
import type { Route } from "./+types/UnifiedEventDetailPage";

export function meta({}: Route.MetaArgs) {
  return [{ title: `${i18n.t("event.title")} · Domus` }];
}

export default function UnifiedEventDetailPage() {
  return <EventDetailPage useExtraTabs={useLiturgiEventExtension} />;
}
