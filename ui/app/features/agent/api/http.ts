import {
  type ApiEnvelope,
  ApiError,
  type ApiMeta,
  getActiveKeuskupanId,
  getActiveParokiId,
  getNativeAuthHeaders,
} from "~/shared/api/client";
import { resolveErrorMessage } from "~/shared/api/errors";
import { resolveApiUrl } from "~/shared/api/serverUrl";
import { AGENT_ERRORS } from "./errors";
import type { UploadAgentFileResponse } from "./types";

export interface AgentFetchResult<T> {
  data: T;
  meta: ApiMeta | null;
}

export async function agentRequest<T>(
  path: string,
  init: RequestInit = {},
): Promise<AgentFetchResult<T>> {
  const headers = new Headers(init.headers);
  if (init.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  const keuskupanId = getActiveKeuskupanId();
  if (keuskupanId) {
    headers.set("X-Keuskupan-Id", keuskupanId);
  }
  const parokiId = getActiveParokiId();
  if (parokiId) {
    headers.set("X-Paroki-Id", parokiId);
  }
  for (const [key, value] of Object.entries(getNativeAuthHeaders())) {
    if (!headers.has(key)) {
      headers.set(key, value);
    }
  }

  const response = await fetch(resolveApiUrl(`/api${path}`), {
    ...init,
    credentials: "include",
    headers,
  });

  if (response.status === 204) {
    return { data: undefined as T, meta: null };
  }

  let envelope: ApiEnvelope<T> | undefined;
  try {
    envelope = (await response.json()) as ApiEnvelope<T>;
  } catch {
    envelope = undefined;
  }

  if (!response.ok || envelope?.error) {
    const errPayload = envelope?.error;
    const code = errPayload?.code ?? `HTTP_${response.status}`;
    const details = (errPayload?.details ?? []).map((d) => ({
      field: d.field ?? "",
      code: d.code ?? code,
      message: d.message ?? "",
    }));
    const msg = resolveErrorMessage(
      code,
      errPayload?.message ?? response.statusText,
      AGENT_ERRORS,
    );
    throw new ApiError(
      response.status,
      code,
      msg,
      errPayload?.requestId,
      details,
    );
  }

  return {
    data: envelope?.data as T,
    meta: envelope?.meta ?? null,
  };
}

export function uploadAgentFile(
  file: File,
  onProgress?: (percent: number) => void,
): Promise<UploadAgentFileResponse> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.open("POST", resolveApiUrl("/api/agent/files/upload"));
    xhr.withCredentials = true;

    const keuskupanId = getActiveKeuskupanId();
    if (keuskupanId) {
      xhr.setRequestHeader("X-Keuskupan-Id", keuskupanId);
    }
    const parokiId = getActiveParokiId();
    if (parokiId) {
      xhr.setRequestHeader("X-Paroki-Id", parokiId);
    }
    for (const [key, value] of Object.entries(getNativeAuthHeaders())) {
      xhr.setRequestHeader(key, value);
    }

    xhr.upload.onprogress = (ev) => {
      if (ev.lengthComputable && onProgress) {
        onProgress(Math.round((ev.loaded / ev.total) * 100));
      }
    };

    xhr.onload = () => {
      let envelope: ApiEnvelope<UploadAgentFileResponse> | undefined;
      try {
        envelope = JSON.parse(
          xhr.responseText,
        ) as ApiEnvelope<UploadAgentFileResponse>;
      } catch {
        envelope = undefined;
      }

      if (xhr.status < 200 || xhr.status >= 300 || envelope?.error) {
        const errPayload = envelope?.error;
        const code = errPayload?.code ?? `HTTP_${xhr.status}`;
        const details = (errPayload?.details ?? []).map((d) => ({
          field: d.field ?? "",
          code: d.code ?? code,
          message: d.message ?? "",
        }));
        const msg = resolveErrorMessage(
          code,
          errPayload?.message ?? (xhr.statusText || "Upload failed."),
          AGENT_ERRORS,
        );
        reject(
          new ApiError(xhr.status, code, msg, errPayload?.requestId, details),
        );
        return;
      }

      if (!envelope?.data) {
        reject(
          new ApiError(
            xhr.status,
            "INVALID_RESPONSE",
            "Invalid upload response.",
          ),
        );
        return;
      }
      resolve(envelope.data);
    };

    xhr.onerror = () => {
      reject(new ApiError(0, "NETWORK_ERROR", "Gagal mengunggah berkas."));
    };

    const form = new FormData();
    form.append("file", file);
    xhr.send(form);
  });
}
