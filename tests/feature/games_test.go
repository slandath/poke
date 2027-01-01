package feature_test

import (
	"net/url"
	"testing"

	"app/models"
	"app/tests"
)

func gamesForm(versions ...string) url.Values {
	return url.Values{"versions[]": versions}
}

func TestGuestsAreRedirectedToLoginOnGames(t *testing.T) {
	client := tests.New(t)

	client.Get("/games").AssertRedirect("/login")
	client.Put("/games", gamesForm("firered")).AssertRedirect("/login")
}

func TestUsersWithNoOwnedGamesSeeEveryGame(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)

	teams := signedIn.Get("/teams").AssertOK()
	teams.AssertSee(`href="/teams?version=red-japan"`)
	teams.AssertSee(`href="/teams?version=scarlet"`)
	teams.AssertSee("Choose my games…")
	signedIn.Get("/pokedex").AssertOK().AssertSee(`<option value="green-japan">`)
	signedIn.Get("/hall-of-fame").AssertOK().AssertSee(`<option value="blue-japan">`)
}

func TestMyGamesPageListsEveryGameAsAToggle(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	res := client.ActingAs(user).Get("/games").AssertOK()
	res.AssertSee("<title>My Games · Poke</title>").AssertSee(`<h1 class="h2 mb-2">My Games</h1>`)
	res.AssertSeeInOrder(
		`<legend class="h5">Generation I</legend>`,
		`<input type="checkbox" class="btn-check" name="versions[]" value="red" id="game-red" autocomplete="off">`,
		`<label class="btn btn-outline-primary" for="game-red">Red</label>`,
		`<legend class="h5">Generation IX</legend>`,
		`<label class="btn btn-outline-primary" for="game-scarlet">Scarlet</label>`,
	)
	res.AssertSee(`href="/games" aria-current="page" aria-labelledby="games-label" data-bs-toggle="tooltip" data-bs-title="My Games"><i class="bi bi-controller" aria-hidden="true"></i></a>`)
}

func TestSavingOwnedGamesFiltersEveryPicker(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)

	signedIn.Put("/games", gamesForm("scarlet", "firered")).AssertRedirect("/games").
		AssertSee(`<div class="alert alert-success alert-dismissible fade show" role="status">`).
		AssertSee("Saved.")
	signedIn.Get("/games").AssertOK().
		AssertSee(`value="firered" id="game-firered" autocomplete="off" checked>`).
		AssertSee(`value="scarlet" id="game-scarlet" autocomplete="off" checked>`).
		AssertSee(`value="red" id="game-red" autocomplete="off">`)

	teams := signedIn.Get("/teams?version=firered").AssertOK()
	teams.AssertSeeInOrder(
		`<h6 class="dropdown-header">Generation III</h6>`,
		`href="/teams?version=firered"`,
		`<h6 class="dropdown-header">Generation IX</h6>`,
		`href="/teams?version=scarlet"`,
		"Edit my games…",
	)
	teams.AssertDontSee(`href="/teams?version=red-japan"`)
	teams.AssertDontSee(`<h6 class="dropdown-header">Generation I</h6>`)

	pokedex := signedIn.Get("/pokedex").AssertOK()
	pokedex.AssertSee(`<option value="scarlet">Scarlet</option>`)
	pokedex.AssertDontSee(`<option value="green-japan">`)

	hof := signedIn.Get("/hall-of-fame").AssertOK()
	hof.AssertSee(`<option value="">All games</option>`)
	hof.AssertSee(`<option value="firered">FireRed</option>`)
	hof.AssertDontSee(`<option value="blue-japan">`)
}

func TestPlayedGamesStayListedWhenNotOwned(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "emerald", "Pikachu")
	fakePikachu(t, client, "pikachu")
	memorialTeam := seedTeam(t, client, user, "yellow", "Pikachu")
	enshrine(t, client, memorialTeam.ID)
	seedTeam(t, client, user, "crystal") // empty active team: not played
	signedIn := client.ActingAs(user)

	signedIn.Put("/games", gamesForm("scarlet")).AssertRedirect("/games")

	teams := signedIn.Get("/teams?version=scarlet").AssertOK()
	teams.AssertSee(`href="/teams?version=emerald"`)
	teams.AssertSee(`href="/teams?version=yellow"`)
	teams.AssertDontSee(`href="/teams?version=crystal"`)
	signedIn.Get("/hall-of-fame").AssertOK().AssertSee(`<option value="yellow">Yellow</option>`)
}

func TestSavingNoGamesShowsEveryGameAgain(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)

	signedIn.Put("/games", gamesForm("scarlet")).AssertRedirect("/games")
	signedIn.Put("/games", url.Values{}).AssertRedirect("/games")

	signedIn.Get("/teams").AssertOK().
		AssertSee(`href="/teams?version=red-japan"`).
		AssertSee("Choose my games…")
}

func TestSavingAnUnknownGameChangesNothing(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)

	signedIn.Put("/games", gamesForm("scarlet")).AssertRedirect("/games")
	signedIn.Put("/games", gamesForm("firered", "pokemon-snap")).AssertRedirect("/games").
		AssertSee("Choose games from the list. Nothing was saved.")

	signedIn.Get("/games").AssertOK().
		AssertDontSee("Nothing was saved.").
		AssertSee(`value="scarlet" id="game-scarlet" autocomplete="off" checked>`).
		AssertSee(`value="firered" id="game-firered" autocomplete="off">`)
}

func TestPagesOpenOnTheFirstOwnedGameWhenRedIsNotOwned(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)

	signedIn.Put("/games", gamesForm("violet", "sapphire")).AssertRedirect("/games")

	signedIn.Get("/teams").AssertOK().AssertSee("<title>Sapphire team · Poke</title>")
	signedIn.Get("/pokedex").AssertOK().AssertSee(`<option value="sapphire" selected>Sapphire</option>`)

	// An explicit link to a game that isn't owned still works, and that game
	// shows in the picker as the current one.
	signedIn.Get("/teams?version=red-japan").AssertOK().
		AssertSee("<title>Red (Japan) team · Poke</title>").
		AssertSee(`<a class="dropdown-item" href="/teams?version=red-japan">Red (Japan)</a>`)

	signedIn.Put("/games", gamesForm("red", "violet")).AssertRedirect("/games")
	signedIn.Get("/teams").AssertOK().AssertSee("<title>Red team · Poke</title>")
}

func TestOwnedGamesAreKeptPerUser(t *testing.T) {
	client := tests.New(t)
	ash := createUser(t, client, nil)
	misty := createUser(t, client, nil)

	client.ActingAs(ash).Put("/games", gamesForm("scarlet")).AssertRedirect("/games")

	client.ActingAs(misty).Get("/teams").AssertOK().AssertSee(`href="/teams?version=red-japan"`)
	owned, err := models.OwnedVersions(client.Context(), misty.ID)
	if err != nil || len(owned) != 0 {
		t.Fatalf("misty owned = %v, %v; want none", owned, err)
	}
}
