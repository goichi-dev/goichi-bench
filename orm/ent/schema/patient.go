// Package schema describes the patients table for ent.
package schema

import (
	"database/sql"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// Patient is the row every library reads and writes.
type Patient struct{ ent.Schema }

// Annotations names the table.
func (Patient) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "patients"}}
}

// Fields lists the columns.
func (Patient) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.String("name"),
		field.String("hosp"),
		field.String("email").GoType(sql.NullString{}).Optional(),
		field.Time("created_at"),
	}
}
