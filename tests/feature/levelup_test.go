package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

// Level up (spec 13): a +1 button on BDSP Teams cards.

func levelForm(version string) url.Values {
	return url.Values{"version": {version}}
}

func storedMember(t *testing.T, client *laraveltest.Client, teamID int64, name string) models.TeamPokemon {
	t.Helper()
	member, err := model.Query[models.TeamPokemon]().WhereEq("team_id", teamID).WhereEq("name", name).First(client.Context())
	if err != nil {
		t.Fatalf("loading %s: %v", name, err)
	}

	return member
}

func levelOf(member models.TeamPokemon) int {
	if member.Level == nil {
		return 0
	}

	return *member.Level
}

func TestGuestsAreRedirectedToLoginOnLevelUp(t *testing.T) {
	client := tests.New(t)

	client.Post("/teams/Piplup/level", levelForm("brilliant-diamond")).AssertRedirect("/login")
}

func TestLevelUpAddsOneLevelAndReturnsToTheCard(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	stubBattleWorld(lookupFake(client))
	team := seedTeam(t, client, user, "brilliant-diamond", "Piplup", "Geodude")
	setBattleData(t, client, team.ID, "Piplup", 20, "modest", "surf", "water-gun")

	signedIn := client.ActingAs(user)
	signedIn.Get("/teams?version=brilliant-diamond").AssertOK().
		AssertSeeInOrder(
			`<article class="card" id="member-Piplup">`,
			`<h3 class="h5 card-title mb-0">Piplup</h3>`,
			`<span class="text-body-secondary">lvl 20</span>`,
			// The footer reads Edit, Level up, then Remove (spec 14, decision 2).
			`<div class="card-footer`,
			`<a href="/teams/Piplup/edit?version=brilliant-diamond" class="btn btn-sm btn-outline-secondary" aria-label="Edit"`,
			`<form method="POST" action="/teams/Piplup/level">`,
			`<input type="hidden" name="version" value="brilliant-diamond">`,
			`<button type="submit" class="btn btn-sm btn-outline-primary" aria-label="Level up Piplup" data-bs-toggle="tooltip" data-bs-title="Level up Piplup"><i class="bi bi-chevron-double-up" aria-hidden="true"></i></button>`,
			`aria-label="Remove"`,
			`<article class="card" id="member-Geodude">`,
			`<div class="card-footer`,
			`<a href="/teams/Geodude/edit?version=brilliant-diamond" class="btn btn-sm btn-outline-secondary" aria-label="Edit"`,
			`<a href="/teams/Geodude/edit?version=brilliant-diamond" class="btn btn-sm btn-outline-primary">Set level</a>`,
			`aria-label="Remove"`,
		).
		AssertDontSee(`action="/teams/Geodude/level"`)

	signedIn.From("/teams?version=brilliant-diamond").
		Post("/teams/Piplup/level", levelForm("brilliant-diamond")).
		AssertRedirect("/teams?version=brilliant-diamond#member-Piplup").
		AssertSee(`<span class="text-body-secondary">lvl 21</span>`).
		AssertDontSee(`class="alert`)

	// A second tap makes a second level.
	signedIn.Post("/teams/Piplup/level", levelForm("brilliant-diamond")).
		AssertRedirect("/teams?version=brilliant-diamond#member-Piplup")

	member := storedMember(t, client, team.ID, "Piplup")
	if levelOf(member) != 22 {
		t.Fatalf("level = %d, want 22", levelOf(member))
	}
	// Only the level changes (spec 13, detail 14).
	if member.Nature == nil || *member.Nature != "modest" || member.Move1 == nil || *member.Move1 != "surf" ||
		member.Move2 == nil || *member.Move2 != "water-gun" || member.Move3 != nil || member.Move4 != nil {
		t.Fatalf("battle data changed: %+v", member)
	}
}

func TestLevelUpNeedsALevelFirst(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	stubBattleWorld(lookupFake(client))
	team := seedTeam(t, client, user, "brilliant-diamond", "Piplup")

	client.ActingAs(user).Post("/teams/Piplup/level", levelForm("brilliant-diamond")).
		AssertRedirect("/teams/Piplup/edit?version=brilliant-diamond").
		AssertSee("Set a level first.")

	if member := storedMember(t, client, team.ID, "Piplup"); member.Level != nil {
		t.Fatalf("level = %d, want none", *member.Level)
	}
}

func TestLevelUpStopsAt100(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	stubBattleWorld(lookupFake(client))
	team := seedTeam(t, client, user, "brilliant-diamond", "Piplup")
	setBattleData(t, client, team.ID, "Piplup", 100, "", "surf")

	signedIn := client.ActingAs(user)
	signedIn.Get("/teams?version=brilliant-diamond").AssertOK().
		AssertSee(`<span class="text-body-secondary">lvl 100</span>`).
		AssertSee(`<button type="submit" class="btn btn-sm btn-outline-primary" aria-label="Level up Piplup" disabled><i class="bi bi-chevron-double-up" aria-hidden="true"></i></button>`).
		AssertDontSee(`data-bs-title="Level up Piplup"`)

	signedIn.Post("/teams/Piplup/level", levelForm("brilliant-diamond")).
		AssertRedirect("/teams?version=brilliant-diamond#member-Piplup").
		AssertSee("Piplup is already lvl 100.")

	if level := levelOf(storedMember(t, client, team.ID, "Piplup")); level != 100 {
		t.Fatalf("level = %d, want 100", level)
	}
}

func TestLevelUpIsOnlyForGamesWithDamageRules(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	stubBattleWorld(lookupFake(client))
	team := seedTeam(t, client, user, "firered", "Piplup")
	setBattleData(t, client, team.ID, "Piplup", 20, "", "surf")

	signedIn := client.ActingAs(user)
	signedIn.Get("/teams?version=firered").AssertOK().
		AssertSee(`<h3 class="h5 card-title mb-2">Piplup</h3>`).
		AssertDontSee("lvl 20").
		AssertDontSee("Level up").
		AssertDontSee("Set level")

	signedIn.Post("/teams/Piplup/level", levelForm("firered")).
		AssertRedirect("/teams?version=firered").
		AssertSee("Battle data is only used in Brilliant Diamond and Shining Pearl.")
	signedIn.Post("/teams/Piplup/level", levelForm("nope")).
		AssertRedirect("/teams").
		AssertSee("Unknown game version.")

	if level := levelOf(storedMember(t, client, team.ID, "Piplup")); level != 20 {
		t.Fatalf("level = %d, want 20", level)
	}
}

func TestPeopleCannotLevelAnotherUsersOrAMemorialsMember(t *testing.T) {
	client := tests.New(t)
	owner := createUser(t, client, nil)
	other := createUser(t, client, nil)
	stubBattleWorld(lookupFake(client))
	theirs := seedTeam(t, client, owner, "brilliant-diamond", "Piplup")
	setBattleData(t, client, theirs.ID, "Piplup", 20, "", "surf")
	seedTeam(t, client, other, "brilliant-diamond", "Geodude")

	client.ActingAs(other).Post("/teams/Piplup/level", levelForm("brilliant-diamond")).
		AssertRedirect("/teams?version=brilliant-diamond").
		AssertSee("That Pokémon isn&#39;t on your team.")
	if level := levelOf(storedMember(t, client, theirs.ID, "Piplup")); level != 20 {
		t.Fatalf("another user's level = %d, want 20", level)
	}

	// A memorial's member can't be levelled either, even by its owner.
	memorial := seedTeam(t, client, owner, "shining-pearl", "Chimchar")
	setBattleData(t, client, memorial.ID, "Chimchar", 30, "", "")
	enshrine(t, client, memorial.ID)
	client.ActingAs(owner).Post("/teams/Chimchar/level", levelForm("shining-pearl")).
		AssertRedirect("/teams?version=shining-pearl").
		AssertSee("That Pokémon isn&#39;t on your team.")
	if level := levelOf(storedMember(t, client, memorial.ID, "Chimchar")); level != 30 {
		t.Fatalf("memorial level = %d, want 30", level)
	}
}

func TestHallOfFameShowsMemorialLevels(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	memorial := seedTeam(t, client, user, "brilliant-diamond", "Piplup", "Geodude")
	setBattleData(t, client, memorial.ID, "Piplup", 36, "", "surf")
	enshrine(t, client, memorial.ID)

	client.ActingAs(user).Get("/hall-of-fame").AssertOK().
		AssertSeeInOrder(
			`<span class="badge text-bg-secondary">Piplup lvl 36</span>`,
			`<span class="badge text-bg-secondary">Geodude</span>`,
		).
		AssertDontSee("Level up")
}
