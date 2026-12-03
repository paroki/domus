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

// UserDeviceToken stores native push device tokens (FCM/APNs) bound to a User and optional UserSession.
type UserDeviceToken struct {
	ent.Schema
}

// Annotations returns the table annotations for UserDeviceToken.
func (UserDeviceToken) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "user_device_tokens"},
	}
}

// Mixin returns the shared mixins for UserDeviceToken.
func (UserDeviceToken) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
	}
}

// Fields returns the fields of the UserDeviceToken entity.
func (UserDeviceToken) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}),
		field.UUID("session_id", uuid.UUID{}).Optional().Nillable(),
		field.String("platform").NotEmpty(),
		field.String("token").NotEmpty().Unique(),
		field.String("device_name").Default(""),
		field.Time("last_used_at").Optional().Nillable(),
	}
}

// Edges returns the intra-feature edges of the UserDeviceToken entity.
func (UserDeviceToken) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("device_tokens").
			Field("user_id").
			Unique().
			Required(),
		edge.From("session", UserSession.Type).
			Ref("device_tokens").
			Field("session_id").
			Unique(),
	}
}

// Indexes returns the indexes for the UserDeviceToken entity.
func (UserDeviceToken) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id"),
		index.Fields("session_id"),
	}
}
