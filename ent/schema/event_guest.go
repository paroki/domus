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

// EventGuest records a public or walk-in guest registration for an Event.
type EventGuest struct {
	ent.Schema
}

// Annotations returns the table annotations for EventGuest.
func (EventGuest) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "event_guests"},
	}
}

// Mixin returns the shared mixins for EventGuest.
func (EventGuest) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
	}
}

// Fields returns the fields of the EventGuest entity.
func (EventGuest) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("paroki_id", uuid.UUID{}),
		field.UUID("event_id", uuid.UUID{}),
		field.String("name").NotEmpty(),
		field.String("phone").Optional().Nillable(),
		field.String("email").Optional().Nillable(),
		field.Enum("status").Values("pending", "approved", "rejected").Default("pending"),
		field.Enum("source").Values("public", "walk_in"),
		field.String("ticket_code").NotEmpty(),
		field.UUID("approved_by", uuid.UUID{}).Optional().Nillable(),
		field.Time("approved_at").Optional().Nillable(),
		field.Time("last_notified_at").Optional().Nillable(),
		field.String("rejection_reason").Optional().Nillable(),
	}
}

// Edges returns the intra-feature edges of the EventGuest entity.
func (EventGuest) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("event", Event.Type).
			Ref("guests").
			Field("event_id").
			Unique().
			Required(),
	}
}

// Indexes returns the indexes for the EventGuest entity.
func (EventGuest) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("paroki_id", "event_id"),
		index.Fields("event_id", "phone").Unique().Annotations(entsql.IndexWhere("phone IS NOT NULL")),
		index.Fields("event_id", "email").Unique().Annotations(entsql.IndexWhere("email IS NOT NULL")),
		index.Fields("event_id", "status", "created_at", "id"),
		index.Fields("event_id", "ticket_code").Unique(),
	}
}
