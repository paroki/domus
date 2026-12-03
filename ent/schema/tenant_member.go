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

// TenantMember links a User ID to a Tenant with a workspace role and delegated specialist roles.
type TenantMember struct {
	ent.Schema
}

// Annotations returns the table annotations for TenantMember.
func (TenantMember) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "tenant_members"},
	}
}

// Mixin returns the shared mixins for TenantMember.
func (TenantMember) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
	}
}

// Fields returns the fields of the TenantMember entity.
func (TenantMember) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("tenant_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}),
		field.Enum("role").Values("admin", "member").Default("member"),
		field.JSON("roles", []string{}).
			Default([]string{}).
			Annotations(entsql.Default("[]")),
	}
}

// Edges returns the intra-feature edges of the TenantMember entity.
func (TenantMember) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).
			Ref("members").
			Field("tenant_id").
			Unique().
			Required(),
	}
}

// Indexes returns the indexes for the TenantMember entity.
func (TenantMember) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "user_id").Unique(),
		index.Fields("user_id"),
	}
}
