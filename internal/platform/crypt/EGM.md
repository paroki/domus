# crypt

## Overview
Provides AES-256-GCM authenticated encryption at rest (binary and `enc:v1:` base64url strings), deterministic HMAC-SHA256 blind indexing, and domain-separated HMAC-SHA256 signing/verification, using isolated subkeys derived from a single `APP_SECRET` via HKDF-SHA256.

## Interface
- `[crypt.go:MinSecretLen]` - Minimum secret length in bytes (`32`).
- `[crypt.go:Version1]` - Binary wire format version byte (`0x01`).
- `[crypt.go:StringPrefixV1]` - Text ciphertext prefix (`"enc:v1:"`).
- `[crypt.go:ErrSecretTooShort]`, `[crypt.go:ErrInvalidCiphertext]`, `[crypt.go:ErrUnsupportedVersion]`, `[crypt.go:ErrDecryptFailed]` - Sentinel errors for key setup and decryption failures.
- `[crypt.go:Cipher]` - Encryption, blind-indexing, and signing handle holding `cipher.AEAD`, `blindKey`, and `signKey`.
- `[crypt.go:New]` - Derives separate AES-256-GCM, blind-index, and signing 32-byte subkeys from `secret` via HKDF-SHA256.
- `[crypt.go:Cipher.EncryptBytes]`, `[crypt.go:Cipher.DecryptBytes]` - Encrypts and verifies/decrypts binary payloads (`[Version1 | 12B Nonce | Ciphertext + 16B Tag]`).
- `[crypt.go:Cipher.EncryptString]`, `[crypt.go:Cipher.DecryptString]` - Encrypts and decrypts UTF-8 strings with `"enc:v1:<base64url>"` encoding.
- `[crypt.go:IsEncryptedString]` - Reports whether a string starts with `StringPrefixV1`.
- `[crypt.go:Cipher.BlindIndex]` - Computes a deterministic 64-character hex HMAC-SHA256 digest of `strings.TrimSpace(value)` (or `""` if empty).
- `[crypt.go:Cipher.Sign]`, `[crypt.go:Cipher.Verify]` - Computes and constant-time verifies (`hmac.Equal`) domain-separated HMAC-SHA256 signatures over `domain || 0x00 || msg` encoded with `base64.RawURLEncoding`.

## Invariants
- `[crypt.go:New]` - Rejects secrets whose trimmed length is less than `MinSecretLen` (32 bytes) with `ErrSecretTooShort`.
- `[crypt.go:Cipher.EncryptBytes]` - Authenticates `Version1` as AAD and generates a fresh random 12-byte nonce per call.
- `[crypt.go:Cipher.DecryptBytes]` - Rejects truncated payloads with `ErrInvalidCiphertext`, unknown version bytes with `ErrUnsupportedVersion`, and authentication failures with `ErrDecryptFailed`.
- `[crypt.go:Cipher.BlindIndex]` - Returns `""` for whitespace-only or empty input.

## Side Effects
- `[crypt.go:Cipher.EncryptBytes]` - Reads cryptographic randomness from `crypto/rand.Reader` for nonce generation.

## Verification
- Run: `go test ./internal/platform/crypt`
