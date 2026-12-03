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

// Tenant stores an active onboarded diocese (keuskupan) or parish (paroki) workspace.
type Tenant struct {
	ent.Schema
}

// Annotations returns the table annotations and check constraints for Tenant.
func (Tenant) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "tenants"},
		entsql.Checks(map[string]string{
			"tenants_scope_paroki_chk": "(scope_type = 'keuskupan' AND paroki_id IS NULL) OR (scope_type = 'paroki' AND paroki_id IS NOT NULL)",
		}),
	}
}

// Mixin returns the shared mixins for Tenant.
func (Tenant) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
		SoftDeleteMixin{},
	}
}

// Fields returns the fields of the Tenant entity.
func (Tenant) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("scope_type").Values("keuskupan", "paroki").Default("paroki"),
		field.UUID("keuskupan_id", uuid.UUID{}),
		field.UUID("paroki_id", uuid.UUID{}).Optional().Nillable(),
		field.Enum("status").Values("active", "suspended").Default("active"),
		field.String("timezone").NotEmpty().Default("Asia/Makassar"),
		field.String("logo_url").Optional().Nillable(),
		field.String("kop_surat").Optional().Nillable(),
		field.JSON("settings", map[string]any{}).Optional(),
	}
}

// Edges returns the intra-feature edges of the Tenant entity.
func (Tenant) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("members", TenantMember.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// Indexes returns the indexes for the Tenant entity.
func (Tenant) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("keuskupan_id", "scope_type"),
		index.Fields("paroki_id"),
		index.Fields("keuskupan_id").
			Unique().
			StorageKey("idx_tenants_keuskupan_active_uniq").
			Annotations(entsql.IndexWhere("scope_type = 'keuskupan' AND deleted_at IS NULL")),
		index.Fields("paroki_id").
			Unique().
			StorageKey("idx_tenants_paroki_active_uniq").
			Annotations(entsql.IndexWhere("scope_type = 'paroki' AND deleted_at IS NULL")),
	}
}
