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

// User stores core user profile and account status.
type User struct {
	ent.Schema
}

// Annotations returns the table annotations for User.
func (User) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "users"},
	}
}

// Mixin returns the shared mixins for User.
func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
		SoftDeleteMixin{},
	}
}

// Fields returns the fields of the User entity.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("email").NotEmpty(),
		field.String("name").NotEmpty(),
		field.String("phone").Optional().Nillable(),
		field.Enum("gender").Values("pria", "wanita").Optional().Nillable(),
		field.String("birth_date").Optional().Nillable().Validate(ValidateYYYYMMDD),
		field.String("avatar_url").Optional().Nillable(),
		field.String("timezone").NotEmpty().Default("Asia/Makassar"),
		field.Bool("notify_push").Default(true),
		field.Bool("notify_whatsapp").Default(true),
		field.Bool("notify_telegram").Default(true),
		field.Enum("status").Values("active", "disabled").Default("active"),
		field.Bool("onboarded").Default(false),
		field.Bool("verified").Default(false),
		field.Time("verified_at").Optional().Nillable(),
		field.JSON("roles", []string{}).
			Default([]string{}).
			Annotations(entsql.Default("[]")),
		field.UUID("default_keuskupan_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("default_paroki_id", uuid.UUID{}).Optional().Nillable(),
		field.Time("last_login_at").Optional().Nillable(),
	}
}

// Edges returns the intra-feature edges of the User entity.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("accounts", UserAccount.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("sessions", UserSession.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("tokens", UserToken.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("device_tokens", UserDeviceToken.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// Indexes returns the indexes for the User entity.
func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("email").
			Unique().
			Annotations(entsql.IndexWhere("deleted_at IS NULL")).
			StorageKey("users_email_active_uq"),
		index.Fields("phone"),
		index.Fields("created_at", "id"),
	}
}
