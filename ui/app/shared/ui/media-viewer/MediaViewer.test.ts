import { strict as assert } from "node:assert";
import { test } from "node:test";
import {
  clampZoom,
  isEditableTarget,
  MAX_ZOOM,
  MIN_ZOOM,
  resolveMediaKind,
} from "./MediaViewer";

test("resolveMediaKind discriminates MIME types with parameters", () => {
  assert.equal(resolveMediaKind("application/pdf"), "pdf");
  assert.equal(resolveMediaKind("application/pdf; charset=binary"), "pdf");
  assert.equal(resolveMediaKind("IMAGE/PNG; name=score.png"), "image");
  assert.equal(resolveMediaKind("image/*"), "image");
});

test("resolveMediaKind falls back to URL pathname extensions ignoring S3 query strings", () => {
  assert.equal(
    resolveMediaKind(
      undefined,
      "https://s3.example.com/bucket/partitur/Kyrie.PDF?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Signature=abc",
    ),
    "pdf",
  );
  assert.equal(
    resolveMediaKind(
      "application/octet-stream",
      "https://s3.example.com/bucket/uploads/scan.JPG?response-content-disposition=inline",
    ),
    "image",
  );
  assert.equal(
    resolveMediaKind(
      undefined,
      "https://s3.example.com/bucket/audio.mp3?sig=1",
    ),
    "unknown",
  );
  assert.equal(resolveMediaKind(undefined, undefined), "unknown");
});

test("clampZoom bounds scale between MIN_ZOOM and MAX_ZOOM", () => {
  assert.equal(clampZoom(0.1), MIN_ZOOM);
  assert.equal(clampZoom(5.0), MAX_ZOOM);
  assert.equal(clampZoom(1.25), 1.25);
  assert.equal(clampZoom(Number.NaN), 1);
});

test("isEditableTarget guards form inputs and contentEditable elements", () => {
  assert.equal(
    isEditableTarget({ tagName: "INPUT" } as unknown as EventTarget),
    true,
  );
  assert.equal(
    isEditableTarget({ tagName: "textarea" } as unknown as EventTarget),
    true,
  );
  assert.equal(
    isEditableTarget({ tagName: "SELECT" } as unknown as EventTarget),
    true,
  );
  assert.equal(
    isEditableTarget({
      tagName: "DIV",
      isContentEditable: true,
    } as unknown as EventTarget),
    true,
  );
  assert.equal(
    isEditableTarget({
      tagName: "DIV",
      getAttribute: (name: string) =>
        name === "contenteditable" ? "true" : null,
    } as unknown as EventTarget),
    true,
  );
  assert.equal(
    isEditableTarget({
      tagName: "BUTTON",
      isContentEditable: false,
      getAttribute: () => null,
    } as unknown as EventTarget),
    false,
  );
  assert.equal(isEditableTarget(null), false);
});
