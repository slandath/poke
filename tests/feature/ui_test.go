package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/webtest"

	"app/tests"
)

func TestLayoutRendersBootstrapNavbarWithThemeToggle(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/login").AssertOK()
	// app-navbar sets the bar's color; bg-body-tertiary's !important would
	// override it (spec 14, detail 36).
	res.AssertSee(`<nav class="navbar app-navbar" aria-label="Main">`)
	res.AssertSee(`data-bs-toggle="offcanvas"`)
	res.AssertSee(`id="navDrawer"`)
	res.AssertSee(`data-bs-dismiss="offcanvas"`)
	res.AssertSee(`data-bs-theme-value="light"`)
	res.AssertSee(`data-bs-theme-value="dark"`)
	res.AssertSee(`data-bs-theme-value="auto"`)
	res.AssertDontSee("localStorage") // theme logic lives in the built JS, not an inline script
}

// The theme choices live in the navigation drawer, not the navbar (spec 05,
// decision 3, owner request 2026-12-30), for signed-out and signed-in visitors.
func TestThemeChoicesSitInTheDrawer(t *testing.T) {
	client := tests.New(t)

	for _, res := range []*webtest.Response{
		client.Get("/login").AssertOK(),
		signedInClient(t).Get("/teams").AssertOK(),
	} {
		res.AssertDontSee(`id="bd-theme"`)
		res.AssertDontSee(`theme-toggle`)
		res.AssertSeeInOrder(
			`<a class="navbar-brand d-flex align-items-center py-0" href="/"><img src="/img/logo.svg" alt="Poke" width="36" height="36"></a>`,
			`class="navbar-toggler"`,
			`<div class="offcanvas offcanvas-end" tabindex="-1" id="navDrawer"`,
			`<p class="text-body-secondary small mb-2" id="theme-label">Theme</p>`,
			`<div class="btn-group w-100" role="group" aria-labelledby="theme-label">`,
			`<button type="button" class="btn btn-outline-primary" data-bs-theme-value="light" aria-pressed="false"><i class="bi bi-sun-fill me-1" aria-hidden="true"></i>Light</button>`,
			`<button type="button" class="btn btn-outline-primary" data-bs-theme-value="dark" aria-pressed="false"><i class="bi bi-moon-stars-fill me-1" aria-hidden="true"></i>Dark</button>`,
			`<button type="button" class="btn btn-outline-primary" data-bs-theme-value="auto" aria-pressed="true"><i class="bi bi-circle-half me-1" aria-hidden="true"></i>Auto</button>`,
		)
	}
}

// The navbar brand is the Poke ball logo, named "Poke" for screen readers, and
// the same artwork is the favicon (spec 05, owner request 2026-12-30).
func TestBrandIsTheLogoAndTheFaviconMatches(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/login").AssertOK()
	res.AssertSee(`<a class="navbar-brand d-flex align-items-center py-0" href="/"><img src="/img/logo.svg" alt="Poke" width="36" height="36"></a>`)
	res.AssertDontSee(`<a class="navbar-brand fw-semibold" href="/">Poke</a>`)
	res.AssertSee(`<link rel="icon" href="/favicon.ico" sizes="16x16 32x32 48x48">`)
	res.AssertSee(`<link rel="icon" href="/img/logo.svg" type="image/svg+xml">`)
	res.AssertSee(`<link rel="apple-touch-icon" href="/apple-touch-icon.png">`)

	for _, path := range []string{"/img/logo.svg", "/favicon.ico", "/apple-touch-icon.png"} {
		client.Get(path).AssertOK()
	}
}

func TestIconOnlyControlsHaveAccessibleNamesAndTooltips(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/login").AssertOK()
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
	res.AssertDontSee(`href="/pokedex"`)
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
	res.AssertSee(`<a class="nav-link" href="/pokedex">Pokédex</a>`)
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

	pokedex := client.Get("/pokedex").AssertOK()
	pokedex.AssertSee(`<a class="nav-link active" href="/pokedex" aria-current="page">Pokédex</a>`)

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

	client.Get("/pokedex?name=missingno").AssertOK().
		AssertSee(`class="alert alert-danger" role="alert">Pokémon not found.</div>`)
}

func TestRosterRendersCardsWithTypeBadgesAndMatchups(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Pikachu")
	fakePikachu(t, client, "pikachu")

	res := client.ActingAs(user).Get("/teams?version=scarlet").AssertOK()
	res.AssertSee(`class="badge rounded-pill type-electric">Electric</span>`)
	res.AssertSee("Match-ups")
	res.AssertSee(`<div class="small fw-semibold text-body-secondary mb-2">Weak</div>`)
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
	res.AssertSee(iconButton("btn btn-danger", "Remove", "bi-trash"))
	// The Enshrine opener carries visible text and a tooltip (spec 14,
	// decision 4); the modal's submit stays icon-only.
	res.AssertSee(`<button type="button" class="btn btn-primary" data-bs-toggle="modal" data-bs-target="#enshrine-dialog" data-bs-title="Add this roster into your Hall of Fame."><i class="bi bi-trophy me-1" aria-hidden="true"></i>Enshrine this team</button>`)
	res.AssertSee(iconButton("btn btn-primary", "Enshrine team", "bi-trophy"))
	res.AssertDontSee(`<h2 class="h5 card-title">Enshrine this team</h2>`)
	res.AssertDontSee(`></i>Add</button>`)
	res.AssertDontSee(`></i>Remove</button>`)
	res.AssertDontSee(`></i>Enshrine team</button>`)
}

func TestLookupButtonIsIconOnly(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	res := client.ActingAs(user).Get("/pokedex").AssertOK()
	res.AssertSee(iconButton("btn btn-primary w-100", "Look up", "bi-search"))
	res.AssertDontSee(`></i>Look up</button>`)
}

func TestDeleteMemorialButtonIsIconOnly(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	team := seedTeam(t, client, user, "scarlet", "Pikachu")
	enshrine(t, client, team.ID)

	res := client.ActingAs(user).Get("/hall-of-fame").AssertOK()
	res.AssertSee(fmt.Sprintf(`<button type="button" class="btn btn-sm btn-danger" aria-label="Delete memorial" data-bs-toggle="modal" data-bs-target="#delete-memorial-%d" data-bs-title="Delete memorial"><i class="bi bi-trash" aria-hidden="true"></i></button>`, team.ID))
	res.AssertSee(iconButton("btn btn-danger", "Delete memorial", "bi-trash"))
	res.AssertDontSee(`></i>Delete memorial</button>`)
}

func TestLoginButtonsKeepTheirText(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/login").AssertOK()
	res.AssertSee("Continue with GitHub")
	res.AssertSee("Continue with Discord")
}

func TestDrawerHasNoNestedNavLandmark(t *testing.T) {
	client := signedInClient(t)

	client.Get("/teams").AssertOK().AssertDontSee(`aria-label="Site"`)
}

func TestPagesHaveTheirOwnTitles(t *testing.T) {
	client := tests.New(t)
	client.Get("/login").AssertOK().AssertSee("<title>Log in · Poke</title>")

	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)
	signedIn.Get("/teams?version=firered").AssertOK().AssertSee("<title>FireRed team · Poke</title>")
	signedIn.Get("/hall-of-fame").AssertOK().AssertSee("<title>Hall of Fame · Poke</title>")
	signedIn.Get("/pokedex").AssertOK().AssertSee("<title>Pokédex · Poke</title>")
	signedIn.Get("/guides").AssertOK().AssertSee("<title>Game guides · Poke</title>")
	signedIn.Get("/guides/firered/walkthrough/first-badge").AssertOK().AssertSee("<title>1. Beginnings of Your Journey and the First Badge · Pokemon FireRed &amp; LeafGreen · Poke</title>")
}

// Game pickers use no inline JavaScript: Teams links from a Bootstrap
// dropdown, Hall of Fame submits with a button (spec 05, decisions 9 and 11).
func TestGameSelectsHaveNoInlineScript(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)

	teams := signedIn.Get("/teams").AssertOK()
	teams.AssertDontSee("onchange")
	teams.AssertDontSee(`aria-label="Switch game"`)

	hof := signedIn.Get("/hall-of-fame").AssertOK()
	hof.AssertDontSee("onchange")
	hof.AssertSee(iconButton("btn btn-outline-primary", "Filter", "bi-funnel"))

	signedIn.Get("/pokedex").AssertOK().AssertDontSee("onchange")
}

func TestDeletingAMemorialConfirmsInAModal(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	team := seedTeam(t, client, user, "scarlet", "Pikachu")
	enshrine(t, client, team.ID)

	res := client.ActingAs(user).Get("/hall-of-fame").AssertOK()
	res.AssertDontSee("confirm(")
	res.AssertDontSee("onsubmit")
	res.AssertSeeInOrder(
		fmt.Sprintf(`<div class="modal fade" id="delete-memorial-%d" data-bs-backdrop="static"`, team.ID),
		fmt.Sprintf(`<form method="POST" action="/hall-of-fame/%d" class="modal-content">`, team.ID),
		"Delete this memorial?",
		iconButton("btn btn-danger", "Delete memorial", "bi-trash"),
	)
}

func TestRemovingAPokemonConfirmsInAModal(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Pikachu")
	fakePikachu(t, client, "pikachu")

	res := client.ActingAs(user).Get("/teams?version=scarlet").AssertOK()
	res.AssertSee(`<button type="button" class="btn btn-sm btn-danger" aria-label="Remove" data-bs-toggle="modal" data-bs-target="#remove-member-0" data-bs-title="Remove"><i class="bi bi-trash" aria-hidden="true"></i></button>`)
	res.AssertSeeInOrder(
		`<div class="modal fade" id="remove-member-0" tabindex="-1" aria-labelledby="remove-member-0-title" aria-hidden="true">`,
		`<form method="POST" action="/teams/Pikachu?version=scarlet" class="modal-content">`,
		`name="_method" value="DELETE"`,
		"Remove Pikachu?",
		"leaves your Scarlet team. You can add it back at any time.",
		iconButton("btn btn-danger", "Remove", "bi-trash"),
	)
	res.AssertDontSee(iconButton("btn btn-sm btn-danger", "Remove", "bi-trash"))
}

func TestEnshriningConfirmsInAModal(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Pikachu")
	fakePikachu(t, client, "pikachu")

	client.ActingAs(user).Get("/teams?version=scarlet").AssertOK().AssertSeeInOrder(
		`<div class="modal fade" id="enshrine-dialog"`,
		`<form method="POST" action="/teams/enshrine" class="modal-content">`,
		`name="title"`,
		`name="notes"`,
		iconButton("btn btn-primary", "Enshrine team", "bi-trophy"),
	)
}

func TestMatchupsUseABootstrapAccordion(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Pikachu")
	fakePikachu(t, client, "pikachu")

	res := client.ActingAs(user).Get("/teams?version=scarlet").AssertOK()
	res.AssertDontSee("<details")
	res.AssertSeeInOrder(
		`<div class="accordion accordion-flush border-top">`,
		`<button class="accordion-button collapsed px-4" type="button" data-bs-toggle="collapse" data-bs-target="#matchups-0" aria-expanded="false" aria-controls="matchups-0">Match-ups</button>`,
		`<div id="matchups-0" class="accordion-collapse collapse">`,
		`<ul class="list-group list-group-flush border-top">`,
		`<li class="list-group-item px-4 py-3">`, "Weak",
		`<li class="list-group-item px-4 py-3">`, "Resistant",
		`<li class="list-group-item px-4 py-3">`, "Immune",
	)
	res.AssertSee(`<img src="https://example.com/pikachu.png" alt="">`)
}

func TestTeamsViewOtherTeamsIsAGroupedDropup(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	setCurrent(t, client, user.ID, "emerald")

	res := client.ActingAs(user).Get("/teams?version=firered").AssertOK()
	res.AssertDontSee(`<select id="version"`)
	res.AssertDontSee(`id="game-picker"`)
	res.AssertSee(`<h1 class="h2 mb-0">Team</h1>
    <span class="text-body-secondary">FireRed</span>`)
	// At the bottom, after the roster; no game is highlighted, and the current
	// game carries the badge (spec 14, decisions 5 and 6).
	res.AssertSeeInOrder(
		`<h2 class="h4">Roster</h2>`,
		`<div class="dropup">`,
		`<button class="btn btn-outline-primary dropdown-toggle" type="button" id="other-teams" data-bs-toggle="dropdown" aria-expanded="false">`,
		`<i class="bi bi-people me-1" aria-hidden="true"></i>View other teams`,
		`<ul class="dropdown-menu game-picker-menu" aria-labelledby="other-teams">`,
		`<h6 class="dropdown-header">Generation I</h6>`,
		`<a class="dropdown-item" href="/teams?version=red">Red</a>`,
		`<h6 class="dropdown-header">Generation III</h6>`,
		`<a class="dropdown-item" href="/teams?version=emerald">Emerald<span class="badge text-bg-secondary ms-2">Current</span></a>`,
		`<a class="dropdown-item" href="/teams?version=firered">FireRed</a>`,
		`<h6 class="dropdown-header">Generation IX</h6>`,
		`<a class="dropdown-item" href="/teams?version=scarlet">Scarlet</a>`,
		`<a class="dropdown-item" href="/games"><i class="bi bi-gear me-2" aria-hidden="true"></i>Choose my games…</a>`,
	)
	res.AssertDontSee(`href="/teams?version=firered" aria-current`)
	// An empty team has no Enshrine button, but still offers other teams.
	res.AssertDontSee("Enshrine this team")
}

func TestEmptyStatesRenderAsStatusAlerts(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	signedIn := client.ActingAs(user)

	signedIn.Get("/teams?version=scarlet").AssertOK().
		AssertSee(`<div class="alert alert-secondary" role="status">Your Scarlet team is empty.`)
	signedIn.Get("/hall-of-fame").AssertOK().
		AssertSee(`<div class="alert alert-secondary" role="status">No enshrined teams yet.`)
}

func TestFieldErrorsShowOnTheField(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).WithHeader("Referer", "/teams").Post("/teams", url.Values{"version": {"scarlet"}}).
		AssertSee(`class="form-control is-invalid"`).
		AssertSee(`aria-invalid="true" aria-describedby="pokemon-feedback"`).
		AssertSee(`<div id="pokemon-feedback" class="invalid-feedback">`)
}

// A rejected Enshrine form reopens its dialog so the field error and the
// typed notes are visible; an ordinary page load keeps it closed.
func TestEnshrineDialogReopensAfterAFieldError(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Pikachu")
	fakePikachu(t, client, "pikachu")
	signedIn := client.ActingAs(user)

	signedIn.Get("/teams?version=scarlet").AssertOK().AssertDontSee("data-show-on-load")

	signedIn.WithHeader("Referer", "/teams?version=scarlet").
		Post("/teams/enshrine", url.Values{"version": {"scarlet"}, "notes": {strings.Repeat("a", 2001)}}).
		AssertSee(`aria-labelledby="enshrine-dialog-title" aria-hidden="true" data-show-on-load>`).
		AssertSee(`aria-describedby="notes-feedback"`)
}
