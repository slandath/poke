package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/battle"
	"app/handlers/games"
	"app/handlers/guides"
	"app/handlers/halloffame"
	"app/handlers/pokedex"
	"app/handlers/prep"
	"app/handlers/sessions"
	"app/handlers/sociallogin"
	"app/handlers/teamenshrines"
	"app/handlers/teamevolutions"
	"app/handlers/teamlevels"
	"app/handlers/teammembers"
	"app/handlers/teams"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
	})

	// OAuth stays public. Signed out, it signs in; signed in, it connects
	// another provider to the account (spec 04, amendment 2026-12-30).
	route.Get("/auth/{provider}/redirect", sociallogin.Redirect)
	route.Get("/auth/{provider}/callback", sociallogin.Callback)

	// Every page except login, OAuth and /up requires sign-in (spec 04).
	// A new public page is a stop-list change: it needs owner approval.
	signedIn := route.Middleware(auth.Authenticate{})
	signedIn.Get("/", welcome.Show)
	signedIn.Get("/pokedex", pokedex.Index).Name("pokedex.index")
	signedIn.Get("/battle", battle.Index).Name("battle.index")
	signedIn.Get("/prep", prep.Index).Name("prep.index")
	signedIn.Get("/prep/{battle}", prep.Show).Name("prep.show")
	signedIn.Get("/guides", guides.Index).Name("guides.index")
	signedIn.Get("/guides/{guide}", guides.Show).Name("guides.show")
	signedIn.Get("/guides/{guide}/{page...}", guides.ShowPage).Name("guides.page")
	signedIn.Post("/logout", sessions.Destroy).Name("logout")
	signedIn.Get("/teams", teams.Index).Name("teams.index")
	signedIn.Post("/teams", teams.Store).Name("teams.store")
	signedIn.Delete("/teams/{name}", teams.Destroy).Name("teams.destroy")
	signedIn.Get("/teams/{name}/edit", teammembers.Edit).Name("teams.edit")
	signedIn.Put("/teams/{name}", teammembers.Update).Name("teams.update")
	signedIn.Post("/teams/enshrine", teamenshrines.Store).Name("teams.enshrine")
	signedIn.Post("/teams/{name}/evolution", teamevolutions.Store).Name("teams.evolve")
	signedIn.Post("/teams/{name}/level", teamlevels.Store).Name("teams.level")
	signedIn.Get("/hall-of-fame", halloffame.Index).Name("hall-of-fame.index")
	signedIn.Get("/games", games.Index).Name("games.index")
	signedIn.Put("/games", games.Update).Name("games.update")
	signedIn.Put("/games/current", games.UpdateCurrent).Name("games.current.update")
	signedIn.Delete("/games/current", games.DestroyCurrent).Name("games.current.destroy")
	signedIn.Delete("/hall-of-fame/{id}", halloffame.Destroy).Name("hall-of-fame.destroy")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
