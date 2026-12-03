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

// Kevikepan stores deanery/vicariate organizational metadata under a Keuskupan.
type Kevikepan struct {
	ent.Schema
}

// Annotations returns the table annotations for Kevikepan.
func (Kevikepan) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ref_kevikepan"},
	}
}

// Mixin returns the shared mixins for Kevikepan.
func (Kevikepan) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
		SoftDeleteMixin{},
	}
}

// Fields returns the fields of the Kevikepan entity.
func (Kevikepan) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("keuskupan_id", uuid.UUID{}),
		field.Int("kode").Positive(),
		field.String("slug").NotEmpty(),
		field.String("nama").NotEmpty(),
		field.String("vikep").Optional().Nillable(),
		field.String("alamat").Optional().Nillable(),
		field.String("telepon").Optional().Nillable(),
		field.String("email").Optional().Nillable(),
		field.Bool("active").Default(true),
	}
}

// Edges returns the intra-feature edges of the Kevikepan entity.
func (Kevikepan) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("keuskupan", Keuskupan.Type).
			Ref("kevikepan").
			Field("keuskupan_id").
			Unique().
			Required(),
		edge.To("paroki", Paroki.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

// Indexes returns the indexes for the Kevikepan entity.
func (Kevikepan) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("keuskupan_id", "kode").
			Unique().
			Annotations(entsql.IndexWhere("deleted_at IS NULL")).
			StorageKey("ref_kevikepan_keuskupan_kode_active_uq"),
		index.Fields("keuskupan_id", "slug").
			Unique().
			Annotations(entsql.IndexWhere("deleted_at IS NULL")).
			StorageKey("ref_kevikepan_keuskupan_slug_active_uq"),
		index.Fields("keuskupan_id", "active"),
	}
}
