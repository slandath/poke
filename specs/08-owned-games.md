# 08 — Owned games

**Status:** Accepted (2026-12-30, owner: "spec 08 approved - ship it", recorded on PR #29). It was written from the owner's request and answers in the agent session the same day. The owner accepted decisions 4–9 as proposed.
**Stack:** stock Laravel Go: one forward-only migration, one model, one resource handler, server-rendered view; Bootstrap 5.3 components (spec 05, `bootstrap-ui` skill)
**Supersedes:** nothing. Specs 01, 02 and 05 keep their behavior. This only narrows which games their pickers list.

## Goal

The game pickers list all 53 allowlisted versions, including ones most players will never play (Red (Japan), Green (Japan), Blue (Japan), …). Let each user say which games they own, so the pickers on Teams, Lookup and Hall of Fame list just those games.

## Owner decisions (2026-12-30)

1. **Where to choose: a "My games" page.** It's linked from the account menu (next to Log out) and from a "Choose my games…" item at the bottom of the Teams game picker (spec 05, PR #28). Every allowlisted game is a toggle button, grouped by generation (`pokeapi.GameGenerations`), with one Save button.
2. **Scope: every game picker.** That's the Teams dropdown, the Lookup Game select and the Hall of Fame Filter select. A game the user has already played stays listed even if they don't mark it as owned, so nothing they made is hidden. "Played" means a non-empty active team or at least one memorial. Visiting Teams creates an empty active team, so empty teams don't count.
3. **Default: all games.** A user who has never chosen sees every game, as today, and the Teams picker's "Choose my games…" item points them to the page. Nobody is blocked or asked on first visit.

## Details (proposed by the agent, accepted by the owner 2026-12-30)

4. **Storage:** a new `user_games` table (`user_id`, `version`, timestamps), unique on (`user_id`, `version`), with `user_id` cascading on user delete. The migration is forward-only and non-destructive: no backfill, so every existing user starts at the all-games default.
5. **Routes:** `GET /games` shows the page. `PUT /games` saves it (form method spoofing, like the existing `DELETE` forms). Both require sign-in.
6. **Saving:** the form posts the checked versions. Each must be on the allowlist (`pokeapi.NormalizeVersion`); an unknown version fails validation with a message and saves nothing. Saving replaces the user's whole set in one transaction. Saving with nothing checked clears the set, which means all games again. After a save, the page redirects back to `/games` with a "Saved." status alert.
7. **Picker order and grouping:** pickers keep the allowlist's generation order and show only the visible games. The Teams dropdown drops generation headers that would be empty. The Lookup and Hall of Fame selects keep their current flat order (Hall of Fame keeps its "All games" option).
8. **Default game:** when `/teams` or `/lookup` is opened without `?version=` and the user has an owned set that excludes `red` (today's default), the page uses the first owned game in generation order. An explicit `?version=` for any allowlisted game still works, owned or not, so links and bookmarks never break; that game then shows in the picker as the current one.
9. **UI:** each game is a toggle built with Bootstrap's `.btn-check` + `.btn-outline-primary` (checkbox `name="versions[]"`, `value` = slug, label = game name), wrapped in a flex-wrap gap stack under a heading per generation. "Select all" and "Clear" are plain submit buttons that post the full set or an empty set, with no JavaScript. Save is a primary button with visible text, since it's a form action like the login buttons. "Select all" (`bi-check2-all`) and "Clear" (`bi-x-circle`) are outline-secondary buttons with visible text, like the account menu's Connect buttons. Save has a `bi-floppy` icon. Once a user has chosen, the Teams picker item reads "Edit my games…" instead of "Choose my games…" (agent decisions, PR #30).

## Scope

In scope:
- `user_games` migration and `models.UserGame`, a `handlers/games` package with `Index` and `Update`, and the `resources/views/games/index.html` view.
- The "My games" link in the account menu and the "Choose my games…" item in the Teams picker.
- Filtering the three pickers (decision 2) and the default game (decision 8).

Out of scope:
- Checking that a team's Pokémon are in its game (spec 01; issue #27, owner decision 2026-12-30).
- Platform, region or console metadata, cover art, or importing games from anywhere.
- Hiding Hall of Fame memorials or guides for unowned games: pickers only.

## Acceptance

- [x] A user with no owned games sees every game in all three pickers, exactly as before. (test: `TestUsersWithNoOwnedGamesSeeEveryGame`; PR #30)
- [x] On `/games`, a user marks FireRed and Scarlet and saves. The Teams dropdown then lists only FireRed and Scarlet (plus any game they've played), with empty generation headers dropped, and Lookup and Hall of Fame list the same games. (tests: `TestMyGamesPageListsEveryGameAsAToggle`, `TestSavingOwnedGamesFiltersEveryPicker`; checked in a browser, PR #30)
- [x] A game with a non-empty active team or a memorial stays in the pickers after it's unmarked. (test: `TestPlayedGamesStayListedWhenNotOwned`, which also checks that an empty active team doesn't count; PR #30)
- [x] Saving with nothing checked returns the user to all games. Saving an unknown version fails with a message and changes nothing. (tests: `TestSavingNoGamesShowsEveryGameAgain`, `TestSavingAnUnknownGameChangesNothing`; PR #30)
- [x] `/teams` and `/lookup` without `?version=` open the first owned game when `red` isn't owned. An explicit `?version=` for an unowned allowlisted game still works. (test: `TestPagesOpenOnTheFirstOwnedGameWhenRedIsNotOwned`; PR #30)
- [x] One user's owned games never affect another user's pickers. (test: `TestOwnedGamesAreKeptPerUser`; PR #30)
- [x] The page and the picker changes pass the `bootstrap-ui` component check, with light and dark screenshots at phone and desktop widths (spec 07, decision 11). (no scan hits; screenshots in `pr-screenshots/pr-30/`, posted on PR #30)

## Go test checks (`go test ./...`)

- Feature tests with `tests.New(t)`: the default list, save-and-filter on all three pages, played games kept, clear-to-all, an unknown version rejected, the default game, an explicit unowned `?version=`, isolation between users, and guests redirected to login on both routes.
- No live PokeAPI calls: the fake client, as in the other feature tests.
