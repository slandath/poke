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
	// Current is the current game, or "" (spec 11, detail 19).
	Current string
	// CurrentChoices are the games the Current game card offers.
	CurrentChoices []pokeapi.GameGeneration
}

// Index shows every game as a toggle, grouped by generation, with the user's
// owned games checked.
func Index(r *web.Request) *web.Response {
	choice, err := models.GameChoices(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	owned := choice.Owned

	page := indexPage{
		Generations:    pokeapi.GameGenerations,
		Owned:          make(map[string]bool, len(owned)),
		AllVersions:    pokeapi.GameVersions,
		Current:        choice.Current,
		CurrentChoices: choice.CurrentChoices(),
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

	cleared, err := models.SetOwnedVersions(r, models.CurrentUser(r).ID, versions)
	if err != nil {
		return web.Fail(err)
	}
	if cleared {
		return web.Redirect("/games").With("status", "Saved. Your current game was cleared.")
	}

	return web.Redirect("/games").With("status", "Saved.")
}

type currentForm struct {
	Version string `json:"version"`
}

// UpdateCurrent sets the user's current game, from the navbar dropdown, the
// Teams button or My games, and always opens its team (spec 11, detail 13).
func UpdateCurrent(r *web.Request) *web.Response {
	form, err := r.Validate[currentForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	choice, err := models.GameChoices(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	version := pokeapi.NormalizeVersion(form.Version)
	if version == "" || !choice.CanBeCurrent(version) {
		return web.Redirect("/games").With("error", "You can only set a game you own as current.")
	}

	if err := models.SetCurrentVersion(r, user.ID, version); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/teams?version="+version).With("status", pokeapi.GameVersionLabel(version)+" is now your current game.")
}

// DestroyCurrent clears the current game without changing owned games
// (spec 11, decision 11).
func DestroyCurrent(r *web.Request) *web.Response {
	if err := models.SetCurrentVersion(r, models.CurrentUser(r).ID, ""); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/teams").With("status", "Current game cleared.")
}
