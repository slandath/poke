package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"

	"app/tests"
)

func TestLayoutRendersBootstrapNavbarWithThemeToggle(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/login").AssertOK()
	res.AssertSee(`<nav class="navbar bg-body-tertiary" aria-label="Main">`)
	res.AssertSee(`data-bs-toggle="offcanvas"`)
	res.AssertSee(`id="navDrawer"`)
	res.AssertSee(`data-bs-dismiss="offcanvas"`)
	res.AssertSee(`id="bd-theme"`)
	res.AssertSee(`data-bs-theme-value="light"`)
	res.AssertSee(`data-bs-theme-value="dark"`)
	res.AssertSee(`data-bs-theme-value="auto"`)
	res.AssertDontSee("localStorage") // theme logic lives in the built JS, not an inline script
}

func TestThemeToggleSitsNextToTheBrandOnTheLeft(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/login").AssertOK()
	res.AssertSeeInOrder(
		`<a class="navbar-brand fw-semibold" href="/">Poke</a>`,
		`<div class="dropdown theme-toggle me-auto" data-bs-title="Toggle theme">`,
		`id="bd-theme"`,
		`class="navbar-toggler"`,
	)
}

func TestIconOnlyControlsHaveAccessibleNamesAndTooltips(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/login").AssertOK()
	res.AssertSee(`id="bd-theme" type="button" aria-expanded="false" data-bs-toggle="dropdown" data-bs-display="static" aria-label="Toggle theme (auto)"`)
	res.AssertSee(`<div class="dropdown theme-toggle me-auto" data-bs-title="Toggle theme">`)
	res.AssertSee(`type="button" data-bs-toggle="offcanvas" data-bs-target="#navDrawer" aria-controls="navDrawer" aria-label="Toggle navigation menu" data-bs-title="Toggle navigation menu"`)
	res.AssertSee(`type="button" class="btn-close" data-bs-dismiss="offcanvas" aria-label="Close navigation menu" data-bs-title="Close navigation menu"`)
}

func TestLogoutButtonIsIconOnlyWithAriaLabelAndTooltip(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	res := client.ActingAs(user).Get("/").AssertOK()
	res.AssertSee(`<button class="btn btn-secondary w-100" type="submit" aria-label="Log out" data-bs-toggle="tooltip" data-bs-title="Log out"><i class="bi bi-box-arrow-right" aria-hidden="true"></i></button>`)
	res.AssertDontSee(`>Log out</button>`)
}

func TestGuestDrawerLinks(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/login").AssertOK()
	res.AssertSee(`<a class="nav-link active" href="/login" aria-current="page">Log in</a>`)
	res.AssertDontSee(`href="/lookup"`)
	res.AssertDontSee(`href="/guides"`)
	res.AssertDontSee(`href="/teams"`)
	res.AssertDontSee(`href="/hall-of-fame"`)
	res.AssertDontSee(`Log out`)
}

func TestSignedInDrawerLinksAndActivePage(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	res := client.ActingAs(user).Get("/teams").AssertOK()
	res.AssertSee(`<a class="nav-link active" href="/teams" aria-current="page">Teams</a>`)
	res.AssertSee(`<a class="nav-link" href="/lookup">Lookup</a>`)
	res.AssertSee(`<a class="nav-link" href="/guides">Guides</a>`)
	res.AssertSee(`<a class="nav-link" href="/hall-of-fame">Hall of Fame</a>`)
	res.AssertSee("Signed in as ")
	res.AssertSee("Log out")
	res.AssertDontSee(`href="/login"`)

	hof := client.ActingAs(user).Get("/hall-of-fame").AssertOK()
	hof.AssertSee(`<a class="nav-link active" href="/hall-of-fame" aria-current="page">Hall of Fame</a>`)
	hof.AssertSee(`<a class="nav-link" href="/teams">Teams</a>`)
}

func TestActiveNavForLookupAndGuides(t *testing.T) {
	client := signedInClient(t)

	lookup := client.Get("/lookup").AssertOK()
	lookup.AssertSee(`<a class="nav-link active" href="/lookup" aria-current="page">Lookup</a>`)

	guides := client.Get("/guides").AssertOK()
	guides.AssertSee(`<a class="nav-link active" href="/guides" aria-current="page">Guides</a>`)
}

func TestFlashErrorRendersAsBootstrapAlert(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	res := client.ActingAs(user).Post("/teams", addForm("bogus", "pikachu")).AssertRedirect("/teams")
	res.AssertSee(`class="alert alert-danger alert-dismissible fade show" role="alert"`)
	res.AssertSee("Unknown game version.")
}

func TestLookupErrorRendersAsAlert(t *testing.T) {
	client := signedInClient(t)
	lookupFake(client).Respond("pokeapi.co/api/v2/pokemon/missingno", httpclienttest.Status(404))

	client.Get("/lookup?name=missingno").AssertOK().
		AssertSee(`class="alert alert-danger" role="alert">Pokemon not found.</div>`)
}

func TestRosterRendersCardsWithTypeBadgesAndMatchups(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Pikachu")
	fakePikachu(t, client, "pikachu")

	res := client.ActingAs(user).Get("/teams?version=scarlet").AssertOK()
	res.AssertSee(`class="badge rounded-pill type-electric">Electric</span>`)
	res.AssertSee("Match-ups")
	res.AssertSee(`<span class="text-body-secondary">Weak:</span>`)
	res.AssertSee(`class="badge rounded-pill type-ground">Ground</span>`)
	res.AssertSee(`action="/teams/Pikachu?version=scarlet"`)
	res.AssertSee("Enshrine this team")
}

func TestThemeScriptLoadsBeforePaint(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertSee(`<script src="/js/main.js"></script>`)
}

// iconButton is the markup spec 05 decision 11 asks for: an icon-only submit
// button whose aria-label and tooltip both name the action.
func iconButton(classes, label, icon string) string {
	return `<button type="submit" class="` + classes + `" aria-label="` + label + `" data-bs-toggle="tooltip" data-bs-title="` + label + `"><i class="bi ` + icon + `" aria-hidden="true"></i></button>`
}

func TestTeamActionButtonsAreIconOnly(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Pikachu")
	fakePikachu(t, client, "pikachu")

	res := client.ActingAs(user).Get("/teams?version=scarlet").AssertOK()
	res.AssertSee(iconButton("btn btn-primary w-100", "Add", "bi-plus-lg"))
	res.AssertSee(iconButton("btn btn-sm btn-danger", "Remove", "bi-trash"))
	res.AssertSee(iconButton("btn btn-primary", "Enshrine team", "bi-trophy"))
	res.AssertDontSee(`></i>Add</button>`)
	res.AssertDontSee(`></i>Remove</button>`)
	res.AssertDontSee(`></i>Enshrine team</button>`)
}

func TestLookupButtonIsIconOnly(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	res := client.ActingAs(user).Get("/lookup").AssertOK()
	res.AssertSee(iconButton("btn btn-primary w-100", "Look up", "bi-search"))
	res.AssertDontSee(`></i>Look up</button>`)
}

func TestDeleteMemorialButtonIsIconOnly(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	team := seedTeam(t, client, user, "scarlet", "Pikachu")
	enshrine(t, client, team.ID)

	res := client.ActingAs(user).Get("/hall-of-fame").AssertOK()
	res.AssertSee(iconButton("btn btn-sm btn-danger", "Delete memorial", "bi-trash"))
	res.AssertDontSee(`></i>Delete memorial</button>`)
}

func TestLoginButtonsKeepTheirText(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/login").AssertOK()
	res.AssertSee("Continue with GitHub")
	res.AssertSee("Continue with Discord")
}
