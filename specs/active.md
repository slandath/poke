# Active spec

This file points to the spec that governs the current task. Workers read this file first.

- Active: `specs/13-level-up.md` (since 2026-12-31, owner decision in the agent session: "go ahead and queue up spec 13. Once spec 12 is done, go ahead and ship spec 13", recorded on the activation PR). Spec 12 (Game Prep) is complete: every acceptance box was checked, the data in PR #49 (with the owner's approval) and the pages in PR #50. Spec 07's two open boxes are still ticked as real PRs prove them.
- Queue, in order (next first): empty. Spec 06 is implemented (2026-12-24).
- If the queue is empty when the active spec's boxes are all checked, the agent sets the Active line to `none` instead, in its own PR as the switch rule below says, then stops: no spec governs, and no new work starts until the owner points this file at a spec.
- Interview record: Final `project.md` in the session workspace governs all four specs; on conflict, the active spec wins for its own scope.
- To switch tasks: when every acceptance box in the active spec is checked, the agent replaces the Active line with the first spec in the queue and removes it from the queue, in its own PR, without asking (owner decision 2026-12-22). The owner can reorder or add to the queue at any time. No other file governs until pointed here.
