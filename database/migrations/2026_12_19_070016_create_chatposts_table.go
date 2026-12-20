package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createChatpostsTable(ctx context.Context) error {
	return schema.Create(ctx, "chat_post", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("chat_id").Default(0)
		table.BigInteger("user_id").Default(0)
		table.Text("title").Nullable()
		table.Text("body").Nullable()
		table.Timestamps()
	})
}
