// Package teammembers edits one team member's battle data: level, nature and
// up to 4 moves, for Battle Companion (spec 10, detail 19).
package teammembers

import (
	"errors"
	"slices"
	"sort"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/pokeapi"
)

type versionQuery struct {
	Version string `json:"version"`
}

type option struct {
	Value string
	Label string
}

// slot is one of the 4 move selects.
type slot struct {
	Field   string
	Number  int
	Current string
}

type editPage struct {
	Version   string
	Name      string
	Sprites   string
	Types     []string
	Level     string
	Nature    string
	Slots     []slot
	Natures   []option
	Options   []option
	NotInGame bool
}

// Edit shows the battle data form for a member of the user's active team.
func Edit(r *web.Request) *web.Response {
	version, member, pokemon, failure := load(r)
	if failure != nil {
		return failure
	}

	page := editPage{
		Version: version,
		Name:    member.Name,
		Sprites: pokemon.Sprites,
		Types:   pokemon.Types,
		Natures: natureOptions(),
	}
	if member.Level != nil {
		page.Level = strconv.Itoa(*member.Level)
	}
	if member.Nature != nil {
		page.Nature = *member.Nature
	}
	for i, move := range []*string{member.Move1, member.Move2, member.Move3, member.Move4} {
		current := ""
		if move != nil {
			current = *move
		}
		page.Slots = append(page.Slots, slot{Field: "move" + strconv.Itoa(i+1), Number: i + 1, Current: current})
	}

	learnable := pokeapi.Learnable(pokemon.Learnsets[pokeapi.VersionGroups[version]])
	page.NotInGame = len(learnable) == 0
	page.Options = moveOptions(learnable, member.Moves())

	return web.View("teammembers.edit", page)
}

type updateForm struct {
	Level  int     `json:"level"`
	Nature *string `json:"nature"`
	Move1  *string `json:"move1"`
	Move2  *string `json:"move2"`
	Move3  *string `json:"move3"`
	Move4  *string `json:"move4"`
}

func (f *updateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Level, rule.Required, rule.Between(1, 100)),
		rule.Field(&f.Nature, rule.In(pokeapi.NatureNames()...).Message("Choose a nature from the list.")),
		rule.Field(&f.Move1, rule.Max(100)),
		rule.Field(&f.Move2, rule.Max(100)),
		rule.Field(&f.Move3, rule.Max(100)),
		rule.Field(&f.Move4, rule.Max(100)),
	)
}

// Update saves the member's battle data. A move outside the learnset (or one
// the member already had) or a repeated move fails validation and saves
// nothing (spec 10, detail 19).
func Update(r *web.Request) *web.Response {
	version, member, pokemon, failure := load(r)
	if failure != nil {
		return failure
	}

	form, err := r.Validate[updateForm]()
	if err != nil {
		return web.Fail(err)
	}

	allowed := moveOptions(pokeapi.Learnable(pokemon.Learnsets[pokeapi.VersionGroups[version]]), member.Moves())
	var invalid validation.Errors
	var seen []string
	slots := []*string{form.Move1, form.Move2, form.Move3, form.Move4}
	for i, move := range slots {
		if move == nil {
			continue
		}
		field := "move" + strconv.Itoa(i+1)
		slug := strings.ToLower(strings.TrimSpace(*move))
		switch {
		case !slices.ContainsFunc(allowed, func(o option) bool { return o.Value == slug }):
			invalid.Add(field, "Choose a move "+member.Name+" can learn.")
		case slices.Contains(seen, slug):
			invalid.Add(field, "Pick each move only once.")
		}
		seen = append(seen, slug)
		slots[i] = &slug
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	if err := model.Update(r, &member, db.Values{
		"level":  form.Level,
		"nature": form.Nature,
		"move1":  slots[0],
		"move2":  slots[1],
		"move3":  slots[2],
		"move4":  slots[3],
	}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/teams?version="+version).With("status", "Saved.")
}

// load finds the named member of the user's active team for the requested
// game, with its PokeAPI details. Only games with damage rules use battle
// data, so other games send the user back to Teams.
func load(r *web.Request) (string, models.TeamPokemon, pokeapi.Pokemon, *web.Response) {
	user := models.CurrentUser(r)

	choice, err := models.GameChoices(r, user.ID)
	if err != nil {
		return "", models.TeamPokemon{}, pokeapi.Pokemon{}, web.Fail(err)
	}
	query := versionQuery{Version: choice.DefaultVersion()}
	if err := r.QueryInto(&query); err != nil {
		return "", models.TeamPokemon{}, pokeapi.Pokemon{}, web.Fail(err)
	}
	version := pokeapi.NormalizeVersion(query.Version)
	if version == "" {
		return "", models.TeamPokemon{}, pokeapi.Pokemon{}, web.Redirect("/teams").With("error", "Unknown game version.")
	}
	back := "/teams?version=" + version
	if !pokeapi.DamageModeled(version) {
		return "", models.TeamPokemon{}, pokeapi.Pokemon{}, web.Redirect(back).With("error", "Battle data is only used in Brilliant Diamond and Shining Pearl.")
	}

	team, err := model.Query[models.Team]().
		WhereEq("user_id", user.ID).
		WhereEq("version", version).
		WhereEq("status", models.TeamActive).
		First(r)
	if db.IsNotFound(err) {
		return "", models.TeamPokemon{}, pokeapi.Pokemon{}, web.Redirect(back).With("error", "That Pokémon isn't on your team.")
	}
	if err != nil {
		return "", models.TeamPokemon{}, pokeapi.Pokemon{}, web.Fail(err)
	}

	member, err := model.Query[models.TeamPokemon]().
		WhereEq("team_id", team.ID).
		WhereEq("name", r.PathValue("name")).
		First(r)
	if db.IsNotFound(err) {
		return "", models.TeamPokemon{}, pokeapi.Pokemon{}, web.Redirect(back).With("error", "That Pokémon isn't on your team.")
	}
	if err != nil {
		return "", models.TeamPokemon{}, pokeapi.Pokemon{}, web.Fail(err)
	}

	pokemon, _, err := pokeapi.LookupCached(r, pokeapi.BaseURL(), member.Name)
	if err != nil {
		return "", models.TeamPokemon{}, pokeapi.Pokemon{}, web.Redirect(back).With("error", unavailableMessage(err))
	}

	return version, member, pokemon, nil
}

// moveOptions lists the learnable moves plus any stored move the species
// can't learn (kept after an evolution), sorted by name (spec 10, detail 19).
func moveOptions(learnable, current []string) []option {
	values := slices.Clone(learnable)
	for _, move := range current {
		if !slices.Contains(values, move) {
			values = append(values, move)
		}
	}
	sort.Strings(values)

	options := make([]option, 0, len(values))
	for _, value := range values {
		options = append(options, option{Value: value, Label: pokeapi.TitleSlug(value)})
	}

	return options
}

func natureOptions() []option {
	options := make([]option, 0, len(pokeapi.Natures))
	for _, nature := range pokeapi.Natures {
		label := pokeapi.Capitalize(nature.Name)
		if nature.Up != "" {
			label += " (+" + statLabel(nature.Up) + ", −" + statLabel(nature.Down) + ")"
		}
		options = append(options, option{Value: nature.Name, Label: label})
	}
	sort.Slice(options, func(i, j int) bool { return options[i].Value < options[j].Value })

	return options
}

func statLabel(stat string) string {
	switch stat {
	case "attack":
		return "Atk"
	case "defense":
		return "Def"
	case "special-attack":
		return "SpA"
	case "special-defense":
		return "SpD"
	case "speed":
		return "Spe"
	}

	return stat
}

func unavailableMessage(err error) string {
	if errors.Is(err, pokeapi.ErrRateLimited) {
		return "PokeAPI is rate-limiting requests. Please try again later."
	}

	return "Could not load Pokémon data right now. Please try again later."
}
