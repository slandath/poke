# Active spec

This file points to the spec that governs the current task. Workers read this file first.

- Active: `specs/11-current-game.md` (since 2026-12-31, owner decision in the agent session: "Please activate and ship spec 11", recorded on the activation PR). Spec 10 (Battle Companion) is complete: every acceptance box was checked in PR #42. Spec 12 (Game Prep) is accepted but not active and not in the queue. Spec 07's two open boxes are still ticked as real PRs prove them.
- Queue, in order (next first): empty. Spec 06 is implemented (2026-12-24).
- If the queue is empty when the active spec's boxes are all checked, the agent sets the Active line to `none` instead, in its own PR as the switch rule below says, then stops: no spec governs, and no new work starts until the owner points this file at a spec.
- Interview record: Final `project.md` in the session workspace governs all four specs; on conflict, the active spec wins for its own scope.
- To switch tasks: when every acceptance box in the active spec is checked, the agent replaces the Active line with the first spec in the queue and removes it from the queue, in its own PR, without asking (owner decision 2026-12-22). The owner can reorder or add to the queue at any time. No other file governs until pointed here.
