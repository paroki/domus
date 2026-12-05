package event

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paroki/domus/internal/event/domain"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/user"
)

// MCPEventRSVP is the MCP-safe representation of an EventRSVP (UUIDs and timestamps as strings).
type MCPEventRSVP struct {
	ID        string  `json:"id"`
	ParokiID  string  `json:"parokiId"`
	EventID   string  `json:"eventId"`
	UserID    string  `json:"userId"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	Phone     *string `json:"phone,omitempty"`
	OrgRole   string  `json:"orgRole,omitempty"`
	Status    string  `json:"status"`
	Note      *string `json:"note,omitempty"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}

// MCPEventRSVPSummary is the MCP-safe representation of EventRSVPSummaryResponse (UUIDs as strings).
type MCPEventRSVPSummary struct {
	EventID            string `json:"eventId"`
	Going              int    `json:"going"`
	Maybe              int    `json:"maybe"`
	NotGoing           int    `json:"notGoing"`
	TotalResponded     int    `json:"totalResponded"`
	TotalActiveMembers int    `json:"totalActiveMembers"`
	Unresponded        int    `json:"unresponded"`
}

// MCPEventPlaceSummary is the MCP-safe summary of a linked Place on MCPEvent.
type MCPEventPlaceSummary struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Address      *string  `json:"address,omitempty"`
	Latitude     *float64 `json:"latitude,omitempty"`
	Longitude    *float64 `json:"longitude,omitempty"`
	RadiusMeters int      `json:"radiusMeters"`
	MapURL       *string  `json:"mapUrl,omitempty"`
	Deleted      bool     `json:"deleted"`
}

// MCPEvent is the MCP-safe representation of an Event (UUIDs and timestamps as strings).
type MCPEvent struct {
	ID                    string                   `json:"id"`
	ParokiID              string                   `json:"parokiId"`
	OrgID                 *string                  `json:"orgId,omitempty"`
	OrgCode               string                   `json:"orgCode,omitempty"`
	OrgName               string                   `json:"orgName,omitempty"`
	OrgJenis              string                   `json:"orgJenis,omitempty"`
	CreatedBy             string                   `json:"createdBy"`
	Title                 string                   `json:"title"`
	Jenis                 *string                  `json:"jenis,omitempty"`
	Description           *string                  `json:"description,omitempty"`
	Note                  *string                  `json:"note,omitempty"`
	Location              *string                  `json:"location,omitempty"`
	LocationURL           *string                  `json:"locationUrl,omitempty"`
	PlaceID               *string                  `json:"placeId,omitempty"`
	Place                 *MCPEventPlaceSummary    `json:"place,omitempty"`
	CoverURL              *string                  `json:"coverUrl,omitempty"`
	CoverS3Key            *string                  `json:"coverS3Key,omitempty"`
	Attachments           []domain.EventAttachment `json:"attachments,omitempty"`
	StartAt               string                   `json:"startAt"`
	EndAt                 string                   `json:"endAt"`
	Timezone              string                   `json:"timezone"`
	Visibility            string                   `json:"visibility"`
	RsvpEnabled           bool                     `json:"rsvpEnabled"`
	RsvpDeadline          *string                  `json:"rsvpDeadline,omitempty"`
	Status                string                   `json:"status"`
	SeriesID              *string                  `json:"seriesId,omitempty"`
	RecurrenceFreq        *string                  `json:"recurrenceFreq,omitempty"`
	RecurrenceInterval    *int                     `json:"recurrenceInterval,omitempty"`
	RecurrenceByWeekday   []string                 `json:"recurrenceByWeekday,omitempty"`
	RecurrenceWeekOfMonth *int                     `json:"recurrenceWeekOfMonth,omitempty"`
	RecurrenceUntil       *string                  `json:"recurrenceUntil,omitempty"`
	SeriesIndex           *int                     `json:"seriesIndex,omitempty"`
	SeriesCount           *int                     `json:"seriesCount,omitempty"`
	SetlistID             *string                  `json:"setlistId,omitempty"`
	SetlistTitle          *string                  `json:"setlistTitle,omitempty"`
	RsvpOpen              bool                     `json:"rsvpOpen"`
	CanManage             bool                     `json:"canManage"`
	CanRsvp               bool                     `json:"canRsvp"`
	MyOrgRole             *string                  `json:"myOrgRole,omitempty"`
	MyRsvp                *MCPEventRSVP            `json:"myRsvp,omitempty"`
	RsvpSummary           *MCPEventRSVPSummary     `json:"rsvpSummary,omitempty"`
	CreatedAt             string                   `json:"createdAt"`
	UpdatedAt             string                   `json:"updatedAt"`
}

// EventListInput is the input schema for event_list.
type EventListInput struct {
	Query          string `json:"query,omitempty" jsonschema:"Optional text search query matching event title, description, note, or location"`
	OrgID          string `json:"orgId,omitempty" jsonschema:"Optional organization UUID filter"`
	ParokiWideOnly bool   `json:"parokiWideOnly,omitempty" jsonschema:"If true, restrict results to parish-level events (not owned by an organization)"`
	Jenis          string `json:"jenis,omitempty" jsonschema:"Optional event type code filter (e.g. misa, ibadat, rapat, latihan, rekoleksi, katekese, bakti-sosial, lainnya, or active event_type lookup code)"`
	From           string `json:"from,omitempty" jsonschema:"Optional inclusive start timestamp in local wall-clock YYYY-MM-DDTHH:MM:SS, YYYY-MM-DD, or RFC3339 with explicit offset (never append Z to a local wall-clock time)"`
	To             string `json:"to,omitempty" jsonschema:"Optional inclusive end timestamp in local wall-clock YYYY-MM-DDTHH:MM:SS, YYYY-MM-DD, or RFC3339 with explicit offset (never append Z to a local wall-clock time)"`
	Visibility     string `json:"visibility,omitempty" jsonschema:"Optional visibility filter: public or private"`
	Status         string `json:"status,omitempty" jsonschema:"Optional status filter: scheduled or cancelled"`
	SeriesID       string `json:"seriesId,omitempty" jsonschema:"Optional recurring series UUID filter"`
	MyOrgsOnly     bool   `json:"myOrgsOnly,omitempty" jsonschema:"If true, restrict results to events owned by caller's organizations"`
	Limit          int    `json:"limit,omitempty" jsonschema:"Maximum number of events to return (default 20, max 100)"`
}

// EventListOutput is the output schema for event_list.
type EventListOutput struct {
	Events []MCPEvent `json:"events"`
}

// EventGetInput is the input schema for event_get.
type EventGetInput struct {
	EventID string `json:"eventId"`
}

// MCPEventRecurrenceInput defines recurrence rules for event_create.
type MCPEventRecurrenceInput struct {
	Freq        string   `json:"freq" jsonschema:"Recurrence frequency: daily, weekly, or monthly"`
	Interval    int      `json:"interval,omitempty" jsonschema:"Recurrence interval (1..12, default 1)"`
	ByWeekday   []string `json:"byWeekday,omitempty" jsonschema:"Optional weekday codes (MO, TU, WE, TH, FR, SA, SU) for weekly or monthly nth-weekday recurrence"`
	WeekOfMonth *int     `json:"weekOfMonth,omitempty" jsonschema:"Optional ordinal weekday position in month (1..4 or -1 for last) for monthly nth-weekday recurrence"`
	Count       *int     `json:"count,omitempty" jsonschema:"Total occurrences (2..52); mutually exclusive with until"`
	Until       *string  `json:"until,omitempty" jsonschema:"Inclusive end timestamp in parish local wall-clock YYYY-MM-DDTHH:MM:SS, YYYY-MM-DD, or RFC3339; mutually exclusive with count"`
}

// EventExtendInput is the input schema for event_extend.
type EventExtendInput struct {
	EventID             string  `json:"eventId" jsonschema:"UUID of any event in the recurring series to extend"`
	Count               *int    `json:"count,omitempty" jsonschema:"Number of new occurrences to append (1..52); mutually exclusive with until"`
	Until               *string `json:"until,omitempty" jsonschema:"Inclusive end timestamp in parish local wall-clock YYYY-MM-DDTHH:MM:SS, YYYY-MM-DD, or RFC3339; mutually exclusive with count"`
	ExpectedSeriesCount *int    `json:"expectedSeriesCount,omitempty" jsonschema:"Optional current active seriesCount precondition; returns 409 SERIES_CHANGED on mismatch"`
}

// EventExtendOutput is the output schema for event_extend.
type EventExtendOutput struct {
	SeriesID    string     `json:"seriesId"`
	AddedCount  int        `json:"addedCount"`
	SeriesCount int        `json:"seriesCount"`
	Events      []MCPEvent `json:"events"`
}

// EventCreateInput is the input schema for event_create.
type EventCreateInput struct {
	OrgID        string                   `json:"orgId,omitempty" jsonschema:"Optional organization UUID; omit to create a parish-level event (requires tenant:paroki-admin)"`
	Title        string                   `json:"title"`
	Jenis        *string                  `json:"jenis,omitempty" jsonschema:"Optional event type code (e.g. misa, ibadat, rapat, latihan, rekoleksi, katekese, bakti-sosial, lainnya, or active event_type lookup code)"`
	Description  *string                  `json:"description,omitempty"`
	Note         *string                  `json:"note,omitempty" jsonschema:"Optional event notes or meeting minutes"`
	Location     *string                  `json:"location,omitempty"`
	LocationURL  *string                  `json:"locationUrl,omitempty" jsonschema:"Optional http/https URL for event location or online meeting"`
	PlaceID      *string                  `json:"placeId,omitempty" jsonschema:"Optional Place UUID to link to this event"`
	CoverURL     *string                  `json:"coverUrl,omitempty" jsonschema:"Optional http/https cover image URL"`
	CoverS3Key   *string                  `json:"coverS3Key,omitempty"`
	Attachments  []domain.EventAttachment `json:"attachments,omitempty" jsonschema:"Optional list of up to 10 file/media attachments"`
	StartAt      string                   `json:"startAt" jsonschema:"Start timestamp in parish local wall-clock YYYY-MM-DDTHH:MM:SS or RFC3339 with explicit offset (never append Z to a local wall-clock time)"`
	EndAt        string                   `json:"endAt" jsonschema:"End timestamp in parish local wall-clock YYYY-MM-DDTHH:MM:SS or RFC3339 with explicit offset (never append Z to a local wall-clock time)"`
	Visibility   string                   `json:"visibility,omitempty"`
	RsvpEnabled  *bool                    `json:"rsvpEnabled,omitempty"`
	RsvpDeadline *string                  `json:"rsvpDeadline,omitempty" jsonschema:"Optional RSVP deadline in parish local wall-clock YYYY-MM-DDTHH:MM:SS or RFC3339 with explicit offset (never append Z to a local wall-clock time)"`
	SetlistID    *string                  `json:"setlistId,omitempty" jsonschema:"Optional Cantus setlist UUID to attach"`
	Recurrence   *MCPEventRecurrenceInput `json:"recurrence,omitempty" jsonschema:"Optional recurrence rules to create a recurring series (max 52 occurrences)"`
}

// EventUpdateInput is the input schema for event_update.
type EventUpdateInput struct {
	EventID           string                    `json:"eventId"`
	Title             *string                   `json:"title,omitempty"`
	Jenis             *string                   `json:"jenis,omitempty" jsonschema:"Optional event type code; pass empty string to clear"`
	Description       *string                   `json:"description,omitempty"`
	Note              *string                   `json:"note,omitempty" jsonschema:"Optional event notes or meeting minutes"`
	ClearNote         *bool                     `json:"clearNote,omitempty"`
	Location          *string                   `json:"location,omitempty"`
	LocationURL       *string                   `json:"locationUrl,omitempty"`
	ClearLocationUrl  *bool                     `json:"clearLocationUrl,omitempty"`
	PlaceID           *string                   `json:"placeId,omitempty" jsonschema:"Optional Place UUID to link to this event"`
	ClearPlaceID      *bool                     `json:"clearPlaceId,omitempty" jsonschema:"If true, unlink any attached Place"`
	CoverURL          *string                   `json:"coverUrl,omitempty"`
	CoverS3Key        *string                   `json:"coverS3Key,omitempty"`
	ClearCover        *bool                     `json:"clearCover,omitempty"`
	Attachments       *[]domain.EventAttachment `json:"attachments,omitempty"`
	StartAt           *string                   `json:"startAt,omitempty" jsonschema:"Start timestamp in parish local wall-clock YYYY-MM-DDTHH:MM:SS or RFC3339 with explicit offset (never append Z to a local wall-clock time)"`
	EndAt             *string                   `json:"endAt,omitempty" jsonschema:"End timestamp in parish local wall-clock YYYY-MM-DDTHH:MM:SS or RFC3339 with explicit offset (never append Z to a local wall-clock time)"`
	Visibility        *string                   `json:"visibility,omitempty"`
	RsvpEnabled       *bool                     `json:"rsvpEnabled,omitempty"`
	RsvpDeadline      *string                   `json:"rsvpDeadline,omitempty" jsonschema:"RSVP deadline in parish local wall-clock YYYY-MM-DDTHH:MM:SS or RFC3339 with explicit offset (never append Z to a local wall-clock time)"`
	ClearRsvpDeadline *bool                     `json:"clearRsvpDeadline,omitempty"`
	SetlistID         *string                   `json:"setlistId,omitempty" jsonschema:"Optional Cantus setlist UUID to attach"`
	ClearSetlistID    *bool                     `json:"clearSetlistId,omitempty" jsonschema:"If true, unlink any attached Cantus setlist"`
	Status            *string                   `json:"status,omitempty"`
	ApplyTo           string                    `json:"applyTo,omitempty" jsonschema:"Apply update to recurring events: single (default) or future"`
}

// EventRSVPInput is the input schema for event_rsvp.
type EventRSVPInput struct {
	EventID string  `json:"eventId"`
	Status  string  `json:"status"`
	Note    *string `json:"note,omitempty"`
}

// EventListRSVPsInput is the input schema for event_list_rsvps.
type EventListRSVPsInput struct {
	EventID string `json:"eventId"`
	Query   string `json:"query,omitempty"`
	Status  string `json:"status,omitempty"`
	Limit   int    `json:"limit,omitempty"`
}

// EventListRSVPsOutput is the output schema for event_list_rsvps.
type EventListRSVPsOutput struct {
	Summary MCPEventRSVPSummary `json:"summary"`
	RSVPs   []MCPEventRSVP      `json:"rsvps"`
}

// RegisterMCP registers all event_* tools on the MCP server.
func (f *Feature) RegisterMCP(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "event_list",
		Description: "List events for the caller in their active paroki (parish-wide events and events of organizations the caller belongs to).",
	}, f.mcpEventList)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "event_get",
		Description: "Get details of a single event in the caller's active paroki, including RSVP summary and caller's RSVP if an org member.",
	}, f.mcpEventGet)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "event_create",
		Description: "Create a new organization-owned event (requires org:admin) or parish-level event (omit orgId, requires tenant:paroki-admin) in the caller's active paroki.",
	}, f.mcpEventCreate)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "event_update",
		Description: "Update or cancel an existing event (requires org:admin for org events or tenant:paroki-admin for parish-level events).",
	}, f.mcpEventUpdate)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "event_extend",
		Description: "Extend an existing recurring event series by appending new occurrences (count 1..52 or until date/timestamp).",
	}, f.mcpEventExtend)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "event_rsvp",
		Description: "Submit or update the caller's RSVP for an organization or parish-level event.",
	}, f.mcpEventRSVP)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "event_list_rsvps",
		Description: "Get RSVP attendance summary and attendee roster for an event.",
	}, f.mcpEventListRSVPs)
}

func (f *Feature) mcpEventList(ctx context.Context, _ *mcp.CallToolRequest, in EventListInput) (*mcp.CallToolResult, EventListOutput, error) {
	p, err := requireMCPTenant(ctx)
	if err != nil {
		return nil, EventListOutput{}, err
	}
	loc := f.service.ResolveParokiLocation(ctx, p.ParokiID)

	filter := &domain.EventSearchFilter{
		UserScope:  true,
		Jenis:      in.Jenis,
		Visibility: in.Visibility,
		Status:     in.Status,
	}
	if in.SeriesID != "" {
		parsed, err := uuid.Parse(in.SeriesID)
		if err != nil {
			return nil, EventListOutput{}, httpx.BadRequest("Invalid series ID.")
		}
		filter.SeriesID = &parsed
	}
	if in.OrgID != "" {
		parsed, err := uuid.Parse(in.OrgID)
		if err != nil {
			return nil, EventListOutput{}, httpx.BadRequest("Invalid organization ID.")
		}
		filter.OrgID = &parsed
	}
	if in.ParokiWideOnly {
		t := true
		filter.ParokiWideOnly = &t
	}
	if in.From != "" {
		t, err := parseMCPTimestampInLocation(in.From, loc, false)
		if err != nil {
			return nil, EventListOutput{}, httpx.BadRequest("Invalid 'from' timestamp; expected RFC3339, YYYY-MM-DDTHH:MM:SS, or YYYY-MM-DD.")
		}
		filter.From = &t
	}
	if in.To != "" {
		t, err := parseMCPTimestampInLocation(in.To, loc, true)
		if err != nil {
			return nil, EventListOutput{}, httpx.BadRequest("Invalid 'to' timestamp; expected RFC3339, YYYY-MM-DDTHH:MM:SS, or YYYY-MM-DD.")
		}
		filter.To = &t
	}
	if in.MyOrgsOnly {
		t := true
		filter.MyOrgsOnly = &t
	}

	items, _, err := f.service.SearchEvents(
		ctx,
		p,
		domain.SearchEventsRequest{Q: in.Query, Filter: filter},
		nil,
		nil,
		clampMCPLimit(in.Limit),
	)
	if err != nil {
		return nil, EventListOutput{}, err
	}
	out := make([]MCPEvent, 0, len(items))
	for _, item := range items {
		out = append(out, toMCPEvent(item, loc))
	}
	return nil, EventListOutput{Events: out}, nil
}

func (f *Feature) mcpEventGet(ctx context.Context, _ *mcp.CallToolRequest, in EventGetInput) (*mcp.CallToolResult, MCPEvent, error) {
	p, err := requireMCPTenant(ctx)
	if err != nil {
		return nil, MCPEvent{}, err
	}
	loc := f.service.ResolveParokiLocation(ctx, p.ParokiID)
	eventID, err := uuid.Parse(in.EventID)
	if err != nil {
		return nil, MCPEvent{}, httpx.BadRequest("Invalid event ID.")
	}
	res, err := f.service.GetEvent(ctx, p, eventID)
	if err != nil {
		return nil, MCPEvent{}, err
	}
	return nil, toMCPEvent(res, loc), nil
}

func (f *Feature) mcpEventCreate(ctx context.Context, _ *mcp.CallToolRequest, in EventCreateInput) (*mcp.CallToolResult, MCPEvent, error) {
	p, err := requireMCPTenant(ctx)
	if err != nil {
		return nil, MCPEvent{}, err
	}
	loc := f.service.ResolveParokiLocation(ctx, p.ParokiID)

	var orgID *uuid.UUID
	if in.OrgID != "" {
		parsed, err := uuid.Parse(in.OrgID)
		if err != nil {
			return nil, MCPEvent{}, httpx.BadRequest("Invalid organization ID.")
		}
		orgID = &parsed
	}
	startAt, err := parseMCPTimestampInLocation(in.StartAt, loc, false)
	if err != nil {
		return nil, MCPEvent{}, httpx.BadRequest("Invalid 'startAt' timestamp; expected RFC3339 or YYYY-MM-DDTHH:MM:SS.")
	}
	endAt, err := parseMCPTimestampInLocation(in.EndAt, loc, false)
	if err != nil {
		return nil, MCPEvent{}, httpx.BadRequest("Invalid 'endAt' timestamp; expected RFC3339 or YYYY-MM-DDTHH:MM:SS.")
	}
	var rsvpDeadline *time.Time
	if in.RsvpDeadline != nil && *in.RsvpDeadline != "" {
		t, err := parseMCPTimestampInLocation(*in.RsvpDeadline, loc, false)
		if err != nil {
			return nil, MCPEvent{}, httpx.BadRequest("Invalid 'rsvpDeadline' timestamp; expected RFC3339 or YYYY-MM-DDTHH:MM:SS.")
		}
		rsvpDeadline = &t
	}

	var recurrence *domain.EventRecurrenceInput
	if in.Recurrence != nil {
		recurrence = &domain.EventRecurrenceInput{
			Freq:        in.Recurrence.Freq,
			Interval:    in.Recurrence.Interval,
			ByWeekday:   in.Recurrence.ByWeekday,
			WeekOfMonth: in.Recurrence.WeekOfMonth,
			Count:       in.Recurrence.Count,
		}
		if in.Recurrence.Until != nil && *in.Recurrence.Until != "" {
			t, err := parseMCPTimestampInLocation(*in.Recurrence.Until, loc, true)
			if err != nil {
				return nil, MCPEvent{}, httpx.BadRequest("Invalid 'recurrence.until' timestamp; expected RFC3339, YYYY-MM-DDTHH:MM:SS, or YYYY-MM-DD.")
			}
			recurrence.Until = &t
		}
	}

	var placeID *uuid.UUID
	if in.PlaceID != nil && strings.TrimSpace(*in.PlaceID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(*in.PlaceID))
		if err != nil {
			return nil, MCPEvent{}, httpx.BadRequest("Invalid place ID.")
		}
		placeID = &parsed
	}

	var setlistID *uuid.UUID
	if in.SetlistID != nil && strings.TrimSpace(*in.SetlistID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(*in.SetlistID))
		if err != nil {
			return nil, MCPEvent{}, httpx.BadRequest("Invalid setlist ID.")
		}
		setlistID = &parsed
	}

	res, err := f.service.CreateEvent(ctx, p, domain.CreateEventRequest{
		OrgID:        orgID,
		Title:        in.Title,
		Jenis:        in.Jenis,
		Description:  in.Description,
		Note:         in.Note,
		Location:     in.Location,
		LocationURL:  in.LocationURL,
		PlaceID:      placeID,
		CoverURL:     in.CoverURL,
		CoverS3Key:   in.CoverS3Key,
		Attachments:  in.Attachments,
		StartAt:      startAt,
		EndAt:        endAt,
		Visibility:   in.Visibility,
		RsvpEnabled:  in.RsvpEnabled,
		RsvpDeadline: rsvpDeadline,
		SetlistID:    setlistID,
		Recurrence:   recurrence,
	})
	if err != nil {
		return nil, MCPEvent{}, err
	}
	return nil, toMCPEvent(res, loc), nil
}

func (f *Feature) mcpEventUpdate(ctx context.Context, _ *mcp.CallToolRequest, in EventUpdateInput) (*mcp.CallToolResult, MCPEvent, error) {
	p, err := requireMCPTenant(ctx)
	if err != nil {
		return nil, MCPEvent{}, err
	}
	loc := f.service.ResolveParokiLocation(ctx, p.ParokiID)
	eventID, err := uuid.Parse(in.EventID)
	if err != nil {
		return nil, MCPEvent{}, httpx.BadRequest("Invalid event ID.")
	}

	req := domain.UpdateEventRequest{
		Title:             in.Title,
		Jenis:             in.Jenis,
		Description:       in.Description,
		Note:              in.Note,
		ClearNote:         in.ClearNote,
		Location:          in.Location,
		LocationURL:       in.LocationURL,
		ClearLocationUrl:  in.ClearLocationUrl,
		ClearPlaceID:      in.ClearPlaceID,
		CoverURL:          in.CoverURL,
		CoverS3Key:        in.CoverS3Key,
		ClearCover:        in.ClearCover,
		Attachments:       in.Attachments,
		Visibility:        in.Visibility,
		RsvpEnabled:       in.RsvpEnabled,
		ClearRsvpDeadline: in.ClearRsvpDeadline,
		ClearSetlistID:    in.ClearSetlistID,
		Status:            in.Status,
		ApplyTo:           in.ApplyTo,
	}
	if in.SetlistID != nil && strings.TrimSpace(*in.SetlistID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(*in.SetlistID))
		if err != nil {
			return nil, MCPEvent{}, httpx.BadRequest("Invalid setlist ID.")
		}
		req.SetlistID = &parsed
	}
	if in.PlaceID != nil && strings.TrimSpace(*in.PlaceID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(*in.PlaceID))
		if err != nil {
			return nil, MCPEvent{}, httpx.BadRequest("Invalid place ID.")
		}
		req.PlaceID = &parsed
	}
	if in.StartAt != nil {
		t, err := parseMCPTimestampInLocation(*in.StartAt, loc, false)
		if err != nil {
			return nil, MCPEvent{}, httpx.BadRequest("Invalid 'startAt' timestamp; expected RFC3339 or YYYY-MM-DDTHH:MM:SS.")
		}
		req.StartAt = &t
	}
	if in.EndAt != nil {
		t, err := parseMCPTimestampInLocation(*in.EndAt, loc, false)
		if err != nil {
			return nil, MCPEvent{}, httpx.BadRequest("Invalid 'endAt' timestamp; expected RFC3339 or YYYY-MM-DDTHH:MM:SS.")
		}
		req.EndAt = &t
	}
	if in.RsvpDeadline != nil && *in.RsvpDeadline != "" {
		t, err := parseMCPTimestampInLocation(*in.RsvpDeadline, loc, false)
		if err != nil {
			return nil, MCPEvent{}, httpx.BadRequest("Invalid 'rsvpDeadline' timestamp; expected RFC3339 or YYYY-MM-DDTHH:MM:SS.")
		}
		req.RsvpDeadline = &t
	}

	res, err := f.service.UpdateEvent(ctx, p, eventID, req)
	if err != nil {
		return nil, MCPEvent{}, err
	}
	return nil, toMCPEvent(res, loc), nil
}

func (f *Feature) mcpEventExtend(ctx context.Context, _ *mcp.CallToolRequest, in EventExtendInput) (*mcp.CallToolResult, EventExtendOutput, error) {
	p, err := requireMCPTenant(ctx)
	if err != nil {
		return nil, EventExtendOutput{}, err
	}
	loc := f.service.ResolveParokiLocation(ctx, p.ParokiID)
	eventID, err := uuid.Parse(in.EventID)
	if err != nil {
		return nil, EventExtendOutput{}, httpx.BadRequest("Invalid event ID.")
	}

	req := domain.ExtendEventSeriesRequest{
		Count:               in.Count,
		ExpectedSeriesCount: in.ExpectedSeriesCount,
	}
	if in.Until != nil && *in.Until != "" {
		t, err := parseMCPTimestampInLocation(*in.Until, loc, true)
		if err != nil {
			return nil, EventExtendOutput{}, httpx.BadRequest("Invalid 'until' timestamp; expected RFC3339, YYYY-MM-DDTHH:MM:SS, or YYYY-MM-DD.")
		}
		req.Until = &t
	}

	res, err := f.service.ExtendEventSeries(ctx, p, eventID, req)
	if err != nil {
		return nil, EventExtendOutput{}, err
	}
	events := make([]MCPEvent, 0, len(res.Events))
	for _, ev := range res.Events {
		events = append(events, toMCPEvent(ev, loc))
	}
	return nil, EventExtendOutput{
		SeriesID:    res.SeriesID.String(),
		AddedCount:  res.AddedCount,
		SeriesCount: res.SeriesCount,
		Events:      events,
	}, nil
}

func (f *Feature) mcpEventRSVP(ctx context.Context, _ *mcp.CallToolRequest, in EventRSVPInput) (*mcp.CallToolResult, MCPEventRSVP, error) {
	p, err := requireMCPTenant(ctx)
	if err != nil {
		return nil, MCPEventRSVP{}, err
	}
	eventID, err := uuid.Parse(in.EventID)
	if err != nil {
		return nil, MCPEventRSVP{}, httpx.BadRequest("Invalid event ID.")
	}
	res, err := f.service.UpsertRSVP(ctx, p, eventID, domain.UpsertEventRSVPRequest{
		Status: in.Status,
		Note:   in.Note,
	})
	if err != nil {
		return nil, MCPEventRSVP{}, err
	}
	return nil, toMCPEventRSVP(res), nil
}

func (f *Feature) mcpEventListRSVPs(ctx context.Context, _ *mcp.CallToolRequest, in EventListRSVPsInput) (*mcp.CallToolResult, EventListRSVPsOutput, error) {
	p, err := requireMCPTenant(ctx)
	if err != nil {
		return nil, EventListRSVPsOutput{}, err
	}
	eventID, err := uuid.Parse(in.EventID)
	if err != nil {
		return nil, EventListRSVPsOutput{}, httpx.BadRequest("Invalid event ID.")
	}

	summary, err := f.service.GetRSVPSummary(ctx, p, eventID)
	if err != nil {
		return nil, EventListRSVPsOutput{}, err
	}

	var filter *domain.EventRSVPSearchFilter
	if in.Status != "" {
		filter = &domain.EventRSVPSearchFilter{Status: in.Status}
	}
	items, _, err := f.service.SearchRSVPs(
		ctx,
		p,
		eventID,
		domain.SearchEventRSVPsRequest{Q: in.Query, Filter: filter},
		nil,
		nil,
		clampMCPLimit(in.Limit),
	)
	if err != nil {
		return nil, EventListRSVPsOutput{}, err
	}
	out := make([]MCPEventRSVP, 0, len(items))
	for _, item := range items {
		out = append(out, toMCPEventRSVP(item))
	}
	return nil, EventListRSVPsOutput{
		Summary: toMCPEventRSVPSummary(summary),
		RSVPs:   out,
	}, nil
}

func requireMCPTenant(ctx context.Context) (user.Principal, error) {
	p, ok := user.UserContext(ctx)
	if !ok || p.UserID == uuid.Nil {
		return user.Principal{}, httpx.Unauthorized("Authentication is required.")
	}
	return user.RequireTenant(ctx)
}

func clampMCPLimit(limit int) int {
	if limit <= 0 {
		return httpx.DefaultLimit
	}
	if limit > httpx.MaxLimit {
		return httpx.MaxLimit
	}
	return limit
}

func toMCPEvent(e domain.EventResponse, loc *time.Location) MCPEvent {
	if loc == nil {
		loc = time.UTC
	}
	var orgID *string
	if e.OrgID != nil {
		s := e.OrgID.String()
		orgID = &s
	}
	var setlistID *string
	if e.SetlistID != nil {
		s := e.SetlistID.String()
		setlistID = &s
	}
	var deadline *string
	if e.RsvpDeadline != nil {
		s := e.RsvpDeadline.In(loc).Format(time.RFC3339)
		deadline = &s
	}
	var myRsvp *MCPEventRSVP
	if e.MyRsvp != nil {
		r := toMCPEventRSVP(*e.MyRsvp)
		myRsvp = &r
	}
	var summary *MCPEventRSVPSummary
	if e.RsvpSummary != nil {
		sum := toMCPEventRSVPSummary(*e.RsvpSummary)
		summary = &sum
	}
	var seriesID *string
	if e.SeriesID != nil {
		s := e.SeriesID.String()
		seriesID = &s
	}
	var recurrenceUntil *string
	if e.RecurrenceUntil != nil {
		s := e.RecurrenceUntil.In(loc).Format(time.RFC3339)
		recurrenceUntil = &s
	}
	var placeID *string
	if e.PlaceID != nil {
		s := e.PlaceID.String()
		placeID = &s
	}
	var placeSummary *MCPEventPlaceSummary
	if e.Place != nil {
		placeSummary = &MCPEventPlaceSummary{
			ID:           e.Place.ID.String(),
			Name:         e.Place.Name,
			Address:      e.Place.Address,
			Latitude:     e.Place.Latitude,
			Longitude:    e.Place.Longitude,
			RadiusMeters: e.Place.RadiusMeters,
			MapURL:       e.Place.MapURL,
			Deleted:      e.Place.Deleted,
		}
	}
	return MCPEvent{
		ID:                    e.ID.String(),
		ParokiID:              e.ParokiID.String(),
		OrgID:                 orgID,
		OrgCode:               e.OrgCode,
		OrgName:               e.OrgName,
		OrgJenis:              e.OrgJenis,
		CreatedBy:             e.CreatedBy.String(),
		Title:                 e.Title,
		Jenis:                 e.Jenis,
		Description:           e.Description,
		Note:                  e.Note,
		Location:              e.Location,
		LocationURL:           e.LocationURL,
		PlaceID:               placeID,
		Place:                 placeSummary,
		CoverURL:              e.CoverURL,
		CoverS3Key:            e.CoverS3Key,
		Attachments:           e.Attachments,
		StartAt:               e.StartAt.In(loc).Format(time.RFC3339),
		EndAt:                 e.EndAt.In(loc).Format(time.RFC3339),
		Timezone:              loc.String(),
		Visibility:            e.Visibility,
		RsvpEnabled:           e.RsvpEnabled,
		RsvpDeadline:          deadline,
		Status:                e.Status,
		SeriesID:              seriesID,
		RecurrenceFreq:        e.RecurrenceFreq,
		RecurrenceInterval:    e.RecurrenceInterval,
		RecurrenceByWeekday:   e.RecurrenceByWeekday,
		RecurrenceWeekOfMonth: e.RecurrenceWeekOfMonth,
		RecurrenceUntil:       recurrenceUntil,
		SeriesIndex:           e.SeriesIndex,
		SeriesCount:           e.SeriesCount,
		SetlistID:             setlistID,
		SetlistTitle:          e.SetlistTitle,
		RsvpOpen:              e.RsvpOpen,
		CanManage:             e.CanManage,
		CanRsvp:               e.CanRsvp,
		MyOrgRole:             e.MyOrgRole,
		MyRsvp:                myRsvp,
		RsvpSummary:           summary,
		CreatedAt:             e.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:             e.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toMCPEventRSVP(r domain.EventRSVPResponse) MCPEventRSVP {
	return MCPEventRSVP{
		ID:        r.ID.String(),
		ParokiID:  r.ParokiID.String(),
		EventID:   r.EventID.String(),
		UserID:    r.UserID.String(),
		Name:      r.Name,
		Email:     r.Email,
		Phone:     r.Phone,
		OrgRole:   r.OrgRole,
		Status:    r.Status,
		Note:      r.Note,
		CreatedAt: r.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: r.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func parseMCPTimestampInLocation(raw string, loc *time.Location, endOfDay bool) (time.Time, error) {
	if loc == nil {
		loc = time.UTC
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC(), nil
	}
	for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02T15:04"} {
		if t, err := time.ParseInLocation(layout, raw, loc); err == nil {
			return t.UTC(), nil
		}
	}
	d, err := time.ParseInLocation(time.DateOnly, raw, loc)
	if err != nil {
		return time.Time{}, err
	}
	if endOfDay {
		return d.Add(24*time.Hour - time.Nanosecond).UTC(), nil
	}
	return d.UTC(), nil
}

func toMCPEventRSVPSummary(s domain.EventRSVPSummaryResponse) MCPEventRSVPSummary {
	return MCPEventRSVPSummary{
		EventID:            s.EventID.String(),
		Going:              s.Going,
		Maybe:              s.Maybe,
		NotGoing:           s.NotGoing,
		TotalResponded:     s.TotalResponded,
		TotalActiveMembers: s.TotalActiveMembers,
		Unresponded:        s.Unresponded,
	}
}
