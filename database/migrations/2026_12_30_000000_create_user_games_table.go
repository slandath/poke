package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createUserGamesTable stores the games each user owns, so the game pickers
// can list just those (spec 08). No backfill: a user with no rows sees every
// game, as before.
func createUserGamesTable(ctx context.Context) error {
	return schema.Create(ctx, "user_games", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("version")
		table.Timestamps()

		table.Unique("user_id", "version")
	})
}
