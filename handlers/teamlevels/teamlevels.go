// Package teamlevels is Level up: a +1 level button on a Teams card
// (spec 13).
package teamlevels

import (
	"net/url"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/pokeapi"
)

// maxLevel is the highest level a Pokémon can reach (spec 13, decision 7).
const maxLevel = 100

type levelForm struct {
	Version string `json:"version"`
}

func (f *levelForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required),
	)
}

// Store adds one level to a member of the user's active team. It is one
// conditional update, so two quick taps make two levels and never pass 100
// (spec 13, detail 10). Each refusal changes nothing (detail 11).
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[levelForm]()
	if err != nil {
		return web.Fail(err)
	}

	version := pokeapi.NormalizeVersion(form.Version)
	if version == "" {
		return web.Redirect("/teams").With("error", "Unknown game version.")
	}
	back := "/teams?version=" + version
	if !pokeapi.DamageModeled(version) {
		return web.Redirect(back).With("error", "Battle data is only used in Brilliant Diamond and Shining Pearl.")
	}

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

	member, err := model.Query[models.TeamPokemon]().
		WhereEq("team_id", team.ID).
		WhereEq("name", r.PathValue("name")).
		First(r)
	if db.IsNotFound(err) {
		return web.Redirect(back).With("error", "That Pokémon isn't on your team.")
	}
	if err != nil {
		return web.Fail(err)
	}

	card := back + "#member-" + member.Name
	if member.Level == nil {
		return web.Redirect("/teams/"+url.PathEscape(member.Name)+"/edit?version="+version).With("error", "Set a level first.")
	}

	updated, err := model.Query[models.TeamPokemon]().
		WhereEq("id", member.ID).
		WhereNotNull("level").
		WhereLt("level", maxLevel).
		Update(r, db.Values{"level": db.Raw("level + ?", 1)})
	if err != nil {
		return web.Fail(err)
	}
	if updated == 0 {
		return web.Redirect(card).With("error", pokeapi.Capitalize(member.Name)+" is already lvl 100.")
	}

	// The new "lvl N" on the card is the feedback: no status alert
	// (spec 13, decision 5).
	return web.Redirect(card)
}
