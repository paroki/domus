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

// Keuskupan stores diocesan organizational metadata.
type Keuskupan struct {
	ent.Schema
}

// Annotations returns the table annotations for Keuskupan.
func (Keuskupan) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "keuskupan"},
	}
}

// Mixin returns the shared mixins for Keuskupan.
func (Keuskupan) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
		SoftDeleteMixin{},
	}
}

// Fields returns the fields of the Keuskupan entity.
func (Keuskupan) Fields() []ent.Field {
	return []ent.Field{
		field.Int("kode").Positive().Unique(),
		field.String("slug").NotEmpty().Unique(),
		field.String("nama").NotEmpty(),
		field.String("uskup").Optional().Nillable(),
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
		field.Bool("active").Default(true),
	}
}

// Edges returns the edges of the Keuskupan entity.
func (Keuskupan) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("paroki", Paroki.Type),
		edge.To("kevikepan", Kevikepan.Type),
		edge.From("kota", Kota.Type).
			Ref("keuskupan").
			Field("kota_id").
			Unique(),
		edge.From("kecamatan", Kecamatan.Type).
			Ref("keuskupan").
			Field("kecamatan_id").
			Unique(),
		edge.From("kelurahan", Kelurahan.Type).
			Ref("keuskupan").
			Field("kelurahan_id").
			Unique(),
	}
}

// Indexes returns the indexes for the Keuskupan entity.
func (Keuskupan) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("kode").Unique(),
		index.Fields("slug").Unique(),
		index.Fields("active"),
		index.Fields("kota_id"),
		index.Fields("kecamatan_id"),
		index.Fields("kelurahan_id"),
	}
}
