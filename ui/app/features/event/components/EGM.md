# components

## Overview

Reusable upload control for event cover images and document attachments.

## Interface

- `EVENT_COVER_ACCEPT`, `EVENT_ATTACHMENT_ACCEPT`, `EventMediaUploadButton` [EventMediaUploadButton.tsx:EventMediaUploadButton] — File upload trigger button accepting cover/attachment MIME types and invoking `useUploadEventMedia`.

## Invariants

- None

## Side Effects

- Executes `useUploadEventMedia` multipart upload mutations via `mutateAsync` [EventMediaUploadButton.tsx:EventMediaUploadButton].

## Verification

- Run: `npm run typecheck`
