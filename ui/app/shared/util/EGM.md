# util

## Overview

General-purpose frontend utilities for invite OTP channel resolution, client-side image compression, IANA timezone detection, and debounced React values.

## Interface

- `INVITE_OTP_CHANNEL_PRIORITY`, `InviteOtpChannel`, `resolveInviteOtpChannels`, `isPlaceholderEmail` [auth.ts:resolveInviteOtpChannels] — OTP channel priority ordering (`whatsapp` before `email`) and `@pending.domus.local` email detection.
- `DEFAULT_MAX_DIMENSION`, `DEFAULT_MAX_BYTES`, `DEFAULT_IMAGE_QUALITY`, `ImageTooLargeError`, `computeTargetSize`, `validateImageMimeType`, `assertCompressedSize`, `CompressImageOptions`, `compressImage` [image.ts:compressImage] — Canvas-based image resizing/re-encoding (WebP with JPEG fallback) and size/MIME validation.
- `DEFAULT_TIMEZONE`, `INDONESIA_TIMEZONES`, `TimezoneOption`, `detectBrowserTimezone`, `getTimezoneOptions` [timezone.ts:detectBrowserTimezone] — Browser timezone detection with `Asia/Makassar` fallback and Indonesian timezone presets.
- `useDebouncedValue` [use-debounced-value.ts:useDebouncedValue] — React hook delaying value propagation by `delayMs` (default 250ms).

## Invariants

- `validateImageMimeType` throws if `mimeType` does not start with `"image/"`; `assertCompressedSize` throws `ImageTooLargeError` when `sizeBytes > maxBytes` (default 2 MiB) [image.ts:validateImageMimeType] [image.ts:assertCompressedSize].
- `compressImage` always closes the decoded `ImageBitmap` in a `finally` block [image.ts:compressImage].
- `detectBrowserTimezone` rejects `"UTC"` and `"Etc/UTC"` and falls back to `"Asia/Makassar"` [timezone.ts:detectBrowserTimezone].

## Side Effects

- `compressImage` creates an offscreen `<canvas>` DOM element and decodes image files via `createImageBitmap` [image.ts:compressImage].
- `useDebouncedValue` schedules and clears `window.setTimeout` timers [use-debounced-value.ts:useDebouncedValue].

## Verification

- Run: `npm run typecheck`
