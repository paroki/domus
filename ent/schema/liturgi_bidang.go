package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// LiturgiBidang configures the organization and leader for one of the 6 parish liturgical bidang roles.
type LiturgiBidang struct {
	ent.Schema
}

// Annotations returns the table annotations for LiturgiBidang.
func (LiturgiBidang) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "liturgi_bidang"},
	}
}

// Mixin returns the shared mixins for LiturgiBidang.
func (LiturgiBidang) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
	}
}

// Fields returns the fields of the LiturgiBidang entity.
func (LiturgiBidang) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("paroki_id", uuid.UUID{}),
		field.Enum("role_slug").Values("lektor", "mazmur", "pembagi-komuni", "misdinar", "organis", "kor"),
		field.UUID("org_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("leader_user_id", uuid.UUID{}).Optional().Nillable(),
	}
}

// Indexes returns the indexes for the LiturgiBidang entity.
func (LiturgiBidang) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("paroki_id", "role_slug").Unique(),
		index.Fields("org_id"),
		index.Fields("paroki_id", "leader_user_id"),
	}
}
