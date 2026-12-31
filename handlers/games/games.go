// Package games lets a user choose which games they own, so the game pickers
// list just those (spec 08).
package games

import (
	"slices"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/pokeapi"
)

type indexPage struct {
	Generations []pokeapi.GameGeneration
	Owned       map[string]bool
	AllVersions []string
}

// Index shows every game as a toggle, grouped by generation, with the user's
// owned games checked.
func Index(r *web.Request) *web.Response {
	owned, err := models.OwnedVersions(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	page := indexPage{
		Generations: pokeapi.GameGenerations,
		Owned:       make(map[string]bool, len(owned)),
		AllVersions: pokeapi.GameVersions,
	}
	for _, version := range owned {
		page.Owned[version] = true
	}

	return web.View("games.index", page)
}

type updateForm struct {
	Versions []string `json:"versions"`
}

func (f *updateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Versions,
			rule.Max(len(pokeapi.GameVersions)),
			rule.Each(rule.In(pokeapi.GameVersions...).Message("Choose games from the list.")),
		),
	)
}

// Update replaces the user's owned games with the checked ones. Saving none
// clears the choice, so every game shows again (spec 08, decision 6).
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[updateForm]()
	if err != nil {
		return web.Fail(err)
	}

	var versions []string
	for _, version := range pokeapi.GameVersions {
		if slices.Contains(form.Versions, version) {
			versions = append(versions, version)
		}
	}

	if err := models.SetOwnedVersions(r, models.CurrentUser(r).ID, versions); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/games").With("status", "Saved.")
}
