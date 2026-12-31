# 11 — Current game

**Status:** Accepted (2026-12-31, owner: "Accept, don't activate", answered in the agent session and recorded on this spec's PR). It was written from the owner's interview answers the same day. Decisions 1–11 are the owner's answers; the owner accepted decisions 12–20 as proposed. Activated 2026-12-31 (owner: "Please activate and ship spec 11", recorded on PR #44) and implemented in PR #45, which checked every acceptance box.
**Stack:** stock Laravel Go: one forward-only, non-destructive migration (a new nullable column), model helpers beside `models.GameChoices`, two routes in the existing `handlers/games` package, one middleware sharing layout data, server-rendered views; Bootstrap 5.3 components (spec 05, `bootstrap-ui` skill)
**Supersedes:** spec 08 decision 8 (default game) only when a current game is set. Without one, spec 08 decision 8 applies unchanged.

## Goal

Every game-aware page opens on Red, or on the user's first owned game in generation order (spec 08 decision 8). A player is usually working through one game at a time, so they pick it again on every page. Let each user name the game they're playing now. Teams, Lookup and Battle then open on it, and a navbar control shows it and switches it from any page.

## Owner decisions (2026-12-31)

### What it is

1. **A sticky default game, set explicitly.** Each user has at most one current game. It changes only when the user sets or clears it. Browsing another game with `?version=` never changes it.
2. **Pages: Teams, Lookup and Battle.** When `/teams`, `/lookup` or `/battle` (spec 10) is opened without `?version=`, it uses the current game. An explicit `?version=` still wins, so links and bookmarks keep working. With no current game, spec 08 decision 8 applies. Hall of Fame is unchanged: it still opens on "All games".
3. **Always visible.** A current-game control in the navbar shows the game's name on every signed-in page. On phones it goes inside the drawer instead of on the bar.

### Setting it

4. **Three places to set it:** the navbar control's dropdown, a "Set as current game" button on Teams, and the My games page (`/games`).
5. **Only owned games.** A game can be current only if it's in the user's owned set (spec 08). A user who has never chosen owned games owns every game for this purpose, so any of the 53 can be current.
6. **Unset state: today's default plus a prompt.** Until a game is set, pages behave as they do now, and the navbar control reads "Choose a game" and opens the same dropdown.
7. **Unmarking clears it.** If the user saves My games with an owned set that leaves out the current game, the current game is cleared and the status alert reads "Saved. Your current game was cleared." Saving with nothing checked means every game is owned again (spec 08 decision 6), so it keeps the current game.
8. **The dropdown lists owned games.** It lists the user's owned games, grouped by generation (all 53 if they've marked none), with the current game checked. Below them: "Go to team", "Guide" (decision 11), "Choose my games…" or "Edit my games…", and "Clear current game" (decision 11).
9. **Picking a game opens its team.** After a game is set from the dropdown, the user lands on `/teams?version=<game>`.
10. **Enshrining changes nothing.** Entering the Hall of Fame with the current game's team leaves it current.

### Extras

11. **Three extras in v1:**
    - A "Current" badge next to the current game in the Teams game picker and on `/games`.
    - A "Guide" item in the navbar dropdown when the current game has a guide (FireRed today).
    - A "Clear current game" item in the navbar dropdown that returns to the unset state without changing owned games.

## Details (proposed by the agent, accepted by the owner 2026-12-31)

12. **Storage.** A nullable `current_version` text column on `users` (a PokeAPI version slug). A column, not a `user_games` flag, because a user who owns every game by default has no `user_games` rows. Forward-only and non-destructive: no backfill, so every existing user starts unset. On read, a stored value that's no longer allowlisted or no longer owned counts as unset, though decision 7 keeps that from happening.
13. **Routes.** `PUT /games/current` sets it from a form field `version`, and `DELETE /games/current` clears it. Both use form method spoofing, like `/games`, and require sign-in. The version must be allowlisted (`pokeapi.NormalizeVersion`) and owned (decision 5). Otherwise the request redirects to `/games` with an error alert, "You can only set a game you own as current.", and nothing changes. A successful set always redirects to `/teams?version=<game>` with the status alert "<Game> is now your current game.", whichever of the three places it came from. That way one route has one behavior. A clear redirects to `/teams` with "Current game cleared." A blank `version` gets the same error alert (agent decision, PR #45).
14. **Default game.** `models.GameChoice` gains `Current` (the current version, or `""`). `DefaultVersion()` returns `Current` when it's set, so Teams, Lookup and Battle pick it up through the code they already share. Hall of Fame doesn't use `DefaultVersion()` and stays as it is.
15. **Saving My games.** `models.SetOwnedVersions` clears `current_version` in the same transaction when the new set is non-empty and leaves out the current game (decision 7). The handler adds the "Your current game was cleared." sentence only when that happened.
16. **Navbar control.** A middleware shares the current game and the owned games (`games.Generations` grouping) with the layout, like `middleware/connect.go` does, for signed-in requests only. The control is a Bootstrap Dropdown. Its toggle is an outline-secondary button with `bi-controller` and the game name (or "Choose a game"), with a visually hidden "Current game:" prefix. At `md` and up it sits on the bar between the brand and the toggler (`d-none d-md-block`, `dropdown-menu-end`). Below `md` it's a full-width copy at the top of the drawer's account section, above "My games" (`d-md-none`). Each copy's menu reuses the Teams picker's scrolling style. Games are `<button type="submit" class="dropdown-item" name="version" value="<slug>">` items in one `PUT /games/current` form per copy, with a `dropdown-header` for each generation. The current game is `.active` with `aria-current="true"` and a `bi-check2` icon. "Go to team", "Guide" and "Clear current game" (a `DELETE` form) appear only when a game is set. No JavaScript beyond Bootstrap's dropdown. The items below the games carry icons: "Go to team" `bi-people`, "Guide" `bi-book`, "Choose/Edit my games…" `bi-gear`, "Clear current game" `bi-x-circle` (agent decision, PR #45).
17. **Guide mapping.** A small map beside the guides list says which versions a guide covers: `firered` covers `firered` and `leafgreen`, and links to `/guides/firered`. A current game with no entry gets no "Guide" item.
18. **Teams button.** Beside the Teams game picker, when the open game is owned (decision 5) and isn't current, there's an outline-primary "Set as current game" button (`bi-pin-angle`, visible text) posting to `PUT /games/current`. When the open game is the current one, the button is replaced by a `text-bg-primary` "Current game" badge. A game that can't be current gets neither.
19. **My games page.** A "Current game" card above the owned-games toggles holds a select of the owned games (all if none are marked), a primary "Set as current" button posting to `PUT /games/current`, and an outline-secondary "Clear" button (`bi-x-circle`, a `DELETE` form) when a game is set. It's separate from the owned-games form, so saving one never submits the other. The current game's toggle label gets the "Current" badge (decision 11). The select groups the games by generation with `<optgroup>`, and a "Games you own" heading now sits above the owned-games buttons, so the two forms read as separate (agent decision, PR #45).
20. **"Current" badge.** A `badge text-bg-secondary ms-2` reading "Current", in the Teams picker item and on the `/games` toggle. Native `<select>` options (Lookup, Hall of Fame, Battle) can't hold badges, so they show none. Those pages already open on the current game.

## Scope

In scope:
- The `users.current_version` migration and the model fields and helpers.
- `PUT /games/current` and `DELETE /games/current` in `handlers/games`.
- The current-game default for Teams, Lookup and Battle (through `DefaultVersion()`), and the clear-on-unmark rule on `PUT /games`.
- The navbar control (bar and drawer copies), its middleware, and the guide mapping.
- The Teams "Set as current game" button and badge, the My games "Current game" card, and the "Current" badges.

Out of scope:
- Setting the current game automatically from the last game used.
- Progress tracking: badges, location, story point, play time.
- A now-playing hub page.
- Changing Hall of Fame's default filter, or prompting for a next game after enshrining.
- Badges inside native `<select>` options.

## Acceptance

- [x] A user with no current game sees exactly today's defaults on Teams, Lookup and Battle, and the navbar control reads "Choose a game". (PR #45)
- [x] Setting a current game from the navbar dropdown, the Teams button or My games lands on `/teams?version=<game>` with the status alert, and `/teams`, `/lookup` and `/battle` without `?version=` then open on it. An explicit `?version=` for another game still opens that game and leaves the current game unchanged. (PR #45)
- [x] Setting a game that isn't owned (when the user has an owned set) or isn't allowlisted fails with the error alert and changes nothing. With no owned set, any allowlisted game can be set. (PR #45)
- [x] Saving My games with a set that leaves out the current game clears it, and the alert says so. Saving a set that includes it, or saving with nothing checked, keeps it. (PR #45)
- [x] "Clear current game" returns the user to the unset state without changing their owned games. (PR #45)
- [x] Enshrining the current game's team leaves the current game set. (PR #45)
- [x] The navbar dropdown lists only owned games (all if none marked), with the current one checked. It shows the "Guide" item for FireRed and LeafGreen only, and "Go to team" and "Clear current game" only when a game is set. (PR #45)
- [x] The current game shows the "Current" badge in the Teams picker and on `/games`, and Teams shows the "Set as current game" button or the "Current game" badge per decision 18. (PR #45)
- [x] One user's current game never affects another user. (PR #45)
- [x] The navbar control and the page changes pass the `bootstrap-ui` component check, with light and dark screenshots at phone and desktop widths (spec 07, decision 11). On phones the control is in the drawer, and at desktop width it's on the bar. (PR #45: light and dark screenshots at 390px and 1280px in `pr-screenshots/pr-45/`, posted before merge)

## Go test checks (`go test ./...`)

- Feature tests with `tests.New(t)`: unset defaults, setting from each place and the redirect, the default on Teams, Lookup and Battle, an explicit `?version=` override, unowned and unknown versions rejected, clear-on-unmark and the alert text, keep-on-empty-save, the clear route, enshrining leaves it set, the dropdown's contents and its Guide, Go to team and Clear items, the badges and the Teams button, isolation between users, and guests redirected to login on both new routes.
- No live PokeAPI calls: the fake client, as in the other feature tests.
