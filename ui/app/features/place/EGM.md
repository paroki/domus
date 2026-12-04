# place

## Overview

Parish places feature module managing reusable parish-wide and organization-owned locations (halls, chapels, `lingkungan` venues, `rumah umat` coordinates), Google Maps URL resolution, and zero-SDK browser GPS coordinate capture.

## Interface

- `app` [app.ts:app] — Launcher `AppDef` entry registering Places (`id: "place"`, `path: "/place"`, `order: 7`, `plate: 4`) in `~/apps`.
- `DEFAULT_PLACE_RADIUS_METERS`, `MIN_PLACE_RADIUS_METERS`, `MAX_PLACE_RADIUS_METERS`, `PlaceVisibility`, `PlaceScopeTab`, `buildGoogleMapsSearchUrl`, `canCreateParishPlace`, `placeVisibilityMeta` [model.ts:buildGoogleMapsSearchUrl] — Geofence radius bounds (`10..5000`, default `100`), visibility/scope types, Google Maps search link builder, parish-place creation role check (`tenant:paroki-admin`), and visibility badge metadata.
- `default` [routes.ts:default] — Route definitions for `/place` (`PlacesPage.tsx`), `/place/new` (`PlaceCreatePage.tsx`), and `/place/:placeId` (`PlaceDetailPage.tsx`).
- `api`:
  - `placeKeys` [api/keys.ts:placeKeys] — TanStack Query key factory (`all`, `places`, `place`, `orgs`).
  - `Place`, `CreatePlaceRequest`, `UpdatePlaceRequest`, `SearchPlacesRequest`, `PlaceSearchFilter`, `ResolveMapURLRequest`, `ResolveMapURLResponse`, `PlaceApiClient` [api/types.ts:Place] — Feature DTOs and typed client aliases.
  - `PLACE_ERRORS`, `resolvePlaceError` [api/errors.ts:resolvePlaceError] — Indonesian error code mapping (`PLACE_NOT_FOUND`, `PLACE_FORBIDDEN`, `PLACE_IN_USE`, `PLACE_UNSUPPORTED_MAP_URL`, `PLACE_MAP_RESOLVE_FAILED`, `TENANT_REQUIRED`).
  - `placesInfiniteOptions`, `usePlaces`, `placeDetailOptions`, `usePlace`, `usePlaceOrgs` [api/queries.ts:usePlaces] — Cursor-paginated place search, detail, and org list queries.
  - `useCreatePlace`, `useUpdatePlace`, `useDeletePlace`, `useResolveMapURL` [api/actions.ts:useCreatePlace] — CRUD and map-URL resolution mutations with cache invalidation.
- `components`:
  - `PlaceCoordinatesInput`, `PlaceCoordinatesValue` [components/PlaceCoordinatesInput.tsx:PlaceCoordinatesInput] — Coordinate/radius/map-URL input with browser GPS capture and Google Maps link resolution.
- `pages`:
  - `PlacesPage` [pages/PlacesPage.tsx:PlacesPage], `PlaceCreatePage` [pages/PlaceCreatePage.tsx:PlaceCreatePage], `PlaceDetailPage` [pages/PlaceDetailPage.tsx:PlaceDetailPage] — List, creation, and detail/edit/delete pages.

## Invariants

- **Zero-SDK GPS behavior**: `PlaceCoordinatesInput` uses the native browser `navigator.geolocation.getCurrentPosition` API directly with no external map or geolocation SDK, formats coordinates to 6 decimal places, surfaces permission/availability errors, and warns when reported GPS accuracy exceeds the configured geofence radius [components/PlaceCoordinatesInput.tsx:PlaceCoordinatesInput].
- **Feature isolation**: Files in `ui/app/features/place/` MUST NOT import from sibling `~/features/*` (such as `~/features/event`); `useUpdatePlace` and `useDeletePlace` invalidate `["event"]` query keys by prefix without cross-feature imports [api/actions.ts:useUpdatePlace].
- **Radius bounds**: Geofence radius defaults to `DEFAULT_PLACE_RADIUS_METERS` (`100`) and is bounded by `MIN_PLACE_RADIUS_METERS` (`10`) and `MAX_PLACE_RADIUS_METERS` (`5000`) [model.ts:DEFAULT_PLACE_RADIUS_METERS].

## Side Effects

- None

## Verification

- Run: `npm run typecheck`
