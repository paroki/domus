package domain

import (
	"time"

	"github.com/google/uuid"
)

// MaxRecurrenceOccurrences caps the maximum number of occurrences in a single create or extend operation.
const MaxRecurrenceOccurrences = 52

// MaxSeriesActiveRows caps the maximum number of future active rows (start_at >= now) in a series.
const MaxSeriesActiveRows = 260

// MaxSeriesTotalRows caps the maximum total number of rows (including past and soft-deleted) in a series.
const MaxSeriesTotalRows = 1000

// MaxEventAttachments caps the maximum number of attachments on an event.
const MaxEventAttachments = 10

// MaxEventMediaBytes caps uploaded event media/attachment size (20 MiB).
const MaxEventMediaBytes = 20 * 1024 * 1024

// Event attachment type constants.
const (
	AttachmentTypeImage    = "image"
	AttachmentTypePDF      = "pdf"
	AttachmentTypeDocument = "document"
)

// EventAttachment represents a single file or media attachment on an Event.
type EventAttachment struct {
	Type        string `json:"type"`
	Title       string `json:"title"`
	S3Key       string `json:"s3Key,omitempty"`
	ViewURL     string `json:"viewUrl"`
	DownloadURL string `json:"downloadUrl,omitempty"`
	MimeType    string `json:"mimeType,omitempty"`
	SizeBytes   int64  `json:"sizeBytes,omitempty"`
}

// UploadEventMediaResponse represents the result of uploading an event cover or attachment to S3.
type UploadEventMediaResponse struct {
	Type        string `json:"type"`
	Title       string `json:"title,omitempty"`
	S3Key       string `json:"s3Key"`
	ViewURL     string `json:"viewUrl"`
	DownloadURL string `json:"downloadUrl"`
	MimeType    string `json:"mimeType"`
	SizeBytes   int64  `json:"sizeBytes"`
}

// EventRecurrenceInput defines recurrence rules for creating a recurring event series.
type EventRecurrenceInput struct {
	Freq        string     `json:"freq"`
	Interval    int        `json:"interval,omitempty"`
	ByWeekday   []string   `json:"byWeekday,omitempty"`
	WeekOfMonth *int       `json:"weekOfMonth,omitempty"`
	Count       *int       `json:"count,omitempty"`
	Until       *time.Time `json:"until,omitempty"`
}

// ExtendEventSeriesRequest extends an existing recurring event series.
type ExtendEventSeriesRequest struct {
	Count               *int       `json:"count,omitempty"`
	Until               *time.Time `json:"until,omitempty"`
	ExpectedSeriesCount *int       `json:"expectedSeriesCount,omitempty"`
}

// ExtendEventSeriesResponse returns the newly appended occurrences of a recurring event series.
type ExtendEventSeriesResponse struct {
	SeriesID    uuid.UUID       `json:"seriesId"`
	AddedCount  int             `json:"addedCount"`
	SeriesCount int             `json:"seriesCount"`
	Events      []EventResponse `json:"events"`
}

// EventPlaceSummary is a compact read-only summary of a linked Place on EventResponse.
type EventPlaceSummary struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Address      *string   `json:"address,omitempty"`
	Latitude     *float64  `json:"latitude,omitempty"`
	Longitude    *float64  `json:"longitude,omitempty"`
	RadiusMeters int       `json:"radiusMeters"`
	MapURL       *string   `json:"mapUrl,omitempty"`
	Deleted      bool      `json:"deleted"`
}

// EventResponse is the public API representation of an Event.
type EventResponse struct {
	ID                    uuid.UUID                 `json:"id"`
	ParokiID              uuid.UUID                 `json:"parokiId"`
	OrgID                 *uuid.UUID                `json:"orgId,omitempty"`
	OrgCode               string                    `json:"orgCode,omitempty"`
	OrgName               string                    `json:"orgName,omitempty"`
	OrgJenis              string                    `json:"orgJenis,omitempty"`
	CreatedBy             uuid.UUID                 `json:"createdBy"`
	Title                 string                    `json:"title"`
	Jenis                 *string                   `json:"jenis,omitempty"`
	Description           *string                   `json:"description,omitempty"`
	Note                  *string                   `json:"note,omitempty"`
	Location              *string                   `json:"location,omitempty"`
	LocationURL           *string                   `json:"locationUrl,omitempty"`
	PlaceID               *uuid.UUID                `json:"placeId,omitempty"`
	Place                 *EventPlaceSummary        `json:"place,omitempty"`
	CoverURL              *string                   `json:"coverUrl,omitempty"`
	CoverS3Key            *string                   `json:"coverS3Key,omitempty"`
	Attachments           []EventAttachment         `json:"attachments,omitempty"`
	StartAt               time.Time                 `json:"startAt"`
	EndAt                 time.Time                 `json:"endAt"`
	Visibility            string                    `json:"visibility"`
	RsvpEnabled           bool                      `json:"rsvpEnabled"`
	RsvpDeadline          *time.Time                `json:"rsvpDeadline,omitempty"`
	Status                string                    `json:"status"`
	SeriesID              *uuid.UUID                `json:"seriesId,omitempty"`
	RecurrenceFreq        *string                   `json:"recurrenceFreq,omitempty"`
	RecurrenceInterval    *int                      `json:"recurrenceInterval,omitempty"`
	RecurrenceByWeekday   []string                  `json:"recurrenceByWeekday,omitempty"`
	RecurrenceWeekOfMonth *int                      `json:"recurrenceWeekOfMonth,omitempty"`
	RecurrenceUntil       *time.Time                `json:"recurrenceUntil,omitempty"`
	SeriesIndex           *int                      `json:"seriesIndex,omitempty"`
	SeriesCount           *int                      `json:"seriesCount,omitempty"`
	SetlistID             *uuid.UUID                `json:"setlistId,omitempty"`
	SetlistTitle          *string                   `json:"setlistTitle,omitempty"`
	RsvpOpen              bool                      `json:"rsvpOpen"`
	CanManage             bool                      `json:"canManage"`
	CanRsvp               bool                      `json:"canRsvp"`
	MyOrgRole             *string                   `json:"myOrgRole,omitempty"`
	MyRsvp                *EventRSVPResponse        `json:"myRsvp,omitempty"`
	RsvpSummary           *EventRSVPSummaryResponse `json:"rsvpSummary,omitempty"`
	CreatedAt             time.Time                 `json:"createdAt"`
	UpdatedAt             time.Time                 `json:"updatedAt"`
}

// EventSearchFilter filters event search results.
type EventSearchFilter struct {
	OrgID          *uuid.UUID  `json:"orgId,omitempty"`
	ParokiWideOnly *bool       `json:"parokiWideOnly,omitempty"`
	Jenis          string      `json:"jenis,omitempty"`
	Visibility     string      `json:"visibility,omitempty" validate:"omitempty,oneof=public private"`
	Status         string      `json:"status,omitempty" validate:"omitempty,oneof=scheduled cancelled"`
	MyOrgsOnly     *bool       `json:"myOrgsOnly,omitempty"`
	From           *time.Time  `json:"from,omitempty"`
	To             *time.Time  `json:"to,omitempty"`
	EndFrom        *time.Time  `json:"endFrom,omitempty"`
	SeriesID       *uuid.UUID  `json:"seriesId,omitempty"`
	EventIDs       []uuid.UUID `json:"-"`
	UserScope      bool        `json:"-"`
}

// SearchEventsRequest searches visible events within the active paroki.
type SearchEventsRequest struct {
	Q      string             `json:"q,omitempty"`
	Filter *EventSearchFilter `json:"filter,omitempty"`
	Cursor string             `json:"cursor,omitempty"`
	Limit  int                `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateEventRequest creates a new Event owned by an organization or the active paroki.
type CreateEventRequest struct {
	OrgID        *uuid.UUID            `json:"orgId,omitempty"`
	Title        string                `json:"title" validate:"required,min=1"`
	Jenis        *string               `json:"jenis,omitempty"`
	Description  *string               `json:"description,omitempty"`
	Note         *string               `json:"note,omitempty"`
	Location     *string               `json:"location,omitempty"`
	LocationURL  *string               `json:"locationUrl,omitempty"`
	PlaceID      *uuid.UUID            `json:"placeId,omitempty"`
	CoverURL     *string               `json:"coverUrl,omitempty"`
	CoverS3Key   *string               `json:"coverS3Key,omitempty"`
	Attachments  []EventAttachment     `json:"attachments,omitempty"`
	StartAt      time.Time             `json:"startAt" validate:"required"`
	EndAt        time.Time             `json:"endAt" validate:"required"`
	Visibility   string                `json:"visibility,omitempty" validate:"omitempty,oneof=public private"`
	RsvpEnabled  *bool                 `json:"rsvpEnabled,omitempty"`
	RsvpDeadline *time.Time            `json:"rsvpDeadline,omitempty"`
	Recurrence   *EventRecurrenceInput `json:"recurrence,omitempty"`
	SetlistID    *uuid.UUID            `json:"setlistId,omitempty"`
}

// UpdateEventRequest updates an existing Event.
type UpdateEventRequest struct {
	Title             *string            `json:"title,omitempty" validate:"omitempty,min=1"`
	Jenis             *string            `json:"jenis,omitempty"`
	Description       *string            `json:"description,omitempty"`
	Note              *string            `json:"note,omitempty"`
	ClearNote         *bool              `json:"clearNote,omitempty"`
	Location          *string            `json:"location,omitempty"`
	LocationURL       *string            `json:"locationUrl,omitempty"`
	ClearLocationUrl  *bool              `json:"clearLocationUrl,omitempty"`
	PlaceID           *uuid.UUID         `json:"placeId,omitempty"`
	ClearPlaceID      *bool              `json:"clearPlaceId,omitempty"`
	CoverURL          *string            `json:"coverUrl,omitempty"`
	CoverS3Key        *string            `json:"coverS3Key,omitempty"`
	ClearCover        *bool              `json:"clearCover,omitempty"`
	Attachments       *[]EventAttachment `json:"attachments,omitempty"`
	StartAt           *time.Time         `json:"startAt,omitempty"`
	EndAt             *time.Time         `json:"endAt,omitempty"`
	Visibility        *string            `json:"visibility,omitempty" validate:"omitempty,oneof=public private"`
	RsvpEnabled       *bool              `json:"rsvpEnabled,omitempty"`
	RsvpDeadline      *time.Time         `json:"rsvpDeadline,omitempty"`
	ClearRsvpDeadline *bool              `json:"clearRsvpDeadline,omitempty"`
	Status            *string            `json:"status,omitempty" validate:"omitempty,oneof=scheduled cancelled"`
	SetlistID         *uuid.UUID         `json:"setlistId,omitempty"`
	ClearSetlistID    *bool              `json:"clearSetlistId,omitempty"`
	ApplyTo           string             `json:"applyTo,omitempty" validate:"omitempty,oneof=single future"`
}

// EventRSVPResponse is the public API representation of an EventRSVP.
type EventRSVPResponse struct {
	ID        uuid.UUID `json:"id"`
	ParokiID  uuid.UUID `json:"parokiId"`
	EventID   uuid.UUID `json:"eventId"`
	UserID    uuid.UUID `json:"userId"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     *string   `json:"phone,omitempty"`
	OrgRole   string    `json:"orgRole,omitempty"`
	Status    string    `json:"status"`
	Note      *string   `json:"note,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// UpsertEventRSVPRequest creates or updates the caller's RSVP for an Event.
type UpsertEventRSVPRequest struct {
	Status string  `json:"status" validate:"required,oneof=going maybe not_going"`
	Note   *string `json:"note,omitempty"`
}

// EventRSVPSummaryResponse summarizes RSVP counts for an Event.
type EventRSVPSummaryResponse struct {
	EventID            uuid.UUID `json:"eventId"`
	Going              int       `json:"going"`
	Maybe              int       `json:"maybe"`
	NotGoing           int       `json:"notGoing"`
	TotalResponded     int       `json:"totalResponded"`
	TotalActiveMembers int       `json:"totalActiveMembers"`
	Unresponded        int       `json:"unresponded"`
}

// EventRSVPSearchFilter filters event RSVP roster search results.
type EventRSVPSearchFilter struct {
	Status string `json:"status,omitempty" validate:"omitempty,oneof=going maybe not_going"`
}

// SearchEventRSVPsRequest searches RSVPs for an Event.
type SearchEventRSVPsRequest struct {
	Q      string                 `json:"q,omitempty"`
	Filter *EventRSVPSearchFilter `json:"filter,omitempty"`
	Cursor string                 `json:"cursor,omitempty"`
	Limit  int                    `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}
