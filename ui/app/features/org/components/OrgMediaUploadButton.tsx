import { Upload } from "lucide-react";
import { useRef } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "~/shared/ui/Button";
import { useUploadOrgMedia } from "../api/actions";
import { resolveOrgError } from "../api/errors";
import type { UploadOrgMediaResponse } from "../api/types";

export const ORG_IMAGE_ACCEPT = "image/jpeg,image/png,image/webp";

export function OrgMediaUploadButton({
  orgId,
  kind,
  label,
  disabled,
  onUploaded,
  onError,
}: {
  orgId: string;
  kind: "logo" | "cover";
  label: string;
  disabled?: boolean;
  onUploaded: (res: UploadOrgMediaResponse) => void;
  onError: (message: string) => void;
}) {
  const { t } = useTranslation();
  const inputRef = useRef<HTMLInputElement | null>(null);
  const uploadMutation = useUploadOrgMedia();

  async function handleFileChange(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = "";
    if (!file) return;

    try {
      const res = await uploadMutation.mutateAsync({ orgId, kind, file });
      if (res) {
        onUploaded(res);
      }
    } catch (err) {
      onError(resolveOrgError(err));
    }
  }

  return (
    <>
      <input
        ref={inputRef}
        type="file"
        accept={ORG_IMAGE_ACCEPT}
        className="hidden"
        onChange={handleFileChange}
      />
      <Button
        type="button"
        variant="outline"
        className="min-h-10 w-full sm:w-auto"
        disabled={disabled || uploadMutation.isPending}
        onClick={() => inputRef.current?.click()}
      >
        <Upload aria-hidden className="size-4" />
        {uploadMutation.isPending ? t("org.uploadingImage") : label}
      </Button>
    </>
  );
}
