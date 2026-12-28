# 03 — FireRed Game Guides

**Status:** Accepted (2026-12-22, owner; built and tested — unchecked acceptance boxes below are still open)
**Amendment (2026-12-24, owner):** login wall: every page except login, OAuth and `/up` requires sign-in, and a signed-out visitor is redirected to `/login`. Guides are signed-in only. Also: Pokémon guides live in poke, and game-guide keeps non-Pokémon games only.
**Stack:** stock Laravel Go, server-rendered `resources/views`, checked-in markdown/HTML

## Goal

Docs-like pages hosting cleaned game guides, starting with the existing FireRed guide only. Later games arrive behind a feature flag.

## Known facts

- Source: the in-repo `resources/guides/firered/`: cleaned markdown converted from `Pokemone FireRed-LeafGreen FAQ.txt`, including walkthrough per badge (first–seventh, elite-four, victory-road), `type-chart.md`, `abilities.md`, `attacks.md`, `ev-iv.md`, `natures.md`, `controls.md`, `version-exclusives.md`, `post-game/`, `faq.md`.
- Guide home (owner decision 2026-12-24): Pokémon guides live in poke; the game-guide repo keeps guides for non-Pokémon games only. The original FAQ text and its converter are archived outside the repo.
- No admin UI in v1; guides ship as checked-in content rendered server-side (a Go markdown library at render time is fine; no SPA needed).

## Scope

In scope:
- One guide (FireRed): index + section pages with stable URLs, prev/next within walkthrough, shared layout with the rest of the app.
- Rendering: markdown → HTML server-side with code-safe escaping; ASCII tables/diagrams from the conversion must remain readable on desktop and ~390px phone widths.
- Guide switcher UI exists but lists FireRed only; the `guides` feature flag gates any second guide path (flag off = FireRed routes only, unknown guide slug → 404).
- Content updates ship with the app (edit markdown, redeploy); no DB storage for guide bodies in v1.

Out of scope: admin upload/paste flow, bulk GameFAQs import pipeline, search across guides, user comments, additional games, Inertia.

## Acceptance

- [x] `/guides` lists FireRed; opening it renders the index with walkthrough links intact. (tests: `TestGuidesIndexListsFireRed`, `TestGuideIndexRendersWalkthroughLinks`; verified 2026-12-28, PR #13)
- [x] Each walkthrough page (e.g. first-badge → victory-road) renders with readable tables on desktop and phone widths. (running-app check at 390px and 1280px: table cells no longer break words letter by letter (fixed in PR #13), wide tables scroll inside themselves, and no page scrolls sideways; screenshots on PR #13)
- [x] Type chart, version exclusives, and post-game pages all render from the checked-in files with no missing-asset 404s. (test: `TestEveryCheckedInGuidePageRenders`; running-app check of all 26 guide URLs at both widths found no failed requests; verified 2026-12-28, PR #13)
- [x] Flag off + unknown guide slug → 404; flag on is the only path that can expose a second guide. (tests: `TestUnknownGuideAndPageReturn`, `TestSecondGuideHiddenUntilGuidesFeatureFlagIsOn`; verified 2026-12-28, PR #13)
- [x] Guides are signed-in only: a signed-out visitor is redirected to `/login` and returns to the same page after signing in (tests: `TestGuestIsRedirectedToLogin`, `TestLoginReturnsToIntendedPage`).

## Go test checks (`go test ./...`)

- Feature tests: `/guides` lists FireRed; each checked-in page returns 200 and contains its title; unknown slug → 404 with flag off; each page renders for a signed-in user, and a guest is redirected to login.
- Rendering test: a fixture markdown with tables/code fences renders escaped HTML (no raw `<script>` passthrough).
- Flag test: second-guide route hidden when the flag is off, visible when on — using the repo's feature-flag fake (`features`/`featuretest` equivalent), no live config.
