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

// Wilayah stores a territorial zone or mission station within a Paroki.
type Wilayah struct {
	ent.Schema
}

// Annotations returns the table annotations for Wilayah.
func (Wilayah) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "tenant_wilayah"},
	}
}

// Mixin returns the shared mixins for Wilayah.
func (Wilayah) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
		SoftDeleteMixin{},
	}
}

// Fields returns the fields of the Wilayah entity.
func (Wilayah) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("paroki_id", uuid.UUID{}),
		field.Enum("jenis").Values("wilayah", "stasi").Default("wilayah"),
		field.Int("kode").Positive(),
		field.String("slug").NotEmpty(),
		field.String("nama").NotEmpty(),
		field.String("koordinator").Optional().Nillable(),
		field.String("telepon_koordinator").Optional().Nillable(),
		field.Bool("active").Default(true),
	}
}

// Edges returns the intra-feature edges of the Wilayah entity.
func (Wilayah) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("lingkungan", Lingkungan.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

// Indexes returns the indexes for the Wilayah entity.
func (Wilayah) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("paroki_id", "kode").
			Unique().
			Annotations(entsql.IndexWhere("deleted_at IS NULL")).
			StorageKey("tenant_wilayah_paroki_kode_active_uq"),
		index.Fields("paroki_id", "slug").
			Unique().
			Annotations(entsql.IndexWhere("deleted_at IS NULL")).
			StorageKey("tenant_wilayah_paroki_slug_active_uq"),
		index.Fields("paroki_id", "jenis", "active"),
	}
}
