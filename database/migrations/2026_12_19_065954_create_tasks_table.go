package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "task_item", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("project_id").Default(0)
		table.BigInteger("user_id").Default(0)
		table.Text("title")
		table.Text("content").Nullable()
		table.BigInteger("complete").Default(0)
		table.BigInteger("start_date").Default(0)
		table.Text("status")
		table.Timestamps()
	})
}
