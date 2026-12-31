package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/support/pokeapi"
)

// UserGame marks one game version as owned by a user (spec 08). A user with
// no rows hasn't chosen, and sees every game.
type UserGame struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Version   string    `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (UserGame) TableName() string {
	return "user_games"
}

// OwnedVersions returns the versions the user marked as owned, in allowlist
// order. It is empty when the user hasn't chosen.
func OwnedVersions(ctx context.Context, userID int64) ([]string, error) {
	rows, err := model.Query[UserGame]().WhereEq("user_id", userID).Get(ctx)
	if err != nil {
		return nil, err
	}

	owned := make([]string, 0, len(rows))
	for _, version := range pokeapi.GameVersions {
		if slices.ContainsFunc(rows, func(g UserGame) bool { return g.Version == version }) {
			owned = append(owned, version)
		}
	}

	return owned, nil
}

// SetOwnedVersions replaces the user's owned versions. An empty list clears
// the choice, so the user sees every game again.
func SetOwnedVersions(ctx context.Context, userID int64, versions []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[UserGame]().WhereEq("user_id", userID).Delete(ctx); err != nil {
			return err
		}
		if len(versions) == 0 {
			return nil
		}

		rows := make([]UserGame, 0, len(versions))
		for _, version := range versions {
			rows = append(rows, UserGame{UserID: userID, Version: version})
		}

		return model.CreateMany(ctx, rows)
	})
}

// playedVersions returns the versions where the user has a non-empty active
// team or a memorial. Visiting Teams creates an empty active team, so empty
// teams don't count.
func playedVersions(ctx context.Context, userID int64) ([]string, error) {
	return db.Select[string](ctx,
		"select distinct version from teams where user_id = ? and "+
			"(status = ? or (status = ? and exists (select 1 from team_pokemon where team_pokemon.team_id = teams.id)))",
		userID, TeamEnshrined, TeamActive)
}

// GameChoice is what a game picker may list for one user.
type GameChoice struct {
	// Chosen reports whether the user has marked any owned games.
	Chosen bool
	// Owned holds the marked versions, in allowlist order.
	Owned []string
	// Visible holds the owned and played versions, in allowlist order. It
	// holds every version when the user hasn't chosen.
	Visible []string
	// First is the first owned version in generation order, or "" when the
	// user hasn't chosen.
	First string
}

// GameChoices works out which games the user's pickers list (spec 08,
// decision 2).
func GameChoices(ctx context.Context, userID int64) (GameChoice, error) {
	owned, err := OwnedVersions(ctx, userID)
	if err != nil {
		return GameChoice{}, err
	}
	if len(owned) == 0 {
		return GameChoice{Visible: pokeapi.GameVersions}, nil
	}

	played, err := playedVersions(ctx, userID)
	if err != nil {
		return GameChoice{}, err
	}

	choice := GameChoice{Chosen: true, Owned: owned}
	for _, version := range pokeapi.GameVersions {
		if slices.Contains(owned, version) || slices.Contains(played, version) {
			choice.Visible = append(choice.Visible, version)
		}
	}
	for _, generation := range pokeapi.GameGenerations {
		for _, version := range generation.Versions {
			if choice.First == "" && slices.Contains(owned, version) {
				choice.First = version
			}
		}
	}

	return choice, nil
}

// DefaultVersion is the game a page opens on without ?version=: red, unless
// the user owns games and red isn't one of them (spec 08, decision 8).
func (c GameChoice) DefaultVersion() string {
	if !c.Chosen || slices.Contains(c.Owned, pokeapi.DefaultGameVersion) {
		return pokeapi.DefaultGameVersion
	}

	return c.First
}

// Versions returns the visible versions plus current, if current is an
// allowlisted game that isn't already listed, keeping allowlist order.
func (c GameChoice) Versions(current string) []string {
	if current == "" || slices.Contains(c.Visible, current) {
		return c.Visible
	}

	var versions []string
	for _, version := range pokeapi.GameVersions {
		if version == current || slices.Contains(c.Visible, version) {
			versions = append(versions, version)
		}
	}

	return versions
}

// Generations returns the Teams picker's groups: the visible versions plus
// current, with empty generations dropped (spec 08, decision 7).
func (c GameChoice) Generations(current string) []pokeapi.GameGeneration {
	versions := c.Versions(current)
	var groups []pokeapi.GameGeneration
	for _, generation := range pokeapi.GameGenerations {
		group := pokeapi.GameGeneration{Name: generation.Name}
		for _, version := range generation.Versions {
			if slices.Contains(versions, version) {
				group.Versions = append(group.Versions, version)
			}
		}
		if len(group.Versions) > 0 {
			groups = append(groups, group)
		}
	}

	return groups
}
