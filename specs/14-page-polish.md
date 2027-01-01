# 14 — Page polish: Teams, navbar, Pokédex, Battle, Prep, drawer

**Status:** Accepted and activated (2026-12-31, owner: "Accept and activate", answered in the agent session and recorded on this spec's PR). Complete: every acceptance box was checked in PR #56. It was written from the owner's interview answers the same day. Decisions 1–30 are the owner's answers. Details 31–42 are the agent's proposals, and they're accepted along with the spec.
**Stack:** stock Laravel Go, server-rendered views; Bootstrap 5.3 components (spec 05, `bootstrap-ui` skill). There's one route change (`/lookup` becomes `/pokedex`) and no migration.
**Supersedes:** nothing. **Amends:** spec 02 (the page's name and route), spec 05 decisions 4, 9 and 11 (drawer layout, navbar color, the Enshrine button), spec 10 decisions 4 and 23 (the Picks card), spec 11 decisions 4, 8 and 18 (the Teams picker and button, how the nav marks the current game), spec 12 decision 23 (Prep battle page order) and spec 13 decisions 1 and 12 (where the level-up button sits, its icon, "Lv").

**Amendment (2026-12-31, owner request after using it in production; recorded on the amendment's PR):** three changes.
1. **Your pick's types.** The Battle Picks card shows your pick's type badges under its name, as it does for the opponent (decision 17).
2. **Warning first.** "No safe pick: it gets KO'd first" is the first thing in the card body, on its own line above "Use <move>", not beside it (decision 19).
3. **Levels in parentheses, not "lvl".** Owner: "I don't like the new abbreviation for level… remove any letter abbreviation… just put it inside of an open and close parenthesis." After a name, a level reads "Piplup (36)": on Teams cards, the Prep battle page's cards and Your team rows, and Hall of Fame badges. The Prep list shows the target as "(14)". Where there's no name for the number to follow, the owner picked these (answered in the agent session): the battle page reads "Level target: 14"; evolution hints read "Level 16" ("Level 28, night"); the lvl-100 message reads "<Name> is already level 100." This replaces decisions 9, 22 and 27 and detail 42's "lvl". Lines below that still say "lvl" are kept as history.

## Goal

This spec gathers owner-requested enhancements across several pages, so it's reviewed and shipped as one change set. None of them adds data or a new feature. Each one changes how an existing page looks, what it's called, or where a control sits.

## Owner decisions (2026-12-31)

### Teams (`/teams`)

1. **Add form collapses.** The "Add a Pokémon" card is a Bootstrap Collapse, collapsed by default. It starts open after any failed add, so the error and the typed name show, and when the team is empty.
2. **Level up moves to the footer.** The footer order, left to right, is Edit, Level up, Evolve, Remove. This reverses spec 13 decision 1. The "lvl N" text stays beside the name. On a member with no level, the Level up slot holds a "Set level" button linking to the edit page (spec 13 decision 4).
3. **Chevron icon.** Level up uses `bi-chevron-double-up` instead of `bi-plus-lg`.
4. **Enshrine is a button, not a card.** The "Enshrine this team" card and its description go. In their place is a button reading "Enshrine this team" beside the `bi-trophy` icon, with the tooltip "Add this roster into your Hall of Fame." It opens the same Enshrine modal as today.
5. **"View other teams" replaces the game picker.** The game dropdown beside the Team heading goes. A "View other teams" dropdown button (`bi-people` icon, visible text) sits at the bottom of the page, beside Enshrine this team. Its menu links to `/teams?version=<game>` for the same games today's picker lists (owned games plus any game with a non-empty team or a memorial, or every game when none are marked; spec 08), grouped by generation as today (CodeRabbit, PR #54). It views other teams and never changes the current game.
6. **What the menu marks.** The current game carries a "Current" badge. The game you're viewing isn't highlighted. An "Edit my games…" / "Choose my games…" link to `/games` stays at the bottom of the menu.
7. **Empty team.** Enshrine stays hidden on an empty team (spec 01), but "View other teams" still shows.
8. **No current-game controls on Teams.** The "Current game" badge and the "Set as current game" button beside the heading go. The current game is set from the navbar dropdown or My Games (this amends spec 11 decisions 4 and 18).
9. **(Replaced by the amendment: levels in parentheses.)** **"lvl", not "Lv".** Levels read "lvl 36" (lowercase l, v, l), on Teams and everywhere else (decision 27).

### Navbar

10. **"Current" badge in the nav dropdown.** The current game in the navbar's current-game dropdown (bar and drawer copies) shows the same "Current" badge as the Teams menu. The badge replaces the active highlight and check mark (this amends spec 11 decision 8).
11. **Darker bar, light mode only.** In light mode the navbar is one step darker than today. Dark mode is unchanged (this amends spec 05 decision 4's "no custom navbar colors").

### Pokédex (was Lookup)

12. **Renamed "Pokédex".** The page is called "Pokédex", with the accent, in the nav, the heading and the tab title. Its URL is `/pokedex`, and links that pointed at `/lookup` point there.
13. **`/lookup` is dropped.** There's no redirect: `/lookup` returns 404.
14. **No all-caps headings.** The Weak, Resistant, Immune and Evolution labels lose `text-uppercase`. Bold text sets them apart instead.
15. **Collapsed sections.** The Pokémon card holds a Bootstrap Accordion with two items, "Match-ups" (Weak / Resistant / Immune) and "Evolution", both collapsed by default.
16. **Shorter recommendation cards.** Each card (Defense-first, Offense-first, Combined) shows its title, "Winner: X", the winner's one reason line, then a numbered list of names only. The list's per-entry reasons and the "—" go.

### Battle Companion (`/battle`)

17. **Versus header.** Each Picks card's header reads [their sprite] Their name **VS** [your sprite] Your pick's name. The opponent's type badges stay under their name, and your pick's type badges sit under its name (amendment).
18. **No opponent level on the card.** The opponent's level is removed from the card. It's in the form above.
19. **No "Send in" line.** The body starts with "Use <move>". The "No safe pick" badge comes first, on its own line above it, when it applies (amendment; it sat beside the move before). The header already says who to send in.
20. **Reason as bullets.** The reason line becomes a bulleted list with one item per sentence: your move and its KO count, % per hit and crit %; their best move; who moves first; moves not modeled.

### Prep battle page (`/prep/{battle}`)

21. **New order.** Header (ending with the level target), then the starter picker when the battle has one, then "<Trainer>'s team" (e.g. "Roark's team") with its cards, then "Your team", then the "Open in Battle Companion" button. Previous / Next and the credit stay last.
22. **(Replaced by the amendment.)** **"lvl" here too.** "Level target: lvl 14", the Your team rows and the opponent cards all use "lvl".
23. **No all-caps headings.** The opponent cards' Moves, Weak, Resistant and Immune labels lose `text-uppercase`. Bold text sets them apart instead.

### Off-canvas drawer

24. **New order.** Signed in, the drawer shows the nav links, then **Theme** (unchanged), then **My Games**, then **Signed in as <name>**. Each section has a small heading like Theme's and a top border.
25. **My Games section.** It holds a full-width, icon-only outline button with `bi-controller` linking to `/games` (accessible name and tooltip "My Games"). Under it, on phones, is the current-game dropdown.
26. **Account section.** The heading reads "Signed in as <name>". Below it are the "Connect GitHub / Discord" buttons when they apply, then the icon-only Log out button. The Log out button is the last thing in the drawer.

### Site-wide

27. **(Replaced by the amendment.)** **"lvl" everywhere a level is shown:** Teams, the Prep index and battle pages, Hall of Fame badges, and messages such as "<Name> is already lvl 100." (spec 13). Form labels that spell out "Level" stay as they are.
28. **"My Games" with a capital G**, in the drawer, the `/games` heading and its tab title.
29. **Bootstrap first.** Collapse, Accordion, Dropdown and Tooltip come from Bootstrap's own JavaScript. There's no new script.
30. **Same behavior.** Nothing changes in what gets saved, what's calculated or who can see what. This spec changes wording, order, icons and placement only.

## Details (proposed by the agent, accepted with the spec)

31. **Teams heading.** With the picker gone, the heading reads "Team", followed by the game's name in `text-body-secondary`, as on Battle Companion and Pokédex, so it's still clear which game's team is showing.
32. **Add form markup.** It's a one-item Bootstrap Accordion: an `accordion-button` toggle ("Add a Pokémon", with `aria-expanded` / `aria-controls`) controlling an `.accordion-collapse` body that holds today's form unchanged. The accordion gives it the same chevron as the cards' Match-ups with no custom CSS (agent decision, PR #56). The body gets `show` when the team has no members or the last add failed. A validation failure already returns the `pokemon` field error and old input. The other failures ("Pokémon not found.", a duplicate, a full team, PokeAPI unavailable) redirect with a flash error and no old input today, so `teams.Store` also flashes the submitted input with those errors (the framework's `WithInput()`). The page opens the collapse when `old "pokemon"` is set and prefills the field from it. That uses the old-input mechanism a validation failure already uses, in place of a separate key (agent decision, PR #56). The error alert itself is unchanged (CodeRabbit, PR #54). The empty-team alert reads "Add your first Pokémon above." as today.
33. **Footer buttons.** The Level up button stays a `btn btn-sm btn-outline-primary` inside its POST form, icon-only, with `aria-label` and tooltip "Level up <Name>". At lvl 100 it's still disabled with no tooltip (spec 13 decision 7). "Set level" is a `btn btn-sm btn-outline-primary` link with visible text. The footer stays `justify-content-end`, and the buttons appear in decision 2's order. Level up and Set level appear only where Edit does (BDSP, spec 13 decision 2).
34. **Bottom button row.** After the roster (or the empty-team alert) is a `d-flex flex-wrap gap-2` row. It holds the Enshrine button (`btn btn-primary`, `bi-trophy me-1` and visible text, `data-bs-title` tooltip, `data-bs-toggle="modal"`; `main.js` already starts tooltips on `[data-bs-title]`), then the "View other teams" `.dropup`, so the menu opens upward at the bottom of the page. Its toggle is a `btn btn-outline-primary dropdown-toggle`, and its menu reuses today's `game-picker-menu` list. The handler drops `CanSetCurrent`.
35. **Nav badge markup.** In `current-game-menu` the current game's item keeps `aria-current="true"`, loses `active` and the `bi-check2` icon, and gets `<span class="badge text-bg-secondary ms-2">Current</span>`, as on Teams and `/games`.
36. **Navbar color.** The bar drops `bg-body-tertiary`, because that utility sets `background-color` with `!important` and would beat an app rule. It gets an app class instead, and `app.css` gives that class `var(--bs-tertiary-bg)`, which is today's color in dark mode, and `var(--bs-secondary-bg)` under `[data-bs-theme="light"]`. That's Bootstrap's `$gray-200`, one step darker than today's light bar (CodeRabbit, PR #54).
37. **Pokédex rename in code.** The route is `GET /pokedex`, named `pokedex.index`. The `handlers/lookup` package becomes `handlers/pokedex`, the view moves to `resources/views/pokedex/index.html`, and the nav key is `pokedex`. The query parameters keep their names (`name`, `version`). Every `/lookup` link (the evolution list, the "Unknown game version." redirect, the nav, tests) moves to `/pokedex`. Spec 11's rule that `/pokedex` without `?version=` opens on the current game carries over.
38. **Pokédex accordion markup.** It's a flush `.accordion` at the bottom of the card, with independent items (no `data-bs-parent`), so both can be open at once. Match-ups reuses the Teams card's list-group rows (`fw-semibold` labels). The Evolution item appears only when a family is loaded, as today, and it holds today's list group or "Doesn't evolve in <game>."
39. **Battle reason data.** `Duel.Reason()` becomes `Duel.Reasons() []string`, one string per decision 20 item, with no trailing period. The view renders a `<ul>`. Games without damage rules show the type-only reason as bullets too, one per clause of today's "; "-joined line. When a card has no pick, the header shows only the opponent's side, and the body reads "No pick." as today.
40. **Your sprite.** The pick's sprite comes from the team member's PokeAPI data, which the page already loads for the matchup, so there's no extra fetch. The two sprites are the same `pokemon-sprite-sm` tiles. Each side is a centered column (sprite, then name, then the opponent's types), top-aligned, with "VS" as a `fw-bold` span centered between them. A row layout wrapped the pick onto its own line even at desktop width in a three-column grid. The columns keep both sides on one row at every width (agent decision, PR #56).
41. **Drawer markup.** Each section is a `border-top mt-4 pt-3` block with a `text-body-secondary small` label, like Theme today. The Games label is linked to the button by `aria-labelledby`. The phone-only current-game dropdown keeps `d-md-none`. Signed out, the drawer is unchanged: Log in, then Theme.
42. **(Replaced by the amendment: the views write `({{.Level}})`, and Go text uses "Level N" / "level 100".)** **"lvl" helper.** The views write `lvl {{.Level}}` literally. There's no template function for it. Text built in Go changes to match: the `teamlevels` messages, and evolution hints from `pokeapi.Hint` ("lvl 16"), which show in the Teams Evolve menu and the Pokédex evolution list (CodeRabbit, PR #54).

## Scope

In scope:
- Every decision above, on Teams, the navbar and drawer, Pokédex, Battle Companion, the Prep battle page and index, Hall of Fame badges, and the My Games heading.
- The `/lookup` → `/pokedex` route rename, and the package, view and test moves that come with it.
- Updating existing tests whose expected text changes ("Lv" → "lvl", including evolution hints, "Lookup" → "Pokédex", the reason line, the removed Teams current-game button).

Out of scope:
- A redirect from `/lookup`.
- Any change to calculations, rankings, stored data or validation.
- New pages, new routes beyond the rename, or new JavaScript.
- Dark-mode navbar color.
- Setting the current game from Teams.

## Acceptance

- [x] Teams: the Add form is collapsed by default, open on an empty team, and open after any failed add (a validation error, "Pokémon not found.", a duplicate or a full team) with the error and the typed name shown. (PR #56)
- [x] Teams (BDSP): the card footer reads Edit, Level up (`bi-chevron-double-up`), Evolve, Remove. "lvl N" stays beside the name. A member with no level shows "Set level" in the Level up slot. Level up still works as spec 13 says, and is disabled at lvl 100. (PR #56)
- [x] Teams: at the bottom, "Enshrine this team" (trophy plus text, tooltip "Add this roster into your Hall of Fame.") opens the Enshrine modal, and there's no Enshrine card. (PR #56)
- [x] Teams: "View other teams" (people icon) sits at the bottom, beside Enshrine or alone on an empty team. It lists owned and played games by generation, with the "Current" badge on the current game, no highlight on the viewed game, and an "Edit my games…" link. Following a link views that team and leaves the current game unchanged. There's no game picker, "Current game" badge or "Set as current game" button by the heading, which shows the game's name. (PR #56)
- [x] Navbar: the current game shows a "Current" badge in the dropdown (bar and drawer), with no highlight or check mark. In light mode the bar is one step darker. Dark mode is unchanged. (PR #56)
- [x] Pokédex: `/pokedex` serves the page titled "Pokédex", the nav link reads "Pokédex", and `/lookup` returns 404. Guests are redirected to login from `/pokedex`. (PR #56)
- [x] Pokédex: the card's Match-ups and Evolution are accordion items, both collapsed by default. No label on the card is all caps. (PR #56)
- [x] Pokédex: each recommendation card shows the title, the winner, the winner's reason and a numbered list of names with no per-entry reason or dash. (PR #56)
- [x] Battle: each Picks card's header reads [their sprite] name VS [your sprite] name, with no opponent level. The body reads "Use <move>", then one bullet per reason sentence. (PR #56)
- [x] Prep battle page: the order is the level target, the starter picker when the battle has one, "<Trainer>'s team", "Your team", then "Open in Battle Companion". No label is all caps. (PR #56)
- [x] "lvl N" replaces "Lv N" on Teams, Prep (index and battle pages), Hall of Fame, the lvl-100 message and evolution hints (Evolve menu, Pokédex evolution list). (PR #56)
- [x] Drawer (signed in): the nav links, then Theme, then My Games (the icon-only controller button, with the current-game dropdown on phones), then "Signed in as <name>" (the Connect buttons, then Log out). `/games` is headed "My Games". (PR #56)
- [x] Every changed page passes the `bootstrap-ui` component check, with light and dark screenshots at phone and desktop widths (spec 07, decision 11). (PR #56: no stand-in hits; screenshots from `pr-screenshots/pr-56/`)

## Go test checks (`go test ./...`)

- Feature tests with `tests.New(t)`: the Add collapse's `show` state and prefilled name (default, empty team, a validation failure, an unknown Pokémon, a duplicate); the footer order and `bi-chevron-double-up`; "Set level" in the footer; the Enshrine button's text and tooltip; the View other teams menu (owned games, the Current badge, no active item, the games link) on full and empty teams; no Set as current game button on Teams; the nav menu's Current badge with no `bi-check2`; `/pokedex` renders and `/lookup` is 404; guests are redirected to login from `/pokedex`; the accordion items are collapsed; the recommendation lists have no reasons; the Picks card's VS header, the pick's sprite, no opponent level and the reason bullets; the Prep battle page's section order; "lvl" on every page listed; the drawer's section order and headings.
- A unit test for `Duel.Reasons()`.
- No live PokeAPI calls: every test uses the fake client, as the existing feature tests do.
