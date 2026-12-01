# Org Domain

## Overview
Defines request/response DTOs and sentinel domain errors for parish organizations, memberships, multi-use invite links, leadership periods (`periode`), and hierarchical position nodes (`jabatan`).

## Interface
- `[dto.go:OrganizationResponse]`, `[dto.go:OrganizationSearchFilter]`, `[dto.go:SearchOrganizationsRequest]`, `[dto.go:CreateOrganizationRequest]`, `[dto.go:UpdateOrganizationRequest]` — Organization CRUD and search DTOs.
- `[dto.go:OrgMemberResponse]`, `[dto.go:OrgMemberSearchFilter]`, `[dto.go:SearchOrgMembersRequest]`, `[dto.go:AddOrgMemberRequest]`, `[dto.go:UpdateOrgMemberRequest]` — Organization membership DTOs.
- `[dto.go:OrgInviteResponse]`, `[dto.go:OrgInvitePreviewResponse]`, `[dto.go:CreateOrgInviteRequest]`, `[dto.go:OrgInviteSearchFilter]`, `[dto.go:SearchOrgInvitesRequest]`, `[dto.go:RedeemOrgInviteResponse]` — Invite link creation, preview, search, and redemption DTOs.
- `[dto.go:OrgPeriodeResponse]`, `[dto.go:OrgPeriodeSearchFilter]`, `[dto.go:SearchOrgPeriodeRequest]`, `[dto.go:CreateOrgPeriodeRequest]`, `[dto.go:UpdateOrgPeriodeRequest]` — Organization term/period DTOs.
- `[dto.go:OrgJabatanResponse]`, `[dto.go:OrgJabatanSearchFilter]`, `[dto.go:SearchOrgJabatanRequest]`, `[dto.go:CreateOrgJabatanRequest]`, `[dto.go:UpdateOrgJabatanRequest]` — Organization position tree DTOs.
- `[errors.go:ErrOrgNotFound]`, `[errors.go:ErrCodeConflict]`, `[errors.go:ErrInUse]`, `[errors.go:ErrForbidden]`, `[errors.go:ErrMemberNotFound]`, `[errors.go:ErrMemberConflict]`, `[errors.go:ErrLastAdminRequired]`, `[errors.go:ErrInviteNotFound]`, `[errors.go:ErrInviteExpired]`, `[errors.go:ErrInviteRevoked]`, `[errors.go:ErrInviteMaxUsesReached]`, `[errors.go:ErrInviteCodeConflict]`, `[errors.go:ErrPeriodeNotFound]`, `[errors.go:ErrPeriodeOverlap]`, `[errors.go:ErrJabatanNotFound]`, `[errors.go:ValidationError]` — Sentinel errors and 422 field validation error constructor.

## Invariants
- `[dto.go:CreateOrganizationRequest]` and `[dto.go:UpdateOrganizationRequest]` restrict `Kind` to `dpp`, `bgkp`, `section`, `categorical`, `wilayah`, `lingkungan`, or `community`.
- `[dto.go:AddOrgMemberRequest]` and `[dto.go:UpdateOrgMemberRequest]` restrict `Role` to `admin|member` and `Status` to `active|inactive`.

## Side Effects
- None

## Verification
- Run: `go test ./internal/org/domain/...`
