# s3x

## Overview
Implements a dependency-free S3-compatible object storage client using AWS Signature Version 4 (`AWS4-HMAC-SHA256`) for uploading (`PutObject`), downloading (`GetObject`), presigned GET URL generation (`PresignGetObject`), and public/presigned URL resolution (`ResolveURLs`).

## Interface
- `[s3x.go:Config]` - S3 configuration (`Endpoint`, `Region`, `Bucket`, `AccessKeyID`, `SecretAccessKey`, `PublicBaseURL`, `ForcePathStyle`, `HTTPClient`, `Now`).
- `[s3x.go:Client]` - SigV4-authenticated S3 HTTP client.
- `[s3x.go:New]` - Validates endpoint, bucket, credentials, and optional `PublicBaseURL`, defaulting `Region` to `"us-east-1"`, HTTP timeout to 30s, and `Now` to `time.Now`.
- `[s3x.go:Client.PutObject]` - Uploads bytes with SHA-256 payload signing via `PUT`.
- `[s3x.go:Client.GetObject]` - Downloads object bytes and returns `(data, contentType, err)` via signed `GET`.
- `[s3x.go:Client.PresignGetObject]` - Generates a SigV4 presigned `GET` URL with `UNSIGNED-PAYLOAD` and optional extra query parameters.
- `[s3x.go:Client.ResolveURLs]` - Returns `(viewURL, downloadURL, err)` using `PublicBaseURL` when configured, or presigned GET URLs (with `response-content-disposition=attachment` for `downloadURL`) otherwise.

## Invariants
- `[s3x.go:New]` - Requires valid `http://` or `https://` `Endpoint` (and `PublicBaseURL` if set) plus non-empty `Bucket`, `AccessKeyID`, and `SecretAccessKey`.
- `[s3x.go:normalizeKey]` - Rejects empty keys and any path segment equal to `"."` or `".."` to prevent path traversal.
- `[s3x.go:Client.PresignGetObject]` - Defaults `ttl <= 0` to 1 hour (`defaultPresignTTL`) and clamps `ttl > 7 days` to 7 days (`maxPresignTTL`).

## Side Effects
- `[s3x.go:Client.PutObject]` - Executes an outbound HTTP `PUT` request to the S3 endpoint.
- `[s3x.go:Client.GetObject]` - Executes an outbound HTTP `GET` request to the S3 endpoint and reads the full response body into memory.

## Verification
- Run: `go test ./internal/platform/s3x`
