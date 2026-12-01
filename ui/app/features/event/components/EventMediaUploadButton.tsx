import { Upload } from "lucide-react";
import { useRef } from "react";
import { Button } from "~/shared/ui/Button";
import { useUploadEventMedia } from "../api/actions";
import { resolveEventError } from "../api/errors";
import type { UploadEventMediaResponse } from "../api/types";

export const EVENT_COVER_ACCEPT = "image/jpeg,image/png,image/webp";
export const EVENT_ATTACHMENT_ACCEPT =
  "image/jpeg,image/png,image/webp,application/pdf,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.odt,.ods,.txt,.csv,.md,.rtf";

export function EventMediaUploadButton({
  accept = EVENT_ATTACHMENT_ACCEPT,
  label = "Unggah Berkas",
  title,
  disabled,
  onUploaded,
  onError,
}: {
  accept?: string;
  label?: string;
  title?: string;
  disabled?: boolean;
  onUploaded: (res: UploadEventMediaResponse, filename: string) => void;
  onError: (message: string) => void;
}) {
  const inputRef = useRef<HTMLInputElement | null>(null);
  const uploadMutation = useUploadEventMedia();

  async function handleFileChange(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = "";
    if (!file) return;

    try {
      const res = await uploadMutation.mutateAsync({ file, title });
      if (res) {
        onUploaded(res, file.name);
      }
    } catch (err) {
      onError(resolveEventError(err));
    }
  }

  return (
    <>
      <input
        ref={inputRef}
        type="file"
        accept={accept}
        className="hidden"
        onChange={handleFileChange}
      />
      <Button
        type="button"
        variant="outline"
        className="h-11 w-full sm:w-auto"
        disabled={disabled || uploadMutation.isPending}
        onClick={() => inputRef.current?.click()}
      >
        <Upload aria-hidden className="size-4" />
        {uploadMutation.isPending ? "Mengunggah…" : label}
      </Button>
    </>
  );
}
