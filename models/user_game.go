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
// the choice, so the user sees every game again. A non-empty list that leaves
// out the current game clears it in the same transaction, and cleared reports
// that (spec 11, decision 7 and detail 15).
func SetOwnedVersions(ctx context.Context, userID int64, versions []string) (cleared bool, err error) {
	err = db.Transaction(ctx, func(ctx context.Context) error {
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
		if err := model.CreateMany(ctx, rows); err != nil {
			return err
		}

		current, err := storedCurrentVersion(ctx, userID)
		if err != nil || current == "" || slices.Contains(versions, current) {
			return err
		}
		cleared = true

		return SetCurrentVersion(ctx, userID, "")
	})

	return cleared, err
}

// SetCurrentVersion stores the user's current game; "" clears it. Callers
// check CanBeCurrent first.
func SetCurrentVersion(ctx context.Context, userID int64, version string) error {
	var value *string
	if version != "" {
		value = &version
	}
	_, err := model.Query[User]().WhereEq("id", userID).Update(ctx, db.Values{"current_version": value})

	return err
}

func storedCurrentVersion(ctx context.Context, userID int64) (string, error) {
	user, err := model.Query[User]().WhereEq("id", userID).First(ctx)
	if err != nil {
		return "", err
	}
	if user.CurrentVersion == nil {
		return "", nil
	}

	return *user.CurrentVersion, nil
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
	// Current is the user's current game, or "" when unset. A stored value
	// that is no longer allowlisted or owned counts as unset (spec 11,
	// detail 12).
	Current string
}

// GameChoices works out which games the user's pickers list (spec 08,
// decision 2).
func GameChoices(ctx context.Context, userID int64) (GameChoice, error) {
	owned, err := OwnedVersions(ctx, userID)
	if err != nil {
		return GameChoice{}, err
	}
	current, err := storedCurrentVersion(ctx, userID)
	if err != nil {
		return GameChoice{}, err
	}
	if len(owned) == 0 {
		choice := GameChoice{Visible: pokeapi.GameVersions}
		choice.Current = choice.validCurrent(current)

		return choice, nil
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
	choice.Current = choice.validCurrent(current)

	return choice, nil
}

func (c GameChoice) validCurrent(version string) string {
	if version == "" || !c.CanBeCurrent(version) {
		return ""
	}

	return version
}

// CanBeCurrent reports whether version may be the user's current game: an
// allowlisted game the user owns, where a user who hasn't chosen owns every
// game (spec 11, decision 5).
func (c GameChoice) CanBeCurrent(version string) bool {
	if pokeapi.NormalizeVersion(version) != version {
		return false
	}

	return !c.Chosen || slices.Contains(c.Owned, version)
}

// CurrentChoices returns the games that may be current, grouped by
// generation: the owned games, or every game when the user hasn't chosen
// (spec 11, decision 8).
func (c GameChoice) CurrentChoices() []pokeapi.GameGeneration {
	if !c.Chosen {
		return pokeapi.GameGenerations
	}

	var groups []pokeapi.GameGeneration
	for _, generation := range pokeapi.GameGenerations {
		group := pokeapi.GameGeneration{Name: generation.Name}
		for _, version := range generation.Versions {
			if slices.Contains(c.Owned, version) {
				group.Versions = append(group.Versions, version)
			}
		}
		if len(group.Versions) > 0 {
			groups = append(groups, group)
		}
	}

	return groups
}

// DefaultVersion is the game a page opens on without ?version=: the current
// game when one is set (spec 11, detail 14), otherwise red, unless the user
// owns games and red isn't one of them (spec 08, decision 8).
func (c GameChoice) DefaultVersion() string {
	if c.Current != "" {
		return c.Current
	}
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
