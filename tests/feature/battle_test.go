package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

// Battle Companion fixtures (spec 10). Every Pokémon has base 50 in every
// stat except where a speed is given, so the stats work out by hand:
//
//   Lv 20, IV 0 (yours):  HP 50, others 25.
//   Lv 20, IV 31 (theirs): HP 56, others 31.
//   Lv 15, IV 31: HP 44, others 24.   Lv 18, IV 31: HP 51, others 28.
//
// Piplup (base speed 60) has speed 29 at Lv 20 and Geodude (base speed 20)
// has 13.

const bdsp = "brilliant-diamond-shining-pearl"

type learned struct {
	move   string
	method string
	level  int
	order  int
}

func levelUp(move string, level int) learned { return learned{move, "level-up", level, 0} }
func machine(move string) learned            { return learned{move, "machine", 0, 0} }

func stubBattleMon(fake *httpclienttest.Fake, name string, types []string, speed int, learnset ...learned) {
	slots := make([]map[string]any, 0, len(types))
	for i, typeName := range types {
		slots = append(slots, map[string]any{"slot": i + 1, "type": map[string]any{"name": typeName}})
	}
	stats := make([]map[string]any, 0, 6)
	for _, stat := range []string{"hp", "attack", "defense", "special-attack", "special-defense", "speed"} {
		base := 50
		if stat == "speed" {
			base = speed
		}
		stats = append(stats, map[string]any{"base_stat": base, "stat": map[string]any{"name": stat}})
	}
	moves := make([]map[string]any, 0, len(learnset))
	for _, entry := range learnset {
		var order any
		if entry.order > 0 {
			order = entry.order
		}
		moves = append(moves, map[string]any{
			"move": map[string]any{"name": entry.move},
			"version_group_details": []map[string]any{{
				"level_learned_at":  entry.level,
				"move_learn_method": map[string]any{"name": entry.method},
				"order":             order,
				"version_group":     map[string]any{"name": bdsp},
			}},
		})
	}
	fake.Respond("pokeapi.co/api/v2/pokemon/"+name, httpclienttest.JSON(map[string]any{
		"name":       name,
		"is_default": true,
		"species":    map[string]any{"name": name},
		"types":      slots,
		"sprites":    map[string]any{"front_default": "https://example.com/" + name + ".png"},
		"stats":      stats,
		"moves":      moves,
	}))
}

func stubMove(fake *httpclienttest.Fake, name, typeName, class string, power int, meta map[string]any) {
	var p any
	if power > 0 {
		p = power
	}
	if meta == nil {
		meta = map[string]any{"min_hits": nil, "category": map[string]any{"name": "damage"}}
	}
	fake.Respond("pokeapi.co/api/v2/move/"+name, httpclienttest.JSON(map[string]any{
		"name":         name,
		"power":        p,
		"type":         map[string]any{"name": typeName},
		"damage_class": map[string]any{"name": class},
		"meta":         meta,
		"past_values":  []any{},
	}))
}

// stubBattleWorld registers the type chart, moves and Pokémon the battle
// tests use.
func stubBattleWorld(fake *httpclienttest.Fake) {
	stubType(fake, "water", []string{"electric", "grass"}, []string{"steel", "fire", "water", "ice"}, nil)
	stubType(fake, "rock", []string{"water", "grass", "fighting", "ground", "steel"}, []string{"normal", "fire", "poison", "flying"}, nil)
	stubType(fake, "ground", []string{"water", "grass", "ice"}, []string{"poison", "rock"}, []string{"electric"})
	stubType(fake, "fire", []string{"water", "ground", "rock"}, []string{"fire", "grass", "ice", "bug", "steel", "fairy"}, nil)
	stubType(fake, "normal", []string{"fighting"}, nil, []string{"ghost"})
	stubType(fake, "flying", []string{"electric", "ice", "rock"}, []string{"grass", "fighting", "bug"}, []string{"ground"})
	stubType(fake, "ghost", []string{"ghost", "dark"}, []string{"poison", "bug"}, []string{"normal", "fighting"})
	stubType(fake, "poison", []string{"ground", "psychic"}, []string{"fighting", "poison", "bug", "grass", "fairy"}, nil)
	stubType(fake, "grass", []string{"fire", "ice", "poison", "flying", "bug"}, []string{"water", "electric", "grass", "ground"}, nil)

	stubMove(fake, "surf", "water", "special", 90, nil)
	stubMove(fake, "tackle", "normal", "physical", 40, nil)
	stubMove(fake, "rock-throw", "rock", "physical", 50, nil)
	stubMove(fake, "fissure", "ground", "physical", 0, map[string]any{"min_hits": nil, "category": map[string]any{"name": "ohko"}})
	stubMove(fake, "ember", "fire", "special", 40, nil)
	stubMove(fake, "quick-attack", "normal", "physical", 40, nil)
	stubMove(fake, "growl", "normal", "status", 0, map[string]any{"min_hits": nil, "category": map[string]any{"name": "net-good-stats"}})
	stubMove(fake, "lick", "ghost", "physical", 30, nil)
	stubMove(fake, "night-shade", "ghost", "special", 0, nil)

	stubBattleMon(fake, "piplup", []string{"water"}, 60,
		levelUp("pound", 1), levelUp("water-gun", 7), machine("surf"))
	stubBattleMon(fake, "geodude", []string{"rock", "ground"}, 20,
		levelUp("tackle", 1), levelUp("rock-throw", 16), levelUp("fissure", 40), machine("earthquake"))
	stubBattleMon(fake, "ponyta", []string{"fire"}, 50,
		levelUp("tackle", 1), levelUp("ember", 10), levelUp("flame-wheel", 25))
	stubBattleMon(fake, "starly", []string{"normal", "flying"}, 50,
		learned{"tackle", "level-up", 1, 1}, learned{"growl", "level-up", 1, 2}, levelUp("quick-attack", 5), levelUp("wing-attack", 21))
	stubBattleMon(fake, "gastly", []string{"ghost", "poison"}, 50,
		levelUp("lick", 1), levelUp("night-shade", 10))
	// Snivy isn't in Brilliant Diamond: no BDSP learnset.
	stubBattleMon(fake, "snivy", []string{"grass"}, 50)
	fake.Respond("pokeapi.co/api/v2/pokemon/missingno", httpclienttest.Status(404))
}

func setBattleData(t *testing.T, client *laraveltest.Client, teamID int64, name string, level int, nature string, moves ...string) {
	t.Helper()
	member, err := model.Query[models.TeamPokemon]().WhereEq("team_id", teamID).WhereEq("name", name).First(client.Context())
	if err != nil {
		t.Fatalf("loading %s: %v", name, err)
	}
	values := map[string]any{"level": level, "nature": nil, "move1": nil, "move2": nil, "move3": nil, "move4": nil}
	if nature != "" {
		values["nature"] = nature
	}
	for i, move := range moves {
		values["move"+strconv.Itoa(i+1)] = move
	}
	if err := model.Update(client.Context(), &member, values); err != nil {
		t.Fatalf("setting battle data on %s: %v", name, err)
	}
}

func party(version string, rows ...string) string {
	query := url.Values{"version": {version}}
	for i := 0; i+1 < len(rows); i += 2 {
		query.Set("p["+strconv.Itoa(i/2)+"]", rows[i])
		query.Set("l["+strconv.Itoa(i/2)+"]", rows[i+1])
	}
	return "/battle?" + query.Encode()
}

func TestGuestsAreRedirectedToLoginOnBattleCompanion(t *testing.T) {
	client := tests.New(t)

	client.Get("/battle").AssertRedirect("/login")
	client.Get("/teams/Piplup/edit?version=brilliant-diamond").AssertRedirect("/login")
	client.Put("/teams/Piplup?version=brilliant-diamond", url.Values{"level": {"20"}}).AssertRedirect("/login")
}

func TestNavShowsBattleNextToLookup(t *testing.T) {
	client := signedInClient(t)

	client.Get("/battle").AssertOK().
		AssertSee("<h1 class=\"h2 mb-0\">Battle Companion</h1>").
		AssertSeeInOrder(`href="/pokedex"`, `<a class="nav-link active" href="/battle" aria-current="page">Battle</a>`)
}

func TestBattleCompanionPicksFromTheDamageCalc(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := lookupFake(client)
	stubBattleWorld(fake)
	team := seedTeam(t, client, user, "brilliant-diamond", "Piplup", "Geodude")
	setBattleData(t, client, team.ID, "Piplup", 20, "hardy", "surf")
	setBattleData(t, client, team.ID, "Geodude", 20, "", "tackle", "rock-throw", "fissure")

	res := client.ActingAs(user).Get(party("brilliant-diamond", "Ponyta", "20", " STARLY ", "15", "gastly", "18")).AssertOK()

	res.AssertSeeInOrder(
		// Ponyta (Fire, Lv 20: HP 56, Sp. Def 31, speed 31; moves Tackle, Ember).
		// Surf: floor(2·20/5+2) = 10; 10·90·25/31 = 725; /50 = 14; +2 = 16; low roll 13;
		// STAB 19.5 → 19; ×2 = 38, 2 hits on 56 HP (67%). Crit: 24 → 20 → 30 → 60 (107%).
		// Tackle back: 10·40·31/25 = 496; /50 = 9; +2 = 11 on 50 HP (22%), crit 16 (32%).
		// Geodude also survives but needs 3 hits (Rock Throw 24), so Piplup wins.
		`<h3 class="h5 mb-1">Ponyta</h3>`,
		`<span class="fw-bold align-self-center">VS</span>`,
		`<img src="https://example.com/piplup.png" alt="">`,
		`<p class="h5 mb-1">Piplup</p>`,
		// Your pick's types sit under its name (spec 14 amendment).
		`<span class="badge rounded-pill type-water">Water</span>`,
		`Use <strong>Surf</strong>`,
		`<li>Surf: 2HKO, 67% per hit, crit 107%</li>`,
		`<li>Their best: Tackle, 22%, crit 32%</li>`,
		`<li>They move first</li>`,
		// Starly (Normal/Flying, Lv 15: HP 44, stats 24; moves Tackle, Growl, Quick Attack).
		// Piplup: Surf 25 → 2 hits, takes Tackle 12 of 50. Geodude: Rock Throw
		// 10·50·25/24 = 520; /50 = 10; +2 = 12; low 10; STAB 15; ×2 = 30 → 2 hits (68%),
		// crit 18 → 15 → 22 → 44 (100%); takes Tackle 12 → ½ = 6 of 50 (12%), crit 9 (18%).
		// Both take 2 hits, Geodude takes less damage, so Geodude wins.
		`<h3 class="h5 mb-1">Starly</h3>`,
		`<span class="fw-bold align-self-center">VS</span>`,
		`<img src="https://example.com/geodude.png" alt="">`,
		`<p class="h5 mb-1">Geodude</p>`,
		`Use <strong>Rock Throw</strong>`,
		`<li>Rock Throw: 2HKO, 68% per hit, crit 100%</li>`,
		`<li>Their best: Tackle, 12%, crit 18%</li>`,
		`<li>They move first</li>`,
		`<li>Not modeled: Fissure (yours)</li>`,
		// Gastly (Ghost/Poison, Lv 18: HP 51, stats 28, speed 28; moves Lick, Night Shade).
		// Surf: 10·90·25/28 = 803; /50 = 16; +2 = 18; low 15; STAB 22 → 3 hits (43%),
		// crit 27 → 22 → 33 (64%). Night Shade deals 18 (36%), 3 hits; Piplup moves
		// first (29 > 28), so 3 ≤ 3 survives. Geodude's Tackle can't touch a Ghost and
		// Rock Throw needs 5 hits, so it doesn't.
		`<h3 class="h5 mb-1">Gastly</h3>`,
		`<span class="fw-bold align-self-center">VS</span>`,
		`<img src="https://example.com/piplup.png" alt="">`,
		`<p class="h5 mb-1">Piplup</p>`,
		`Use <strong>Surf</strong>`,
		`<li>Surf: 3HKO, 43% per hit, crit 64%</li>`,
		`<li>Their best: Night Shade, 36%, crit 36%</li>`,
		`<li>You move first</li>`,
	)
	// The opponent's level isn't on the card (spec 14, decision 18).
	res.AssertDontSee("(20)").AssertDontSee("Lv 20").AssertDontSee("Send in").
		AssertDontSee("No safe pick").
		AssertDontSee("Damage calc isn't available").
		AssertDontSee("Not considered")
}

func TestBattleCompanionFlagsNoSafePickAndListsMembersWithoutData(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := lookupFake(client)
	stubBattleWorld(fake)
	team := seedTeam(t, client, user, "brilliant-diamond", "Piplup", "Geodude")
	setBattleData(t, client, team.ID, "Geodude", 20, "", "tackle", "rock-throw")

	client.ActingAs(user).Get(party("brilliant-diamond", "gastly", "18")).AssertOK().
		AssertSeeInOrder(
			`<p class="h5 mb-1">Geodude</p>`,
			`<span class="badge rounded-pill type-rock">Rock</span><span class="badge rounded-pill type-ground">Ground</span>`,
			// The warning comes first, above the move (spec 14 amendment).
			`<p class="card-text mb-2"><span class="badge text-bg-warning">No safe pick: it gets KO'd first</span></p>`,
			`<p class="card-text mb-2">Use <strong>Rock Throw</strong></p>`,
			`Not considered: set a level and moves`,
			`<a href="/teams/Piplup/edit?version=brilliant-diamond" class="list-group-item list-group-item-action`,
		)
}

func TestBattleCompanionMarksOnlyTheBadRows(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := lookupFake(client)
	stubBattleWorld(fake)
	team := seedTeam(t, client, user, "brilliant-diamond", "Piplup")
	setBattleData(t, client, team.ID, "Piplup", 20, "", "surf")

	res := client.ActingAs(user).Get(party("brilliant-diamond",
		"ponyta", "20", "missingno", "20", "starly", "101", "starly", "", "snivy", "5")).AssertOK()

	res.AssertSee(`<input id="p-1" name="p[1]" type="text" class="form-control is-invalid" value="missingno"`).
		AssertSee(`<div id="p-1-feedback" class="invalid-feedback">Pokémon not found.</div>`).
		AssertSee(`<input id="l-2" name="l[2]" type="number" class="form-control is-invalid" value="101"`).
		AssertSee(`<div id="l-3-feedback" class="invalid-feedback">Enter a level from 1 to 100.</div>`).
		AssertSee(`<div id="p-4-feedback" class="invalid-feedback">Snivy isn&#39;t in Brilliant Diamond.</div>`).
		AssertSee(`<input id="p-0" name="p[0]" type="text" class="form-control" value="ponyta"`).
		AssertSee(`<p class="h5 mb-1">Piplup</p>`).
		AssertSee(`Use <strong>Surf</strong>`)
	if got := strings.Count(res.Body, `<article class="card h-100">`); got != 1 {
		t.Fatalf("opponent cards = %d, want 1", got)
	}
}

func TestBattleCompanionWithoutConsideredMembersStillShowsTheParty(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := lookupFake(client)
	stubBattleWorld(fake)

	client.ActingAs(user).Get(party("brilliant-diamond", "ponyta", "20", "starly", "15")).AssertOK().
		AssertSee("Add Pokémon to your team and set their level and moves to get picks.").
		AssertSee(`<a href="/teams?version=brilliant-diamond" class="alert-link">Go to your team</a>`).
		AssertSeeInOrder(`<h3 class="h5 mb-1">Ponyta</h3>`, `<h3 class="h5 mb-1">Starly</h3>`).
		AssertDontSee(`<span class="fw-bold align-self-center">VS</span>`)
}

func TestBattleCompanionFallsBackToTypesInOtherGames(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := lookupFake(client)
	stubBattleWorld(fake)
	seedTeam(t, client, user, "firered", "Piplup", "Geodude")

	// Levels are ignored; Geodude's Rock and Ground hit Fire super effectively.
	client.ActingAs(user).Get(party("firered", "ponyta", "")).AssertOK().
		AssertSee(`<div class="alert alert-info" role="status">Damage calc isn't available for this game yet. Picks use types only.</div>`).
		AssertSeeInOrder(`<span class="fw-bold align-self-center">VS</span>`, `<img src="https://example.com/geodude.png" alt="">`, `<p class="h5 mb-1">Geodude</p>`,
			`<li>Weak to nothing from Fire</li>`).
		AssertDontSee(`Use <strong>`).
		AssertDontSee("Enter a level")
}

func TestBattleCompanionShowsUpstreamFailures(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := lookupFake(client)
	fake.Respond("pokeapi.co/api/v2/move/surf", httpclienttest.Status(429))
	stubBattleWorld(fake)
	team := seedTeam(t, client, user, "brilliant-diamond", "Piplup")
	setBattleData(t, client, team.ID, "Piplup", 20, "", "surf")

	client.ActingAs(user).Get(party("brilliant-diamond", "ponyta", "20")).AssertOK().
		AssertSee("PokeAPI is rate-limiting requests. Please try again later.").
		AssertDontSee("Send in")
}

func TestBattleCompanionReusesCachedMoves(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := lookupFake(client)
	stubBattleWorld(fake)
	team := seedTeam(t, client, user, "brilliant-diamond", "Piplup", "Geodude")
	setBattleData(t, client, team.ID, "Piplup", 20, "", "surf")
	setBattleData(t, client, team.ID, "Geodude", 20, "", "tackle", "rock-throw")

	signedIn := client.ActingAs(user)
	signedIn.Get(party("brilliant-diamond", "ponyta", "20", "starly", "15")).AssertOK()
	signedIn.Get(party("brilliant-diamond", "ponyta", "20", "starly", "15")).AssertOK()

	tackle := 0
	for _, req := range fake.Sent() {
		if strings.HasSuffix(req.URL, "/move/tackle") {
			tackle++
		}
	}
	if tackle != 1 {
		t.Fatalf("move/tackle fetched %d times, want 1", tackle)
	}
}

func TestMembersHaveAnEditButtonOnlyWhereDamageIsModeled(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := lookupFake(client)
	stubBattleWorld(fake)
	seedTeam(t, client, user, "brilliant-diamond", "Piplup")
	seedTeam(t, client, user, "firered", "Piplup")

	signedIn := client.ActingAs(user)
	signedIn.Get("/teams?version=brilliant-diamond").AssertOK().
		AssertSee(`<a href="/teams/Piplup/edit?version=brilliant-diamond" class="btn btn-sm btn-outline-secondary" aria-label="Edit"`)
	signedIn.Get("/teams?version=firered").AssertOK().
		AssertDontSee(`aria-label="Edit"`)
	signedIn.Get("/teams/Piplup/edit?version=firered").
		AssertRedirect("/teams?version=firered").
		AssertSee("Battle data is only used in Brilliant Diamond and Shining Pearl.")
}

func TestPeopleCanSetAMembersBattleData(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := lookupFake(client)
	stubBattleWorld(fake)
	team := seedTeam(t, client, user, "brilliant-diamond", "Piplup")

	signedIn := client.ActingAs(user)
	signedIn.Get("/teams/Piplup/edit?version=brilliant-diamond").AssertOK().
		AssertSee(`<form method="POST" action="/teams/Piplup?version=brilliant-diamond" class="card card-body mb-4">`).
		AssertSee(`<option value="modest">Modest (&#43;SpA, −Atk)</option>`).
		AssertSeeInOrder(`<option value="pound">Pound</option>`, `<option value="surf">Surf</option>`, `<option value="water-gun">Water Gun</option>`)

	signedIn.From("/teams/Piplup/edit?version=brilliant-diamond").
		Put("/teams/Piplup?version=brilliant-diamond", url.Values{
			"level": {"21"}, "nature": {"modest"}, "move1": {"surf"}, "move2": {""}, "move3": {"water-gun"}, "move4": {""},
		}).
		AssertRedirect("/teams?version=brilliant-diamond").
		AssertSee("Saved.")

	signedIn.Get("/teams/Piplup/edit?version=brilliant-diamond").AssertOK().
		AssertSee(`value="21"`).
		AssertSee(`<option value="modest" selected>`).
		AssertSee(`<option value="surf" selected>Surf</option>`).
		AssertSee(`<option value="water-gun" selected>Water Gun</option>`)

	member, err := model.Query[models.TeamPokemon]().WhereEq("team_id", team.ID).First(client.Context())
	if err != nil {
		t.Fatalf("loading member: %v", err)
	}
	if member.Level == nil || *member.Level != 21 || member.Nature == nil || *member.Nature != "modest" ||
		member.Move1 == nil || *member.Move1 != "surf" || member.Move2 != nil || member.Move3 == nil || *member.Move3 != "water-gun" {
		t.Fatalf("member = %+v", member)
	}
}

func TestBadBattleDataSavesNothing(t *testing.T) {
	cases := []struct {
		name  string
		form  url.Values
		field string
		want  string
	}{
		{"move outside the learnset", url.Values{"level": {"20"}, "move1": {"earthquake"}}, "move1", "Choose a move Piplup can learn."},
		{"duplicate move", url.Values{"level": {"20"}, "move1": {"surf"}, "move2": {"surf"}}, "move2", "Pick each move only once."},
		{"level out of range", url.Values{"level": {"0"}, "move1": {"surf"}}, "level", ""},
		{"unknown nature", url.Values{"level": {"20"}, "nature": {"grumpy"}}, "nature", "Choose a nature from the list."},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := createUser(t, client, nil)
			fake := lookupFake(client)
			stubBattleWorld(fake)
			team := seedTeam(t, client, user, "brilliant-diamond", "Piplup")

			res := client.ActingAs(user).From("/teams/Piplup/edit?version=brilliant-diamond").
				Put("/teams/Piplup?version=brilliant-diamond", tc.form).
				AssertRedirect("/teams/Piplup/edit?version=brilliant-diamond").
				AssertSee(`id="` + tc.field + `-feedback" class="invalid-feedback">`)
			if tc.want != "" {
				res.AssertSee(tc.want)
			}

			member, err := model.Query[models.TeamPokemon]().WhereEq("team_id", team.ID).First(client.Context())
			if err != nil {
				t.Fatalf("loading member: %v", err)
			}
			if member.Level != nil || member.Move1 != nil || member.Nature != nil {
				t.Fatalf("member changed: %+v", member)
			}
		})
	}
}

func TestPeopleCannotEditAnotherUsersMember(t *testing.T) {
	client := tests.New(t)
	owner := createUser(t, client, nil)
	other := createUser(t, client, nil)
	fake := lookupFake(client)
	stubBattleWorld(fake)
	team := seedTeam(t, client, owner, "brilliant-diamond", "Piplup")
	seedTeam(t, client, other, "brilliant-diamond", "Geodude")

	signedIn := client.ActingAs(other)
	signedIn.Get("/teams/Piplup/edit?version=brilliant-diamond").
		AssertRedirect("/teams?version=brilliant-diamond").
		AssertSee("That Pokémon isn&#39;t on your team.")
	signedIn.Put("/teams/Piplup?version=brilliant-diamond", url.Values{"level": {"30"}, "move1": {"surf"}}).
		AssertRedirect("/teams?version=brilliant-diamond")

	member, err := model.Query[models.TeamPokemon]().WhereEq("team_id", team.ID).First(client.Context())
	if err != nil {
		t.Fatalf("loading member: %v", err)
	}
	if member.Level != nil || member.Move1 != nil {
		t.Fatalf("another user's member changed: %+v", member)
	}
}

func TestEvolvedMembersKeepTheirBattleData(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := lookupFake(client)
	stubBattleWorld(fake)
	stubBattleMon(fake, "prinplup", []string{"water"}, 50, levelUp("metal-claw", 0), machine("surf"))
	team := seedTeam(t, client, user, "brilliant-diamond", "Prinplup")
	// Water Gun came over from Piplup; Prinplup's learnset here doesn't list it.
	setBattleData(t, client, team.ID, "Prinplup", 20, "", "water-gun", "surf")

	client.ActingAs(user).Get("/teams/Prinplup/edit?version=brilliant-diamond").AssertOK().
		AssertSeeInOrder(`<option value="metal-claw">Metal Claw</option>`, `<option value="surf" selected>Surf</option>`).
		AssertSee(`<option value="water-gun" selected>Water Gun</option>`)
}

func TestNewMembersStartWithoutBattleData(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	team := seedTeam(t, client, user, "red", "Pikachu")

	member, err := model.Query[models.TeamPokemon]().WhereEq("team_id", team.ID).First(client.Context())
	if err != nil {
		t.Fatalf("loading member: %v", err)
	}
	if member.Level != nil || member.Nature != nil || member.HasBattleData() {
		t.Fatalf("member = %+v, want no battle data", member)
	}
}
