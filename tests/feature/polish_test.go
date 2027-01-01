package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/httpclienttest"

	"app/tests"
)

// Spec 14 (Page polish): the checks that aren't covered by the page tests
// they amend.

const (
	addCollapsed = `<div id="add-pokemon" class="accordion-collapse collapse">`
	addOpen      = `<div id="add-pokemon" class="accordion-collapse collapse show">`
)

func TestAddFormIsCollapsedUntilItIsNeeded(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)

	// An empty team opens it (decision 1).
	signedIn.Get("/teams?version=violet").AssertOK().
		AssertSee(`<button class="accordion-button" type="button" data-bs-toggle="collapse" data-bs-target="#add-pokemon" aria-expanded="true" aria-controls="add-pokemon">Add a Pokémon</button>`).
		AssertSee(addOpen)

	// A team with members keeps it collapsed.
	seedTeam(t, client, user, "scarlet", "Pikachu")
	fakePikachu(t, client, "pikachu", "Pikachu")
	signedIn.Get("/teams?version=scarlet").AssertOK().
		AssertSee(`<button class="accordion-button collapsed" type="button" data-bs-toggle="collapse" data-bs-target="#add-pokemon" aria-expanded="false" aria-controls="add-pokemon">Add a Pokémon</button>`).
		AssertSee(addCollapsed).
		AssertSee(`<input id="pokemon" name="pokemon" type="text" class="form-control" value="" required maxlength="100">`)
}

func TestAFailedAddReopensTheFormWithTheName(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Pikachu")
	httpclienttest.New(client).
		Respond("pokeapi.co/api/v2/type/electric", httpclienttest.JSON(electricTypePayload())).
		Respond("pokeapi.co/api/v2/pokemon/pikachu", httpclienttest.JSON(pikachuPayload("pikachu"))).
		Respond("pokeapi.co/api/v2/pokemon/Pikachu", httpclienttest.JSON(pikachuPayload("Pikachu"))).
		Respond("pokeapi.co/api/v2/pokemon/missingno", httpclienttest.Status(http.StatusNotFound))
	signedIn := client.ActingAs(user)

	// Unknown Pokémon: a flash error, not a field error.
	signedIn.Post("/teams", addForm("scarlet", "missingno")).AssertRedirect("/teams?version=scarlet").
		AssertSee("Pokémon not found.").
		AssertSee(addOpen).
		AssertSee(`<input id="pokemon" name="pokemon" type="text" class="form-control" value="missingno" required maxlength="100">`)

	// Duplicate.
	signedIn.Post("/teams", addForm("scarlet", "pikachu")).AssertRedirect("/teams?version=scarlet").
		AssertSee("already on team.").
		AssertSee(addOpen).
		AssertSee(`value="pikachu" required maxlength="100">`)

	// Validation failure: the field error opens it too.
	signedIn.From("/teams?version=scarlet").Post("/teams", addForm("scarlet", "")).
		AssertRedirect("/teams?version=scarlet").
		AssertSee(addOpen).
		AssertSee(`class="form-control is-invalid"`)

	// The next plain visit is collapsed again.
	signedIn.Get("/teams?version=scarlet").AssertOK().AssertSee(addCollapsed)
}

func TestLookupIsGoneAndPokedexNeedsSignIn(t *testing.T) {
	client := tests.New(t)
	client.Get("/pokedex").AssertRedirect("/login")

	signedIn := signedInClient(t)
	signedIn.Get("/lookup").AssertStatus(404)
	signedIn.Get("/lookup?name=pikachu&version=red").AssertStatus(404)
	signedIn.Get("/pokedex").AssertOK().
		AssertSee(`<h1 class="h2 mb-0">Pokédex</h1>`).
		AssertDontSee(`href="/lookup`)
}

func TestDrawerSectionsAreInOrder(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	res := client.ActingAs(user).Get("/teams").AssertOK()
	res.AssertSeeInOrder(
		`<a class="nav-link" href="/hall-of-fame">Hall of Fame</a>`,
		`<p class="text-body-secondary small mb-2" id="theme-label">Theme</p>`,
		`<p class="text-body-secondary small mb-2" id="games-label">My Games</p>`,
		`<a class="btn btn-outline-secondary w-100" href="/games" aria-labelledby="games-label" data-bs-toggle="tooltip" data-bs-title="My Games"><i class="bi bi-controller" aria-hidden="true"></i></a>`,
		`<div class="dropdown d-md-none mt-2">`,
		`<p class="text-body-secondary small mb-2">Signed in as `+user.Name+`</p>`,
		`<form method="POST" action="/logout">`,
		`aria-label="Log out"`,
		`</nav>`,
	)
	res.AssertDontSee(`></i>My games</a>`)

	// Signed out: Log in, then Theme, and no account sections.
	client.Get("/login").AssertOK().
		AssertSeeInOrder(`>Log in</a>`, `id="theme-label">Theme</p>`).
		AssertDontSee(`id="games-label"`).
		AssertDontSee("Signed in as")
}

func TestNavMenuMarksTheCurrentGameWithABadge(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	setCurrent(t, client, user.ID, "emerald")

	client.ActingAs(user).Get("/games").AssertOK().
		AssertSee(`<button type="submit" class="dropdown-item" name="version" value="emerald" aria-current="true">Emerald<span class="badge text-bg-secondary ms-2">Current</span></button>`).
		AssertDontSee(`Emerald<i class="bi bi-check2`).
		AssertDontSee(`class="dropdown-item active`)
}
