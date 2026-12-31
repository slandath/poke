# 13 — Level up

**Status:** Accepted (2026-12-31, owner: "Accepted, not queued", answered in the agent session and recorded on this spec's PR). It was written from the owner's interview answers the same day. Decisions 1–8 are the owner's answers. Details 9–15 are the agent's proposals and come with the acceptance. Activated 2026-12-31 (owner: "go ahead and queue up spec 13. Once spec 12 is done, go ahead and ship spec 13", in the agent session, recorded on the activation PR). Complete: every acceptance box was checked in PR #52.
**Stack:** stock Laravel Go: one new route in a new `handlers/teamlevels` package, server-rendered views; Bootstrap 5.3 components (spec 05, `bootstrap-ui` skill). No migration: it uses spec 10's `team_pokemon.level` column.
**Supersedes:** nothing. **Amends spec 10:** Teams cards now show each member's level (spec 10 stored it but only showed it on the edit page). The edit page (spec 10 decision 19) is still where a level is first set or corrected.

## Goal

During a run, team members level up all the time. Today, changing a level means opening the member edit page, changing the number and saving. Battle Companion (spec 10) and Game Prep's level targets (spec 12) are only as good as those stored levels. Show each member's level on its Teams card, with a one-tap **+1** button next to it.

## Owner decisions (2026-12-31)

1. **On the Teams card.** Each member's card shows "Lv N" beside its name, with a +1 button right next to it in the card's header area. The button isn't in the footer with Edit / Evolve / Remove.
2. **Brilliant Diamond and Shining Pearl only.** The level and the button appear only in games where damage is modeled (`pokeapi.DamageModeled`, BDSP in v1). This is the same rule as spec 10's Edit button, so nobody tracks data that no page uses.
3. **+1 only.** One button that adds one level. There's no −1 and no custom jump. Mistakes and big jumps are fixed on the edit page.
4. **No level yet: a link to set it.** A member with no stored level (every member before spec 10, and every new member) shows a "Set level" link to its edit page instead of the +1. We don't guess a starting level.
5. **Back on the same card.** A +1 is a plain form post with a full page reload. It redirects to `/teams?version=<game>#member-<name>`, so the browser scrolls back to that card. There's no status alert: the new "Lv N" is the feedback.
6. **No evolution nudge.** Reaching an evolution level says nothing. The Evolve dropdown (spec 09) is unchanged.
7. **Lv 100: disabled.** At Lv 100 the +1 button is still shown, but disabled. The server also refuses to go past 100.
8. **Memorials show the level, read-only.** Wherever Hall of Fame lists a memorial's members, a member with a stored level shows it ("Piplup Lv 36"). Memorials are read-only (spec 01) and get no button.

## Details (proposed by the agent, accepted with the spec 2026-12-31)

9. **Route.** `POST /teams/{name}/level`, named `teams.level`, with a form field `version`. It needs sign-in and a CSRF token, and lives in a new `handlers/teamlevels` package, like `/teams/{name}/evolution` in `handlers/teamevolutions`. `{name}` identifies the member of the user's active team for that game (names are unique within a team, spec 01), and matches the stored name exactly, as the evolution and edit handlers do: names are stored as lowercase PokeAPI slugs, and the card's form posts that slug (CodeRabbit, PR #47). Clarification: Teams stores each name as the PokeAPI slug with its first letter capitalized (`Piplup`, `Mr-mime`), so the card's id, form action and "Set level" link use the stored name exactly as stored (agent decision, PR #52).
10. **What it does.** It runs one conditional update, `level = level + 1` where the row is the member's, `level` is not null and `level < 100`, so two quick taps make two levels and never pass 100. It makes no PokeAPI call.
11. **Refusals.** Each one changes nothing:
    - an unknown version redirects to `/teams` with "Unknown game version.";
    - a game without damage rules redirects to `/teams?version=<game>` with spec 10's "Battle data is only used in Brilliant Diamond and Shining Pearl.";
    - a member that isn't on the user's active team for that game (including another user's member, or a memorial's) redirects to `/teams?version=<game>` with "That Pokémon isn't on your team.";
    - a member with no level redirects to its edit page with "Set a level first.";
    - a member at Lv 100 redirects to `/teams?version=<game>#member-<name>` with "<Name> is already Lv 100."
12. **Card markup.** Each member's `<article class="card">` gets `id="member-<name>"`. Names are PokeAPI slugs, so they're safe in ids. Beside the `h3` name, in the same header row: "Lv N" in `text-body-secondary`, then a small inline `POST` form holding `{{csrfField}}`, a hidden `version` and a `btn btn-sm btn-outline-primary` with `bi-plus-lg`. The button is icon-only, so it has `aria-label="Level up <Name>"` and a matching "Level up <Name>" tooltip (spec 05 decision 9; CodeRabbit, PR #47). At Lv 100 it's `disabled` with no tooltip, because a disabled button can't show one. With no level, a `btn btn-sm btn-link` "Set level" links to `/teams/<name>/edit?version=<game>`.
13. **Hall of Fame.** The Hall of Fame handler passes each memorial member's name and level instead of the name alone. The member badge reads "<Name> Lv N" when a level is stored, and just "<Name>" otherwise. Memorials from non-BDSP games never have levels, so they look as they do now.
14. **Edit page unchanged.** The edit page's level field, validation and "Saved." redirect (spec 10 decision 19) stay as they are. A +1 changes only `level`: nature and moves are untouched.
15. **No JavaScript.** Just the form and Bootstrap's tooltip initialization, which already exists. The scroll back to the card comes from the URL fragment, not a script.

## Scope

In scope:
- "Lv N", the +1 button and the "Set level" link on Teams cards in BDSP.
- `POST /teams/{name}/level` in `handlers/teamlevels`, and the route.
- Card ids for the fragment redirect.
- Levels on Hall of Fame member badges.

Out of scope:
- −1, custom jumps, or typing a level inline on the card.
- A starting level guessed from the species or the catch location.
- Evolution nudges when a level is reached.
- Levels in games without damage rules.
- Level history, or undo.
- JavaScript or `fetch` to save without a reload.

## Acceptance

- [x] On a BDSP team, a member with a level shows "Lv N" and a +1 button on its card. Pressing it saves N+1 and lands on `/teams?version=<game>#member-<name>` with "Lv N+1" shown and no status alert. (PR #52)
- [x] A member with no level shows a "Set level" link to its edit page and no +1. Posting +1 for it redirects to the edit page with "Set a level first." and saves nothing. (PR #52)
- [x] At Lv 100 the button is disabled, and a posted +1 leaves the level at 100 with "<Name> is already Lv 100." (PR #52)
- [x] A +1 changes only the level: nature and moves are unchanged. (PR #52)
- [x] Teams cards in games without damage rules show no level and no button, and a posted +1 there is refused with spec 10's message. (PR #52)
- [x] A user can't level another user's member or a memorial's member: the request is refused and nothing changes. (PR #52)
- [x] Hall of Fame shows "<Name> Lv N" for memorial members with a level and just the name otherwise, with no button. (PR #52)
- [x] The card and Hall of Fame changes pass the `bootstrap-ui` component check, with light and dark screenshots at phone and desktop widths (spec 07, decision 11). (PR #52: no stand-in hits; screenshots from `pr-screenshots/pr-52/`)

## Go test checks (`go test ./...`)

- Feature tests with `tests.New(t)`: +1 saves and redirects to the card fragment; the card shows "Lv N", the button, the disabled button at 100 and the "Set level" link; each refusal in detail 11 and its message; nature and moves unchanged after a +1; no level or button on a non-BDSP team; isolation between users and memorials; Hall of Fame badges with and without a level; guests redirected to login on the new route.
- No live PokeAPI calls: the route makes none, and the Teams page uses the fake client, as in the other feature tests.
