# Cantus Service

## Overview
Implements business logic for the global `cantus` catalog: validation, slug normalization, soft-delete reactivation, cross-feature in-use guards, S3 media upload and URL resolution, and SSRF-hardened AI Vision PDF partitur extraction.

## Interface
- `[service.go:InUseChecker]`: Callback type `func(ctx context.Context, cantusID uuid.UUID) (bool, error)` checked before soft-deletion.
- `[service.go:Service]`, `[service.go:New]`: Service struct and constructor backed by `*repo.Repository` and `*authz.Enforcer`.
- `[service.go:Service.SetInUseChecker]`, `[service.go:Service.SetS3Client]`, `[service.go:Service.SetPartiturExtractor]`: Thread-safe setters for optional runtime hooks and clients.
- `[service.go:Service.CanManage]`: Evaluates Casbin write permission on `domain.PermCantus` in `authz.DomainGlobal`.
- `[service.go:Service.Search]`, `[service.go:Service.Get]`, `[service.go:Service.GetBySlug]`: Catalog query methods returning `domain.CantusResponse` with resolved S3 URLs and `CanManage` flag.
- `[service.go:Service.Create]`, `[service.go:Service.Update]`, `[service.go:Service.Delete]`: Catalog mutation methods supporting slug reactivation, `sourceS3Key` promotion, and `InUseChecker` enforcement.
- `[service.go:Service.UploadMedia]`: Validates MIME type and size, uploads to S3 under `cantus/YYYY/MM/<uuid><ext>`, and returns presigned/public URLs.
- `[partitur.go:Service.ExtractPartiturPDF]`: Fetches a PDF from `s3Key`, `pdfUrl`, or `base64Data`, validates size and `%PDF-` header, and invokes the registered `domain.PartiturExtractor`.

## Invariants
- `[service.go:validateSlug]`: Slugs are lowercased, trimmed, and must match `^[a-z0-9][a-z0-9_-]{1,63}$`.
- `[service.go:Service.Create]`: Runs inside `repo.WithTx`; reactivates an existing soft-deleted row with the same slug, or returns `domain.ErrCantusCodeConflict` if an active row exists.
- `[service.go:Service.Delete]`: Rejects deletion with `domain.ErrCantusInUse` whenever a registered `InUseChecker` returns `true`.
- `[service.go:detectCantusMIME]`: Only permits MIME types in `[service.go:cantusAllowedMIME]` (JPEG, PNG, WebP, PDF, MP3, M4A, OGG, WAV, WebM, MP4) using content sniffing with extension fallback only when `application/octet-stream` is detected.
- `[partitur.go:Service.ExtractPartiturPDF]`: Requires exactly one source among `s3Key`, `pdfUrl`, and `base64Data`; enforces `<= 20 MiB` and `%PDF-` magic header via `[partitur.go:validatePDFBytes]`.
- `[partitur.go:validateRelativeS3Key]`, `[partitur.go:validateAgentS3Ownership]`: Rejects leading slashes or `..` in S3 keys; `agent/<paroki_id>/<user_id>/...` keys require `parts[2] == actorID.String()` or return `domain.ErrCantusForbidden`.
- `[partitur.go:fetchPDFFromURL]`, `[partitur.go:validatePublicHTTPURL]`, `[partitur.go:isPublicIP]`: Blocks non-HTTP(S) schemes, `localhost`/`.local`/`.internal`, loopback, private, link-local, multicast, unspecified, `0.0.0.0/8`, and CGNAT `100.64.0.0/10` IPs on both initial request, redirects (max 5), and dial-time DNS resolution.

## Side Effects
- `[service.go:Service.SetInUseChecker]`, `[service.go:Service.SetS3Client]`, `[service.go:Service.SetPartiturExtractor]`: Acquires `sync.RWMutex` write lock to mutate runtime dependencies.
- `[service.go:Service.UploadMedia]`, `[partitur.go:promoteSourceS3Key]`: Reads/writes objects in S3 (`GetObject`, `PutObject`) and generates 1-hour URLs (`ResolveURLs`).
- `[partitur.go:fetchPDFFromURL]`: Performs outbound DNS lookups and HTTP GET requests with a 30-second timeout (`[partitur.go:partiturFetchWindow]`).
- `[partitur.go:Service.ExtractPartiturPDF]`: Invokes the external AI Vision `domain.PartiturExtractor`.
- `[service.go:Service.Create]`, `[service.go:Service.Update]`, `[service.go:Service.Delete]`: Persists mutations to PostgreSQL via `repo.Repository`.

## Verification
- Run: `go test ./internal/cantus/service/...`
