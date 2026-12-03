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

// Kecamatan stores civil district (Kecamatan) reference data under a Kota.
type Kecamatan struct {
	ent.Schema
}

// Annotations returns the table annotations for Kecamatan.
func (Kecamatan) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ref_kecamatan"},
	}
}

// Mixin returns the shared mixins for Kecamatan.
func (Kecamatan) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
		SoftDeleteMixin{},
	}
}

// Fields returns the fields of the Kecamatan entity.
func (Kecamatan) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("kota_id", uuid.UUID{}),
		field.Int("kode").Positive(),
		field.String("slug").NotEmpty(),
		field.String("nama").NotEmpty(),
		field.Bool("active").Default(true),
	}
}

// Edges returns the intra-feature edges of the Kecamatan entity.
func (Kecamatan) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("kota", Kota.Type).
			Ref("kecamatan").
			Field("kota_id").
			Unique().
			Required(),
		edge.To("kelurahan", Kelurahan.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("keuskupan", Keuskupan.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
		edge.To("paroki", Paroki.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

// Indexes returns the indexes for the Kecamatan entity.
func (Kecamatan) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("kota_id", "kode").
			Unique().
			Annotations(entsql.IndexWhere("deleted_at IS NULL")).
			StorageKey("ref_kecamatan_kota_kode_active_uq"),
		index.Fields("kota_id", "slug").
			Unique().
			Annotations(entsql.IndexWhere("deleted_at IS NULL")).
			StorageKey("ref_kecamatan_kota_slug_active_uq"),
		index.Fields("kota_id", "active"),
	}
}
