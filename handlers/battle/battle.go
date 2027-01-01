// Package battle is Battle Companion: enter the opponent's party, and each
// opponent gets the team member to send in (spec 10).
package battle

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/pokeapi"
	prepdata "app/support/prep"
)

// partySize is the number of opponent rows on the form (spec 10, decision 3).
const partySize = 6

// battleQuery reads the party form. Blank inputs arrive as null, so the rows
// are pointers (spec 10, detail 18).
type battleQuery struct {
	Version string    `json:"version"`
	P       []*string `json:"p"`
	L       []*string `json:"l"`
	// Prep and Starter open a game prep battle's roster (spec 12,
	// detail 24).
	Prep    string `json:"prep"`
	Starter string `json:"starter"`
}

// rowView is one opponent row of the form.
type rowView struct {
	Index      int
	Number     int
	Name       string
	Level      string
	NameError  string
	LevelError string
}

// opponentView is one opponent's card.
type opponentView struct {
	Name    string
	Types   []string
	Sprites string
	// Pick is the member to send in; empty when there is no pick.
	// PickSprites and PickTypes are its sprite and types, for the card's
	// VS header (spec 14, decision 17 and amendment).
	Pick        string
	PickSprites string
	PickTypes   []string
	Move        string
	Reasons     []string
	NoSafe      bool
}

type memberLink struct {
	Name string
}

type battlePage struct {
	Version   string
	Versions  []string
	Modeled   bool
	Rows      []rowView
	Submitted bool
	Error     string
	Opponents []opponentView
	// NotConsidered lists members without a level or moves (spec 10,
	// decision 6).
	NotConsidered []memberLink
	// NoPicks says the team has nobody to pick from (spec 10, detail 24).
	NoPicks string
	// Prep, Starter and Roster name the game prep battle the party came
	// from (spec 12, detail 24); empty without one.
	Prep    string
	Starter string
	Roster  string
	PrepURL string
}

// opponentRow is a valid row, loaded from PokeAPI.
type opponentRow struct {
	pokemon pokeapi.Pokemon
	damage  pokeapi.DamageRelations
	level   int
	// moves are the game prep roster's checked-in moves, used instead of
	// inferred ones; nil when the row isn't the roster's (spec 12,
	// detail 24).
	moves []string
}

// Index shows the party form and, once a party is entered, one card per
// opponent with the pick.
func Index(r *web.Request) *web.Response {
	var query battleQuery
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
			return web.Redirect("/battle").With("error", "Unknown game version.")
		}
		version = choice.DefaultVersion()
	}

	page := battlePage{
		Version:  version,
		Versions: choice.Versions(version),
		Modeled:  pokeapi.DamageModeled(version),
	}

	roster := prepRoster(version, &query, &page)

	var opponents []opponentRow
	for i := range partySize {
		row := rowView{Index: i, Number: i + 1, Name: strings.TrimSpace(at(query.P, i)), Level: strings.TrimSpace(at(query.L, i))}
		page.Rows = append(page.Rows, row)
		if row.Name == "" {
			continue
		}
		page.Submitted = true

		// Levels only matter where damage is modeled (spec 10, decision 17).
		level, levelOK := parseLevel(row.Level)
		if !page.Modeled {
			level = 0
		} else if !levelOK {
			page.Rows[i].LevelError = "Enter a level from 1 to 100."
		}
		if utf8.RuneCountInString(row.Name) > 100 {
			page.Rows[i].NameError = "Pokémon not found."
			continue
		}
		if page.Error != "" {
			continue
		}

		pokemon, damage, err := pokeapi.LookupCached(r, pokeapi.BaseURL(), row.Name)
		switch {
		case errors.Is(err, pokeapi.ErrNotFound):
			page.Rows[i].NameError = "Pokémon not found."
			continue
		case err != nil:
			page.Error = upstreamMessage(err)
			continue
		}
		if page.Modeled && len(pokemon.Learnsets[pokeapi.VersionGroups[version]]) == 0 {
			page.Rows[i].NameError = pokemon.Name + " isn't in " + pokeapi.GameVersionLabel(version) + "."
			continue
		}
		if page.Rows[i].LevelError != "" {
			continue
		}
		opponent := opponentRow{pokemon: pokemon, damage: damage, level: level}
		if i < len(roster) && strings.EqualFold(row.Name, roster[i].Pokemon) && level == roster[i].Level {
			opponent.moves = roster[i].Moves
		}
		opponents = append(opponents, opponent)
	}

	if page.Error != "" || len(opponents) == 0 {
		return web.View("battle.index", page)
	}

	members, err := activeMembers(r, models.CurrentUser(r).ID, version)
	if err != nil {
		page.Error = "Could not load your team right now. Please try again later."
		return web.View("battle.index", page)
	}

	if page.Modeled {
		err = damagePicks(r, version, members, opponents, &page)
	} else {
		err = typePicks(r, members, opponents, &page)
	}
	if err != nil {
		page.Error = upstreamMessage(err)
		page.Opponents = nil
	}

	return web.View("battle.index", page)
}

// damagePicks fills each opponent's card from the damage calculation
// (spec 10, decisions 9–14).
func damagePicks(r *web.Request, version string, members []models.TeamPokemon, opponents []opponentRow, page *battlePage) error {
	group := pokeapi.VersionGroups[version]
	chart := pokeapi.TypeChart{}

	var team []pokeapi.Battler
	sprites, types := map[string]string{}, map[string][]string{}
	for _, member := range members {
		if !member.HasBattleData() {
			page.NotConsidered = append(page.NotConsidered, memberLink{Name: member.Name})
			continue
		}
		pokemon, _, err := pokeapi.LookupCached(r, pokeapi.BaseURL(), member.Name)
		if err != nil {
			return err
		}
		moves, err := pokeapi.LoadMoves(r, pokeapi.BaseURL(), group, member.Moves())
		if err != nil {
			return err
		}
		nature := ""
		if member.Nature != nil {
			nature = *member.Nature
		}
		if err := pokeapi.LoadTypeChart(r, pokeapi.BaseURL(), chart, pokemon.Types); err != nil {
			return err
		}
		sprites[pokemon.Name], types[pokemon.Name] = pokemon.Sprites, pokemon.Types
		team = append(team, pokeapi.Battler{
			Name:  pokemon.Name,
			Types: pokemon.Types,
			Level: *member.Level,
			Stats: pokeapi.CalcStats(pokemon.Stats, *member.Level, pokeapi.YourIV, nature),
			Moves: moves,
		})
	}
	if len(team) == 0 {
		page.NoPicks = "Add Pokémon to your team and set their level and moves to get picks."
	}

	for _, row := range opponents {
		view := opponentCard(row)
		if len(team) > 0 {
			names := row.moves
			if names == nil {
				names = pokeapi.InferMoves(row.pokemon.Learnsets[group], row.level)
			}
			moves, err := pokeapi.LoadMoves(r, pokeapi.BaseURL(), group, names)
			if err != nil {
				return err
			}
			if err := pokeapi.LoadTypeChart(r, pokeapi.BaseURL(), chart, row.pokemon.Types); err != nil {
				return err
			}
			opponent := pokeapi.Battler{
				Name:  row.pokemon.Name,
				Types: row.pokemon.Types,
				Level: row.level,
				Stats: pokeapi.CalcStats(row.pokemon.Stats, row.level, pokeapi.OpponentIV, ""),
				Moves: moves,
			}

			duels := make([]pokeapi.Duel, 0, len(team))
			for i, member := range team {
				duels = append(duels, pokeapi.Fight(i, member, opponent, chart))
			}
			if pick, safe, ok := pokeapi.Pick(duels); ok {
				view.Pick = pick.Member
				view.PickSprites, view.PickTypes = sprites[pick.Member], types[pick.Member]
				view.Move = pick.Yours.Move
				view.Reasons = pick.Reasons()
				view.NoSafe = !safe
			}
		}
		page.Opponents = append(page.Opponents, view)
	}

	return nil
}

// typePicks gives each opponent Pokédex's combined type-only pick, for games
// without damage rules (spec 10, decision 17).
func typePicks(r *web.Request, members []models.TeamPokemon, opponents []opponentRow, page *battlePage) error {
	matchups := make([]pokeapi.MemberMatchup, 0, len(members))
	sprites, types := map[string]string{}, map[string][]string{}
	for _, member := range members {
		pokemon, damage, err := pokeapi.LookupCached(r, pokeapi.BaseURL(), member.Name)
		if err != nil {
			return err
		}
		sprites[pokemon.Name], types[pokemon.Name] = pokemon.Sprites, pokemon.Types
		matchups = append(matchups, pokeapi.MemberMatchup{Name: pokemon.Name, Types: pokemon.Types, Relations: damage})
	}
	if len(matchups) == 0 {
		page.NoPicks = "Add Pokémon to your team to get picks."
	}

	for _, row := range opponents {
		view := opponentCard(row)
		ranked := pokeapi.RankCombined(pokeapi.Matchup{Types: row.pokemon.Types, Relations: row.damage}, matchups)
		if len(ranked) > 0 {
			view.Pick = ranked[0].Name
			view.PickSprites, view.PickTypes = sprites[ranked[0].Name], types[ranked[0].Name]
			view.Reasons = typeReasons(ranked[0].Reason)
		}
		page.Opponents = append(page.Opponents, view)
	}

	return nil
}

// typeReasons splits a type-only reason line ("Weak to nothing from Rock;
// resists Normal; ….") into one bullet per clause (spec 14, detail 39).
func typeReasons(reason string) []string {
	clauses := strings.Split(strings.TrimSuffix(reason, "."), "; ")
	for i, clause := range clauses {
		clauses[i] = pokeapi.Capitalize(clause)
	}

	return clauses
}

// prepRoster reads the prep parameter: on a game with prep data it returns
// the battle's roster for the starter, and fills an empty party from it
// (spec 12, detail 24). An unknown prep value is ignored.
func prepRoster(version string, query *battleQuery, page *battlePage) []prepdata.Member {
	game, ok := prepdata.Builtin.ForVersion(version)
	if !ok {
		return nil
	}
	battle, _, ok := game.Find(strings.TrimSpace(query.Prep))
	if !ok {
		return nil
	}
	starter, _ := game.Starter(query.Starter)
	roster := battle.Team(starter.Type)
	if len(roster) > partySize {
		roster = roster[:partySize]
	}

	page.Prep, page.Starter, page.Roster = battle.Slug, starter.Slug, battle.Name
	page.PrepURL = "/prep/" + battle.Slug + "?" + prepQuery(version, starter.Slug)

	for i := range partySize {
		if strings.TrimSpace(at(query.P, i)) != "" {
			return roster
		}
	}
	query.P, query.L = nil, nil
	for _, member := range roster {
		name, level := pokeapi.Capitalize(member.Pokemon), strconv.Itoa(member.Level)
		query.P = append(query.P, &name)
		query.L = append(query.L, &level)
	}

	return roster
}

func prepQuery(version, starter string) string {
	query := url.Values{"version": {version}}
	if starter != "" {
		query.Set("starter", starter)
	}

	return query.Encode()
}

func opponentCard(row opponentRow) opponentView {
	return opponentView{
		Name:    row.pokemon.Name,
		Types:   row.pokemon.Types,
		Sprites: row.pokemon.Sprites,
	}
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

func at(values []*string, i int) string {
	if i < len(values) && values[i] != nil {
		return *values[i]
	}

	return ""
}

func parseLevel(text string) (int, bool) {
	level, err := strconv.Atoi(text)
	if err != nil || level < 1 || level > 100 {
		return 0, false
	}

	return level, true
}

func upstreamMessage(err error) string {
	if errors.Is(err, pokeapi.ErrRateLimited) {
		return "PokeAPI is rate-limiting requests. Please try again later."
	}

	return "Could not load Pokémon data right now. Please try again later."
}
