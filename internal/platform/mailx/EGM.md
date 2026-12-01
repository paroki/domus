# mailx

## Overview
Provides a standard-library SMTP plain-text email sender with context cancellation/deadline enforcement, implicit TLS (port 465), opportunistic STARTTLS for non-loopback hosts, and header CRLF sanitization.

## Interface
- `[mailx.go:Config]` - SMTP configuration (`Host`, `Port`, `User`, `Pass`, `From`).
- `[mailx.go:Message]` - Plain-text email payload (`To`, `Subject`, `TextBody`).
- `[mailx.go:Mailer]` - Configured SMTP sender holding parsed `fromAddr` and sanitized `fromHeader`.
- `[mailx.go:New]` - Validates `Host` and RFC 5322 `From` address, defaulting `Port <= 0` to `587`.
- `[mailx.go:Mailer.Send]` - Sends a UTF-8 `text/plain` email over SMTP respecting `ctx` cancellation and deadlines.

## Invariants
- `[mailx.go:New]` - Rejects empty `Host` or invalid `From` email addresses; strips `\r` and `\n` from `From` via `sanitizeHeader`.
- `[mailx.go:Mailer.Send]` - Rejects cancelled contexts and invalid recipient addresses; strips `\r` and `\n` from `To` and `Subject` headers; enforces TLS 1.2 minimum for port 465 and STARTTLS on non-loopback hosts.

## Side Effects
- `[mailx.go:Mailer.Send]` - Opens an outbound TCP connection (10s dial timeout, 15s default connection deadline), spawns a goroutine to close the socket on `ctx.Done()`, performs optional TLS/STARTTLS and `PLAIN` SMTP auth, and transmits the email payload.

## Verification
- Run: `go test ./internal/platform/mailx`
