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

// LiturgiPetugasMemberConfirmation records an individual org member's personal attendance confirmation for an org liturgy assignment.
type LiturgiPetugasMemberConfirmation struct {
	ent.Schema
}

// Annotations returns the table annotations for LiturgiPetugasMemberConfirmation.
func (LiturgiPetugasMemberConfirmation) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "liturgi_petugas_member_confirmations"},
	}
}

// Mixin returns the shared mixins for LiturgiPetugasMemberConfirmation.
func (LiturgiPetugasMemberConfirmation) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
	}
}

// Fields returns the fields of the LiturgiPetugasMemberConfirmation entity.
func (LiturgiPetugasMemberConfirmation) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("paroki_id", uuid.UUID{}),
		field.UUID("petugas_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}),
		field.Enum("status").Values("confirmed", "declined"),
		field.String("note").Optional().Nillable(),
		field.Time("responded_at"),
	}
}

// Edges returns the intra-feature edges of the LiturgiPetugasMemberConfirmation entity.
func (LiturgiPetugasMemberConfirmation) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("petugas", LiturgiPetugas.Type).
			Ref("member_confirmations").
			Field("petugas_id").
			Unique().
			Required(),
	}
}

// Indexes returns the indexes for the LiturgiPetugasMemberConfirmation entity.
func (LiturgiPetugasMemberConfirmation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("petugas_id", "user_id").Unique(),
		index.Fields("paroki_id", "petugas_id"),
		index.Fields("paroki_id", "user_id"),
	}
}
