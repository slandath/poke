# 04 — GitHub + Discord Auth

**Status:** Accepted (2026-12-22, owner; built and tested, every acceptance box checked in PR #13). Reopened by the 2026-12-30 amendment, whose boxes are open.
**Amendment (2026-12-24, owner):** login wall: every page except login, OAuth and `/up` requires sign-in, and a signed-out visitor is redirected to `/login`.
**Amendment (2026-12-28, owner, PR #16):** linked provider accounts are stored. A new `social_accounts` table (`user_id`, `provider`, `provider_id`, unique on provider + provider id) holds every provider a user has signed in with, backfilled from `users.provider`/`provider_id`, which stay as they are. Sign-in matches the provider account first, and uses the verified email only to link a provider account seen for the first time. So changing your email at a provider no longer creates a second account (issue #1, "Two providers").
**Amendment (2026-12-30, owner, PR #21): connect a provider while signed in.** The owner approved it as written on 2026-12-30. Decision 2's flow check was added in review (agent decision, PR #21). Account linking only works when both providers report the same verified email. The owner's own GitHub and Discord report different addresses, so their first Discord sign-in on 2026-12-28 (#7) made a second account. The agent merged it into the GitHub account by hand on 2026-12-30 with the owner's approval (#17). Any user whose second provider reports a different email the first time they sign in with it gets the same split, and #16 makes it stick. A user who linked both providers while the emails matched can still change one email later without splitting (amendment 2026-12-28). Decisions:
1. A signed-in user can connect the provider they haven't linked yet, whatever email it reports. The account menu in the layout (next to Log out) shows **Connect GitHub** or **Connect Discord** for each provider with no `social_accounts` row for that user. Each is an outline link-button with the provider icon and visible text, like the login buttons, which spec 05 decision 11 lets keep their text. An icon-only provider logo under "Signed in as" would read as signing in (agent decision, PR #22).
2. The link goes through the existing OAuth routes, so no new redirect URI has to be registered with GitHub or Discord, and no Railway variable changes. `/auth/{provider}/redirect` and `/auth/{provider}/callback` move out of the guest-only group. When a signed-in user starts the redirect, the session records a connect flow: the provider and that user's id. The callback links only when the session holds a connect flow for that provider whose user id is the signed-in user. It then links the provider account, clears the flow, and returns to `/teams` with a message. A signed-out callback signs in as today and clears any leftover connect flow. A signed-in callback with no matching connect flow (for example, a sign-in started while signed out, finished after signing in as someone else in another tab) links nothing and returns to `/teams` with a message. This check was added in review (agent decision, PR #21). No new pages; the redirect and callback stay public as they are now.
3. A provider account already linked to a **different** user is refused with a message ("That Discord account is already linked to another account."). It is never moved, because moving it would hand one user's sign-in to another. Linking an account already linked to the current user says it is already connected.
4. Accounts already split stay split; merging them is a manual, owner-approved data fix (like #17), not a feature.
5. The acceptance boxes marked "amendment 2026-12-30" below cover this, and `specs/active.md` points at this spec until they are checked.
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
- [x] GitHub login with verified email creates an account; same verified email via Discord links to it (one user, two providers). (tests: `TestPeopleCanSignUpWithGitHub`, `TestGitHubAccountLinksDiscordByVerifiedEmail`; the owner signed in on production with both GitHub and Discord on 2026-12-28 (#7), but those providers report different emails, so that Discord sign-in created a second account instead of linking. It was merged by hand on 2026-12-30 (#17), so #7 doesn't prove linking; verified 2026-12-28, PR #13)
- [x] Unverified email or cancelled OAuth → back to login with a message, no account created. (tests: `TestUnverifiedEmailsCannotSignUp`, `TestCancelledLoginsReturnToLogin`; verified 2026-12-28, PR #13)
- [x] User A cannot read User B's team or memorial by id (not-found, same as missing). (tests: `TestUsersOnlySeeTheirOwnMemorials`, `TestUsersCannotDeleteEachOthersMemorials` (404); teams are only looked up by the signed-in user and version, never by id; verified 2026-12-28, PR #13)
- [x] Logout ends the session; next team request redirects to login. (test: `TestLogoutEndsTheSession`; verified 2026-12-28, PR #13)
- [x] A linked provider account signs in as the same user after its email changes at the provider; every sign-up and first link records a `social_accounts` row (tests: `TestDiscordStaysLinkedWhenItsEmailChanges`, `TestSignUpRecordsTheProviderAccount`; migration backfill checked on a local database; PR #16).
- [x] (amendment 2026-12-30) A signed-in GitHub user connects a Discord account with a different email, and both providers then sign in as that one user (test: `TestSignedInUserConnectsDiscordWithADifferentEmail`; PR #22).
- [x] (amendment 2026-12-30) A provider account already linked to another user is refused with a message and stays linked where it was. Connecting one already linked to the current user says it is already connected (tests: `TestConnectingAProviderLinkedToAnotherUserIsRefused`, `TestConnectingAnAlreadyConnectedProviderSaysSo`; PR #22).
- [x] (amendment 2026-12-30) A signed-in callback with no matching connect flow links nothing (tests: `TestSignedInCallbackWithoutAConnectFlowLinksNothing`; a cancelled connect returns to Teams, `TestCancelledConnectReturnsToTeams`; PR #22).
- [x] (amendment 2026-12-30) The account menu offers Connect only for providers the user hasn't linked (test, plus light and dark screenshots at phone and desktop widths, spec 07 decision 11). (test: `TestAccountMenuOffersConnectOnlyForUnlinkedProviders`; screenshots in `pr-screenshots/pr-22/`, posted on PR #22)
- [x] (amendment 2026-12-30) After it deploys, the owner connects a provider and signs in with both on production (spec 07 decision 12). (Owner signed in with GitHub and with Discord on production on 2026-12-30; both reach the same account and team (#23). The owner's account already had both providers linked, so the connect step is covered by #22's tests instead; agent decision, PR #26.)

## Go test checks (`go test ./...`)

- Feature tests with subsystem fakes: OAuth callback happy path (GitHub creates, Discord links on same verified email, a linked Discord account survives an email change), unverified email refused, cancelled flow → login redirect, connect while signed in (different email links; linked-to-another refused; no matching connect flow links nothing), guest → login redirect on every page (`TestGuestIsRedirectedToLogin`), login returns to the intended page, cross-user id → 404, logout clears session.
- No live OAuth, no real email delivery, no external network in tests.
