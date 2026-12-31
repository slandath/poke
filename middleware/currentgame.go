package middleware

import (
	"go.laravel.com/view"
	"go.laravel.com/web"

	"app/models"
	"app/support/guides"
	"app/support/pokeapi"
)

// CurrentGame is what the navbar's current-game control shows (spec 11,
// detail 16).
type CurrentGame struct {
	// Version is the current game, or "" when unset.
	Version string
	// Guide is the current game's guide URL, or "".
	Guide string
	// Chosen reports whether the user has marked owned games, for the
	// "Choose my games…" or "Edit my games…" item.
	Chosen bool
	// Generations are the games that may be current, grouped.
	Generations []pokeapi.GameGeneration
}

// ShareCurrentGame shares the signed-in user's current game and the games
// that may be current, so every page's navbar can show and switch it.
func ShareCurrentGame(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return next(r)
	}

	choice, err := models.GameChoices(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return next(view.Share(r, "currentGame", CurrentGame{
		Version:     choice.Current,
		Guide:       guides.GuideForVersion(choice.Current),
		Chosen:      choice.Chosen,
		Generations: choice.CurrentChoices(),
	}))
}
