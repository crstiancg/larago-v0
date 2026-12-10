package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "tasks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.Morphs("taskable")
		table.String("title")
		table.Text("description").Nullable()
		table.String("status").Default("pending")
		table.String("priority").Default("medium")
		table.Date("due_date").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()

		table.Index("status")
	})
}
