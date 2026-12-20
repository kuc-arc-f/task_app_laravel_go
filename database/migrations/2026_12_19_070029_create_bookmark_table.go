package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBookmarkTable(ctx context.Context) error {
	return schema.Create(ctx, "bookmark", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id").Default(0)
		table.BigInteger("chat_id").Default(0)
		table.BigInteger("chat_post_id").Default(0)
		table.Timestamps()
	})
}
