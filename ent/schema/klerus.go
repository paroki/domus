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

// Klerus stores clergy profile records across dioceses and parishes.
type Klerus struct {
	ent.Schema
}

// Annotations returns the table-level SQL annotations for Klerus.
func (Klerus) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "klerus"},
	}
}

// Mixin returns the shared mixins for Klerus.
func (Klerus) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
		SoftDeleteMixin{},
	}
}

// Fields returns the fields of the Klerus entity.
func (Klerus) Fields() []ent.Field {
	return []ent.Field{
		field.String("kode").NotEmpty(),
		field.String("nama").NotEmpty(),
		field.Enum("tahbisan").Values("diakon", "imam", "uskup"),
		field.Enum("jenis").Values("diosesan", "religius"),
		field.String("kongregasi").Optional().Nillable(),
		field.UUID("keuskupan_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("user_id", uuid.UUID{}).Optional().Nillable(),
		field.String("tempat_lahir").Optional().Nillable(),
		field.String("tanggal_lahir").Optional().Nillable().Validate(ValidateYYYYMMDD),
		field.String("tanggal_tahbisan").Optional().Nillable().Validate(ValidateYYYYMMDD),
		field.String("telepon").Optional().Nillable(),
		field.String("email").Optional().Nillable(),
		field.String("foto_url").Optional().Nillable(),
		field.Enum("status").Values("aktif", "cuti_studi", "emeritus", "wafat", "nonaktif").Default("aktif"),
		field.Text("catatan").Optional().Nillable(),
	}
}

// Edges returns the intra-feature edges of the Klerus entity.
func (Klerus) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("penugasan", KlerusPenugasan.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// Indexes returns the indexes for the Klerus entity.
func (Klerus) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("kode").
			Unique().
			Annotations(entsql.IndexWhere("deleted_at IS NULL")).
			StorageKey("klerus_kode_active_unique"),
		index.Fields("user_id").
			Unique().
			Annotations(entsql.IndexWhere("user_id IS NOT NULL AND deleted_at IS NULL")).
			StorageKey("klerus_user_active_unique"),
		index.Fields("keuskupan_id", "status"),
		index.Fields("tahbisan", "jenis", "status"),
		index.Fields("nama"),
		index.Fields("created_at", "id"),
	}
}
