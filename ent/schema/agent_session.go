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

// AgentSession stores an AI assistant conversation session scoped to a parish and user.
type AgentSession struct {
	ent.Schema
}

// Annotations returns the table annotations for AgentSession.
func (AgentSession) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "agent_sessions"},
	}
}

// Mixin returns the shared mixins for AgentSession.
func (AgentSession) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
		SoftDeleteMixin{},
	}
}

// Fields returns the fields of the AgentSession entity.
func (AgentSession) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("paroki_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}).Optional().Nillable(),
		field.Enum("channel").Values("web", "whatsapp_group").Default("web"),
		field.UUID("org_id", uuid.UUID{}).Optional().Nillable(),
		field.String("title").Default("Percakapan Baru"),
		field.UUID("provider_id", uuid.UUID{}).Optional().Nillable(),
		field.String("model_id").Optional().Nillable(),
		field.Time("last_message_at").Default(nowUTC),
	}
}

// Edges returns the intra-feature edges of the AgentSession entity.
func (AgentSession) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("provider", AgentProvider.Type).
			Ref("sessions").
			Field("provider_id").
			Unique(),
		edge.To("messages", AgentMessage.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("memories", AgentMemory.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

// Indexes returns the indexes for the AgentSession entity.
func (AgentSession) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("paroki_id", "user_id", "last_message_at"),
		index.Fields("provider_id"),
		index.Fields("paroki_id", "org_id", "channel"),
		index.Fields("paroki_id", "org_id").
			Unique().
			Annotations(entsql.IndexWhere("channel = 'whatsapp_group' AND deleted_at IS NULL")).
			StorageKey("agent_sessions_paroki_org_wa_group_active_uq"),
	}
}
