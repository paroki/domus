package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// AgentMemory stores a long-term parish/user memory for hybrid RAG search.
type AgentMemory struct {
	ent.Schema
}

// Annotations returns the table annotations for AgentMemory.
func (AgentMemory) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "agent_memories"},
	}
}

// Mixin returns the shared mixins for AgentMemory.
func (AgentMemory) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
	}
}

// Fields returns the fields of the AgentMemory entity.
func (AgentMemory) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("paroki_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}),
		field.Enum("category").Values("preference", "fact", "context").Default("fact"),
		field.Text("content").NotEmpty(),
		field.UUID("source_session_id", uuid.UUID{}).Optional().Nillable(),
		field.Other("embedding", Halfvec{}).
			Optional().
			Nillable().
			SchemaType(map[string]string{
				dialect.Postgres: "halfvec(768)",
			}),
	}
}

// Edges returns the intra-feature edges of the AgentMemory entity.
func (AgentMemory) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("source_session", AgentSession.Type).
			Ref("memories").
			Field("source_session_id").
			Unique(),
	}
}

// Indexes returns the indexes for the AgentMemory entity.
func (AgentMemory) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("paroki_id", "user_id", "created_at"),
		index.Fields("source_session_id"),
	}
}
