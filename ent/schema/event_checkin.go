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

// EventCheckin records a unified attendance check-in for a user or guest.
type EventCheckin struct {
	ent.Schema
}

// Annotations returns the table annotations for EventCheckin.
func (EventCheckin) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "event_checkins"},
	}
}

// Mixin returns the shared mixins for EventCheckin.
func (EventCheckin) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
	}
}

// Fields returns the fields of the EventCheckin entity.
func (EventCheckin) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("paroki_id", uuid.UUID{}),
		field.UUID("event_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("guest_id", uuid.UUID{}).Optional().Nillable(),
		field.Enum("method").Values("panitia_scan", "self_venue_qr", "desk_walk_in"),
		field.UUID("checked_in_by", uuid.UUID{}).Optional().Nillable(),
		field.Time("checked_in_at"),
	}
}

// Edges returns the intra-feature edges of the EventCheckin entity.
func (EventCheckin) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("event", Event.Type).
			Ref("checkins").
			Field("event_id").
			Unique().
			Required(),
	}
}

// Indexes returns the indexes for the EventCheckin entity.
func (EventCheckin) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("paroki_id", "event_id"),
		index.Fields("event_id", "user_id").Unique().Annotations(entsql.IndexWhere("user_id IS NOT NULL")),
		index.Fields("event_id", "guest_id").Unique().Annotations(entsql.IndexWhere("guest_id IS NOT NULL")),
		index.Fields("event_id", "checked_in_at", "id"),
	}
}
