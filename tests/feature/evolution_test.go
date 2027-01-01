package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

// Evolution fixtures follow PokeAPI's shapes (spec 09, detail 20). Every
// Pokemon is Normal type so one type stub covers the match-ups. Patterns match
// anywhere in the URL, so a form (vulpix-alola) is stubbed before its base
// name (vulpix).

func stubMon(fake *httpclienttest.Fake, name, species string, isDefault bool) {
	fake.Respond("pokeapi.co/api/v2/pokemon/"+name, httpclienttest.JSON(map[string]any{
		"name":       name,
		"is_default": isDefault,
		"species":    map[string]any{"name": species},
		"types":      []map[string]any{{"slot": 1, "type": map[string]any{"name": "normal"}}},
		"sprites":    map[string]any{"front_default": "https://example.com/" + name + ".png"},
	}))
}

// stubSpecies registers a species; the first variety is the default.
func stubSpecies(fake *httpclienttest.Fake, name, generation, chainID string, varieties ...string) {
	if len(varieties) == 0 {
		varieties = []string{name}
	}
	list := make([]map[string]any, 0, len(varieties))
	for i, variety := range varieties {
		list = append(list, map[string]any{"is_default": i == 0, "pokemon": map[string]any{"name": variety}})
	}
	fake.Respond("pokeapi.co/api/v2/pokemon-species/"+name, httpclienttest.JSON(map[string]any{
		"name":            name,
		"generation":      map[string]any{"name": "generation-" + generation},
		"evolution_chain": map[string]any{"url": "https://pokeapi.co/api/v2/evolution-chain/" + chainID + "/"},
		"varieties":       list,
	}))
}

func stubChain(fake *httpclienttest.Fake, id string, chain map[string]any) {
	fake.Respond("pokeapi.co/api/v2/evolution-chain/"+id, httpclienttest.JSON(map[string]any{"id": id, "chain": chain}))
}

func link(species string, details []map[string]any, next ...map[string]any) map[string]any {
	if details == nil {
		details = []map[string]any{}
	}
	if next == nil {
		next = []map[string]any{}
	}
	return map[string]any{
		"species":           map[string]any{"name": species},
		"evolution_details": details,
		"evolves_to":        next,
	}
}

func detail(group, trigger string, extra map[string]any) map[string]any {
	out := map[string]any{
		"version_group": map[string]any{"name": group},
		"trigger":       map[string]any{"name": trigger},
		"item":          nil,
		"min_level":     nil,
		"time_of_day":   "",
		"gender":        nil,
	}
	for key, value := range extra {
		out[key] = value
	}
	return out
}

func named(name string) map[string]any {
	return map[string]any{"name": name}
}

func evolutionFake(client *laraveltest.Client) *httpclienttest.Fake {
	fake := lookupFake(client)
	stubType(fake, "normal", []string{"fighting"}, nil, []string{"ghost"})
	return fake
}

// stubBulbasaurLine registers Bulbasaur → Ivysaur (Lv 16) → Venusaur (Lv 32).
func stubBulbasaurLine(fake *httpclienttest.Fake) {
	for _, name := range []string{"bulbasaur", "ivysaur", "venusaur"} {
		stubMon(fake, name, name, true)
		stubSpecies(fake, name, "i", "1")
	}
	stubChain(fake, "1", link("bulbasaur", nil,
		link("ivysaur", []map[string]any{detail("red-blue", "level-up", map[string]any{"min_level": 16})},
			link("venusaur", []map[string]any{detail("red-blue", "level-up", map[string]any{"min_level": 32})}),
		),
	))
}

func stubTauros(fake *httpclienttest.Fake) {
	stubMon(fake, "tauros", "tauros", true)
	stubSpecies(fake, "tauros", "i", "57")
	stubChain(fake, "57", link("tauros", nil))
}

func stubEeveeLine(fake *httpclienttest.Fake) {
	stubMon(fake, "eevee", "eevee", true)
	stubSpecies(fake, "eevee", "i", "67")
	for name, generation := range map[string]string{
		"vaporeon": "i", "jolteon": "i", "flareon": "i", "espeon": "ii", "umbreon": "ii",
		"leafeon": "iv", "glaceon": "iv", "sylveon": "vi",
	} {
		stubSpecies(fake, name, generation, "67")
	}
	stone := func(item string) []map[string]any {
		return []map[string]any{detail("red-blue", "use-item", map[string]any{"item": named(item)})}
	}
	friendship := func(time string) []map[string]any {
		return []map[string]any{detail("gold-silver", "level-up", map[string]any{"min_happiness": 160, "time_of_day": time})}
	}
	stubChain(fake, "67", link("eevee", nil,
		link("vaporeon", stone("water-stone")),
		link("jolteon", stone("thunder-stone")),
		link("flareon", stone("fire-stone")),
		link("espeon", friendship("day")),
		link("umbreon", friendship("night")),
		link("leafeon", []map[string]any{detail("diamond-pearl", "level-up", map[string]any{"location": named("eterna-forest")})}),
		link("glaceon", []map[string]any{detail("diamond-pearl", "level-up", map[string]any{"location": named("snowpoint-temple")})}),
		link("sylveon", []map[string]any{detail("x-y", "level-up", map[string]any{"min_affection": 2})}),
	))
}

func stubGolbatLine(fake *httpclienttest.Fake) {
	stubMon(fake, "golbat", "golbat", true)
	stubSpecies(fake, "golbat", "i", "17")
	stubSpecies(fake, "crobat", "ii", "17")
	stubChain(fake, "17", link("zubat", nil,
		link("golbat", []map[string]any{detail("red-blue", "level-up", map[string]any{"min_level": 22})},
			link("crobat", []map[string]any{detail("gold-silver", "level-up", map[string]any{"min_happiness": 220})}),
		),
	))
}

func evolveForm(version, into string) url.Values {
	return url.Values{"version": {version}, "into": {into}}
}

func memberNamesInOrder(t *testing.T, client *laraveltest.Client, teamID int64) []string {
	t.Helper()
	members, err := model.Query[models.TeamPokemon]().WhereEq("team_id", teamID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatalf("loading members: %v", err)
	}
	names := make([]string, 0, len(members))
	for _, member := range members {
		names = append(names, member.Name)
	}
	return names
}

func TestPeopleCanEvolveATeamMemberInPlace(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := evolutionFake(client)
	stubBulbasaurLine(fake)
	stubTauros(fake)
	team := seedTeam(t, client, user, "firered", "Bulbasaur", "Tauros")

	signedIn := client.ActingAs(user)
	signedIn.Get("/teams?version=firered").AssertOK().
		AssertSee(`aria-label="Evolve"`).
		AssertSee(`<form method="POST" action="/teams/Bulbasaur/evolution" class="dropdown-menu dropdown-menu-end">`).
		AssertSee(`<button type="submit" class="dropdown-item" name="into" value="ivysaur">Ivysaur <span class="small text-body-secondary">· Level 16</span></button>`).
		AssertDontSee(`value="venusaur"`).
		AssertDontSee(`action="/teams/Tauros/evolution"`)

	signedIn.Post("/teams/Bulbasaur/evolution", evolveForm("firered", "ivysaur")).
		AssertRedirect("/teams?version=firered").
		AssertSee("Bulbasaur evolved into Ivysaur.").
		AssertSee(`value="venusaur">Venusaur <span class="small text-body-secondary">· Level 32</span>`)

	if got := memberNamesInOrder(t, client, team.ID); len(got) != 2 || got[0] != "Ivysaur" || got[1] != "Tauros" {
		t.Fatalf("members = %v, want [Ivysaur Tauros]", got)
	}
}

func TestEvolveListsOnlyEvolutionsInTheTeamsGame(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := evolutionFake(client)
	stubEeveeLine(fake)
	stubGolbatLine(fake)
	stubBulbasaurLine(fake)
	seedTeam(t, client, user, "firered", "Eevee", "Golbat", "Venusaur")
	seedTeam(t, client, user, "red", "Eevee", "Golbat")

	signedIn := client.ActingAs(user)
	firered := signedIn.Get("/teams?version=firered").AssertOK()
	firered.AssertSeeInOrder(
		`value="vaporeon">Vaporeon <span class="small text-body-secondary">· Water Stone</span>`,
		`value="jolteon">Jolteon <span class="small text-body-secondary">· Thunder Stone</span>`,
		`value="flareon">Flareon <span class="small text-body-secondary">· Fire Stone</span>`,
		`value="espeon">Espeon <span class="small text-body-secondary">· Friendship, day</span>`,
		`value="umbreon">Umbreon <span class="small text-body-secondary">· Friendship, night</span>`,
	)
	firered.AssertDontSee(`value="leafeon"`).AssertDontSee(`value="glaceon"`).AssertDontSee(`value="sylveon"`)
	firered.AssertSee(`value="crobat">Crobat <span class="small text-body-secondary">· Friendship</span>`)
	firered.AssertDontSee(`action="/teams/Venusaur/evolution"`)

	red := signedIn.Get("/teams?version=red").AssertOK()
	red.AssertSee(`value="vaporeon"`).AssertSee(`value="jolteon"`).AssertSee(`value="flareon"`)
	red.AssertDontSee(`value="espeon"`).AssertDontSee(`value="umbreon"`)
	red.AssertDontSee(`action="/teams/Golbat/evolution"`)
}

func TestEvolvingIntoATeammateIsBlocked(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := evolutionFake(client)
	stubBulbasaurLine(fake)
	team := seedTeam(t, client, user, "firered", "Bulbasaur", "Ivysaur")

	signedIn := client.ActingAs(user)
	signedIn.Get("/teams?version=firered").AssertOK().AssertSee(`value="ivysaur"`)
	signedIn.Post("/teams/Bulbasaur/evolution", evolveForm("firered", "ivysaur")).
		AssertRedirect("/teams?version=firered").
		AssertSee("Ivysaur is already on team.")
	if got := memberNamesInOrder(t, client, team.ID); len(got) != 2 || got[0] != "Bulbasaur" || got[1] != "Ivysaur" {
		t.Fatalf("members = %v, want [Bulbasaur Ivysaur]", got)
	}
}

func TestForgedEvolutionsChangeNothing(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := evolutionFake(client)
	stubBulbasaurLine(fake)
	team := seedTeam(t, client, user, "firered", "Bulbasaur")

	signedIn := client.ActingAs(user)
	signedIn.Post("/teams/Bulbasaur/evolution", evolveForm("firered", "venusaur")).
		AssertRedirect("/teams?version=firered").
		AssertSee("That evolution isn&#39;t available.")

	signedIn.Post("/teams/Charmander/evolution", evolveForm("firered", "charmeleon")).
		AssertRedirect("/teams?version=firered").
		AssertSee("That Pokémon isn&#39;t on your team.")

	signedIn.Post("/teams/Bulbasaur/evolution", evolveForm("bogus", "ivysaur")).
		AssertRedirect("/teams").
		AssertSee("Unknown game version.")

	if got := memberNamesInOrder(t, client, team.ID); len(got) != 1 || got[0] != "Bulbasaur" {
		t.Fatalf("members = %v, want [Bulbasaur]", got)
	}
}

func TestGuestsCannotEvolve(t *testing.T) {
	client := tests.New(t)

	client.Post("/teams/Bulbasaur/evolution", evolveForm("firered", "ivysaur")).AssertRedirect("/login")
}

func TestAlternateFormsEvolveIntoTheirOwnForm(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := evolutionFake(client)
	stubMon(fake, "vulpix-alola", "vulpix", false)
	stubMon(fake, "ninetales-alola", "ninetales", false)
	stubSpecies(fake, "vulpix", "i", "26", "vulpix", "vulpix-alola")
	stubSpecies(fake, "ninetales", "i", "26", "ninetales", "ninetales-alola")
	stubChain(fake, "26", link("vulpix", nil,
		link("ninetales", []map[string]any{
			detail("red-blue", "use-item", map[string]any{"item": named("fire-stone")}),
			detail("sun-moon", "use-item", map[string]any{
				"item":                  named("ice-stone"),
				"required_pokemon_form": named("vulpix-alola"),
				"evolved_pokemon_form":  named("ninetales-alola"),
			}),
		}),
	))
	stubMon(fake, "pikachu-rock-star", "pikachu", false)
	stubSpecies(fake, "pikachu", "i", "10", "pikachu", "pikachu-rock-star")
	stubSpecies(fake, "raichu", "i", "10", "raichu", "raichu-alola")
	stubChain(fake, "10", link("pikachu", nil,
		link("raichu", []map[string]any{detail("red-blue", "use-item", map[string]any{
			"item":                  named("thunder-stone"),
			"required_pokemon_form": named("pikachu"),
		})}),
	))
	team := seedTeam(t, client, user, "sun", "Vulpix-alola", "Pikachu-rock-star")

	signedIn := client.ActingAs(user)
	signedIn.Get("/teams?version=sun").AssertOK().
		AssertSee(`value="ninetales-alola">Ninetales-alola <span class="small text-body-secondary">· Ice Stone</span>`).
		AssertDontSee(`action="/teams/Pikachu-rock-star/evolution"`)

	signedIn.Post("/teams/Vulpix-alola/evolution", evolveForm("sun", "ninetales-alola")).
		AssertRedirect("/teams?version=sun")
	if got := memberNamesInOrder(t, client, team.ID); len(got) != 2 || got[0] != "Ninetales-alola" {
		t.Fatalf("members = %v, want Ninetales-alola first", got)
	}
}

func TestEvolveIsHiddenWhenEvolutionDataFails(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := evolutionFake(client)
	stubMon(fake, "bulbasaur", "bulbasaur", true)
	fake.Respond("pokeapi.co/api/v2/pokemon-species/bulbasaur", httpclienttest.Status(500))
	seedTeam(t, client, user, "firered", "Bulbasaur")

	signedIn := client.ActingAs(user)
	signedIn.Get("/teams?version=firered").AssertOK().
		AssertSee("Bulbasaur").
		AssertDontSee(`aria-label="Evolve"`).
		AssertDontSee("Could not load Pokémon data")

	signedIn.Get("/pokedex?name=bulbasaur&version=firered").AssertOK().
		AssertSee("Bulbasaur").
		AssertDontSee(`id="pokedex-evolution"`)
}

func TestLookupShowsTheEvolutionFamily(t *testing.T) {
	client := signedInClient(t)
	fake := evolutionFake(client)
	stubBulbasaurLine(fake)
	stubTauros(fake)

	client.Get("/pokedex?name=ivysaur&version=firered").AssertOK().
		AssertSee(`<button class="accordion-button collapsed" type="button" data-bs-toggle="collapse" data-bs-target="#pokedex-evolution" aria-expanded="false" aria-controls="pokedex-evolution">Evolution</button>`).
		AssertSee(`<div id="pokedex-evolution" class="accordion-collapse collapse">`).
		AssertDontSee("text-uppercase").
		AssertSeeInOrder(
			`<a href="/pokedex?name=bulbasaur&amp;version=firered" class="list-group-item list-group-item-action">`,
			`<span class="fw-semibold">Bulbasaur</span>`,
			`<a href="/pokedex?name=ivysaur&amp;version=firered" class="list-group-item list-group-item-action active" aria-current="true">`,
			`<span class="fw-semibold">Ivysaur</span> <span class="small">from Bulbasaur · Level 16</span>`,
			`<a href="/pokedex?name=venusaur&amp;version=firered" class="list-group-item list-group-item-action">`,
			`<span class="fw-semibold">Venusaur</span> <span class="small text-body-secondary">from Ivysaur · Level 32</span>`,
		)

	client.Get("/pokedex?name=tauros&version=firered").AssertOK().
		AssertSee("Doesn't evolve in FireRed.")
}

func TestEvolvingNeverChangesAnotherUsersTeam(t *testing.T) {
	client := tests.New(t)
	owner := createUser(t, client, nil)
	other := createUser(t, client, nil)
	fake := evolutionFake(client)
	stubBulbasaurLine(fake)
	seedTeam(t, client, owner, "firered", "Bulbasaur")
	otherTeam := seedTeam(t, client, other, "firered", "Bulbasaur")

	client.ActingAs(owner).Post("/teams/Bulbasaur/evolution", evolveForm("firered", "ivysaur")).
		AssertRedirect("/teams?version=firered")

	client.AssertDatabaseHas("team_pokemon", db.Values{"team_id": otherTeam.ID, "name": "Bulbasaur"})
	client.AssertDatabaseMissing("team_pokemon", db.Values{"team_id": otherTeam.ID, "name": "Ivysaur"})
}
