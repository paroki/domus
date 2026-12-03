package domain

import (
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/authz"
)

// PermKlerus is the single Casbin permission for the klerus feature.
var PermKlerus = authz.Permission("klerus", "klerus")

// Klerus tahbisan, jenis, and status constants.
const (
	TahbisanDiakon = "diakon"
	TahbisanImam   = "imam"
	TahbisanUskup  = "uskup"

	JenisDiosesan = "diosesan"
	JenisReligius = "religius"

	StatusAktif     = "aktif"
	StatusCutiStudi = "cuti_studi"
	StatusEmeritus  = "emeritus"
	StatusWafat     = "wafat"
	StatusNonaktif  = "nonaktif"
)

// KlerusPenugasan scope_type and jabatan constants.
const (
	ScopeKeuskupan = "keuskupan"
	ScopeKevikepan = "kevikepan"
	ScopeParoki    = "paroki"

	JabatanUskup               = "uskup"
	JabatanVikjen              = "vikjen"
	JabatanSekjen              = "sekjen"
	JabatanEkonom              = "ekonom"
	JabatanVikep               = "vikep"
	JabatanPastorKepala        = "pastor_kepala"
	JabatanPastorRekan         = "pastor_rekan"
	JabatanAdministratorParoki = "administrator_paroki"
	JabatanDiakon              = "diakon"
	JabatanLainnya             = "lainnya"
)

var kongregasiAbbreviations = map[string]string{
	"svd":    "SVD",
	"msf":    "MSF",
	"sj":     "SJ",
	"ofmcap": "OFMCap",
	"ofm":    "OFM",
	"osc":    "OSC",
	"cm":     "CM",
	"ocarm":  "O.Carm",
	"scj":    "SCJ",
	"sx":     "SX",
	"sscc":   "SS.CC.",
	"omi":    "OMI",
	"cssr":   "CSsR",
	"op":     "OP",
	"osb":    "OSB",
	"pr":     "Pr",
}

var validScopeJabatan = map[string][]string{
	ScopeKeuskupan: {JabatanUskup, JabatanVikjen, JabatanSekjen, JabatanEkonom, JabatanLainnya},
	ScopeKevikepan: {JabatanVikep, JabatanLainnya},
	ScopeParoki:    {JabatanPastorKepala, JabatanPastorRekan, JabatanAdministratorParoki, JabatanDiakon, JabatanLainnya},
}

// KongregasiSingkatan formats a kongregasi lookup code into its canonical display abbreviation.
func KongregasiSingkatan(code *string) string {
	if code == nil {
		return ""
	}
	trimmed := strings.ToLower(strings.TrimSpace(*code))
	if trimmed == "" {
		return ""
	}
	if abbr, ok := kongregasiAbbreviations[trimmed]; ok {
		return abbr
	}
	return strings.ToUpper(trimmed)
}

// FormatNamaTampilan computes the dynamic liturgical display name with honorific and order suffix.
func FormatNamaTampilan(tahbisan, jenis, nama string, kongregasi *string) string {
	cleanNama := strings.TrimSpace(nama)
	singkatan := KongregasiSingkatan(kongregasi)

	switch tahbisan {
	case TahbisanUskup:
		if singkatan != "" {
			return "Mgr. " + cleanNama + ", " + singkatan
		}
		return "Mgr. " + cleanNama
	case TahbisanImam:
		if jenis == JenisDiosesan {
			return "RD. " + cleanNama + ", Pr"
		}
		if singkatan != "" {
			return "RP. " + cleanNama + ", " + singkatan
		}
		return "RP. " + cleanNama
	case TahbisanDiakon:
		if jenis == JenisReligius && singkatan != "" {
			return "Diakon " + cleanNama + ", " + singkatan
		}
		return "Diakon " + cleanNama
	default:
		return cleanNama
	}
}

// IsValidScopeJabatan reports whether jabatan is allowed under scopeType.
func IsValidScopeJabatan(scopeType, jabatan string) bool {
	allowed, ok := validScopeJabatan[scopeType]
	if !ok {
		return false
	}
	return slices.Contains(allowed, jabatan)
}

// IsSingleLeaderJabatan reports whether (scopeType, jabatan) is a single-leader position that auto-rotates.
func IsSingleLeaderJabatan(scopeType, jabatan string) bool {
	switch scopeType {
	case ScopeKeuskupan:
		return jabatan == JabatanUskup
	case ScopeKevikepan:
		return jabatan == JabatanVikep
	case ScopeParoki:
		return jabatan == JabatanPastorKepala || jabatan == JabatanAdministratorParoki
	default:
		return false
	}
}

// KlerusPenugasanResponse is the public API representation of a KlerusPenugasan row.
type KlerusPenugasanResponse struct {
	ID                 uuid.UUID  `json:"id"`
	KlerusID           uuid.UUID  `json:"klerusId"`
	KlerusNama         *string    `json:"klerusNama,omitempty"`
	KlerusNamaTampilan *string    `json:"klerusNamaTampilan,omitempty"`
	ScopeType          string     `json:"scopeType"`
	KeuskupanID        *uuid.UUID `json:"keuskupanId,omitempty"`
	KevikepanID        *uuid.UUID `json:"kevikepanId,omitempty"`
	ParokiID           *uuid.UUID `json:"parokiId,omitempty"`
	Jabatan            string     `json:"jabatan"`
	KeteranganJabatan  *string    `json:"keteranganJabatan,omitempty"`
	NomorSK            *string    `json:"nomorSk,omitempty"`
	TanggalMulai       string     `json:"tanggalMulai"`
	TanggalSelesai     *string    `json:"tanggalSelesai,omitempty"`
	Active             bool       `json:"active"`
	Catatan            *string    `json:"catatan,omitempty"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
}

// KlerusResponse is the public API representation of a Klerus profile.
type KlerusResponse struct {
	ID              uuid.UUID                 `json:"id"`
	Kode            string                    `json:"kode"`
	Nama            string                    `json:"nama"`
	NamaTampilan    string                    `json:"namaTampilan"`
	Tahbisan        string                    `json:"tahbisan"`
	Jenis           string                    `json:"jenis"`
	Kongregasi      *string                   `json:"kongregasi,omitempty"`
	KeuskupanID     *uuid.UUID                `json:"keuskupanId,omitempty"`
	UserID          *uuid.UUID                `json:"userId,omitempty"`
	TempatLahir     *string                   `json:"tempatLahir,omitempty"`
	TanggalLahir    *string                   `json:"tanggalLahir,omitempty"`
	TanggalTahbisan *string                   `json:"tanggalTahbisan,omitempty"`
	Telepon         *string                   `json:"telepon,omitempty"`
	Email           *string                   `json:"email,omitempty"`
	FotoURL         *string                   `json:"fotoUrl,omitempty"`
	Status          string                    `json:"status"`
	Catatan         *string                   `json:"catatan,omitempty"`
	Penugasan       []KlerusPenugasanResponse `json:"penugasan,omitempty"`
	CreatedAt       time.Time                 `json:"createdAt"`
	UpdatedAt       time.Time                 `json:"updatedAt"`
}

// KlerusSearchFilter filters klerus searches.
type KlerusSearchFilter struct {
	Kode           string     `json:"kode,omitempty"`
	KeuskupanID    *uuid.UUID `json:"keuskupanId,omitempty"`
	KevikepanID    *uuid.UUID `json:"kevikepanId,omitempty"`
	ParokiID       *uuid.UUID `json:"parokiId,omitempty"`
	Jabatan        string     `json:"jabatan,omitempty" validate:"omitempty,oneof=uskup vikjen sekjen ekonom vikep pastor_kepala pastor_rekan administrator_paroki diakon lainnya"`
	Tahbisan       string     `json:"tahbisan,omitempty" validate:"omitempty,oneof=diakon imam uskup"`
	Jenis          string     `json:"jenis,omitempty" validate:"omitempty,oneof=diosesan religius"`
	Kongregasi     string     `json:"kongregasi,omitempty"`
	Status         string     `json:"status,omitempty" validate:"omitempty,oneof=aktif cuti_studi emeritus wafat nonaktif"`
	PenugasanAktif *bool      `json:"penugasanAktif,omitempty"`
}

// SearchKlerusRequest searches klerus profiles with optional filters and cursor pagination.
type SearchKlerusRequest struct {
	Q      string              `json:"q,omitempty"`
	Filter *KlerusSearchFilter `json:"filter,omitempty"`
	Cursor string              `json:"cursor,omitempty"`
	Limit  int                 `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateKlerusRequest creates a new klerus profile.
type CreateKlerusRequest struct {
	Kode            *string    `json:"kode,omitempty"`
	Nama            string     `json:"nama" validate:"required,max=200"`
	Tahbisan        string     `json:"tahbisan" validate:"required,oneof=diakon imam uskup"`
	Jenis           string     `json:"jenis" validate:"required,oneof=diosesan religius"`
	Kongregasi      *string    `json:"kongregasi,omitempty"`
	KeuskupanID     *uuid.UUID `json:"keuskupanId,omitempty"`
	UserID          *uuid.UUID `json:"userId,omitempty"`
	TempatLahir     *string    `json:"tempatLahir,omitempty"`
	TanggalLahir    *string    `json:"tanggalLahir,omitempty"`
	TanggalTahbisan *string    `json:"tanggalTahbisan,omitempty"`
	Telepon         *string    `json:"telepon,omitempty"`
	Email           *string    `json:"email,omitempty"`
	FotoURL         *string    `json:"fotoUrl,omitempty"`
	Status          *string    `json:"status,omitempty" validate:"omitempty,oneof=aktif cuti_studi emeritus wafat nonaktif"`
	Catatan         *string    `json:"catatan,omitempty"`
}

// UpdateKlerusRequest updates an existing klerus profile.
type UpdateKlerusRequest struct {
	Kode            *string    `json:"kode,omitempty"`
	Nama            *string    `json:"nama,omitempty" validate:"omitempty,max=200"`
	Tahbisan        *string    `json:"tahbisan,omitempty" validate:"omitempty,oneof=diakon imam uskup"`
	Jenis           *string    `json:"jenis,omitempty" validate:"omitempty,oneof=diosesan religius"`
	Kongregasi      *string    `json:"kongregasi,omitempty"`
	KeuskupanID     *uuid.UUID `json:"keuskupanId,omitempty"`
	UserID          *uuid.UUID `json:"userId,omitempty"`
	TempatLahir     *string    `json:"tempatLahir,omitempty"`
	TanggalLahir    *string    `json:"tanggalLahir,omitempty"`
	TanggalTahbisan *string    `json:"tanggalTahbisan,omitempty"`
	Telepon         *string    `json:"telepon,omitempty"`
	Email           *string    `json:"email,omitempty"`
	FotoURL         *string    `json:"fotoUrl,omitempty"`
	Status          *string    `json:"status,omitempty" validate:"omitempty,oneof=aktif cuti_studi emeritus wafat nonaktif"`
	Catatan         *string    `json:"catatan,omitempty"`
}

// KlerusPenugasanSearchFilter filters klerus assignment searches.
type KlerusPenugasanSearchFilter struct {
	KlerusID    *uuid.UUID `json:"klerusId,omitempty"`
	ScopeType   string     `json:"scopeType,omitempty" validate:"omitempty,oneof=keuskupan kevikepan paroki"`
	KeuskupanID *uuid.UUID `json:"keuskupanId,omitempty"`
	KevikepanID *uuid.UUID `json:"kevikepanId,omitempty"`
	ParokiID    *uuid.UUID `json:"parokiId,omitempty"`
	Jabatan     string     `json:"jabatan,omitempty" validate:"omitempty,oneof=uskup vikjen sekjen ekonom vikep pastor_kepala pastor_rekan administrator_paroki diakon lainnya"`
	Active      *bool      `json:"active,omitempty"`
}

// SearchKlerusPenugasanRequest searches klerus assignments with optional filters and cursor pagination.
type SearchKlerusPenugasanRequest struct {
	Q      string                       `json:"q,omitempty"`
	Filter *KlerusPenugasanSearchFilter `json:"filter,omitempty"`
	Cursor string                       `json:"cursor,omitempty"`
	Limit  int                          `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateKlerusPenugasanRequest creates a new assignment for a klerus.
type CreateKlerusPenugasanRequest struct {
	ScopeType         string     `json:"scopeType" validate:"required,oneof=keuskupan kevikepan paroki"`
	KeuskupanID       *uuid.UUID `json:"keuskupanId,omitempty"`
	KevikepanID       *uuid.UUID `json:"kevikepanId,omitempty"`
	ParokiID          *uuid.UUID `json:"parokiId,omitempty"`
	Jabatan           string     `json:"jabatan" validate:"required,oneof=uskup vikjen sekjen ekonom vikep pastor_kepala pastor_rekan administrator_paroki diakon lainnya"`
	KeteranganJabatan *string    `json:"keteranganJabatan,omitempty"`
	NomorSK           *string    `json:"nomorSk,omitempty"`
	TanggalMulai      string     `json:"tanggalMulai" validate:"required"`
	TanggalSelesai    *string    `json:"tanggalSelesai,omitempty"`
	Active            *bool      `json:"active,omitempty"`
	Catatan           *string    `json:"catatan,omitempty"`
}

// UpdateKlerusPenugasanRequest updates an existing assignment.
type UpdateKlerusPenugasanRequest struct {
	ScopeType         *string    `json:"scopeType,omitempty" validate:"omitempty,oneof=keuskupan kevikepan paroki"`
	KeuskupanID       *uuid.UUID `json:"keuskupanId,omitempty"`
	KevikepanID       *uuid.UUID `json:"kevikepanId,omitempty"`
	ParokiID          *uuid.UUID `json:"parokiId,omitempty"`
	Jabatan           *string    `json:"jabatan,omitempty" validate:"omitempty,oneof=uskup vikjen sekjen ekonom vikep pastor_kepala pastor_rekan administrator_paroki diakon lainnya"`
	KeteranganJabatan *string    `json:"keteranganJabatan,omitempty"`
	NomorSK           *string    `json:"nomorSk,omitempty"`
	TanggalMulai      *string    `json:"tanggalMulai,omitempty"`
	TanggalSelesai    *string    `json:"tanggalSelesai,omitempty"`
	Active            *bool      `json:"active,omitempty"`
	Catatan           *string    `json:"catatan,omitempty"`
}
