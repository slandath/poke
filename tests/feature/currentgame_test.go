package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

// Current game (spec 11). These pages open without a Pokémon name or party,
// and the teams are empty, so no PokeAPI call is made.

func currentForm(version string) url.Values {
	return url.Values{"version": {version}}
}

func storedCurrent(t *testing.T, client *laraveltest.Client, userID int64) string {
	t.Helper()
	user, err := model.Query[models.User]().WhereEq("id", userID).First(client.Context())
	if err != nil {
		t.Fatalf("loading user: %v", err)
	}
	if user.CurrentVersion == nil {
		return ""
	}
	return *user.CurrentVersion
}

func setOwned(t *testing.T, client *laraveltest.Client, userID int64, versions ...string) {
	t.Helper()
	if _, err := models.SetOwnedVersions(client.Context(), userID, versions); err != nil {
		t.Fatalf("setting owned games: %v", err)
	}
}

func setCurrent(t *testing.T, client *laraveltest.Client, userID int64, version string) {
	t.Helper()
	if err := models.SetCurrentVersion(client.Context(), userID, version); err != nil {
		t.Fatalf("setting current game: %v", err)
	}
}

// barMenu returns the navbar's bar copy of the current-game control.
func barMenu(body string) string {
	start := strings.Index(body, `id="current-game-bar"`)
	end := strings.Index(body, `id="navDrawer"`)
	if start < 0 || end < start {
		return ""
	}
	return body[start:end]
}

func TestGuestsAreRedirectedToLoginOnCurrentGame(t *testing.T) {
	client := tests.New(t)

	client.Put("/games/current", currentForm("emerald")).AssertRedirect("/login")
	client.Delete("/games/current").AssertRedirect("/login")
}

func TestWithoutACurrentGamePagesKeepTodaysDefaults(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)

	signedIn.Get("/teams").AssertOK().
		AssertSee("<title>Red team · Poke</title>").
		AssertSee(`<span class="visually-hidden">Current game: </span>Choose a game`).
		AssertDontSee("Go to team").
		AssertDontSee("Clear current game")
	signedIn.Get("/lookup").AssertOK().AssertSee(`<span class="text-body-secondary">Red</span>`)
	signedIn.Get("/battle").AssertOK().AssertSee(`<span class="text-body-secondary">Red</span>`)

	// With owned games and no current one, spec 08's first owned game still applies.
	setOwned(t, client, user.ID, "emerald", "platinum")
	signedIn.Get("/teams").AssertOK().AssertSee("<title>Emerald team · Poke</title>")
}

func TestSettingTheCurrentGameMakesItTheDefault(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)

	signedIn.Put("/games/current", currentForm("platinum")).
		AssertRedirect("/teams?version=platinum").
		AssertSee("Platinum is now your current game.")

	signedIn.Get("/teams").AssertOK().
		AssertSee("<title>Platinum team · Poke</title>").
		AssertSee(`<span class="visually-hidden">Current game: </span>Platinum`)
	signedIn.Get("/lookup").AssertOK().AssertSee(`<span class="text-body-secondary">Platinum</span>`)
	signedIn.Get("/battle").AssertOK().AssertSee(`<span class="text-body-secondary">Platinum</span>`)

	// An explicit ?version= still wins and leaves the current game alone.
	signedIn.Get("/teams?version=emerald").AssertOK().AssertSee("<title>Emerald team · Poke</title>")
	signedIn.Get("/lookup?version=emerald").AssertOK().AssertSee(`<span class="text-body-secondary">Emerald</span>`)
	if got := storedCurrent(t, client, user.ID); got != "platinum" {
		t.Fatalf("current game = %q, want platinum", got)
	}
}

func TestEveryPlaceOffersTheSameSetForm(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)

	// Navbar: one PUT form per copy, games as submit buttons.
	res := signedIn.Get("/teams?version=emerald").AssertOK()
	if got := strings.Count(res.Body, `<form method="POST" action="/games/current">`); got < 3 {
		t.Fatalf("current-game forms = %d, want the bar, the drawer and the Teams button", got)
	}
	res.AssertSee(`<button type="submit" class="dropdown-item" name="version" value="emerald">Emerald</button>`)
	// Teams button.
	res.AssertSee(`<button type="submit" class="btn btn-outline-primary" name="version" value="emerald"><i class="bi bi-pin-angle me-1" aria-hidden="true"></i>Set as current game</button>`)
	// My games card.
	signedIn.Get("/games").AssertOK().
		AssertSee(`<select id="current-version" name="version" class="form-select">`).
		AssertSee(`<i class="bi bi-pin-angle me-2" aria-hidden="true"></i>Set as current</button>`)
}

func TestOnlyOwnedAllowlistedGamesCanBeCurrent(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)

	// No owned set: any allowlisted game.
	signedIn.Put("/games/current", currentForm("legends-za")).AssertRedirect("/teams?version=legends-za")

	setOwned(t, client, user.ID, "firered", "legends-za")
	for _, version := range []string{"emerald", "pokemon-blue", ""} {
		signedIn.Put("/games/current", currentForm(version)).
			AssertRedirect("/games").
			AssertSee("You can only set a game you own as current.")
	}
	if got := storedCurrent(t, client, user.ID); got != "legends-za" {
		t.Fatalf("current game = %q, want legends-za unchanged", got)
	}
}

func TestSavingMyGamesClearsAnUnownedCurrentGame(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)
	setOwned(t, client, user.ID, "firered", "emerald")
	setCurrent(t, client, user.ID, "firered")

	// A set that includes it keeps it.
	signedIn.Put("/games", gamesForm("firered", "platinum")).AssertRedirect("/games").AssertSee("Saved.").
		AssertDontSee("Your current game was cleared.")
	if got := storedCurrent(t, client, user.ID); got != "firered" {
		t.Fatalf("current game = %q, want firered", got)
	}

	// Nothing checked means every game is owned again: it keeps it too.
	signedIn.Put("/games", gamesForm()).AssertRedirect("/games").AssertDontSee("Your current game was cleared.")
	if got := storedCurrent(t, client, user.ID); got != "firered" {
		t.Fatalf("current game = %q, want firered", got)
	}

	// A set that leaves it out clears it.
	signedIn.Put("/games", gamesForm("emerald")).AssertRedirect("/games").
		AssertSee("Saved. Your current game was cleared.")
	if got := storedCurrent(t, client, user.ID); got != "" {
		t.Fatalf("current game = %q, want cleared", got)
	}
}

func TestClearingTheCurrentGameKeepsOwnedGames(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)
	setOwned(t, client, user.ID, "emerald", "platinum")
	setCurrent(t, client, user.ID, "platinum")

	signedIn.Delete("/games/current").
		AssertRedirect("/teams").
		AssertSee("Current game cleared.").
		AssertSee("Choose a game")

	if got := storedCurrent(t, client, user.ID); got != "" {
		t.Fatalf("current game = %q, want cleared", got)
	}
	owned, err := models.OwnedVersions(client.Context(), user.ID)
	if err != nil || len(owned) != 2 {
		t.Fatalf("owned = %v, %v; want emerald and platinum", owned, err)
	}
}

func TestEnshriningLeavesTheCurrentGameSet(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "emerald", "Pikachu")
	fakePikachu(t, client, "Pikachu")
	setCurrent(t, client, user.ID, "emerald")

	client.ActingAs(user).Post("/teams/enshrine", url.Values{"version": {"emerald"}}).
		AssertRedirect("/hall-of-fame?version=emerald")

	if got := storedCurrent(t, client, user.ID); got != "emerald" {
		t.Fatalf("current game = %q, want emerald", got)
	}
}

func TestTheNavbarDropdownListsOwnedGames(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)

	// No owned set: all 53 games, in both the bar and the drawer copies.
	res := signedIn.Get("/games").AssertOK()
	if got := strings.Count(barMenu(res.Body), `class="dropdown-item" name="version"`); got != 53 {
		t.Fatalf("bar menu games = %d, want 53", got)
	}
	res.AssertSee(`id="current-game-drawer"`).
		AssertSee(`<i class="bi bi-gear me-2" aria-hidden="true"></i>Choose my games…</a>`)

	setOwned(t, client, user.ID, "firered", "emerald", "platinum")
	setCurrent(t, client, user.ID, "leafgreen") // not owned: counts as unset
	res = signedIn.Get("/games").AssertOK().AssertSee("Choose a game")
	menu := barMenu(res.Body)
	if got := strings.Count(menu, `name="version" value=`); got != 3 {
		t.Fatalf("bar menu games = %d, want 3 owned", got)
	}

	setCurrent(t, client, user.ID, "firered")
	menu = barMenu(signedIn.Get("/games").AssertOK().Body)
	for _, want := range []string{
		`<span class="visually-hidden">Current game: </span>FireRed`,
		`class="dropdown-item active d-flex justify-content-between align-items-center" name="version" value="firered" aria-current="true">FireRed<i class="bi bi-check2 ms-2" aria-hidden="true"></i>`,
		`<a class="dropdown-item" href="/teams?version=firered">`,
		`<a class="dropdown-item" href="/guides/firered">`,
		`Edit my games…`,
		`Clear current game`,
	} {
		if !strings.Contains(menu, want) {
			t.Errorf("bar menu missing %q", want)
		}
	}

	// Emerald has no guide.
	setCurrent(t, client, user.ID, "emerald")
	menu = barMenu(signedIn.Get("/games").AssertOK().Body)
	if strings.Contains(menu, `href="/guides/`) || !strings.Contains(menu, "Go to team") {
		t.Errorf("Emerald's menu should have Go to team and no Guide")
	}
}

func TestCurrentBadgesAndTheTeamsButton(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)
	setOwned(t, client, user.ID, "firered", "emerald")
	seedTeam(t, client, user, "platinum", "Pikachu") // played, not owned
	fakePikachu(t, client, "Pikachu")
	setCurrent(t, client, user.ID, "firered")

	signedIn.Get("/teams?version=firered").AssertOK().
		AssertSee(`<span class="badge text-bg-primary">Current game</span>`).
		AssertSee(`FireRed<span class="badge text-bg-secondary ms-2">Current</span></a></li>`).
		AssertDontSee("Set as current game")
	signedIn.Get("/teams?version=emerald").AssertOK().
		AssertSee("Set as current game").
		AssertDontSee(`<span class="badge text-bg-primary">Current game</span>`)
	// Played but not owned: neither the button nor the badge.
	signedIn.Get("/teams?version=platinum").AssertOK().
		AssertDontSee("Set as current game").
		AssertDontSee(`<span class="badge text-bg-primary">Current game</span>`)

	signedIn.Get("/games").AssertOK().
		AssertSee(`<label class="btn btn-outline-primary" for="game-firered">FireRed<span class="badge text-bg-secondary ms-2">Current</span></label>`).
		AssertSee(`<option value="firered" selected>FireRed</option>`).
		AssertSee(`<i class="bi bi-x-circle me-2" aria-hidden="true"></i>Clear</button>`)
}

func TestCurrentGamesAreKeptPerUser(t *testing.T) {
	client := tests.New(t)
	first := createUser(t, client, nil)
	second := createUser(t, client, nil)

	client.ActingAs(first).Put("/games/current", currentForm("platinum")).AssertRedirect("/teams?version=platinum")

	client.ActingAs(second).Get("/teams").AssertOK().
		AssertSee("<title>Red team · Poke</title>").
		AssertSee("Choose a game")
	if got := storedCurrent(t, client, second.ID); got != "" {
		t.Fatalf("second user's current game = %q, want unset", got)
	}
}
