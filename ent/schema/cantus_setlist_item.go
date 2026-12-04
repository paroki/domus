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

// CantusSetlistItem represents a single song entry inside a CantusSetlist.
type CantusSetlistItem struct {
	ent.Schema
}

// Annotations returns the table annotations for CantusSetlistItem.
func (CantusSetlistItem) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "cantus_setlist_items"},
	}
}

// Mixin returns the shared mixins for CantusSetlistItem.
func (CantusSetlistItem) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
	}
}

// Fields returns the fields of the CantusSetlistItem entity.
func (CantusSetlistItem) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("paroki_id", uuid.UUID{}),
		field.UUID("setlist_id", uuid.UUID{}),
		field.Int("urutan").Default(0),
		field.String("bagian").NotEmpty(),
		field.UUID("cantus_id", uuid.UUID{}).Optional().Nillable(),
		field.String("sumber").Optional().Nillable(),
		field.String("nomor").Optional().Nillable(),
		field.String("judul").NotEmpty(),
		field.String("nada_dasar").Optional().Nillable(),
		field.String("note").Optional().Nillable(),
	}
}

// Edges returns the intra-feature edges of the CantusSetlistItem entity.
func (CantusSetlistItem) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("setlist", CantusSetlist.Type).
			Ref("items").
			Field("setlist_id").
			Unique().
			Required(),
	}
}

// Indexes returns the indexes for the CantusSetlistItem entity.
func (CantusSetlistItem) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("setlist_id", "urutan"),
		index.Fields("paroki_id", "setlist_id"),
		index.Fields("cantus_id"),
	}
}
