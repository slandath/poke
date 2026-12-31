# Active spec

This file points to the spec that governs the current task. Workers read this file first.

- Active: none (since 2026-12-30, PR #26). Spec 04's 2026-12-30 amendment is complete, its last box verified by the owner's production sign-in (#23), and the queue is empty. No new work starts until the owner points this file at a spec. Spec 07's two open boxes are still ticked as real PRs prove them.
- Queue, in order (next first): empty. Spec 06 is implemented (2026-12-24).
- If the queue is empty when the active spec's boxes are all checked, the agent sets the Active line to `none` instead, in its own PR as the switch rule below says, then stops: no spec governs, and no new work starts until the owner points this file at a spec.
- Interview record: Final `project.md` in the session workspace governs all four specs; on conflict, the active spec wins for its own scope.
- To switch tasks: when every acceptance box in the active spec is checked, the agent replaces the Active line with the first spec in the queue and removes it from the queue, in its own PR, without asking (owner decision 2026-12-22). The owner can reorder or add to the queue at any time. No other file governs until pointed here.
