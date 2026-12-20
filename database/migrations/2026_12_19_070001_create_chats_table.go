package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createChatsTable(ctx context.Context) error {
	return schema.Create(ctx, "chats", func(table *schema.Blueprint) {
		table.ID()
		table.Text("name")
		table.Text("content").Nullable()
		table.Timestamps()
	})
}
