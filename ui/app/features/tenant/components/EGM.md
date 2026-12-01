# components

## Overview

Reusable editor component for viewing and mutating tenant status, metadata, and JSON configuration settings.

## Interface

- `TenantConfigEditor` [TenantConfigEditor.tsx:TenantConfigEditor] — Form card for editing a tenant's status and JSON settings payload via `useUpdateTenant`.

## Invariants

- None

## Side Effects

- Executes `useUpdateTenant` mutations via `mutateAsync` [TenantConfigEditor.tsx:TenantConfigEditor].

## Verification

- Run: `npm run typecheck`
