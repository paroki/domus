import { Upload } from "lucide-react";
import { useRef } from "react";
import { Button } from "~/shared/ui/Button";
import { useUploadCantusMedia } from "../api/actions";
import { resolveCantusErrorMessage } from "../api/errors";
import type { UploadCantusMediaResponse } from "../api/types";
import { CANTUS_MEDIA_ACCEPT } from "../model";

export function CantusMediaUploadButton({
  title,
  onUploaded,
  onError,
}: {
  title?: string;
  onUploaded: (res: UploadCantusMediaResponse, filename: string) => void;
  onError: (message: string) => void;
}) {
  const inputRef = useRef<HTMLInputElement | null>(null);
  const uploadMutation = useUploadCantusMedia();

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
      onError(resolveCantusErrorMessage(err));
    }
  }

  return (
    <>
      <input
        ref={inputRef}
        type="file"
        accept={CANTUS_MEDIA_ACCEPT}
        className="hidden"
        onChange={handleFileChange}
      />
      <Button
        type="button"
        variant="outline"
        className="h-11 w-full sm:w-auto"
        disabled={uploadMutation.isPending}
        onClick={() => inputRef.current?.click()}
      >
        <Upload aria-hidden className="size-4" />
        {uploadMutation.isPending ? "Mengunggah…" : "Unggah Berkas ke S3"}
      </Button>
    </>
  );
}
