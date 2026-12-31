package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addCurrentVersionToUsersTable stores each user's current game (spec 11,
// detail 12). It's nullable and not backfilled, so every user starts unset.
func addCurrentVersionToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Text("current_version").Nullable()
	})
}
