package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createThreadsTable(ctx context.Context) error {
	return schema.Create(ctx, "threads", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id").Default(0)
		table.BigInteger("chat_id").Default(0)
		table.BigInteger("chat_post_id").Default(0)
		table.Text("title").Nullable()
		table.Text("body").Nullable()
		table.Timestamps()
	})
}
