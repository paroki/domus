package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// EventAttachmentItem stores a single file or media attachment in event.attachments JSONB.
type EventAttachmentItem struct {
	Type        string `json:"type"`
	Title       string `json:"title"`
	S3Key       string `json:"s3Key,omitempty"`
	ViewURL     string `json:"viewUrl"`
	DownloadURL string `json:"downloadUrl,omitempty"`
	MimeType    string `json:"mimeType,omitempty"`
	SizeBytes   int64  `json:"sizeBytes,omitempty"`
}

// Event represents a scheduled parish or organizational event.
type Event struct {
	ent.Schema
}

// Annotations returns the table annotations and check constraints for Event.
func (Event) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "events"},
		entsql.Checks(map[string]string{
			"events_time_order_chk": "end_at >= start_at",
		}),
	}
}

// Mixin returns the shared mixins for Event.
func (Event) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
		SoftDeleteMixin{},
	}
}

// Fields returns the fields of the Event entity.
func (Event) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("paroki_id", uuid.UUID{}),
		field.UUID("org_id", uuid.UUID{}).Optional().Nillable(),
		field.String("title").NotEmpty(),
		field.String("jenis").Optional().Nillable(),
		field.String("description").Optional().Nillable(),
		field.Text("note").Optional().Nillable(),
		field.String("location").Optional().Nillable(),
		field.String("location_url").Optional().Nillable(),
		field.String("cover_url").Optional().Nillable(),
		field.String("cover_s3_key").Optional().Nillable(),
		field.JSON("attachments", []EventAttachmentItem{}).Optional(),
		field.Time("start_at"),
		field.Time("end_at"),
		field.Enum("visibility").Values("public", "private").Default("public"),
		field.Bool("rsvp_enabled").Default(true),
		field.Time("rsvp_deadline").Optional().Nillable(),
		field.Enum("status").Values("scheduled", "cancelled").Default("scheduled"),
		field.UUID("series_id", uuid.UUID{}).Optional().Nillable(),
		field.Enum("recurrence_freq").Values("daily", "weekly", "monthly").Optional().Nillable(),
		field.Int("recurrence_interval").Optional().Nillable(),
		field.Strings("recurrence_by_weekday").Optional(),
		field.Int("recurrence_week_of_month").Optional().Nillable(),
		field.Time("recurrence_until").Optional().Nillable(),
		field.Int("series_index").Optional().Nillable(),
		field.Int("series_count").Optional().Nillable(),
		field.UUID("setlist_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("place_id", uuid.UUID{}).Optional().Nillable(),
	}
}

// Edges returns the intra-feature edges of the Event entity.
func (Event) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("rsvps", EventRSVP.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// Indexes returns the indexes for the Event entity.
func (Event) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("paroki_id", "start_at"),
		index.Fields("paroki_id", "jenis", "start_at"),
		index.Fields("paroki_id", "org_id", "start_at"),
		index.Fields("paroki_id", "visibility", "status", "start_at"),
		index.Fields("paroki_id", "series_id", "start_at"),
		index.Fields("status", "start_at"),
		index.Fields("org_id"),
		index.Fields("paroki_id", "setlist_id"),
		index.Fields("paroki_id", "place_id"),
		index.Fields("paroki_id", "created_at", "id"),
	}
}
