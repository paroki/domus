package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// OrgNotificationLog stores deduplication records for dispatched organization notifications.
type OrgNotificationLog struct {
	ent.Schema
}

// Annotations returns the table annotations for OrgNotificationLog.
func (OrgNotificationLog) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "org_notification_logs"},
	}
}

// Mixin returns the shared mixins for OrgNotificationLog.
func (OrgNotificationLog) Mixin() []ent.Mixin {
	return []ent.Mixin{
		IDMixin{},
		AuditMixin{},
	}
}

// Fields returns the fields of the OrgNotificationLog entity.
func (OrgNotificationLog) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("org_id", uuid.UUID{}),
		field.UUID("paroki_id", uuid.UUID{}),
		field.String("kind").NotEmpty(),
		field.UUID("ref_id", uuid.UUID{}),
		field.Time("event_start_at"),
		field.String("window").NotEmpty(),
		field.Time("sent_at"),
	}
}

// Indexes returns the indexes for the OrgNotificationLog entity.
func (OrgNotificationLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("org_id", "kind", "ref_id", "event_start_at", "window").Unique(),
		index.Fields("sent_at"),
	}
}
