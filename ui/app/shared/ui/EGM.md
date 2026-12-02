# ui

## Overview

Shared design-system primitives (buttons, cards, badges, confirmation modal, plate color tokens, placeholder view) and Inductive UI (IUI) page layout components.

## Interface

- `BadgeTone`, `Badge` [Badge.tsx:Badge] — Status pill badge with semantic tone styles.
- `ButtonVariant`, `buttonClass`, `Button` [Button.tsx:Button] — Styled button component and class helper.
- `Card` [Card.tsx:Card] — Surface container card component.
- `ConfirmDialog` [ConfirmDialog.tsx:ConfirmDialog] — Accessible modal confirmation dialog with Escape-key dismissal.
- `UnderConstruction` [UnderConstruction.tsx:UnderConstruction] — Placeholder view for unfinished routes.
- `BreadcrumbItem`, `InductivePageHeader`, `InductiveStepCard`, `InductiveHubGrid`, `InductiveFilterBar`, `InductiveFormSection`, `InductiveDangerZone`, `InductiveEmptyState` [iui.tsx:InductivePageHeader] — Standardized page header, hub grid, step card, filter bar, form section, danger zone, and empty state components.
- `plateBg` [plate.ts:plateBg] — Mapping from plate token numbers `1..6` to CSS background classes.
- `MediaViewer` [./media-viewer/EGM.md] — Shared client-side PDF (`pdfjs-dist`) and image viewer with zoom, two-tier fullscreen, and cross-platform download.

## Invariants

- `ConfirmDialog` ignores Escape key presses and disables action buttons while `pending` is true [ConfirmDialog.tsx:ConfirmDialog].

## Side Effects

- `ConfirmDialog` registers and cleans up a `window` `keydown` listener while `open` is true [ConfirmDialog.tsx:ConfirmDialog].

## Verification

- Run: `npm run typecheck`
