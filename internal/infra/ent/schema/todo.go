package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Todo holds the schema definition for the Todo entity.
type Todo struct {
	ent.Schema
}

// Fields of the Todo.
func (Todo) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Unique(),
		field.String("title").
			NotEmpty(),
		field.Text("description").
			Default(""),
		field.Enum("status").
			Values("pending", "in_progress", "done").
			Default("pending"),
		field.Time("due_date").
			Optional().
			Nillable().
			SchemaType(map[string]string{dialect.MySQL: "date"}),
		field.Time("created_at").
			Immutable().
			Default(time.Now),
	}
}

// Edges of the Todo.
func (Todo) Edges() []ent.Edge {
	return nil
}

// ステータスで絞り込んだ一覧の取得（ORDER BY created_at）と件数の COUNT の両方で使う
func (Todo) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("status", "created_at"),
	}
}
