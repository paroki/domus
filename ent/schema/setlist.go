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

// Setlist represents a reusable parish-wide or organization-owned song setlist.
type Setlist struct {
	ent.Schema
}

// Annotations returns the table annotations for Setlist.
func (Setlist) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "setlists"},
	}
}

// Mixin returns the shared mixins for Setlist.
func (Setlist) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
		SoftDeleteMixin{},
	}
}

// Fields returns the fields of the Setlist entity.
func (Setlist) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("paroki_id", uuid.UUID{}),
		field.UUID("org_id", uuid.UUID{}).Optional().Nillable(),
		field.String("title").NotEmpty(),
		field.String("description").Optional().Nillable(),
	}
}

// Edges returns the intra-feature edges of the Setlist entity.
func (Setlist) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("items", SetlistItem.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// Indexes returns the indexes for the Setlist entity.
func (Setlist) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("paroki_id", "org_id"),
		index.Fields("paroki_id", "created_at", "id"),
	}
}
