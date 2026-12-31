# 09 — Evolve a team member

**Status:** Accepted (2026-12-31). Written from the owner's request and an agent-session interview the same day. The owner answered decisions 1–12 and chose "accept and make active" for the spec, recorded on the spec PR. Details 13–21 were proposed by the agent from those answers.
**Stack:** stock Laravel Go: one new resource handler, PokeAPI client additions with cache, server-rendered views; Bootstrap 5.3 components (spec 05, `bootstrap-ui` skill). No migration.
**Supersedes:** nothing. Spec 01's team rules (6-member cap, no duplicates, name-only storage) still apply. Spec 02's Lookup page gains a read-only section.

## Goal

To evolve a team member today, the player removes it, looks up the evolution's name, and adds that. Add an evolve control to each roster card on the Teams page that swaps the member for one of its next stages in place. Also show the Pokémon's evolution family, read-only, on the Lookup page.

## Known facts (PokeAPI, checked 2026-12-31)

- `GET /pokemon/{name}` has no evolution data. It has `species` (name + URL) and `is_default`.
- `GET /pokemon-species/{name}` has `generation`, `evolves_from_species`, `varieties` (each a Pokémon name with `is_default`) and an `evolution_chain` URL.
- `GET /evolution-chain/{id}` is a tree. Each node has `species` and `evolves_to` (the next stages). Each next stage has `evolution_details`, which can hold several entries, one per `version_group`, with `trigger` (`level-up`, `use-item`, `trade`, …), `min_level`, `item`, `held_item`, `min_happiness`, `time_of_day`, `known_move`, `location`, and more. For example, Eevee's node lists 8 next stages, and Leafeon's details say level-up near a rock in `diamond-pearl` but Leaf Stone in `sword-shield`.
- Chains name species, never forms. Every member of a family shares one chain, so a chain is cacheable once for the whole family.

## Owner decisions (2026-12-31)

1. **The control is a dropdown, always.** Each roster card gets an evolve dropdown that lists every next stage, even when there is only one. The same control works for every Pokémon.
2. **Only evolutions in the team's game.** An option is listed only if its species' generation is at or before the team's game generation (`pokeapi.GameGenerations`). A Red (Generation I) Golbat has no Crobat option (Generation II), and since that leaves nothing, no evolve control. A FireRed (Generation III) Golbat does list Crobat.
3. **Each option shows a short hint** of how it's triggered, such as "Ivysaur · Lv 16", "Vaporeon · Water Stone", "Alakazam · Trade" or "Espeon · Friendship, day" (detail 16).
4. **Picking an option applies right away.** No confirmation dialog. The page reloads with a status alert: "Bulbasaur evolved into Ivysaur."
5. **Next stage only.** Bulbasaur lists Ivysaur, not Venusaur.
6. **No undo.** To go back, the player removes the member and adds the earlier stage, as today.
7. **Duplicates are blocked.** If the evolution is already on the team, picking it shows the error "Ivysaur is already on team." and changes nothing. The option stays listed.
8. **Where:** the active team's roster cards on Teams, plus a read-only evolution section on Lookup. Hall of Fame memorials stay frozen.
9. **Lookup shows the whole family,** for example Bulbasaur → Ivysaur (Lv 16) → Venusaur (Lv 32), with branches listed, the looked-up Pokémon highlighted, and the same game filter (decision 2) using the Lookup page's selected game. Each name links to its own lookup in that game.
10. **When PokeAPI fails,** the card hides the evolve control, the same as for a fully evolved Pokémon. The rest of the page renders as it does today. On Lookup, the evolution section is left out.
11. **Alternate forms evolve into the matching form, or not at all.** Alolan Vulpix (`vulpix-alola`) evolves into `ninetales-alola`, because Ninetales has a variety with the same `-alola` suffix. A non-default form with no matching variety in the next stage (for example `pikachu-rock-star`) gets no evolve control.
12. **The control is icon-only with a tooltip,** an outline-primary small button with a `bi-stars` icon, `aria-label="Evolve"` and an "Evolve" tooltip, to the left of Remove in the card footer.

## Details (proposed by the agent, 2026-12-31)

13. **Route:** `POST /teams/{name}/evolution` (`teams.evolve`), signed-in only, handled by a new `handlers/teamevolutions` package with `Store`, like `teamenshrines`. The form posts `version` and `into` (the target Pokémon name).
14. **Saving:** the handler loads the user's active team for `version` and finds the member `{name}`; an unknown game redirects to `/teams` with "Unknown game version.", and a missing member redirects to `/teams?version=…` with "That Pokémon isn't on your team." (agent decision, PR #37). It recomputes the member's options on the server and accepts `into` only if it is one of them; otherwise it fails with "That evolution isn't available." and changes nothing. The duplicate check (decision 7) ignores the member being evolved. The row's `name` is updated in place, so the member keeps its id and its place in the roster.
15. **Computing options for a member:** fetch `/pokemon/{name}` (already cached) for `species` and `is_default`, then `/pokemon-species/{species}`, then its `evolution_chain`. Find the species' node and take its `evolves_to`. For each next species, fetch its species record for `generation` and `varieties`, and drop it if its generation is after the team's game (decision 2). Pick the target Pokémon name: the default variety when the member is a default form; otherwise the variety named `<next species><member's form suffix>`, where the suffix is the member's name minus its species name (`vulpix-alola` → `-alola`). With no such variety, drop that option (decision 11). A member left with no options gets no control.
    - **Form-specific evolution data comes first (agent decision, PR #37).** PokeAPI marks some details with `required_pokemon_form` (only that form can use it), `evolved_pokemon_form` (the form it produces) and `region` (only games set in that region). The suffix rule alone gets these wrong: Galarian Meowth evolves into Perrserker, which has no `-galar` form, and Pikachu in Sun or Moon evolves into Alolan Raichu. So a detail applies only if its version group is at or before the game's generation, its required form (if any) is the member's own name, and its region (if any) is one of the game's regions, from a third static table, `pokeapi.VersionGroupRegions`. Among the details that apply, a region-specific one or one requiring this exact non-default form wins, then detail 16's order. The target is the detail's evolved form when it names one; otherwise the default variety for a default member or for a detail requiring this form; otherwise the suffix rule above. A next stage with no applicable detail is dropped, like one from a later generation.
16. **Hint text:** from the option's `evolution_details`, use the entry whose `version_group` is the team's own game's version group (X → `x-y`, Omega Ruby → `omega-ruby-alpha-sapphire`). Without one, use the entry for the newest version group at or before the team's game generation, then fall back to the first entry. Two static tables, like the existing version allowlist, back this: `pokeapi.VersionGroups` (game slug → version group slug) and `pokeapi.VersionGroupGenerations` (version group slug → generation). Choosing by version group first matters because games in one generation can differ: Leafeon's X entry and its Omega Ruby entry name different locations (CodeRabbit, PR #34). Text, joined with ", ": `level-up` with `min_level` → "Lv N"; `use-item` → the item name ("Water Stone"); `trade` → "Trade", plus " holding <item>" when `held_item` is set; `min_happiness` → "Friendship"; `time_of_day` → "day" or "night"; `known_move` → "knowing <Move>"; `location` → "at <Location>"; `level-up` with none of these → "Level up". A held item on a level-up is added as "holding <item>" too, as for Happiny and Gligar, and any `time_of_day` value is shown as PokeAPI names it, such as "dusk" (agent decision, PR #37). Any other condition: just the name, no hint. Item, move and location names are formatted from their slugs by a new `pokeapi.TitleSlug`, which replaces hyphens with spaces and capitalizes each word (`water-stone` → "Water Stone"). `pokeapi.Capitalize` only uppercases the first letter, so it would give "Water-stone" (CodeRabbit, PR #34).
17. **Caching:** species and chains are cached for 24 hours under `pokeapi:species:<name>` and `pokeapi:evolution-chain:<id>`, using `cache.Remember` like the Pokémon and type caches. Failed fetches are not cached. The Pokémon cache key gains a version (`pokeapi:pokemon:v2:<name>`), because `Pokemon` now carries `Species` and `IsDefault` and entries cached before this change don't have them (agent decision, PR #37).
18. **Teams markup:** the dropdown's toggle is a `btn btn-sm btn-outline-primary dropdown-toggle` with `data-bs-toggle="dropdown"`. Its tooltip comes from `data-bs-title="Evolve"` on the toggle itself, which `main.js` already initializes, the same way the card's Remove button (a modal toggle) gets its tooltip. No wrapper is needed (agent decision, PR #37). The menu is one `<form method="POST">` whose items are `<button type="submit" class="dropdown-item" name="into" value="ivysaur">`, so no JavaScript is added. Each item shows the name, with its hint in `text-body-secondary` small text.
19. **Lookup markup:** an "Evolution" section inside the result card, below the match-ups. Stages are listed in order, earliest first, as a list group of `list-group-item-action` links to `/lookup?name=<pokemon>&version=<version>`, each showing the name plus "from <previous stage> · <hint>". The looked-up Pokémon's item has `active` and `aria-current="true"`. A Pokémon with no evolutions in that game shows "Doesn't evolve in <game>." The family uses default varieties, except that the looked-up Pokémon's own item keeps its form name. When the looked-up Pokémon's own species is from a later generation than the selected game (Leafeon in FireRed), the section is left out (agent decision, PR #37). A stage whose earlier stage isn't in the game starts the list (Pikachu in Red, without Pichu).
20. **Fake PokeAPI in tests:** feature tests stub `/pokemon-species/…` and `/evolution-chain/…` on the existing `httpclienttest` fake, next to the current `/pokemon/…` and `/type/…` stubs.
21. **Recommendations:** nothing changes. Lookup's team recommendations read the team at request time, so an evolved member counts as its new self on the next request.

## Scope

In scope:
- `pokeapi` client additions: species and evolution-chain fetches with cache, the `Species`/`IsDefault` fields on `Pokemon`, `VersionGroups`, `VersionGroupGenerations`, `VersionGroupRegions`, `TitleSlug`, and the option and hint logic (details 15–17).
- The `teams.evolve` route and the `handlers/teamevolutions` package.
- The evolve dropdown on Teams roster cards and the Evolution section on Lookup.

Out of scope:
- Devolving or undo (decision 6), skipping stages (decision 5), and evolving Hall of Fame memorials (decision 8).
- Checking that a team's Pokémon are in its game's regional dex (spec 01; issue #27). The generation filter (decision 2) is not a dex check. For example, Let's Go games are Generation VII but only have Kanto Pokémon.
- An evolution history or log, levels, or tracking whether the player has met a condition.
- Showing a "Doesn't evolve" note on roster cards. They just have no control.

## Acceptance

- [x] A FireRed team with Bulbasaur shows an evolve dropdown listing only "Ivysaur · Lv 16". Picking it replaces Bulbasaur with Ivysaur in the same roster position, with the alert "Bulbasaur evolved into Ivysaur." (test: `TestPeopleCanEvolveATeamMemberInPlace`; checked against live PokeAPI in a browser, PR #37)
- [x] A FireRed Eevee lists Vaporeon, Jolteon, Flareon, Espeon and Umbreon with their hints, and no Leafeon, Glaceon or Sylveon. A Red Eevee lists only Vaporeon, Jolteon and Flareon. A Red Golbat and a fully evolved Venusaur show no evolve control, while a FireRed Golbat lists Crobat. (test: `TestEvolveListsOnlyEvolutionsInTheTeamsGame`; LeafGreen Eevee and Golbat checked against live PokeAPI, PR #37)
- [x] Evolving into a Pokémon already on the team fails with "<Name> is already on team." and changes nothing. (test: `TestEvolvingIntoATeammateIsBlocked`; PR #37)
- [x] A forged `into` that isn't one of the member's options (for example Bulbasaur → Venusaur), a member not on the team, and an unknown game all fail and change nothing. Guests are redirected to login. (tests: `TestForgedEvolutionsChangeNothing`, `TestGuestsCannotEvolve`; PR #37)
- [x] `vulpix-alola` evolves into `ninetales-alola`. A non-default form with no matching variety has no evolve control. (test: `TestAlternateFormsEvolveIntoTheirOwnForm`, plus unit tests for Meowth, Cubone and Vulpix forms; PR #37)
- [x] When the species or chain fetch fails, the card has no evolve control and the page still renders, and Lookup leaves out its Evolution section. (test: `TestEvolveIsHiddenWhenEvolutionDataFails`; PR #37)
- [x] Lookup for Ivysaur in FireRed shows Bulbasaur → Ivysaur (Lv 16) → Venusaur (Lv 32) with Ivysaur active, each linking to its own lookup. Lookup for Tauros shows "Doesn't evolve in FireRed." (test: `TestLookupShowsTheEvolutionFamily`; checked in a browser, PR #37)
- [x] One user evolving a member never changes another user's team. (test: `TestEvolvingNeverChangesAnotherUsersTeam`; PR #37)
- [x] The Teams and Lookup changes pass the `bootstrap-ui` component check, with light and dark screenshots at phone and desktop widths (spec 07, decision 11). (no scan hits; screenshots in `pr-screenshots/pr-37/`, posted on PR #37)

## Go test checks (`go test ./...`)

- Feature tests with `tests.New(t)` for each acceptance item above, using the fake PokeAPI (detail 20). No live PokeAPI calls.
- Unit tests in `support/pokeapi` for option and hint building from chain payloads: branching, the generation filter, form-suffix matching, picking version-group details (own version group first, so X and Omega Ruby differ), slug formatting, and the hint text for each trigger.
