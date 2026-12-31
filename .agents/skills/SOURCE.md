# Vendored Bootstrap skills: where they came from

`bootstrap-components/` and `bootstrap-forms/` are third-party reference skills, copied unmodified. They are background material: the `bootstrap-ui` skill sets this repo's rules and wins on any conflict.

- **Author:** Steve Nims (`sjnims`), from the `bootstrap-expert` Claude Code plugin (Bootstrap 5.3.8, nine skills). Upstream was `https://github.com/sjnims/bootstrap-expert`, which no longer exists (404 as of 2026-12-30).
- **License:** MIT, "Copyright (c) 2025 Steve Nims". The full notice is in `LICENSE-bootstrap-expert` next to this file, and must stay with both folders. It was taken from `ronnieiscoo/bootstrap-expert` at commit `59e04b6` (`LICENSE` blob `ec261c2`), a copy of the same plugin: its `bootstrap-components` files match ours byte for byte.
- **Copied from:** the unmodified mirror in `Xceptance/posters-demo-store` at commit `03716034a8f46110d1b43406100fed59ebda3ea5`, path `.agents/skills/bootstrap-components/` and `.agents/skills/bootstrap-forms/`.
- **Retrieved:** 2026-12-30, owner-requested. The content was reviewed before vendoring: Bootstrap demo markup, no install steps or agent instructions beyond the skill text.
- **Why not the official skills:** the Bootstrap team's own skills (`twbs/bootstrap`, `skills/`) target Bootstrap 6 and cover authoring Bootstrap itself (Sass token maps, plugin TypeScript), not building pages with 5.3.

Notes for use:

- The example files load Bootstrap 5.3.8 from jsDelivr with `<script>`/`<link>` tags. Never copy those tags into this app. The layout already loads Bootstrap (see `bootstrap-ui`, "This project").
- Placeholder images point at `via.placeholder.com`. Don't ship those either.
- The copies have known gaps, listed in the CodeRabbit review of PR #20 and left as-is so the copies stay unmodified. Many examples leave icon-only buttons and controls without an accessible name, or don't link error text to its field. A few have behavior bugs too: carousel indicators sit outside the carousel, scrollspy offsets are wrong, and some carousel CSS variables don't exist in 5.3.9. Treat the markup as a starting point. Anything you copy must meet `bootstrap-ui` and spec 05 decision 9 (an accessible name on every control, decorative icons `aria-hidden`, errors linked by `aria-describedby`, motion guarded by `prefers-reduced-motion`). Check behavior against the 5.3 docs.
- To refresh or drop these copies, replace or delete both folders together, and update this file and `LICENSE-bootstrap-expert`.
