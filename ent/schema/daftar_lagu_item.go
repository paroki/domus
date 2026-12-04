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

// DaftarLaguItem represents a single song entry inside a Daftar Lagu.
type DaftarLaguItem struct {
	ent.Schema
}

// Annotations returns the table annotations for DaftarLaguItem.
func (DaftarLaguItem) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "daftar_lagu_items"},
	}
}

// Mixin returns the shared mixins for DaftarLaguItem.
func (DaftarLaguItem) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
	}
}

// Fields returns the fields of the DaftarLaguItem entity.
func (DaftarLaguItem) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("paroki_id", uuid.UUID{}),
		field.UUID("daftar_lagu_id", uuid.UUID{}),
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

// Edges returns the intra-feature edges of the DaftarLaguItem entity.
func (DaftarLaguItem) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("daftar_lagu", DaftarLagu.Type).
			Ref("items").
			Field("daftar_lagu_id").
			Unique().
			Required(),
	}
}

// Indexes returns the indexes for the DaftarLaguItem entity.
func (DaftarLaguItem) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("daftar_lagu_id", "urutan"),
		index.Fields("paroki_id", "daftar_lagu_id"),
		index.Fields("cantus_id"),
	}
}
