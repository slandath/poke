package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	"app/tests"
)

// Game prep (spec 12) reads the checked-in BDSP data. These fixtures stub
// the PokeAPI side of Roark's and Barry's Route 201 rosters on top of the
// Battle Companion world.
func stubPrepWorld(fake *httpclienttest.Fake) {
	status := func(name, typeName string) {
		stubMove(fake, name, typeName, "status", 0, map[string]any{"min_hits": nil, "category": map[string]any{"name": "net-good-stats"}})
	}
	// Roark: Geodude (Lv 12), Onix (Lv 12), Cranidos (Lv 14).
	stubMove(fake, "rollout", "rock", "physical", 30, nil)
	status("stealth-rock", "rock")
	status("defense-curl", "normal")
	stubMove(fake, "bind", "normal", "physical", 15, nil)
	stubMove(fake, "headbutt", "normal", "physical", 70, nil)
	status("leer", "normal")
	stubMove(fake, "bulldoze", "ground", "physical", 60, nil)
	stubBattleMon(fake, "onix", []string{"rock", "ground"}, 70, levelUp("tackle", 1))
	stubBattleMon(fake, "cranidos", []string{"rock"}, 58, levelUp("headbutt", 1))
	// Barry on Route 201: Chimchar, Piplup or Turtwig at Lv 5.
	stubMove(fake, "scratch", "normal", "physical", 40, nil)
	stubMove(fake, "pound", "normal", "physical", 40, nil)
	status("withdraw", "water")
	stubBattleMon(fake, "chimchar", []string{"fire"}, 61, levelUp("scratch", 1))
	stubBattleMon(fake, "turtwig", []string{"grass"}, 31, levelUp("tackle", 1))
	stubBattleWorld(fake)
}

func TestGuestsAreRedirectedToLoginOnGamePrep(t *testing.T) {
	client := tests.New(t).WithoutRedirects()

	client.Get("/prep").AssertRedirect("/login")
	client.Get("/prep?version=brilliant-diamond").AssertRedirect("/login")
	client.Get("/prep/roark?version=brilliant-diamond").AssertRedirect("/login")
	client.Get("/prep/giovanni").AssertRedirect("/login")
}

func TestNavShowsPrepNextToBattle(t *testing.T) {
	client := signedInClient(t)

	client.Get("/prep?version=brilliant-diamond").AssertOK().
		AssertSee(`<h1 class="h2 mb-0">Game Prep</h1>`).
		AssertSeeInOrder(`href="/battle"`, `<a class="nav-link active" href="/prep" aria-current="page">Prep</a>`, `href="/guides"`)
	client.Get("/battle").AssertOK().
		AssertSee(`<a class="nav-link" href="/prep">Prep</a>`)
}

func TestPrepListsEveryBattleInStoryOrder(t *testing.T) {
	for _, version := range []string{"brilliant-diamond", "shining-pearl"} {
		t.Run(version, func(t *testing.T) {
			client := signedInClient(t)

			res := client.Get("/prep?version=" + version).AssertOK()
			res.AssertSeeInOrder(
				`<a href="/prep/barry-1?version=`+version+`" class="list-group-item`,
				`<span class="fw-semibold">Barry</span>`, `<span class="badge text-bg-secondary ms-1">Rival</span>`, `Route 201`, `lvl 5`,
				`/prep/barry-2?`,
				`<a href="/prep/roark?version=`+version+`" class="list-group-item`,
				`<span class="fw-semibold">Roark</span>`, `<span class="badge text-bg-secondary ms-1">Gym 1</span>`, `Oreburgh Gym`, `lvl 14`,
				`/prep/mars-1?`, `<span class="badge text-bg-secondary ms-1">Team Galactic</span>`, `Valley Windworks`,
				`/prep/saturn-1?`, `Lake Valor`,
				`/prep/mars-jupiter?`,
				`/prep/volkner?`, `Gym 8`,
				`/prep/aaron?`, `<span class="badge text-bg-secondary ms-1">Elite Four</span>`,
				`/prep/cynthia?`, `<span class="badge text-bg-secondary ms-1">Champion</span>`, `lvl 66`,
				`Battle data from <a href="https://github.com/domtronn/nuzlocke.data" class="link-secondary">nuzlocke.data</a> by domtronn`,
			)
			if got := strings.Count(res.Body, `class="list-group-item list-group-item-action d-flex`); got != 27 {
				t.Fatalf("battles listed = %d, want 27", got)
			}
		})
	}
}

func TestPrepOpensOnTheCurrentGame(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	setCurrent(t, client, user.ID, "shining-pearl")

	client.ActingAs(user).Get("/prep").AssertOK().
		AssertSee(`<option value="shining-pearl" selected>Shining Pearl</option>`).
		AssertSee(`/prep/roark?version=shining-pearl`)
}

func TestAGymPageShowsTheRoster(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	stubPrepWorld(lookupFake(client))

	res := client.ActingAs(user).Get("/prep/roark?version=brilliant-diamond").AssertOK()
	res.AssertSeeInOrder(
		`<h1 class="h2 mb-0">Roark</h1>`,
		`<span class="badge text-bg-secondary">Gym 1</span>`,
		`Oreburgh Gym · Brilliant Diamond`,
		`Level target: <strong>lvl 14</strong>`,
		// The trainer's team, then yours, then the button (spec 14, decision 21).
		`<h2 id="roster-heading" class="h4">Roark's team</h2>`,
		`<img src="https://example.com/geodude.png" alt="">`,
		`<h3 class="h5 mb-1">Geodude <span class="text-body-secondary fw-normal">lvl 12</span></h3>`,
		`<span class="badge rounded-pill type-rock">Rock</span><span class="badge rounded-pill type-ground">Ground</span>`,
		`<span>Rollout</span>`, `<span class="badge rounded-pill type-rock">Rock</span>`, `Physical`, `<span class="text-nowrap">30</span>`,
		`<span>Stealth Rock</span>`, `Status`, `<span class="text-nowrap">—</span>`,
		`<span>Defense Curl</span>`,
		`Weak`, `type-water">Water`, `Resistant`, `type-normal">Normal`, `Immune`, `type-electric">Electric`,
		`<h3 class="h5 mb-1">Onix <span class="text-body-secondary fw-normal">lvl 12</span></h3>`,
		`<span>Rock Throw</span>`, `<span>Bind</span>`,
		`<h3 class="h5 mb-1">Cranidos <span class="text-body-secondary fw-normal">lvl 14</span></h3>`,
		`<span>Headbutt</span>`, `<span>Leer</span>`, `<span>Bulldoze</span>`, `type-ground">Ground</span>`, `<span class="text-nowrap">60</span>`,
		`<h2 id="team-heading" class="h4">Your team</h2>`,
		`<a href="/battle?prep=roark&amp;version=brilliant-diamond" class="btn btn-primary"><i class="bi bi-lightning me-2" aria-hidden="true"></i>Open in Battle Companion</a>`,
		`Previous: Barry`, `href="/prep/mars-1?version=brilliant-diamond" rel="next">Next: Mars`,
		`Battle data from <a href="https://github.com/domtronn/nuzlocke.data"`,
	)
	res.AssertDontSee("text-uppercase").
		AssertDontSee("Pick your starter").
		AssertDontSee("Double battle").
		AssertDontSee(`name="starter"`).
		AssertDontSee(`alert-warning`)
	if got := strings.Count(res.Body, `<article class="card h-100">`); got != 3 {
		t.Fatalf("roster cards = %d, want 3", got)
	}
}

func TestBarryShowsOnlyThePickedStartersPokemon(t *testing.T) {
	cases := []struct {
		starter, shows string
		hidden         []string
	}{
		{"turtwig", "Chimchar", []string{">Piplup <", ">Turtwig <"}},
		{"chimchar", "Piplup", []string{">Chimchar <", ">Turtwig <"}},
		{"piplup", "Turtwig", []string{">Chimchar <", ">Piplup <"}},
	}
	for _, tc := range cases {
		t.Run(tc.starter, func(t *testing.T) {
			client := tests.New(t)
			user := createUser(t, client, nil)
			stubPrepWorld(lookupFake(client))

			res := client.ActingAs(user).Get("/prep/barry-1?version=brilliant-diamond&starter=" + tc.starter).AssertOK()
			res.AssertSee(`<input type="radio" class="btn-check" name="starter" id="starter-` + tc.starter + `" value="` + tc.starter + `" autocomplete="off" checked>`).
				AssertSee(`<h3 class="h5 mb-1">` + tc.shows + ` <span class="text-body-secondary fw-normal">lvl 5</span></h3>`).
				AssertSee(`href="/battle?prep=barry-1&amp;starter=` + tc.starter + `&amp;version=brilliant-diamond"`).
				AssertSee(`href="/prep/barry-2?starter=` + tc.starter + `&amp;version=brilliant-diamond" rel="next"`).
				AssertDontSee("Pick your starter")
			for _, hidden := range tc.hidden {
				res.AssertDontSee(hidden)
			}
		})
	}
}

func TestBarryWithoutAStarterHidesTheStarterPokemon(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	stubPrepWorld(lookupFake(client))
	signedIn := client.ActingAs(user)

	// An unknown starter is ignored, as if none was picked (spec 12, detail 20).
	for _, path := range []string{"/prep/barry-1?version=brilliant-diamond", "/prep/barry-1?version=brilliant-diamond&starter=pikachu"} {
		signedIn.Get(path).AssertOK().
			AssertSee(`<div class="alert alert-info" role="status">Pick your starter to see Barry's full team.</div>`).
			AssertSee(`Level target: <strong>lvl 5</strong>`).
			AssertSee(`<form method="GET" action="/prep/barry-1" class="card card-body mb-4">`).
			AssertDontSee(` checked>`).
			AssertDontSee(`<article class="card h-100">`).
			AssertSee(`href="/battle?prep=barry-1&amp;version=brilliant-diamond"`)
	}

	// The index keeps the starter in its links.
	signedIn.Get("/prep?version=brilliant-diamond&starter=piplup").AssertOK().
		AssertSee(`<a href="/prep/barry-1?starter=piplup&amp;version=brilliant-diamond"`).
		AssertSee(`id="starter-piplup" value="piplup" autocomplete="off" checked>`)
}

func TestTheTeamComparison(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	stubPrepWorld(lookupFake(client))
	team := seedTeam(t, client, user, "brilliant-diamond", "Piplup", "Geodude", "Ponyta", "Starly")
	setBattleData(t, client, team.ID, "Piplup", 14, "", "surf")
	setBattleData(t, client, team.ID, "Geodude", 11, "", "tackle")
	setBattleData(t, client, team.ID, "Ponyta", 13, "", "ember")
	// Another game's team doesn't count.
	seedTeam(t, client, user, "shining-pearl", "Chimchar")

	client.ActingAs(user).Get("/prep/roark?version=brilliant-diamond").AssertOK().
		AssertSeeInOrder(
			`<h2 id="team-heading" class="h4">Your team</h2>`,
			`<span>Piplup <span class="text-body-secondary">lvl 14</span></span>`, `<span class="badge text-bg-success">At or above target</span>`,
			`<span>Geodude <span class="text-body-secondary">lvl 11</span></span>`, `<span class="badge text-bg-warning">3 levels short</span>`,
			`<span>Ponyta <span class="text-body-secondary">lvl 13</span></span>`, `<span class="badge text-bg-warning">1 level short</span>`,
			`<a href="/teams/Starly/edit?version=brilliant-diamond" class="list-group-item list-group-item-action`, `Level not set`,
		).
		AssertDontSee("Chimchar")
}

func TestTheTeamComparisonWithoutATeam(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	stubPrepWorld(lookupFake(client))

	client.ActingAs(user).Get("/prep/roark?version=brilliant-diamond").AssertOK().
		AssertSee(`No active team for Brilliant Diamond. <a href="/teams?version=brilliant-diamond" class="alert-link">Go to your team</a>`)
}

func TestPrepIsOnlyForGamesWithData(t *testing.T) {
	client := signedInClient(t)

	client.Get("/prep?version=firered").AssertOK().
		AssertSee(`<div class="alert alert-info" role="status">Game prep isn't available for FireRed yet.</div>`).
		AssertSee(`Battle data from <a href="https://github.com/domtronn/nuzlocke.data"`).
		AssertDontSee(`list-group-item`).
		AssertDontSee(`name="starter"`)
	client.Get("/prep/roark?version=firered").AssertNotFound()
	client.Get("/prep/roark?version=nope").AssertNotFound()
	client.Get("/prep/giovanni?version=brilliant-diamond").AssertNotFound()
	client.Get("/prep?version=nope").AssertRedirect("/prep")
}

func TestABattlePageSurvivesPokeAPIFailing(t *testing.T) {
	for name, answer := range map[string]httpclienttest.Answer{
		"rate limited": httpclienttest.Status(429),
		"down":         httpclienttest.Status(500),
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			user := createUser(t, client, nil)
			lookupFake(client).Respond("pokeapi.co/*", answer)

			res := client.ActingAs(user).Get("/prep/roark?version=brilliant-diamond").AssertOK().
				AssertSeeInOrder(
					`<div class="alert alert-warning" role="alert">`,
					`<h3 class="h5 mb-1">Geodude <span class="text-body-secondary fw-normal">lvl 12</span></h3>`,
					`<span>Rollout</span>`, `<span>Stealth Rock</span>`, `<span>Defense Curl</span>`,
					`<h3 class="h5 mb-1">Onix <span class="text-body-secondary fw-normal">lvl 12</span></h3>`,
					`<h3 class="h5 mb-1">Cranidos <span class="text-body-secondary fw-normal">lvl 14</span></h3>`,
					`Battle data from`,
				).
				AssertDontSee(`<img src="https://example.com`).
				AssertDontSee(`badge rounded-pill type-`).
				AssertDontSee(`>Weak<`)
			if name == "rate limited" {
				res.AssertSee("PokeAPI is rate-limiting requests. Please try again later.")
			} else {
				res.AssertSee("Could not load Pokémon data right now. Please try again later.")
			}
		})
	}
}

func TestOpenInBattleCompanionUsesTheRostersMoves(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := lookupFake(client)
	stubPrepWorld(fake)
	team := seedTeam(t, client, user, "brilliant-diamond", "Piplup")
	setBattleData(t, client, team.ID, "Piplup", 20, "", "surf")

	res := client.ActingAs(user).Get("/battle?prep=roark&version=brilliant-diamond").AssertOK()
	res.AssertSeeInOrder(
		`Roster: <a href="/prep/roark?version=brilliant-diamond" class="fw-semibold">Roark</a>`,
		`<input type="hidden" name="prep" value="roark">`,
		`<input id="p-0" name="p[0]" type="text" class="form-control" value="Geodude"`, `<input id="l-0" name="l[0]" type="number" class="form-control" value="12"`,
		`<input id="p-1" name="p[1]" type="text" class="form-control" value="Onix"`, `value="12"`,
		`<input id="p-2" name="p[2]" type="text" class="form-control" value="Cranidos"`, `value="14"`,
		`<input id="p-3" name="p[3]" type="text" class="form-control" value=""`,
		// Geodude's checked-in moves: Rollout, not the inferred Tackle.
		`<h3 class="h5 mb-1">Geodude</h3>`, `Their best: Rollout`,
		// Onix: Rock Throw and Bind, not Tackle.
		`<h3 class="h5 mb-1">Onix</h3>`, `Their best: Rock Throw`,
		`<h3 class="h5 mb-1">Cranidos</h3>`, `Their best: Headbutt`,
	)
	res.AssertDontSee(`<input type="hidden" name="starter"`)
}

func TestAChangedRowFallsBackToInferredMoves(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fake := lookupFake(client)
	stubPrepWorld(fake)
	team := seedTeam(t, client, user, "brilliant-diamond", "Piplup")
	setBattleData(t, client, team.ID, "Piplup", 20, "", "surf")

	// Geodude's level changed and Onix became Starly: both infer. Cranidos is
	// untouched and keeps Bulldoze.
	path := party("brilliant-diamond", "Geodude", "13", "starly", "12", "cranidos", "14") + "&prep=roark"
	client.ActingAs(user).Get(path).AssertOK().
		AssertSee(`Roster: <a href="/prep/roark?version=brilliant-diamond"`).
		AssertSeeInOrder(
			`<input id="l-0" name="l[0]" type="number" class="form-control" value="13"`,
			`<h3 class="h5 mb-1">Geodude</h3>`, `Their best: Tackle`,
			`<h3 class="h5 mb-1">Starly</h3>`, `Their best: `,
			`<h3 class="h5 mb-1">Cranidos</h3>`, `Their best: Headbutt`,
		).
		AssertDontSee(`Their best: Rollout`)

	bulldoze := false
	for _, req := range fake.Sent() {
		if strings.HasSuffix(req.URL, "/move/bulldoze") {
			bulldoze = true
		}
	}
	if !bulldoze {
		t.Fatal("Cranidos's checked-in moves weren't used")
	}
}

func TestBattleCompanionIgnoresAnUnknownPrep(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	stubPrepWorld(lookupFake(client))
	signedIn := client.ActingAs(user)

	for _, path := range []string{"/battle?prep=giovanni&version=brilliant-diamond", "/battle?prep=roark&version=firered"} {
		signedIn.Get(path).AssertOK().
			AssertDontSee("Roster:").
			AssertDontSee(`name="prep"`).
			AssertSee(`<input id="p-0" name="p[0]" type="text" class="form-control" value=""`)
	}
}

func TestBattleCompanionCarriesTheStarter(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	stubPrepWorld(lookupFake(client))
	team := seedTeam(t, client, user, "brilliant-diamond", "Piplup")
	setBattleData(t, client, team.ID, "Piplup", 20, "", "surf")

	client.ActingAs(user).Get("/battle?prep=barry-1&starter=chimchar&version=brilliant-diamond").AssertOK().
		AssertSee(`<input type="hidden" name="starter" value="chimchar">`).
		AssertSee(`Roster: <a href="/prep/barry-1?starter=chimchar&amp;version=brilliant-diamond"`).
		AssertSee(`<input id="p-0" name="p[0]" type="text" class="form-control" value="Piplup"`).
		AssertSee(`<input id="l-0" name="l[0]" type="number" class="form-control" value="5"`).
		AssertSee(`Their best: Pound`)
}
