import { Upload } from "lucide-react";
import { useRef } from "react";
import { Button } from "~/shared/ui/Button";
import { useUploadParokiMedia } from "../api/actions";
import type { UploadParokiMediaResponse } from "../api/types";

export const PAROKI_IMAGE_ACCEPT = "image/jpeg,image/png,image/webp";

export function ParokiMediaUploadButton({
  parokiId,
  kind,
  label,
  disabled,
  onUploaded,
  onError,
}: {
  parokiId: string;
  kind: "logo" | "cover";
  label: string;
  disabled?: boolean;
  onUploaded: (res: UploadParokiMediaResponse) => void;
  onError: (message: string) => void;
}) {
  const inputRef = useRef<HTMLInputElement | null>(null);
  const uploadMutation = useUploadParokiMedia();

  async function handleFileChange(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = "";
    if (!file) return;

    try {
      const res = await uploadMutation.mutateAsync({ parokiId, kind, file });
      if (res) {
        onUploaded(res);
      }
    } catch (err) {
      onError(err instanceof Error ? err.message : "Gagal mengunggah gambar.");
    }
  }

  return (
    <>
      <input
        ref={inputRef}
        type="file"
        accept={PAROKI_IMAGE_ACCEPT}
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
        {uploadMutation.isPending ? "Mengunggah…" : label}
      </Button>
    </>
  );
}
