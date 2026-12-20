package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProjectsTable(ctx context.Context) error {
	return schema.Create(ctx, "projects", func(table *schema.Blueprint) {
		table.ID()
		table.Text("name")
		table.BigInteger("user_id").Default(0)
		table.Timestamps()
	})
}
