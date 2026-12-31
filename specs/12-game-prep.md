# 12 — Game Prep: Brilliant Diamond and Shining Pearl

**Status:** Accepted (2026-12-31, owner: "Accept, don't activate", answered in the agent session and recorded on this spec's PR). It was written from the owner's interview answers the same day. Decisions 1–16 are the owner's answers; the owner accepted details 17–28 as proposed. Activated 2026-12-31 (owner: "Please activate and ship spec twelve", in the agent session, recorded on the activation PR). Complete: every acceptance box was checked (data in PR #49, pages in PR #50). Drafted as spec 11 and numbered 12 because spec 11 (Current game, PR #38) merged first (agent decision). It depends on spec 10 (Battle Companion), which must be built first (decision 14).
**Stack:** stock Laravel Go: checked-in battle data parsed at startup, one new resource handler, server-rendered views, the cached PokeAPI client (spec 10's move fetch); Bootstrap 5.3 components (spec 05, `bootstrap-ui` skill). No migration.
**Supersedes:** nothing. **Amends spec 10** (owner decision 12): Battle Companion's `/battle` gains a `prep` parameter that uses a story battle's real movesets instead of inferred ones.

## Goal

Help the player beat the story's big battles: the 8 gym leaders, the Elite Four, the Champion, the rival and the villain team's bosses. For each battle, show the opponent's Pokémon, their levels, types and movesets, and a target level, with where the player's team stands against it. The player can use it before starting a run and during one. Damage-based picks come from Battle Companion (spec 10), opened with the battle's real roster.

Game prep is written **one spec per game**, so the owner can check each game's data before it ships. This spec covers **Brilliant Diamond and Shining Pearl** (BDSP), which have the same trainers.

## Known facts (checked 2026-12-31)

- No API serves trainer rosters. PokeAPI has no trainer endpoint (`/api/v2/trainer/` errors). Its trainer request (issue #580, 2021) is still open, and PR #1749 (draft, opened 2026-12-16, unreviewed) holds one trainer.
- [`domtronn/nuzlocke.data`](https://github.com/domtronn/nuzlocke.data) at commit `baf5df5a00b5f0772a9e5c9867ec9fe6b2891278` has `leagues/bdsp.txt` (rosters) and `routes/bdsp.txt` (story order). Last edited 2021-12-26. It has **no license**; poke is public and MIT-licensed (owner decision 1 takes this risk knowingly).
- `bdsp.txt` holds 26 battles: Barry ×5, Team Galactic ×8 (Mars ×2, Jupiter, Saturn ×2, Mars & Jupiter, Cyrus ×2), 8 gyms, the Elite Four ×4 and Cynthia. With the Route 201 Barry battle added (detail 27), game prep has 27 (CodeRabbit, PR #40). Each row is `pokemon|level|move1,…,move4|ability|held-item|starter`. Moves and species are PokeAPI slugs. There are no IVs, EVs or natures.
- The `starter` column on Barry's rows names the **player's** starter type (`grass`, `fire`, `water`). Barry takes the starter strong against it: with Turtwig (grass), Barry has Chimchar.
- Gaps found in the upstream file: the first Barry battle (Route 201, his starter only, Lv 5) is missing; Saturn's first battle is located at "Vallor Cavern" (Lake Valor); the Mars & Jupiter battle is a double battle but isn't marked as one; Roark's Pokémon have 3 moves each (possibly correct).

## Owner decisions (2026-12-31)

### Data

1. **Source: a copy of `nuzlocke.data`, checked in with credit.** The BDSP league and routes files are copied into the repo, credited to `domtronn/nuzlocke.data` on every game prep page and in a `SOURCE.md` next to them, with the upstream commit SHA. The owner chose this over asking the author first.
2. **The owner reviews the data before it ships.** That's why game prep is one spec per game.
3. **The agent proposes fixes; the owner reviews them.** The data lands in its own PR (detail 26): the first commit is the upstream files unchanged, the next commits fix the gaps in Known facts, so each fix is a separate diff for the owner to check.

### What it covers

4. **Story battles only:** gym leaders, Elite Four, Champion, the rival (Barry) and Team Galactic's bosses (Mars, Jupiter, Saturn, Cyrus). Nothing after the credits: no rematches, no Battle Tower, no post-game trainers.
5. **Games: Brilliant Diamond and Shining Pearl**, from the same data.
6. **Used before and during a run.** Read-only: nothing about progress is saved, no "beaten" marks, no next-battle tracking.

### Pages

7. **An index and a page per battle.** `/prep` lists every battle in story order with its level target. Each battle has its own page with the roster and details.
8. **A "Prep" nav item** next to Battle, page heading "Game Prep". Signed-in only, like every page (spec 04).
9. **Starter: picked on the page.** A Turtwig / Chimchar / Piplup selector in the query string, like the game picker. Nothing is saved. It decides which of Barry's rows show.
10. **Each opponent Pokémon shows** its name, sprite, level, type badges, moves (each with its type badge, physical / special / status, and power), and its type match-ups (weak to, resists, immune), like Lookup. Abilities and held items are **not shown**.
11. **Level target: the opponent's highest level, plus your team.** Each battle's target is the highest level on its roster (for Barry, after the starter filter). The battle page lists each member of the user's active team for that game with its level and whether it's at or above the target, or how many levels short it is. That uses the `level` stored by spec 10.

### Picks

12. **Picks come from Battle Companion, with the real moves.** Each battle page has an "Open in Battle Companion" button linking to `/battle?version=…&prep=<battle>&starter=…`. Battle Companion fills the party from the battle's roster and uses its checked-in moves instead of inferring them (amends spec 10 decision 7, detail 24). Game prep itself shows no picks.
13. **Other games: an info note.** The game picker works as on Lookup. On a game without prep data, `/prep` shows "Game prep isn't available for <game> yet."
14. **Built after spec 10.** Decisions 11 and 12 need spec 10's stored levels, move data and damage picks. This spec isn't activated until spec 10's acceptance boxes are checked.

### Later games

15. **One spec per game.** Each later game gets its own spec with its own data PR for the owner to review. None are written yet.
16. **Not activated by this spec's PR.** `specs/active.md` is unchanged.

## Details (proposed by the agent, accepted by the owner 2026-12-31)

17. **Files.** `resources/prep/bdsp/league.txt` and `resources/prep/bdsp/routes.txt`, in the upstream format so they diff cleanly against `nuzlocke.data`, plus `resources/prep/bdsp/SOURCE.md` (upstream URL, commit SHA, license note, and a list of every local change). They're embedded and parsed once at startup by a new `support/prep` package into battles: slug, name, kind (gym, elite-four, champion, rival, villain), gym number or order, location, double-battle flag, and roster rows. A parse error fails startup and the tests, never a request. The double-battle flag is upstream's own `==double:true` line under a battle's header, which other `nuzlocke.data` league files already use, and the Champion is told apart from the Elite Four by her upstream id `c`, since the routes file lists her as `elite-four` (agent decision, PR #49).
18. **Story order** comes from the routes file's battle lines (`--<location>|<battle id>|<type>|<name>`), top to bottom. Every battle in the league file must appear exactly once in the routes file, and the reverse; a test enforces it.
19. **Slugs.** Readable and stable: a battle's trainer name, numbered when they appear more than once in story order: `roark`, `crasher-wake`, `barry-1` … `barry-6`, `mars-1`, `mars-2`, `jupiter`, `saturn-1`, `saturn-2`, `mars-jupiter`, `cyrus-1`, `cyrus-2`, `aaron`, `bertha`, `flint`, `lucian`, `cynthia`. The upstream ids (`1`, `e1`, `b2`) stay in the files only.
20. **Routes.** `GET /prep?version=…&starter=…` (`prep.index`) and `GET /prep/{battle}?version=…&starter=…` (`prep.show`), handled by a new `handlers/prep` package with `Index` and `Show`. The game picker lists owned games, and a request without `?version=` uses the shared default (`DefaultVersion()`: the current game from spec 11 once it's built, otherwise spec 08 decision 8), so the game you're playing opens first (agent decision, spec PR). An unknown battle slug, or a battle page for a game without prep data, returns 404. An unknown `starter` value is ignored, as if none was picked.
21. **Starter selector.** A `.btn-group` of three radio buttons (`.btn-check` + `.btn-outline-primary`) in a small GET form with the version as a hidden field and a submit button, so it works without JavaScript. Links between the index and battle pages carry `version` and `starter`. With no starter picked, Barry's starter-dependent Pokémon are hidden behind an `alert-info` with `role="status"`: "Pick your starter to see Barry's full team." His other Pokémon still show, and his level target is the highest level among all three variants. The selector shows on the index and on battle pages whose roster depends on the starter, not on the others (agent decision, PR #50).
22. **Index layout.** A list group of links in story order. Each item: the trainer's name, a kind badge ("Gym 1"…"Gym 8", "Rival", "Team Galactic", "Elite Four", "Champion"), the location in `text-body-secondary`, and the level target ("Lv 14") on the right. The credit line (decision 1) sits under the list in small secondary text.
23. **Battle page layout.** A header with the trainer's name, kind badge, location, a "Double battle" badge when flagged, and the level target. Then the team comparison (decision 11) as a list group, with "Level not set" members linking to spec 10's member edit page. Then the "Open in Battle Companion" button (`btn-primary`, `bi-lightning`). Then one card per opponent Pokémon in a responsive grid (one column on phones): header with sprite, name, level and type badges; body with the moves as a list group (move name, type badge, "Physical"/"Special"/"Status", power or "—"), then Weak / Resistant / Immune rows like Lookup. Prev / next links to the neighbouring battles in story order, like the guides' walkthrough pages. On a double battle, Battle Companion still treats each opponent as a single battle; the page says so under the badge. The page also opens with a breadcrumb back to the index, and with no active team for the game the comparison shows "No active team for <game>." with a link to Teams (agent decision, PR #50).
24. **Spec 10 amendment: `prep` on `/battle`.** With `prep=<battle>` on a game that has prep data, `/battle` fills its six party rows from the battle's roster (after the `starter` filter), carries `prep` and `starter` as hidden fields, and shows "Roster: <trainer name>" above the form. For each submitted row whose name and level match the roster Pokémon in the same position, Battle Companion uses that Pokémon's checked-in moves instead of decision 7's inferred ones; a row the user changed falls back to inference. An unknown `prep` value is ignored. The reason line (spec 10 decision 14) is unchanged.
25. **PokeAPI data.** Types, sprites and type match-ups come from the existing cached `LookupCached`; move type, damage class and power from spec 10's cached `move/{name}` fetch, using BDSP's version group for `past_values`. When PokeAPI fails or rate-limits, the battle page still renders every roster row from the checked-in data (name, level, move names), without sprites, badges or match-ups, under a `alert-warning` with Lookup's upstream-failure message. Never a 500.
26. **Two PRs.** First, a data PR: `resources/prep/bdsp/` and `support/prep` with its parse tests, upstream files in the first commit and each fix in its own commit, labeled `needs-owner` so it waits for the owner's review of the data (decision 2). Agents don't merge it until the owner approves it on the PR. Then the feature PR with the pages and the spec 10 amendment, which follows spec 07 as usual.
27. **Proposed data fixes** for the owner's review, each its own commit: add Barry's Route 201 battle (his starter at Lv 5), first in story order, so his battles are `barry-1` (Route 201) … `barry-6` (Victory Road); correct Saturn's first location to "Lake Valor"; mark Mars & Jupiter as a double battle. Roark's 3-move rows are left unchanged unless the agent finds they're wrong. Also fixed: the "Valley Windoworks" typo on Mars's first battle line in `routes.txt`, which game prep shows as the location (agent decision, PR #49).
28. **Credit.** Every game prep page ends with: "Battle data from nuzlocke.data by domtronn" linking to the upstream repo.

## Scope

In scope:
- `resources/prep/bdsp/` (data, routes, `SOURCE.md`) and the `support/prep` parser.
- `/prep` and `/prep/{battle}`, the `handlers/prep` package, their views, and the "Prep" nav item.
- The starter selector, level targets and team comparison.
- The `prep` parameter on `/battle` (spec 10 amendment, detail 24).

Out of scope:
- Any game other than Brilliant Diamond and Shining Pearl (decision 15).
- Post-game battles, rematches, the Battle Tower, regular trainers and wild encounters.
- Saving progress, beaten marks or a starter choice (decision 6, 9).
- Abilities and held items on the pages (decision 10), and in the damage math (spec 10 decision 9).
- Picks on the game prep pages themselves (decision 12), and double-battle damage rules.
- Fetching data from `nuzlocke.data` at runtime, or syncing upstream changes automatically.

## Acceptance

- [x] The data PR lands with the upstream files in one commit and each fix in its own commit, and the owner records approval of the data on that PR before it merges. (PR #49: upstream files unchanged in the first commit, each fix in its own commit; the owner's approval, given in the agent session, was recorded on the PR before it merged)
- [x] `/prep` and every `/prep/{battle}` are signed-in only: a guest gets a 302 to `/login`. The nav shows "Prep" next to Battle. (PR #50: login-wall and nav tests)
- [x] On Brilliant Diamond and on Shining Pearl, `/prep` lists every battle in story order with its kind badge, location and level target (Roark: Lv 14). (PR #50)
- [x] `/prep/roark` shows Geodude, Onix and Cranidos with their levels, sprites, type badges, moves (type, category, power) and type match-ups. (PR #50)
- [x] Barry's pages show only the Pokémon for the picked starter; with no starter picked, the starter-dependent Pokémon are hidden behind the "Pick your starter" note. (PR #50)
- [x] The team comparison lists each member of the user's active team for that game as at or above the target, N levels short, or "Level not set" with a link to its edit page. (PR #50)
- [x] "Open in Battle Companion" fills `/battle` with the battle's roster, and its picks use the checked-in moves; changing a row falls back to inferred moves. (PR #50)
- [x] On any other game, `/prep` shows the "isn't available" note, and its battle pages return 404. An unknown battle slug returns 404. (PR #50)
- [x] With PokeAPI failing, a battle page still lists the roster from the checked-in data with a warning, and never returns a 500. (PR #50: 429 and 500 fallbacks)
- [x] Every page shows the credit line, and `SOURCE.md` names the upstream commit and every local change. (PRs #49 and #50)
- [x] Both pages pass the `bootstrap-ui` component check, with light and dark screenshots at phone and desktop widths (spec 07, decision 11). (PR #50: no stand-in hits; screenshots from `pr-screenshots/pr-50/`)

## Go test checks (`go test ./...`)

- Pure unit tests on `support/prep`: the checked-in files parse; every battle appears once in both files; story order; slugs are unique and stable; every row has a level of 1–100 and 1–4 moves; the starter filter; level targets (including Barry with and without a starter).
- Feature tests with `tests.New(t)` and the fake PokeAPI client: the index on BD and SP, a gym page, Barry with each starter and with none, the team comparison (at target, short, level not set), the "isn't available" note and 404s, the PokeAPI-failure fallback, the `prep` parameter on `/battle` (real moves used, a changed row inferred, an unknown `prep` ignored), and guests redirected to login on every new route.
- No live PokeAPI or GitHub calls.
