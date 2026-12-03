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

// UserSession stores active authenticated sessions for a User.
type UserSession struct {
	ent.Schema
}

// Annotations returns the table annotations for UserSession.
func (UserSession) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "user_sessions"},
	}
}

// Mixin returns the shared mixins for UserSession.
func (UserSession) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
	}
}

// Fields returns the fields of the UserSession entity.
func (UserSession) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}),
		field.String("token_hash").NotEmpty().Unique().Sensitive(),
		field.String("user_agent").Default(""),
		field.String("ip_address").Default(""),
		field.UUID("active_keuskupan_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("active_paroki_id", uuid.UUID{}).Optional().Nillable(),
		field.Time("last_active_at").Default(nowUTC),
		field.Time("expires_at"),
	}
}

// Edges returns the intra-feature edges of the UserSession entity.
func (UserSession) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("sessions").
			Field("user_id").
			Unique().
			Required(),
		edge.To("device_tokens", UserDeviceToken.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

// Indexes returns the indexes for the UserSession entity.
func (UserSession) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "expires_at"),
		index.Fields("expires_at"),
	}
}
