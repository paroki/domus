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

// KlerusPenugasan stores clergy assignments to keuskupan, kevikepan, or paroki units.
type KlerusPenugasan struct {
	ent.Schema
}

// Annotations returns the table-level SQL annotations and check constraints for KlerusPenugasan.
func (KlerusPenugasan) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "klerus_penugasan"},
		entsql.Checks(map[string]string{
			"klerus_penugasan_scope_chk": "(scope_type = 'keuskupan' AND keuskupan_id IS NOT NULL AND kevikepan_id IS NULL AND paroki_id IS NULL) OR (scope_type = 'kevikepan' AND kevikepan_id IS NOT NULL AND paroki_id IS NULL) OR (scope_type = 'paroki' AND paroki_id IS NOT NULL)",
		}),
	}
}

// Mixin returns the shared mixins for KlerusPenugasan.
func (KlerusPenugasan) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
	}
}

// Fields returns the fields of the KlerusPenugasan entity.
func (KlerusPenugasan) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("klerus_id", uuid.UUID{}),
		field.Enum("scope_type").Values("keuskupan", "kevikepan", "paroki"),
		field.UUID("keuskupan_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("kevikepan_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("paroki_id", uuid.UUID{}).Optional().Nillable(),
		field.Enum("jabatan").Values(
			"uskup",
			"vikjen",
			"sekjen",
			"ekonom",
			"vikep",
			"pastor_kepala",
			"pastor_rekan",
			"administrator_paroki",
			"diakon",
			"lainnya",
		),
		field.String("keterangan_jabatan").Optional().Nillable(),
		field.String("nomor_sk").Optional().Nillable(),
		field.String("tanggal_mulai").NotEmpty().Validate(ValidateYYYYMMDD),
		field.String("tanggal_selesai").Optional().Nillable().Validate(ValidateYYYYMMDD),
		field.Bool("active").Default(true),
		field.Text("catatan").Optional().Nillable(),
	}
}

// Edges returns the intra-feature edges of the KlerusPenugasan entity.
func (KlerusPenugasan) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("klerus", Klerus.Type).
			Ref("penugasan").
			Field("klerus_id").
			Unique().
			Required(),
	}
}

// Indexes returns the indexes for the KlerusPenugasan entity.
func (KlerusPenugasan) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("klerus_id", "active"),
		index.Fields("keuskupan_id", "scope_type", "active"),
		index.Fields("kevikepan_id", "scope_type", "active"),
		index.Fields("paroki_id", "scope_type", "active"),
		index.Fields("jabatan", "active"),
	}
}
