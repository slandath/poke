package feature_test

import (
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func createUser(t testing.TB, client *laraveltest.Client, mutate func(*models.User)) *models.User {
	t.Helper()
	user := client.Create(factories.User, func(user *models.User) {
		if mutate != nil {
			mutate(user)
		}
	})
	return &user
}

// signedInClient returns a test client signed in as a new user. Every page
// except login, OAuth and /up requires sign-in.
func signedInClient(t testing.TB) *laraveltest.Client {
	t.Helper()
	client := tests.New(t)

	return client.ActingAs(createUser(t, client, nil))
}

func githubProfile() *social.Profile {
	return &social.Profile{
		ID:            "github-123",
		Name:          "Ash Ketchum",
		Nickname:      "ashketchum",
		Email:         "ash@example.com",
		EmailVerified: true,
	}
}

func discordProfile() *social.Profile {
	return &social.Profile{
		ID:            "discord-456",
		Name:          "Misty",
		Nickname:      "misty",
		Email:         "misty@example.com",
		EmailVerified: true,
	}
}

func TestLoginPageShowsProviders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().
		AssertSee("Continue with GitHub").
		AssertSee("Continue with Discord")
}

func TestLoggedInUsersLeaveTheLoginPage(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).Get("/login").AssertRedirect("/")
	client.ActingAs(user).Get("/").AssertRedirect("/teams")
}

func TestPeopleCanSignUpWithGitHub(t *testing.T) {
	client := tests.New(t)
	github := client.FakeSocial(social.GitHub, githubProfile())

	github.Get("/auth/github/redirect").AssertRedirect("https://social.fake/github/authorize")
	github.Get("/auth/github/callback").AssertRedirect("/teams")

	client.Get("/").AssertOK().AssertSee("Ash Ketchum")
	client.AssertDatabaseHas("users", db.Values{
		"email":       "ash@example.com",
		"provider":    "github",
		"provider_id": "github-123",
	})
}

func TestPeopleCanSignUpWithDiscord(t *testing.T) {
	client := tests.New(t)
	discord := client.FakeSocial("discord", discordProfile())

	discord.Get("/auth/discord/callback").AssertRedirect("/teams")

	client.AssertDatabaseHas("users", db.Values{
		"email":       "misty@example.com",
		"provider":    "discord",
		"provider_id": "discord-456",
	})
}

func TestSecondProviderLinksByVerifiedEmail(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.User, func(user *models.User) {
		user.Email = "ash@example.com"
	})
	github := client.FakeSocial(social.GitHub, githubProfile())

	github.Get("/auth/github/callback").AssertRedirect("/teams")

	client.AssertDatabaseMissing("users", db.Values{"email": "ash@example.com", "id": existing.ID + 1})
	client.AssertDatabaseHas("users", db.Values{
		"email":       "ash@example.com",
		"provider":    "github",
		"provider_id": "github-123",
	})
}

func TestUnverifiedEmailsCannotSignUp(t *testing.T) {
	client := tests.New(t)
	profile := githubProfile()
	profile.EmailVerified = false
	github := client.FakeSocial(social.GitHub, profile)

	github.Get("/auth/github/callback").AssertRedirect("/login").
		AssertSee("We couldn't confirm your email address.")

	client.AssertDatabaseMissing("users", db.Values{"email": "ash@example.com"})
}

func TestCancelledLoginsReturnToLogin(t *testing.T) {
	client := tests.New(t)

	client.FakeSocialDenied(social.GitHub).Get("/auth/github/callback").AssertRedirect("/login").
		AssertSee("Login was cancelled.")
	client.AssertDatabaseEmpty("users")
}

func TestUnknownProvidersAreNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/auth/twitter/redirect").AssertStatus(404)
}

func TestGuestsCannotLogOut(t *testing.T) {
	client := tests.New(t)

	client.Post("/logout", nil).AssertRedirect("/login")
}

func TestPeopleCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	signedIn := client.ActingAs(user)
	signedIn.Post("/logout", nil).AssertRedirect("/login")

	client.Get("/login").AssertOK()
}

func TestSecondProviderLinksRegardlessOfEmailCase(t *testing.T) {
	client := tests.New(t)
	existing := createUser(t, client, func(user *models.User) {
		user.Email = "Ash@Example.com"
	})

	client.FakeSocial(social.GitHub, githubProfile()).
		Get("/auth/github/callback").AssertRedirect("/teams")

	client.AssertDatabaseMissing("users", db.Values{"email": "ash@example.com"})
	client.AssertDatabaseHas("users", db.Values{"id": existing.ID, "provider": "github"})
}

func TestDiscordUsesTheConfiguredRedirectURI(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"DISCORD_CLIENT_ID":     "discord-client",
		"DISCORD_CLIENT_SECRET": "discord-secret",
		"DISCORD_REDIRECT_URI":  "https://poke.example.com/auth/discord/callback",
	}))

	client.Get("/auth/discord/redirect").
		AssertRedirectContains("https://discord.com/oauth2/authorize").
		AssertRedirectContains("redirect_uri=https%3A%2F%2Fpoke.example.com%2Fauth%2Fdiscord%2Fcallback")
}

func TestLoginPageOffersOnlyGitHubAndDiscord(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/login").AssertOK()
	res.AssertSeeHTML(`href="/auth/github/redirect"`)
	res.AssertSeeHTML(`href="/auth/discord/redirect"`)
	res.AssertDontSee(`type="password"`)
	res.AssertDontSee(`type="email"`)
	res.AssertDontSee(`/auth/google`)
}

func TestGitHubAccountLinksDiscordByVerifiedEmail(t *testing.T) {
	client := tests.New(t)
	client.FakeSocial(social.GitHub, githubProfile()).
		Get("/auth/github/callback").AssertRedirect("/teams")
	client.Post("/logout", nil).AssertRedirect("/login")

	profile := discordProfile()
	profile.Email = "ash@example.com"
	client.FakeSocial("discord", profile).
		Get("/auth/discord/callback").AssertRedirect("/teams")

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{
		"email":       "ash@example.com",
		"provider":    "github",
		"provider_id": "github-123",
	})
}

func TestLogoutEndsTheSession(t *testing.T) {
	client := tests.New(t)
	github := client.FakeSocial(social.GitHub, githubProfile())
	github.Get("/auth/github/callback").AssertRedirect("/teams")
	client.Get("/teams").AssertOK().AssertSee("Ash Ketchum")

	client.Post("/logout", nil).AssertRedirect("/login")

	client.Get("/teams").AssertRedirect("/login")
}

func TestSignUpRecordsTheProviderAccount(t *testing.T) {
	client := tests.New(t)
	client.FakeSocial(social.GitHub, githubProfile()).
		Get("/auth/github/callback").AssertRedirect("/teams")

	client.AssertDatabaseHas("social_accounts", db.Values{
		"provider":    "github",
		"provider_id": "github-123",
	})
}

func TestDiscordStaysLinkedWhenItsEmailChanges(t *testing.T) {
	client := tests.New(t)
	client.FakeSocial(social.GitHub, githubProfile()).
		Get("/auth/github/callback").AssertRedirect("/teams")
	client.Post("/logout", nil).AssertRedirect("/login")

	// First Discord sign-in links by the shared verified email.
	discord := discordProfile()
	discord.Email = "ash@example.com"
	client.FakeSocial("discord", discord).
		Get("/auth/discord/callback").AssertRedirect("/teams")
	client.Post("/logout", nil).AssertRedirect("/login")
	client.AssertDatabaseHas("social_accounts", db.Values{"provider": "discord", "provider_id": "discord-456"})

	// Later the Discord email changes; the same Discord account still signs in
	// as the same user instead of creating a second one.
	discord.Email = "ash.new@example.com"
	client.FakeSocial("discord", discord).
		Get("/auth/discord/callback").AssertRedirect("/teams")
	client.Get("/teams").AssertOK().AssertSee("Ash Ketchum")

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseCount("social_accounts", 2)
}

// signUpWithGitHub signs the client up as Ash with GitHub.
func signUpWithGitHub(t testing.TB, client *laraveltest.Client) {
	t.Helper()
	client.FakeSocial(social.GitHub, githubProfile()).
		Get("/auth/github/callback").AssertRedirect("/teams")
}

func TestSignedInUserConnectsDiscordWithADifferentEmail(t *testing.T) {
	client := tests.New(t)
	signUpWithGitHub(t, client)

	// Discord reports a different email than GitHub, so it can't link by email.
	discord := client.FakeSocial("discord", discordProfile())
	discord.Get("/auth/discord/redirect").AssertRedirect("https://social.fake/discord/authorize")
	discord.Get("/auth/discord/callback").AssertRedirect("/teams").
		AssertSee("Discord connected. You can now sign in with Discord.")

	client.Post("/logout", nil).AssertRedirect("/login")
	discord.Get("/auth/discord/callback").AssertRedirect("/teams").AssertSee("Ash Ketchum")

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseCount("social_accounts", 2)
}

func TestConnectingAProviderLinkedToAnotherUserIsRefused(t *testing.T) {
	client := tests.New(t)
	misty := createUser(t, client, func(user *models.User) { user.Email = "misty@example.com" })
	mistysDiscord := models.SocialAccount{UserID: misty.ID, Provider: "discord", ProviderID: "discord-456"}
	if err := model.Create(client.Context(), &mistysDiscord); err != nil {
		t.Fatal(err)
	}
	signUpWithGitHub(t, client)

	discord := client.FakeSocial("discord", discordProfile())
	discord.Get("/auth/discord/redirect")
	discord.Get("/auth/discord/callback").AssertRedirect("/teams").
		AssertSee("That Discord account is already linked to another account.")

	client.AssertDatabaseCount("social_accounts", 2)
	client.AssertDatabaseHas("social_accounts", db.Values{"provider": "discord", "provider_id": "discord-456", "user_id": misty.ID})
}

func TestConnectingAnAlreadyConnectedProviderSaysSo(t *testing.T) {
	client := tests.New(t)
	signUpWithGitHub(t, client)

	github := client.FakeSocial(social.GitHub, githubProfile())
	github.Get("/auth/github/redirect")
	github.Get("/auth/github/callback").AssertRedirect("/teams").
		AssertSee("Your GitHub account is already connected.")

	client.AssertDatabaseCount("social_accounts", 1)
}

func TestSignedInCallbackWithoutAConnectFlowLinksNothing(t *testing.T) {
	client := tests.New(t)

	// A Discord sign-in started while signed out, then a GitHub sign-in in
	// another tab, then the Discord callback: nothing is linked.
	discord := client.FakeSocial("discord", discordProfile())
	discord.Get("/auth/discord/redirect").AssertRedirect("https://social.fake/discord/authorize")
	signUpWithGitHub(t, client)
	discord.Get("/auth/discord/callback").AssertRedirect("/teams").
		AssertSee("That sign-in wasn't started from this account, so nothing was connected.")

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseMissing("social_accounts", db.Values{"provider": "discord"})
}

func TestCancelledConnectReturnsToTeams(t *testing.T) {
	client := tests.New(t)
	signUpWithGitHub(t, client)

	client.FakeSocialDenied("discord").Get("/auth/discord/callback").AssertRedirect("/teams").
		AssertSee("Connecting was cancelled.")
	client.AssertDatabaseCount("social_accounts", 1)
}

func TestAccountMenuOffersConnectOnlyForUnlinkedProviders(t *testing.T) {
	client := tests.New(t)
	signUpWithGitHub(t, client)

	res := client.Get("/teams").AssertOK()
	res.AssertSeeHTML(`href="/auth/discord/redirect"><i class="bi bi-discord me-2" aria-hidden="true"></i>Connect Discord</a>`)
	res.AssertDontSee("Connect GitHub")

	discord := client.FakeSocial("discord", discordProfile())
	discord.Get("/auth/discord/redirect")
	discord.Get("/auth/discord/callback").AssertRedirect("/teams").AssertDontSee("Connect Discord")
}
