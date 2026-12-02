package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// UmatReferensi stores global Data Umat reference lookup values.
type UmatReferensi struct {
	ent.Schema
}

// Annotations returns the table annotations for UmatReferensi.
func (UmatReferensi) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "umat_referensi"},
	}
}

// Mixin returns the shared mixins for UmatReferensi.
func (UmatReferensi) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
		SoftDeleteMixin{},
	}
}

// Fields returns the fields of the UmatReferensi entity.
func (UmatReferensi) Fields() []ent.Field {
	return []ent.Field{
		field.String("category").NotEmpty(),
		field.String("code").NotEmpty(),
		field.String("label").NotEmpty(),
		field.Int("sort_order").Default(0),
		field.Bool("active").Default(true),
	}
}

// Indexes returns the indexes for the UmatReferensi entity.
func (UmatReferensi) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("category", "code").Unique(),
		index.Fields("category", "sort_order"),
		index.Fields("created_at", "id"),
	}
}
