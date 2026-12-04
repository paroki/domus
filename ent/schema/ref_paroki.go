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

// Paroki stores parish tenant metadata within a Keuskupan.
type Paroki struct {
	ent.Schema
}

// Annotations returns the table annotations for Paroki.
func (Paroki) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ref_paroki"},
	}
}

// Mixin returns the shared mixins for Paroki.
func (Paroki) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
		SoftDeleteMixin{},
	}
}

// Fields returns the fields of the Paroki entity.
func (Paroki) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("keuskupan_id", uuid.UUID{}),
		field.UUID("kevikepan_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("induk_id", uuid.UUID{}).Optional().Nillable(),
		field.Int("kode").Positive(),
		field.String("slug").NotEmpty(),
		field.String("kode_resmi").Optional().Nillable(),
		field.String("nama").NotEmpty(),
		field.String("pelindung").Optional().Nillable(),
		field.String("pastor").Optional().Nillable(),
		field.String("alamat").Optional().Nillable(),
		field.UUID("kota_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("kecamatan_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("kelurahan_id", uuid.UUID{}).Optional().Nillable(),
		field.String("telepon").Optional().Nillable(),
		field.String("fax").Optional().Nillable(),
		field.String("email").Optional().Nillable(),
		field.String("website").Optional().Nillable(),
		field.Float("latitude").Optional().Nillable(),
		field.Float("longitude").Optional().Nillable(),
		field.String("status_paroki").Optional().Nillable(),
		field.String("logo_s3_key").Optional().Nillable(),
		field.String("cover_s3_key").Optional().Nillable(),
		field.Bool("active").Default(true),
	}
}

// Edges returns the intra-feature edges of the Paroki entity.
func (Paroki) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("keuskupan", Keuskupan.Type).
			Ref("paroki").
			Field("keuskupan_id").
			Unique().
			Required(),
		edge.From("kevikepan", Kevikepan.Type).
			Ref("paroki").
			Field("kevikepan_id").
			Unique(),
		edge.To("anak", Paroki.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)).
			From("induk").
			Field("induk_id").
			Unique(),
		edge.From("kota", Kota.Type).
			Ref("paroki").
			Field("kota_id").
			Unique(),
		edge.From("kecamatan", Kecamatan.Type).
			Ref("paroki").
			Field("kecamatan_id").
			Unique(),
		edge.From("kelurahan", Kelurahan.Type).
			Ref("paroki").
			Field("kelurahan_id").
			Unique(),
		edge.To("lookups", Lookup.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

// Indexes returns the indexes for the Paroki entity.
func (Paroki) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("kode").
			Unique().
			Annotations(entsql.IndexWhere("deleted_at IS NULL")).
			StorageKey("ref_paroki_kode_active_uq"),
		index.Fields("slug").
			Unique().
			Annotations(entsql.IndexWhere("deleted_at IS NULL")).
			StorageKey("ref_paroki_slug_active_uq"),
		index.Fields("keuskupan_id", "kevikepan_id", "active"),
		index.Fields("kevikepan_id"),
		index.Fields("induk_id"),
		index.Fields("kota_id"),
		index.Fields("kecamatan_id"),
		index.Fields("kelurahan_id"),
	}
}
