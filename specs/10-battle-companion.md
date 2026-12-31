# 10 — Battle Companion

**Status:** Accepted (2026-12-31, owner: "Accept, don't activate", answered in the agent session and recorded on this spec's PR). It was written from the owner's interview answers the same day. Decisions 1–17 are the owner's answers; the owner accepted decisions 18–24 as proposed. Activated 2026-12-31 (owner: "Activate and ship spec 10", recorded on PR #41) and implemented in PR #42, which checked every acceptance box. It was merged as `09-battle-companion.md` in PR #35, alongside spec 09 (evolve, PR #34), and renumbered to 10 (agent decision, PR #36).
**Stack:** stock Laravel Go: one forward-only, non-destructive migration (new nullable columns), the existing PokeAPI client extended for stats, moves and learnsets, two new resource handlers, server-rendered views; Bootstrap 5.3 components (spec 05, `bootstrap-ui` skill)
**Amended by:** spec 12 (Game Prep, accepted 2026-12-31, owner decision 12): `/battle` gains a `prep` parameter that fills the party from a story battle and uses its checked-in moves instead of decision 7's inferred ones (spec 12, detail 24).
**Supersedes:** spec 01's out-of-scope line "battle stats beyond PokeAPI passthrough", for team members of Brilliant Diamond and Shining Pearl only. Spec 02 (Lookup) is unchanged: it stays type-only and keeps its page.

## Goal

Lookup answers "who on my team does best against this one Pokémon, by type?". During a real fight that isn't enough: levels, stats and moves decide who wins. Battle Companion is a live battle helper. The player enters the opponent's whole party up front (name and level for each), and the page says, for each opponent, which team member to send in and which move to use, from a real damage calculation.

v1 covers **Brilliant Diamond and Shining Pearl** (the owner is playing Brilliant Diamond). Every other game gets a type-only pick until its own spec lands (decision 17).

## Owner decisions (2026-12-31)

### What it is

1. **A live battle helper, stateless.** Enter the opponent party, read the answers. Nothing about the battle is saved: no HP tracking, no fainted marks, no battle history.
2. **A new page, Lookup stays.** `GET /battle`, nav item "Battle" next to Lookup, page heading "Battle Companion". Signed-in only, like every page (spec 04).
3. **Full party up front.** Up to 6 rows, each with an opponent Pokémon name and its level.
4. **Output per opponent: the best pick and its reasons, compact enough for a phone.** Each opponent gets one card naming the team member to send in, the move to use, and one reason line (decision 14). No full damage grid.

### Your team's battle data

5. **Stored per team member: level, up to 4 moves, nature.** Edited on a new per-member edit page (decision 19), and kept on the team (enshrining keeps it on the memorial, since the rows don't change). No ability, no held item (decision 9).
6. **Members without battle data are left out.** A member needs a level and at least one move to be considered. Members missing either are listed under the picks as "Not considered: set a level and moves", each linking to its edit page.

### Opponents

7. **Level entered, moves inferred.** An opponent's moves are the last 4 distinct moves it learns by level-up at or below its level in Brilliant Diamond/Shining Pearl (PokeAPI version group `brilliant-diamond-shining-pearl`), which is how the games build wild and most trainer movesets. Walking the level-up list in order (level, then PokeAPI's order), a move the Pokémon already knows isn't learned again, as in the games; level-0 evolution moves count as level 0 (agent decision, PR #42).
8. **No item, no ability.** Abilities and items are out of v1 for both sides (decision 9), so the earlier answer "no item, worst-case ability" doesn't apply until a later spec adds abilities.

### The math

9. **Damage formula: the game's own generation rules.** BDSP uses the modern formula: physical or special per move, the Gen 6+ type chart (Fairy included), 1.5× STAB, 1.5× critical hits, and a random roll from 85% to 100%. In v1 the only modifiers are STAB, type effectiveness, the random roll and critical hits. Abilities, held items, weather, burn, stat stages, screens and other field effects are out of scope.
10. **Stats from the standard formula, with unknowns as ranges.** Base stats come from PokeAPI. EVs are 0 on both sides. IVs are unknown on both sides and range 0–31. Your members use their stored nature; opponents are always neutral.
11. **Every call is conservative.** Your hits use the low roll, your IVs at 0 and the opponent's at 31. Their hits use the high roll, their IVs at 31 and yours at 0. A speed tie goes to the opponent. So a "safe" pick is really safe.
12. **Odd moves.** Status moves are ignored. Fixed-damage moves (Seismic Toss, Night Shade, Dragon Rage, Sonic Boom) deal their exact damage. Variable-power moves (PokeAPI power is null: Low Kick, Gyro Ball, Grass Knot…), multi-hit moves and one-hit-KO moves are skipped. A skipped move appears in the reason line as "not modeled", so the player knows it was left out.
13. **Best pick: fewest hits to KO while surviving.** For each considered member, take its best move (fewest hits to KO the opponent, then most damage), and the opponent's best move against it. The member survives if it KOs first: when it moves first, its hits to KO ≤ the opponent's; when it moves second, strictly fewer. Among survivors, the pick is the fewest hits to KO, then the least damage taken, then team order. **If nobody survives**, the pick is the member that deals the most damage (low-roll % of the opponent's HP), flagged "No safe pick: it gets KO'd first".
14. **Reason line with crits.** For example: "Surf: 2HKO (52% per hit, crit 78%). Their best: Bite, 21% (crit 32%). You move first." Percentages are of the target's max HP, at the conservative end (decision 11). One hit to KO reads "OHKO". Your percentages round down and theirs round up. With nothing modeled to hit with, the line says "No damaging move modeled." (yours) or "Their best: no damaging move modeled." (theirs). A speed tie reads "They move first." Skipped moves end the line as "Not modeled: Gyro Ball (yours), Low Kick (theirs)." (agent decision, PR #42).

### Rollout

15. **Games in v1: Brilliant Diamond and Shining Pearl only.** Legends: Arceus is left out of every later spec too, since its battle system differs.
16. **Later generations get their own specs, in this order:** Sword/Shield (with Isle of Armor and Crown Tundra), then Generation I, II, III, IV, V, VI, VII and IX. They aren't written yet. Each needs the owner's acceptance like any new spec.
17. **Other games: type-only pick plus a note.** On a game without damage rules, the same form works, levels are ignored, and each opponent gets Lookup's combined type-only pick (spec 02's `RankCombined`) with its reason, under an info alert: "Damage calc isn't available for this game yet. Picks use types only."

## Details (proposed by the agent, accepted by the owner 2026-12-31)

18. **Party form: `GET /battle` with a query string.** `?version=brilliant-diamond&p[0]=geodude&l[0]=12&p[1]=…`, so reloads, the back button and bookmarks work, with no JavaScript. The game picker works like Lookup's: owned games only (spec 08 decision 2), and the same default game (spec 08 decision 8). Six rows of name and level inputs; blank rows are ignored. Names are trimmed and case-insensitive, like Lookup. Each level must be 1–100. An unknown name or a bad level marks that row invalid (`.is-invalid` with `.invalid-feedback`), and the other rows still get their picks. An opponent with no learnset in the selected BDSP game marks its row invalid ("Snivy isn't in Brilliant Diamond."). On a game without damage rules a level isn't needed and isn't checked (agent decision, PR #42).
19. **Member edit page.** `GET /teams/{name}/edit?version=…` shows the form, and `PUT /teams/{name}?version=…` saves it (method spoofing, like `/games`). Names are unique within a team (spec 01), so `{name}` identifies the member of the user's active team for that game. Fields: level (1–100), nature (a select of the 25 natures, blank allowed), and 4 move selects. The move options are every move the species can learn in that game's version group, by any method, sorted by name; each is blank-able. The same move can't be picked twice. A move outside the learnset fails validation and saves nothing. After a save, the page redirects to `/teams?version=…` with a "Saved." status alert. The Edit button (`bi-pencil`, icon-only with an `aria-label` and tooltip, spec 05 decision 9) appears on team cards only in games where damage is modeled (BDSP in v1), so nobody fills in data no page uses. Memorials are read-only (spec 01) and get no Edit button. Evolving a member (spec 09, detail 14) renames its row in place, so its level, nature and moves carry over. A carried-over move the new species can't learn stays listed as an option on the edit page, so saving the form doesn't drop it (agent decision, PR #36). Level is required on save; nature and moves may be blank. Opening the edit page for a game without damage rules redirects to Teams with "Battle data is only used in Brilliant Diamond and Shining Pearl." (agent decision, PR #42).
20. **Storage.** Nullable columns on `team_pokemon`: `level` (smallint), `nature` (text), `move1`–`move4` (text, PokeAPI move slugs). Forward-only and non-destructive: no backfill, so every existing member starts with no battle data.
21. **PokeAPI data.** The cached client also reads base stats and the learnset (move, learn method, level, version group) from the `pokemon/{name}` payload it already fetches, and fetches `move/{name}` for power, type, damage class and multi-hit metadata, cached like type responses. Where PokeAPI lists a `past_values` entry for a later version group, the value that applied in BDSP's version group is used. Upstream failures and rate limits show the same user messages as Lookup, never a 500. Which version groups are later than BDSP comes from a static snapshot of `/version-group` in release order (2026-12-31); an unknown version group counts as newer (agent decision, PR #42).
22. **Rounding.** The damage formula follows the games' integer steps: floor at each stage of the base damage, then the random roll, STAB, type effectiveness and crit applied in the games' order with their rounding. Unit tests pin the results against fixed fixtures that were checked by hand against the formula.
23. **Page layout.** The form is a card, like Lookup's. Each opponent's pick is a card in a responsive grid (one column on phones). The card header holds the opponent's sprite, name, level and type badges (`.type-*`). The body names the pick, the move and the reason line. "No safe pick" is a `text-bg-warning` badge, the type-only note is an `alert-info` with `role="status"`, and the "Not considered" members are a list group of links to their edit pages. The card body reads "Send in **Piplup**, use **Surf**", then the reason line; a type-only pick names just the member (agent decision, PR #42).
24. **Empty team.** With no considered members on a BDSP team, the page still validates the party and shows each opponent's card without a pick: "Add Pokémon to your team and set their level and moves to get picks", linking to `/teams?version=…`.

## Scope

In scope:
- The `/battle` page, its handler package (`handlers/battle`), its view and nav item.
- The member edit page (`GET /teams/{name}/edit`, `PUT /teams/{name}`), its view, and the Edit button on BDSP team cards.
- The `team_pokemon` migration and model fields.
- Stats, learnset and move data in `support/pokeapi`, the BDSP damage calculation, opponent move inference and the pick rule, all as pure functions.
- The type-only fallback for other games.

Out of scope:
- Abilities, held items, weather, burn, stat stages, screens, terrain, doubles, Dynamax, accuracy and PP.
- Saved battles, HP tracking, fainted marks, battle history.
- Picked trainer rosters (gym leaders, Elite Four) or importing parties.
- Damage rules for any game other than BDSP (decision 16), and Legends: Arceus at all.
- Any change to Lookup (spec 02) or to the Teams add/remove/enshrine flow beyond the Edit button.

## Acceptance

- [x] `/battle` is signed-in only: a guest gets a 302 to `/login`. The nav shows "Battle" next to Lookup. (PR #42)
- [x] On Brilliant Diamond, with two team members that have a level and moves, entering a 3-Pokémon party shows one card per opponent naming the pick, its move and a reason line with the conservative % and the crit %, matching the fixture calculation. (PR #42)
- [x] The pick follows decision 13: a member that KOs first beats one that hits harder but gets KO'd first; a speed tie goes to the opponent; when nobody survives, the hardest hitter is picked and flagged "No safe pick". (PR #42)
- [x] Opponent moves are the last 4 distinct level-up moves at or below the entered level in the BDSP learnset. (PR #42)
- [x] Status moves are ignored, the four fixed-damage moves deal exact damage, and variable-power, multi-hit and one-hit-KO moves are skipped and shown as "not modeled". (PR #42)
- [x] A member without a level or moves is left out and listed under "Not considered" with a link to its edit page. (PR #42)
- [x] An unknown opponent name or a level outside 1–100 marks only that row invalid; the other rows still get picks. (PR #42)
- [x] On a game other than BDSP, each opponent gets the type-only combined pick and the info note. (PR #42)
- [x] On the edit page, a user sets level, nature and up to 4 moves and saves; the values show on the next visit. A move outside the learnset or a duplicate move fails validation and saves nothing. Another user can't edit or see someone else's member. (PR #42)
- [x] The migration only adds nullable columns; existing members keep working on Teams, Lookup and the Hall of Fame. (PR #42)
- [x] PokeAPI failures and rate limits show a user message and never a 500; repeated move lookups are served from the cache. (PR #42)
- [x] Both pages pass the `bootstrap-ui` component check, with light and dark screenshots at phone and desktop widths (spec 07, decision 11). (PR #42: light and dark screenshots at 390px and 1280px in `pr-screenshots/pr-42/`, posted before merge)

## Go test checks (`go test ./...`)

- Pure unit tests: the stat formula (HP and other stats, natures, IVs 0 and 31), the damage formula on fixed fixtures (physical and special, STAB, super effective, resisted, immune, crit, low and high roll, rounding), fixed-damage moves, skipped-move rules, opponent move inference (fewer than 4 moves known, repeated moves, level ties), and the pick rule (survivor wins, speed tie, nobody survives, ties broken by damage taken then team order).
- Feature tests with `tests.New(t)` and the fake PokeAPI client: the BDSP party flow, per-row validation, the "Not considered" list, the empty-team message, the type-only fallback, the edit page save and its validation, isolation between users, and guests redirected to login on every new route.
- No live PokeAPI calls.
