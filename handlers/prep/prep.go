// Package prep is Game Prep: the story's big battles with each opponent's
// roster, a level target, and where the user's team stands (spec 12).
package prep

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/pokeapi"
	prepdata "app/support/prep"
)

type prepQuery struct {
	Version string `json:"version"`
	Starter string `json:"starter"`
}

type starterView struct {
	Slug    string
	Label   string
	Checked bool
}

type battleLinkView struct {
	Name     string
	Badge    string
	Location string
	Target   int
	URL      string
}

type indexPage struct {
	Version     string
	Versions    []string
	Available   bool
	Starters    []starterView
	StarterSlug string
	Battles     []battleLinkView
}

type moveView struct {
	Name     string
	Type     string
	Category string
	Power    string
	// Loaded is false when PokeAPI failed; only the name shows.
	Loaded bool
}

type opponentView struct {
	Name        string
	Level       int
	Sprites     string
	Types       []string
	Moves       []moveView
	Weaknesses  []string
	Resistances []string
	Immunities  []string
	// Loaded is false when PokeAPI failed; the card shows the checked-in
	// data only (spec 12, detail 25).
	Loaded bool
}

type memberView struct {
	Name     string
	Level    int
	LevelSet bool
	Short    int
	EditURL  string
}

type showPage struct {
	Version       string
	Versions      []string
	Slug          string
	Name          string
	Badge         string
	Location      string
	Double        bool
	Target        int
	Starters      []starterView
	StarterSlug   string
	NeedsStarter  bool
	Members       []memberView
	TeamsURL      string
	BattleURL     string
	Opponents     []opponentView
	Warning       string
	Prev          *battleLinkView
	Next          *battleLinkView
	IndexURL      string
	HasStarterRow bool
}

// Index lists every battle in story order with its level target
// (spec 12, decisions 7 and 11).
func Index(r *web.Request) *web.Response {
	var query prepQuery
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
			return web.Redirect("/prep").With("error", "Unknown game version.")
		}
		version = choice.DefaultVersion()
	}

	page := indexPage{Version: version, Versions: choice.Versions(version)}
	game, ok := prepdata.Builtin.ForVersion(version)
	if !ok {
		return web.View("prep.index", page)
	}

	starter, _ := game.Starter(query.Starter)
	page.Available = true
	page.Starters = starterViews(game, starter.Slug)
	page.StarterSlug = starter.Slug
	for _, battle := range game.Battles {
		page.Battles = append(page.Battles, battleLink(battle, version, starter))
	}

	return web.View("prep.index", page)
}

// Show is one battle's page: roster, level target, the team comparison and
// the link into Battle Companion (spec 12, details 23 and 25).
func Show(r *web.Request) *web.Response {
	var query prepQuery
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
			return web.Abort(http.StatusNotFound)
		}
		version = choice.DefaultVersion()
	}

	game, ok := prepdata.Builtin.ForVersion(version)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	battle, index, ok := game.Find(r.PathValue("battle"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	starter, _ := game.Starter(query.Starter)

	page := showPage{
		Version:       version,
		Versions:      choice.Versions(version),
		Slug:          battle.Slug,
		Name:          battle.Name,
		Badge:         battle.Badge(),
		Location:      battle.Location,
		Double:        battle.Double,
		Target:        battle.LevelTarget(starter.Type),
		StarterSlug:   starter.Slug,
		HasStarterRow: battle.HasStarterRows(),
		NeedsStarter:  battle.HasStarterRows() && starter.Slug == "",
		TeamsURL:      "/teams?version=" + url.QueryEscape(version),
		BattleURL:     BattleURL(version, battle.Slug, starter.Slug),
		IndexURL:      prepURL("/prep", version, starter.Slug),
	}
	if page.HasStarterRow {
		page.Starters = starterViews(game, starter.Slug)
	}
	if index > 0 {
		prev := battleLink(game.Battles[index-1], version, starter)
		page.Prev = &prev
	}
	if index+1 < len(game.Battles) {
		next := battleLink(game.Battles[index+1], version, starter)
		page.Next = &next
	}

	members, err := activeMembers(r, models.CurrentUser(r).ID, version)
	if err != nil {
		return web.Fail(err)
	}
	for _, member := range members {
		view := memberView{
			Name:    member.Name,
			EditURL: "/teams/" + url.PathEscape(member.Name) + "/edit?version=" + url.QueryEscape(version),
		}
		if member.Level != nil {
			view.LevelSet = true
			view.Level = *member.Level
			view.Short = max(0, page.Target-*member.Level)
		}
		page.Members = append(page.Members, view)
	}

	var upstream error
	for _, member := range battle.Team(starter.Type) {
		view, err := opponent(r, member)
		if err != nil && upstream == nil {
			upstream = err
		}
		page.Opponents = append(page.Opponents, view)
	}
	if upstream != nil {
		page.Warning = upstreamMessage(upstream)
	}

	return web.View("prep.show", page)
}

// opponent loads one roster row's types, sprite, match-ups and moves. On a
// PokeAPI failure it still returns the checked-in name, level and move names
// (spec 12, detail 25).
func opponent(r *web.Request, member prepdata.Member) (opponentView, error) {
	view := opponentView{Name: pokeapi.Capitalize(member.Pokemon), Level: member.Level}
	for _, name := range member.Moves {
		view.Moves = append(view.Moves, moveView{Name: pokeapi.TitleSlug(name)})
	}

	pokemon, damage, err := pokeapi.LookupCached(r, pokeapi.BaseURL(), member.Pokemon)
	if err != nil {
		return view, err
	}
	view.Loaded = true
	view.Name = pokemon.Name
	view.Sprites = pokemon.Sprites
	view.Types = pokemon.Types
	view.Weaknesses = damage.DoubleDamageFrom
	view.Resistances = damage.HalfDamageFrom
	view.Immunities = damage.NoDamageFrom

	for i, name := range member.Moves {
		data, err := pokeapi.MoveCached(r, pokeapi.BaseURL(), name)
		if err != nil {
			return view, err
		}
		move := data.In(pokeapi.BDSPVersionGroup)
		view.Moves[i] = moveView{
			Name:     pokeapi.TitleSlug(name),
			Type:     pokeapi.Capitalize(move.Type),
			Category: pokeapi.Capitalize(move.DamageClass),
			Power:    "—",
			Loaded:   true,
		}
		if move.Power > 0 {
			view.Moves[i].Power = strconv.Itoa(move.Power)
		}
	}

	return view, nil
}

// BattleURL opens Battle Companion with a battle's roster (spec 12,
// decision 12).
func BattleURL(version, battle, starter string) string {
	query := url.Values{"version": {version}, "prep": {battle}}
	if starter != "" {
		query.Set("starter", starter)
	}

	return "/battle?" + query.Encode()
}

func battleLink(battle prepdata.Battle, version string, starter prepdata.Starter) battleLinkView {
	return battleLinkView{
		Name:     battle.Name,
		Badge:    battle.Badge(),
		Location: battle.Location,
		Target:   battle.LevelTarget(starter.Type),
		URL:      prepURL("/prep/"+battle.Slug, version, starter.Slug),
	}
}

// prepURL carries version and starter between the index and battle pages
// (spec 12, detail 21).
func prepURL(path, version, starter string) string {
	query := url.Values{"version": {version}}
	if starter != "" {
		query.Set("starter", starter)
	}

	return path + "?" + query.Encode()
}

func starterViews(game *prepdata.Game, picked string) []starterView {
	views := make([]starterView, 0, len(game.Starters))
	for _, starter := range game.Starters {
		views = append(views, starterView{Slug: starter.Slug, Label: starter.Label, Checked: starter.Slug == picked})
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

// upstreamMessage is Lookup's upstream-failure message (spec 12, detail 25).
func upstreamMessage(err error) string {
	if errors.Is(err, pokeapi.ErrRateLimited) {
		return "PokeAPI is rate-limiting requests. Please try again later."
	}

	return "Could not load Pokémon data right now. Please try again later."
}
