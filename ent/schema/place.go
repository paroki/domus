package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Place represents a saved physical location or venue for events and attendance.
type Place struct {
	ent.Schema
}

// Annotations returns the table annotations and check constraints for Place.
func (Place) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "places"},
		entsql.Checks(map[string]string{
			"places_coords_pair_chk":   "(latitude IS NULL) = (longitude IS NULL)",
			"places_lat_range_chk":     "latitude IS NULL OR (latitude >= -90 AND latitude <= 90)",
			"places_lng_range_chk":     "longitude IS NULL OR (longitude >= -180 AND longitude <= 180)",
			"places_radius_range_chk":  "radius_meters >= 10 AND radius_meters <= 5000",
			"places_paroki_public_chk": "NOT (org_id IS NULL AND visibility = 'private')",
		}),
	}
}

// Mixin returns the shared mixins for Place.
func (Place) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
		SoftDeleteMixin{},
	}
}

// Fields returns the fields of the Place entity.
func (Place) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("paroki_id", uuid.UUID{}),
		field.UUID("org_id", uuid.UUID{}).Optional().Nillable(),
		field.Enum("visibility").Values("public", "private").Default("public"),
		field.String("name").NotEmpty().MaxLen(160),
		field.String("address").Optional().Nillable().MaxLen(500),
		field.Float("latitude").Optional().Nillable(),
		field.Float("longitude").Optional().Nillable(),
		field.Int("radius_meters").Default(100).Min(10).Max(5000),
		field.String("map_url").Optional().Nillable().MaxLen(2048),
		field.String("notes").Optional().Nillable().MaxLen(5000),
	}
}

// Indexes returns the indexes for the Place entity.
func (Place) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("paroki_id", "org_id", "name"),
		index.Fields("paroki_id", "visibility", "name"),
		index.Fields("paroki_id", "created_at", "id"),
		index.Fields("org_id"),
	}
}
