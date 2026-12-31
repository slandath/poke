package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addBattleDataToTeamPokemonTable adds the per-member battle data Battle
// Companion reads (spec 10, detail 20). Every column is nullable and nothing
// is backfilled, so existing members start with no battle data.
func addBattleDataToTeamPokemonTable(ctx context.Context) error {
	return schema.Alter(ctx, "team_pokemon", func(table *schema.Blueprint) {
		table.SmallInteger("level").Nullable()
		table.Text("nature").Nullable()
		table.Text("move1").Nullable()
		table.Text("move2").Nullable()
		table.Text("move3").Nullable()
		table.Text("move4").Nullable()
	})
}
