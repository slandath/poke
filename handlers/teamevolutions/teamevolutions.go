package teamevolutions

import (
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/pokeapi"
)

type evolveForm struct {
	Version string `json:"version"`
	Into    string `json:"into"`
}

func (f *evolveForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required),
		rule.Field(&f.Into, rule.Required, rule.Max(100)),
	)
}

// Store evolves one member of the active team in place: the row keeps its id,
// so the member keeps its place in the roster (spec 09, detail 14).
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[evolveForm]()
	if err != nil {
		return web.Fail(err)
	}

	version := pokeapi.NormalizeVersion(form.Version)
	if version == "" {
		return web.Redirect("/teams").With("error", "Unknown game version.")
	}
	back := "/teams?version=" + version

	user := models.CurrentUser(r)
	team, err := model.Query[models.Team]().
		WhereEq("user_id", user.ID).
		WhereEq("version", version).
		WhereEq("status", models.TeamActive).
		First(r)
	if db.IsNotFound(err) {
		return web.Redirect(back).With("error", "That Pokémon isn't on your team.")
	}
	if err != nil {
		return web.Fail(err)
	}

	members, err := model.Query[models.TeamPokemon]().
		WhereEq("team_id", team.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	member, ok := findMember(members, r.PathValue("name"))
	if !ok {
		return web.Redirect(back).With("error", "That Pokémon isn't on your team.")
	}

	pokemon, _, err := pokeapi.LookupCached(r, pokeapi.BaseURL(), member.Name)
	if err != nil {
		return web.Redirect(back).With("error", unavailableMessage(err))
	}
	evolutions, err := pokeapi.Evolutions(r, pokeapi.BaseURL(), pokemon, version)
	if err != nil {
		return web.Redirect(back).With("error", unavailableMessage(err))
	}

	// Only an option the server computed is accepted, never the posted name
	// alone (spec 09, detail 14).
	into := strings.ToLower(strings.TrimSpace(form.Into))
	if !hasEvolution(evolutions, into) {
		return web.Redirect(back).With("error", "That evolution isn't available.")
	}

	evolved, _, err := pokeapi.LookupCached(r, pokeapi.BaseURL(), into)
	if err != nil {
		return web.Redirect(back).With("error", unavailableMessage(err))
	}
	if onTeam(members, member.ID, evolved.Name) {
		return web.Redirect(back).With("error", evolved.Name+" is already on team.")
	}

	previous := member.Name
	if err := model.Update(r, &member, db.Values{"name": evolved.Name}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(back).With("status", previous+" evolved into "+evolved.Name+".")
}

func findMember(members []models.TeamPokemon, name string) (models.TeamPokemon, bool) {
	for _, member := range members {
		if member.Name == name {
			return member, true
		}
	}

	return models.TeamPokemon{}, false
}

func hasEvolution(evolutions []pokeapi.Evolution, name string) bool {
	for _, evolution := range evolutions {
		if evolution.Name == name {
			return true
		}
	}

	return false
}

// onTeam applies the team's no-duplicates rule, ignoring the member being
// evolved (spec 09, decision 7).
func onTeam(members []models.TeamPokemon, evolvingID int64, name string) bool {
	for _, member := range members {
		if member.ID != evolvingID && strings.EqualFold(member.Name, name) {
			return true
		}
	}

	return false
}

func unavailableMessage(err error) string {
	if errors.Is(err, pokeapi.ErrRateLimited) {
		return "PokeAPI is rate-limiting requests. Please try again later."
	}

	return "Could not load Pokémon data right now. Please try again later."
}
