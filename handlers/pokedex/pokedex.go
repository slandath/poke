package pokedex

import (
	"errors"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/pokeapi"
)

type recommendationView struct {
	Name   string
	Reason string
}

type rankingView struct {
	Title   string
	Winner  recommendationView
	Entries []recommendationView
}

type pokemonView struct {
	Name        string
	Types       []string
	Sprites     string
	Weaknesses  []string
	Resistances []string
	Immunities  []string
}

// familyStageView is one stage of the Evolution section (spec 09, detail 19).
type familyStageView struct {
	Value   string
	Name    string
	From    string
	Hint    string
	Current bool
}

type pokedexPage struct {
	Version             string
	Versions            []string
	Name                string
	Error               string
	Pokemon             *pokemonView
	OpponentName        string
	OpponentTypes       []string
	RecommendationError string
	NoTeamMessage       string
	Rankings            []rankingView
	// Family is the evolution family in the selected game; nil leaves the
	// Evolution section out (PokeAPI failed, or not in this game).
	Family []familyStageView
}

type pokedexQuery struct {
	Version string `json:"version"`
	Name    string `json:"name"`
}

func Index(r *web.Request) *web.Response {
	var query pokedexQuery
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}

	choice, err := models.GameChoices(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	version := pokeapi.NormalizeVersion(query.Version)
	if version == "" {
		if strings.TrimSpace(query.Version) != "" {
			return web.Redirect("/pokedex").With("error", "Unknown game version.")
		}
		version = choice.DefaultVersion()
	}

	name := strings.TrimSpace(query.Name)
	page := pokedexPage{
		Version:  version,
		Versions: choice.Versions(version),
		Name:     name,
	}
	if name == "" {
		return web.View("pokedex.index", page)
	}
	if utf8.RuneCountInString(name) > 100 {
		page.Error = "Pokémon not found."
		return web.View("pokedex.index", page)
	}

	pokemon, damage, err := pokeapi.LookupCached(r, pokeapi.BaseURL(), name)
	if err != nil {
		page.Error = pokemonErrorMessage(err)
		return web.View("pokedex.index", page)
	}

	page.OpponentName = pokemon.Name
	page.OpponentTypes = pokemon.Types
	page.Pokemon = &pokemonView{
		Name:        pokemon.Name,
		Types:       pokemon.Types,
		Sprites:     pokemon.Sprites,
		Weaknesses:  damage.DoubleDamageFrom,
		Resistances: damage.HalfDamageFrom,
		Immunities:  damage.NoDamageFrom,
	}

	page.Family = familyViews(r, pokemon, version)

	loadRecommendations(r, version, pokeapi.Matchup{Types: pokemon.Types, Relations: damage}, &page)

	return web.View("pokedex.index", page)
}

// loadRecommendations fills the three rankings from the signed-in user's
// active team for the selected game. An empty team keeps the lookup result and
// sees a prompt instead of picks. The route requires sign-in, so user is set.
func loadRecommendations(r *web.Request, version string, opponent pokeapi.Matchup, page *pokedexPage) {
	user := models.CurrentUser(r)
	if user == nil {
		return
	}

	members, err := activeMembers(r, user.ID, version)
	if err != nil {
		page.RecommendationError = "Could not load your team right now. Team recommendations are unavailable. Please try again later."
		return
	}
	if len(members) == 0 {
		page.NoTeamMessage = "Add to your team to get picks."
		return
	}

	matchups := make([]pokeapi.MemberMatchup, 0, len(members))
	for _, member := range members {
		pokemon, damage, err := pokeapi.LookupCached(r, pokeapi.BaseURL(), member.Name)
		if err != nil {
			page.RecommendationError = recommendationsErrorMessage(err)
			return
		}
		matchups = append(matchups, pokeapi.MemberMatchup{
			Name:      pokemon.Name,
			Types:     pokemon.Types,
			Relations: damage,
		})
	}

	page.Rankings = buildRankings(opponent, matchups)
}

// familyViews loads the Evolution section, or nil when PokeAPI fails
// (spec 09, decision 10).
func familyViews(r *web.Request, pokemon pokeapi.Pokemon, version string) []familyStageView {
	stages, err := pokeapi.Family(r, pokeapi.BaseURL(), pokemon, version)
	if err != nil {
		return nil
	}

	views := make([]familyStageView, 0, len(stages))
	for _, stage := range stages {
		views = append(views, familyStageView{
			Value:   stage.Name,
			Name:    pokeapi.Capitalize(stage.Name),
			From:    pokeapi.Capitalize(stage.From),
			Hint:    stage.Hint,
			Current: stage.Current,
		})
	}

	return views
}

func activeMembers(r *web.Request, userID int64, version string) ([]models.TeamPokemon, error) {
	team, err := model.Query[models.Team]().
		WhereEq("user_id", userID).
		WhereEq("version", version).
		WhereEq("status", models.TeamActive).
		First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return model.Query[models.TeamPokemon]().
		WhereEq("team_id", team.ID).
		OrderBy("id").
		Get(r)
}

func buildRankings(opponent pokeapi.Matchup, members []pokeapi.MemberMatchup) []rankingView {
	return []rankingView{
		newRanking("Defense-first", pokeapi.RankDefense(opponent, members)),
		newRanking("Offense-first", pokeapi.RankOffense(opponent, members)),
		newRanking("Combined", pokeapi.RankCombined(opponent, members)),
	}
}

func newRanking(title string, ranked []pokeapi.Recommendation) rankingView {
	view := rankingView{Title: title}
	for i, rec := range ranked {
		entry := recommendationView{Name: rec.Name, Reason: rec.Reason}
		if i == 0 {
			view.Winner = entry
		}
		view.Entries = append(view.Entries, entry)
	}

	return view
}

func pokemonErrorMessage(err error) string {
	switch {
	case errors.Is(err, pokeapi.ErrNotFound):
		return "Pokémon not found."
	case errors.Is(err, pokeapi.ErrRateLimited):
		return "PokeAPI is rate-limiting requests. Please try again later."
	default:
		return "Could not load Pokémon data right now. Please try again later."
	}
}

func recommendationsErrorMessage(err error) string {
	if errors.Is(err, pokeapi.ErrRateLimited) {
		return "PokeAPI is rate-limiting requests. Team recommendations are unavailable right now. Please try again later."
	}

	return "Could not load Pokémon data for your team right now. Team recommendations are unavailable. Please try again later."
}
