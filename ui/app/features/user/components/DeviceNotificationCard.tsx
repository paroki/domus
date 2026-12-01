import { Send, Smartphone } from "lucide-react";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiError } from "~/shared/api/client";
import { Badge } from "~/shared/ui/Badge";
import { Button } from "~/shared/ui/Button";
import { Card } from "~/shared/ui/Card";
import { useTestPush, useUpdateMe } from "../api/actions";
import { useMe } from "../api/queries";

export function DeviceNotificationCard() {
  const { t } = useTranslation();
  const { data: me } = useMe();
  const testPush = useTestPush();
  const updateMe = useUpdateMe();

  const [statusMsg, setStatusMsg] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [notifyPush, setNotifyPush] = useState(true);
  const [notifyWhatsapp, setNotifyWhatsapp] = useState(true);
  const [notifyTelegram, setNotifyTelegram] = useState(true);

  useEffect(() => {
    if (me) {
      setNotifyPush(me.notifyPush ?? true);
      setNotifyWhatsapp(me.notifyWhatsapp ?? true);
      setNotifyTelegram(me.notifyTelegram ?? true);
    }
  }, [me]);

  async function handleTestPush() {
    setErrorMsg(null);
    setStatusMsg(null);
    try {
      await testPush.mutateAsync();
      setStatusMsg(t("notifications.testPushSuccess"));
    } catch (err) {
      if (err instanceof ApiError) {
        setErrorMsg(err.details[0]?.message ?? err.message);
      } else if (err instanceof Error) {
        setErrorMsg(err.message);
      }
    }
  }

  async function handlePrefToggle(
    field: "notifyPush" | "notifyWhatsapp" | "notifyTelegram",
    checked: boolean,
  ) {
    setErrorMsg(null);
    setStatusMsg(null);
    const prev =
      field === "notifyPush"
        ? notifyPush
        : field === "notifyWhatsapp"
          ? notifyWhatsapp
          : notifyTelegram;
    if (field === "notifyPush") setNotifyPush(checked);
    else if (field === "notifyWhatsapp") setNotifyWhatsapp(checked);
    else setNotifyTelegram(checked);

    try {
      await updateMe.mutateAsync({ [field]: checked });
    } catch (err) {
      if (field === "notifyPush") setNotifyPush(prev);
      else if (field === "notifyWhatsapp") setNotifyWhatsapp(prev);
      else setNotifyTelegram(prev);
      if (err instanceof ApiError) {
        setErrorMsg(err.details[0]?.message ?? err.message);
      }
    }
  }

  const deviceCount = me?.pushDeviceCount ?? 0;

  return (
    <Card className="p-4 sm:p-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="flex min-w-0 flex-1 items-start gap-3">
          <span className="mt-0.5 flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
            <Smartphone aria-hidden className="size-4" />
          </span>
          <div className="min-w-0 flex-1">
            <h2 className="text-lg font-bold text-fg">
              {t("notifications.deviceCardTitle")}
            </h2>
            <p className="mt-0.5 text-sm text-muted">
              {t("notifications.deviceCardDescription")}
            </p>
          </div>
        </div>

        {deviceCount > 0 && (
          <Badge tone="success">
            {t("notifications.deviceCountBadge", { count: deviceCount })}
          </Badge>
        )}
      </div>

      <p className="mt-3 text-xs text-muted">
        {t("notifications.nativeOnlyHint")}
      </p>

      <div className="mt-5 border-t border-line pt-5">
        <h3 className="text-sm font-semibold text-fg">
          {t("notifications.pushTitle")}
        </h3>

        {errorMsg && (
          <div
            role="alert"
            className="mt-3 rounded-lg bg-danger-bg px-3.5 py-2.5 text-sm font-medium text-danger-fg"
          >
            {errorMsg}
          </div>
        )}
        {statusMsg && (
          <div
            role="status"
            className="mt-3 rounded-lg bg-success-bg px-3.5 py-2.5 text-sm font-medium text-success-fg"
          >
            {statusMsg}
          </div>
        )}

        <div className="mt-3 flex flex-wrap items-center gap-2">
          <Button
            type="button"
            variant="outline"
            disabled={testPush.isPending}
            onClick={handleTestPush}
            className="w-full sm:w-auto"
          >
            <Send aria-hidden className="size-4" />
            {t("notifications.testPushButton")}
          </Button>
        </div>

        <div className="mt-4 flex flex-col gap-1">
          <label className="flex min-h-11 cursor-pointer items-center gap-2.5 text-sm text-fg">
            <input
              type="checkbox"
              checked={notifyPush}
              disabled={updateMe.isPending}
              onChange={(e) =>
                void handlePrefToggle("notifyPush", e.target.checked)
              }
              className="size-4 shrink-0 rounded border-line"
            />
            {t("notifications.channelPushLabel")}
          </label>
          <label className="flex min-h-11 cursor-pointer items-center gap-2.5 text-sm text-fg">
            <input
              type="checkbox"
              checked={notifyWhatsapp}
              disabled={updateMe.isPending}
              onChange={(e) =>
                void handlePrefToggle("notifyWhatsapp", e.target.checked)
              }
              className="size-4 shrink-0 rounded border-line"
            />
            {t("notifications.channelWhatsappLabel")}
          </label>
          <label className="flex min-h-11 cursor-pointer items-center gap-2.5 text-sm text-fg">
            <input
              type="checkbox"
              checked={notifyTelegram}
              disabled={updateMe.isPending}
              onChange={(e) =>
                void handlePrefToggle("notifyTelegram", e.target.checked)
              }
              className="size-4 shrink-0 rounded border-line"
            />
            {t("notifications.channelTelegramLabel")}
          </label>
        </div>
      </div>
    </Card>
  );
}
