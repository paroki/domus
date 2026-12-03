package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Kota stores civil regency/city (Kabupaten/Kota) reference data.
type Kota struct {
	ent.Schema
}

// Annotations returns the table annotations for Kota.
func (Kota) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ref_kota"},
	}
}

// Mixin returns the shared mixins for Kota.
func (Kota) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
		SoftDeleteMixin{},
	}
}

// Fields returns the fields of the Kota entity.
func (Kota) Fields() []ent.Field {
	return []ent.Field{
		field.Int("kode").Positive(),
		field.String("slug").NotEmpty(),
		field.String("nama").NotEmpty(),
		field.Bool("active").Default(true),
	}
}

// Edges returns the intra-feature edges of the Kota entity.
func (Kota) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("kecamatan", Kecamatan.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("keuskupan", Keuskupan.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
		edge.To("paroki", Paroki.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

// Indexes returns the indexes for the Kota entity.
func (Kota) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("kode").
			Unique().
			Annotations(entsql.IndexWhere("deleted_at IS NULL")).
			StorageKey("ref_kota_kode_active_uq"),
		index.Fields("slug").
			Unique().
			Annotations(entsql.IndexWhere("deleted_at IS NULL")).
			StorageKey("ref_kota_slug_active_uq"),
	}
}
