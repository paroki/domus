# Umat HTTP Handler (`internal/umat/handler`)

## Overview
Exposes Fiber v3 HTTP endpoints under `/api/umat` and `/api/umat/referensi` for managing households (`keluarga`), parishioners (`umat`), sacramental histories (`sakramen`), encrypted identity documents (`dokumen`), PII-free parishioner lookup, and global reference dictionaries (`referensi`).

## Interface
- Constructor & route registration: `Handler`, `New`, `Handler.Register` `[handler.go:Handler,New,Register]`
- Keluarga handlers: `SearchKeluarga` (`POST /umat/keluarga/search`), `GetKeluarga` (`GET /umat/keluarga/:id`), `CreateKeluarga` (`POST /umat/keluarga`), `UpdateKeluarga` (`PATCH /umat/keluarga/:id`), `DeleteKeluarga` (`DELETE /umat/keluarga/:id`) `[handler.go:SearchKeluarga,GetKeluarga,CreateKeluarga,UpdateKeluarga,DeleteKeluarga]`
- Umat handlers: `SearchUmat` (`POST /umat/search`), `GetUmat` (`GET /umat/:id`), `CreateUmat` (`POST /umat`), `UpdateUmat` (`PATCH /umat/:id`), `DeleteUmat` (`DELETE /umat/:id`), `LookupUmat` (`POST /umat/lookup`) `[handler.go:SearchUmat,GetUmat,CreateUmat,UpdateUmat,DeleteUmat,LookupUmat]`
- Dokumen handlers: `GetDokumen` (`GET /umat/dokumen/:dokumenId`), `DeleteDokumen` (`DELETE /umat/dokumen/:dokumenId`) `[dokumen.go:GetDokumen,DeleteDokumen]`
- Sakramen handlers: `UpsertSakramen` (`POST /umat/:id/sakramen`), `UpdateSakramen` (`PATCH /umat/:id/sakramen/:sakramenId`), `DeleteSakramen` (`DELETE /umat/:id/sakramen/:sakramenId`) `[sakramen.go:UpsertSakramen,UpdateSakramen,DeleteSakramen]`
- Referensi handlers: `SearchReferensi` (`POST /umat/referensi/search`), `GetReferensi` (`GET /umat/referensi/:id`), `CreateReferensi` (`POST /umat/referensi`), `UpdateReferensi` (`PATCH /umat/referensi/:id`), `DeleteReferensi` (`DELETE /umat/referensi/:id`) `[referensi.go:SearchReferensi,GetReferensi,CreateReferensi,UpdateReferensi,DeleteReferensi]`

## Invariants
- `/umat/referensi` is mounted without `requireTenant` so global dictionary endpoints work with or without `X-Paroki-Id` `[handler.go:Register]`
- Static sub-routes (`/keluarga`, `/search`, `/lookup`, `/dokumen/:dokumenId`) are registered before parameterized `/:id` routes to avoid Fiber route shadowing `[handler.go:Register]`
- JSON request bodies are decoded strictly with `DisallowUnknownFields()` and single-object enforcement, followed by Fiber `StructValidator` validation `[handler.go:decodeStrictJSON,decodeEmptyOrStrictJSON]`
- `GetDokumen` sets `Cache-Control: no-store, private` and streams raw decrypted bytes with the sniffed `Content-Type` `[dokumen.go:GetDokumen]`

## Side Effects
- Delegates HTTP requests to `service.Service` and writes JSON envelopes (`httpx.OK`, `httpx.Created`, `httpx.List`, `httpx.NoContent`) or raw binary image responses (`c.Send`) to the Fiber response context `[handler.go:SearchKeluarga,CreateKeluarga,UpdateKeluarga,DeleteKeluarga,SearchUmat,CreateUmat,UpdateUmat,DeleteUmat]` `[dokumen.go:GetDokumen,DeleteDokumen]` `[sakramen.go:UpsertSakramen,UpdateSakramen,DeleteSakramen]` `[referensi.go:SearchReferensi,CreateReferensi,UpdateReferensi,DeleteReferensi]`

## Verification
- Run: `go test ./internal/umat/handler/...`
