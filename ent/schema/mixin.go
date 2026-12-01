package schema

import (
	"context"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/authx"
)

// NewID generates a time-ordered UUIDv7 identifier.
func NewID() uuid.UUID {
	return uuid.Must(uuid.NewV7())
}

// IDMixin provides a UUIDv7 primary key field.
type IDMixin struct {
	mixin.Schema
}

// Fields returns the IDMixin field definitions.
func (IDMixin) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(NewID).Immutable(),
	}
}

// AuditMixin provides timestamps and actor UUIDs populated from authx.FromContext.
type AuditMixin struct {
	mixin.Schema
}

// Fields returns the AuditMixin field definitions.
func (AuditMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
		field.UUID("created_by", uuid.UUID{}).Optional().Nillable(),
		field.UUID("updated_by", uuid.UUID{}).Optional().Nillable(),
	}
}

// Hooks returns the AuditMixin mutation hooks for created_by and updated_by.
func (AuditMixin) Hooks() []ent.Hook {
	return []ent.Hook{
		func(next ent.Mutator) ent.Mutator {
			return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
				p, ok := authx.FromContext(ctx)
				if ok && p.UserID != uuid.Nil {
					switch {
					case m.Op().Is(ent.OpCreate):
						if _, exists := m.Field("created_by"); !exists {
							if err := m.SetField("created_by", p.UserID); err != nil {
								return nil, err
							}
						}
						if _, exists := m.Field("updated_by"); !exists {
							if err := m.SetField("updated_by", p.UserID); err != nil {
								return nil, err
							}
						}
					case m.Op().Is(ent.OpUpdate | ent.OpUpdateOne):
						if _, exists := m.Field("updated_by"); !exists {
							if err := m.SetField("updated_by", p.UserID); err != nil {
								return nil, err
							}
						}
					}
				}
				return next.Mutate(ctx, m)
			})
		},
	}
}

// SoftDeleteMixin provides an optional nullable deleted_at timestamp.
type SoftDeleteMixin struct {
	mixin.Schema
}

// Fields returns the SoftDeleteMixin field definitions.
func (SoftDeleteMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Time("deleted_at").Optional().Nillable(),
	}
}
