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

// Organization represents a parish organizational unit (struktural, kategorial, komunitas, panitia).
type Organization struct {
	ent.Schema
}

// Annotations returns the table annotations for Organization.
func (Organization) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "orgs"},
	}
}

// Mixin returns the shared mixins for Organization.
func (Organization) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
		SoftDeleteMixin{},
	}
}

// Fields returns the fields of the Organization entity.
func (Organization) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("paroki_id", uuid.UUID{}),
		field.UUID("parent_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("wilayah_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("lingkungan_id", uuid.UUID{}).Optional().Nillable(),
		field.Enum("jenis").Values("struktural", "kategorial", "komunitas", "panitia").Default("komunitas"),
		field.Int("code").Positive(),
		field.String("slug").NotEmpty(),
		field.String("name").NotEmpty(),
		field.String("description").Optional().Nillable(),
		field.String("logo_s3_key").Optional().Nillable(),
		field.String("cover_s3_key").Optional().Nillable(),
		field.Bool("active").Default(true),
		field.String("whatsapp_group_jid").Optional().Nillable(),
		field.Time("whatsapp_linked_at").Optional().Nillable(),
		field.String("whatsapp_bind_code").Optional().Nillable(),
		field.Time("whatsapp_bind_code_expires_at").Optional().Nillable(),
		field.Text("whatsapp_agent_prompt").Optional().Nillable(),
	}
}

// Edges returns the intra-feature edges of the Organization entity.
func (Organization) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("children", Organization.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)).
			From("parent").
			Field("parent_id").
			Unique(),
		edge.To("members", OrgMember.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("invites", OrgInvite.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("periode", OrgPeriode.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("jabatan", OrgJabatan.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

// Indexes returns the indexes for the Organization entity.
func (Organization) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("paroki_id", "code").
			Unique().
			Annotations(entsql.IndexWhere("deleted_at IS NULL")).
			StorageKey("orgs_paroki_code_active_uq"),
		index.Fields("paroki_id", "slug").
			Unique().
			Annotations(entsql.IndexWhere("deleted_at IS NULL")).
			StorageKey("orgs_paroki_slug_active_uq"),
		index.Fields("paroki_id", "jenis", "active"),
		index.Fields("paroki_id", "parent_id"),
		index.Fields("parent_id"),
		index.Fields("paroki_id", "wilayah_id"),
		index.Fields("paroki_id", "lingkungan_id"),
		index.Fields("paroki_id", "created_at", "id"),
		index.Fields("whatsapp_group_jid").
			Unique().
			Annotations(entsql.IndexWhere("deleted_at IS NULL")).
			StorageKey("orgs_whatsapp_group_jid_active_uq"),
		index.Fields("whatsapp_bind_code").
			Unique().
			Annotations(entsql.IndexWhere("whatsapp_bind_code IS NOT NULL AND deleted_at IS NULL")).
			StorageKey("orgs_whatsapp_bind_code_active_uq"),
	}
}
