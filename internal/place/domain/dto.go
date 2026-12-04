package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	// DefaultRadiusMeters is the default geofence radius when omitted on creation.
	DefaultRadiusMeters = 100
	// MinRadiusMeters is the minimum allowed geofence radius.
	MinRadiusMeters = 10
	// MaxRadiusMeters is the maximum allowed geofence radius.
	MaxRadiusMeters = 5000
)

// PlaceResponse is the public API representation of a Place.
type PlaceResponse struct {
	ID           uuid.UUID  `json:"id"`
	ParokiID     uuid.UUID  `json:"parokiId"`
	OrgID        *uuid.UUID `json:"orgId,omitempty"`
	OrgCode      string     `json:"orgCode,omitempty"`
	OrgName      string     `json:"orgName,omitempty"`
	OrgJenis     string     `json:"orgJenis,omitempty"`
	Visibility   string     `json:"visibility"`
	Name         string     `json:"name"`
	Address      *string    `json:"address,omitempty"`
	Latitude     *float64   `json:"latitude,omitempty"`
	Longitude    *float64   `json:"longitude,omitempty"`
	RadiusMeters int        `json:"radiusMeters"`
	MapURL       *string    `json:"mapUrl,omitempty"`
	Notes        *string    `json:"notes,omitempty"`
	CanManage    bool       `json:"canManage"`
	CreatedBy    *uuid.UUID `json:"createdBy,omitempty"`
	UpdatedBy    *uuid.UUID `json:"updatedBy,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	DeletedAt    *time.Time `json:"deletedAt,omitempty"`
}

// PlaceSearchFilter filters place search results.
type PlaceSearchFilter struct {
	OrgID          *uuid.UUID `json:"orgId,omitempty"`
	ParokiWideOnly *bool      `json:"parokiWideOnly,omitempty"`
	Visibility     string     `json:"visibility,omitempty" validate:"omitempty,oneof=public private"`
	MyOrgsOnly     *bool      `json:"myOrgsOnly,omitempty"`
	UserScope      bool       `json:"-"`
}

// SearchPlacesRequest searches visible places within the active paroki.
type SearchPlacesRequest struct {
	Q      string             `json:"q,omitempty"`
	Filter *PlaceSearchFilter `json:"filter,omitempty"`
	Cursor string             `json:"cursor,omitempty"`
	Limit  int                `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreatePlaceRequest creates a new Place owned by an organization or the active paroki.
type CreatePlaceRequest struct {
	OrgID        *uuid.UUID `json:"orgId,omitempty"`
	Visibility   string     `json:"visibility,omitempty" validate:"omitempty,oneof=public private"`
	Name         string     `json:"name" validate:"required,min=1,max=160"`
	Address      *string    `json:"address,omitempty" validate:"omitempty,max=500"`
	Latitude     *float64   `json:"latitude,omitempty" validate:"omitempty,min=-90,max=90"`
	Longitude    *float64   `json:"longitude,omitempty" validate:"omitempty,min=-180,max=180"`
	RadiusMeters *int       `json:"radiusMeters,omitempty" validate:"omitempty,min=10,max=5000"`
	MapURL       *string    `json:"mapUrl,omitempty" validate:"omitempty,max=2048"`
	Notes        *string    `json:"notes,omitempty" validate:"omitempty,max=5000"`
}

// UpdatePlaceRequest updates an existing Place. orgId is immutable after creation.
type UpdatePlaceRequest struct {
	Visibility       *string  `json:"visibility,omitempty" validate:"omitempty,oneof=public private"`
	Name             *string  `json:"name,omitempty" validate:"omitempty,min=1,max=160"`
	Address          *string  `json:"address,omitempty" validate:"omitempty,max=500"`
	ClearAddress     bool     `json:"clearAddress,omitempty"`
	Latitude         *float64 `json:"latitude,omitempty" validate:"omitempty,min=-90,max=90"`
	Longitude        *float64 `json:"longitude,omitempty" validate:"omitempty,min=-180,max=180"`
	ClearCoordinates bool     `json:"clearCoordinates,omitempty"`
	RadiusMeters     *int     `json:"radiusMeters,omitempty" validate:"omitempty,min=10,max=5000"`
	MapURL           *string  `json:"mapUrl,omitempty" validate:"omitempty,max=2048"`
	ClearMapURL      bool     `json:"clearMapUrl,omitempty"`
	Notes            *string  `json:"notes,omitempty" validate:"omitempty,max=5000"`
	ClearNotes       bool     `json:"clearNotes,omitempty"`
}

// ResolveMapURLRequest requests coordinate extraction from a Google Maps URL.
type ResolveMapURLRequest struct {
	URL string `json:"url" validate:"required,min=1,max=2048"`
}

// ResolveMapURLResponse holds the final resolved Google Maps URL and extracted coordinates.
type ResolveMapURLResponse struct {
	ResolvedURL string  `json:"resolvedUrl"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
}
