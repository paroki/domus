import { useTranslation } from "react-i18next";
import { ChannelSettingView } from "../components/ChannelSettingView";
import { CHANNEL_GROUP_NAMES } from "../model";

export function meta() {
  return [{ title: "Pengaturan S3 Storage — Domus" }];
}

export default function S3StoragePage() {
  const { t } = useTranslation();
  return (
    <ChannelSettingView
      groupName={CHANNEL_GROUP_NAMES.s3}
      title={t("settings.channels.s3Title")}
      subtitle={t("settings.channels.s3Subtitle")}
    />
  );
}
