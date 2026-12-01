# setting

## Overview
Manages runtime application settings with descriptor registration, Ent database persistence, optional transparent AES-256-GCM encryption for secret values via `crypt.Cipher`, in-memory caching, hot-reload `OnChangeFunc` validation/listeners, and Fiber HTTP endpoints (`GET`/`PATCH /api/settings`).

## Interface
- `[setting.go:MaskedSecret]` - Mask placeholder (`"••••••••"`) returned for configured secrets and ignored on `PATCH` to preserve existing secrets.
- `[setting.go:Key]` - Formats and validates `<scope>.<name>` setting keys.
- `[setting.go:Descriptor]` - Setting metadata (`Key`, `Group`, `Label`, `Description`, `Secret`, `Multiline`, `Placeholder`, `DefaultValue`).
- `[setting.go:SettingResponse]` - API response DTO including `Value`, `Configured`, and `Overridden`.
- `[setting.go:UpdateSettingsRequest]` - `PATCH /api/settings` request payload (`Values map[string]string`).
- `[setting.go:SettingFeature]`, `[setting.go:RegisterFeatures]` - Feature facade hook (`RegisterSettings(s *Store)`) and batch registrar.
- `[setting.go:OnChangeFunc]` - Listener callback invoked on `Load` and before `Update` persists changes.
- `[setting.go:StoreOption]`, `[setting.go:WithCipher]` - Option enabling at-rest encryption for `Secret: true` keys.
- `[setting.go:Store]`, `[setting.go:NewStore]` - Thread-safe setting store backed by `*ent.Client`.
- `[setting.go:Store.Register]`, `[setting.go:Store.OnChange]`, `[setting.go:Store.Load]`, `[setting.go:Store.Get]`, `[setting.go:Store.List]`, `[setting.go:Store.Update]`, `[setting.go:Store.PersistValue]` - Store registration, load, read, validated update, and direct persistence methods.
- `[setting.go:Feature]`, `[setting.go:NewFeature]`, `[setting.go:Feature.Register]`, `[setting.go:Feature.List]`, `[setting.go:Feature.Update]` - HTTP feature mounting `GET /settings` and `PATCH /settings` with auth and permission middleware.

## Invariants
- `[setting.go:Key]`, `[setting.go:Store.Register]` - Panic if a key does not match `^[a-z][a-z0-9-]*(\.[a-z][a-z0-9_]*)+$`.
- `[setting.go:Store.Update]` - Serializes writes under `writeMu`, rejects unknown keys with 400 `SETTING_KEY_UNKNOWN`, skips `MaskedSecret` values for secret descriptors, and invokes all `OnChangeFunc` listeners BEFORE persisting to DB or mutating cache (aborting with 422 `SETTING_VALIDATION_ERROR` on listener error).
- `[setting.go:Store.List]` - Masks any configured `Secret: true` value with `MaskedSecret`.
- `[setting.go:Feature.Update]` - Rejects invalid JSON with 400 and `nil` `Values` map with 422 `ValidationError`.

## Side Effects
- `[setting.go:Store.Load]` - Acquires `writeMu` and `mu`, queries all `Setting` rows from DB, decrypts encrypted secrets, updates in-memory cache, and invokes all `OnChangeFunc` listeners.
- `[setting.go:Store.Update]` - Acquires `writeMu` and `mu`, invokes `OnChangeFunc` listeners (which may hot-reload external clients), encrypts secret values, deletes/updates/inserts `Setting` rows in DB, and updates in-memory cache.
- `[setting.go:Store.PersistValue]` - Acquires `mu`, deletes/updates/inserts a single `Setting` row in DB without triggering `OnChangeFunc`, and updates in-memory cache.

## Verification
- Run: `go test ./internal/platform/setting`
