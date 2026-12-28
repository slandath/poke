package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createSocialAccountsTable stores every provider a user has signed in with, so a
// second provider is found by its own id instead of by email on each sign-in.
// users.provider and users.provider_id stay as they are (not destructive); the
// existing links are copied over.
func createSocialAccountsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "social_accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("provider")
		table.String("provider_id")
		table.Timestamps()

		table.Unique("provider", "provider_id")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, "insert into social_accounts (user_id, provider, provider_id, created_at, updated_at) "+
		"select id, provider, provider_id, now(), now() from users "+
		"where provider is not null and provider_id is not null")

	return err
}
