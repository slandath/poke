# 04 — GitHub + Discord Auth

**Status:** Accepted (2026-12-22, owner; built and tested, every acceptance box checked in PR #13)
**Amendment (2026-12-24, owner):** login wall: every page except login, OAuth and `/up` requires sign-in, and a signed-out visitor is redirected to `/login`.
**Amendment (2026-12-28, owner, PR #16):** linked provider accounts are stored. A new `social_accounts` table (`user_id`, `provider`, `provider_id`, unique on provider + provider id) holds every provider a user has signed in with, backfilled from `users.provider`/`provider_id`, which stay as they are. Sign-in matches the provider account first, and uses the verified email only to link a provider account seen for the first time. So changing your email at a provider no longer creates a second account (issue #1, "Two providers").
**Stack:** stock Laravel Go auth (framework social login + registered OAuth2 provider pattern, per mtgPrice)

## Goal

Typical Laravel-app accounts with OAuth via GitHub and Discord only. No email/password, no Auth0/HubSpot.

## Known facts

- mtgPrice precedent: GitHub via the framework's social login, Discord as a registered OAuth2 provider; same verified email on a second provider links into the existing account instead of creating a duplicate; new accounts need a verified email; cancelled logins return to the login page; banned users (until `ban_expires`) are logged out on next request and refused re-login.
- Callback URLs (agent decision, PR #11): production sets `GITHUB_REDIRECT_URI` and `DISCORD_REDIRECT_URI` to `https://poke.tomslanda.com/auth/<provider>/callback`, matching the URL registered with each provider. They must be explicit: behind Railway's proxy the app sees plain `http`, so a callback built from the request would not match.
- Current poke app uses Better Auth (GitHub + email/password) — the rewrite drops passwords entirely.

## Scope

In scope:
- Login page with GitHub + Discord buttons only; sessions + logout; every page except login, OAuth and `/up` requires sign-in, and a guest is redirected to login, then back to the page they asked for. A new public page needs owner approval (spec 07 decision 6).
- Account linking: second provider with the same verified email links to the existing user, never duplicates. Once linked, a provider account keeps signing in as that user even if its email later changes (amendment 2026-12-28).
- Verified email required for new accounts; unverified/cancelled OAuth flow returns to login with a message.
- Per-user scoping everywhere (teams, memorials): another user's id reads as not-found, never forbidden-or-leak.
- Minimal roles/bans carried over only as needed for abuse (defer full admin matrix unless the teams spec requires it).

Out of scope: email/password storage, resets, Auth0/HubSpot, additional providers, public profile pages.

## Acceptance

- [x] Guest hitting any page redirects to login; login page shows GitHub + Discord only. (tests: `TestGuestIsRedirectedToLogin`, `TestLoginPageOffersOnlyGitHubAndDiscord`; verified 2026-12-28, PR #13)
- [x] GitHub login with verified email creates an account; same verified email via Discord links to it (one user, two providers). (tests: `TestPeopleCanSignUpWithGitHub`, `TestGitHubAccountLinksDiscordByVerifiedEmail`; the owner signed in on production with both GitHub and Discord on 2026-12-28 (#7); verified 2026-12-28, PR #13)
- [x] Unverified email or cancelled OAuth → back to login with a message, no account created. (tests: `TestUnverifiedEmailsCannotSignUp`, `TestCancelledLoginsReturnToLogin`; verified 2026-12-28, PR #13)
- [x] User A cannot read User B's team or memorial by id (not-found, same as missing). (tests: `TestUsersOnlySeeTheirOwnMemorials`, `TestUsersCannotDeleteEachOthersMemorials` (404); teams are only looked up by the signed-in user and version, never by id; verified 2026-12-28, PR #13)
- [x] Logout ends the session; next team request redirects to login. (test: `TestLogoutEndsTheSession`; verified 2026-12-28, PR #13)
- [x] A linked provider account signs in as the same user after its email changes at the provider; every sign-up and first link records a `social_accounts` row (tests: `TestDiscordStaysLinkedWhenItsEmailChanges`, `TestSignUpRecordsTheProviderAccount`; migration backfill checked on a local database; PR #16).

## Go test checks (`go test ./...`)

- Feature tests with subsystem fakes: OAuth callback happy path (GitHub creates, Discord links on same verified email, a linked Discord account survives an email change), unverified email refused, cancelled flow → login redirect, guest → login redirect on every page (`TestGuestIsRedirectedToLogin`), login returns to the intended page, cross-user id → 404, logout clears session.
- No live OAuth, no real email delivery, no external network in tests.
