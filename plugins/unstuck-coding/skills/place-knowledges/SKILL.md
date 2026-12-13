---
name: place-knowledges
description: Use when deciding where knowledge from a code change, correction, or review belongs (code, tests, comments, docs, schemas, config, decision records, commit messages), before editing, when information could be duplicated or lost. Produces a placement plan only.
---

# Place Knowledge

Give each useful fact one authoritative home so the system stays
understandable after the change context is forgotten. Placement is ownership,
not documentation coverage: do not repeat knowledge to make a change feel
explained. This skill produces a plan; it does not write prose or edit files.

## Homes

- **Code owns How.** Implementation and enforced invariants. Do not restate
  mechanics in comments or tests.
- **Tests own What.** Observable behavior, boundaries, failures, recovery,
  regression contracts.
- **Commit history owns Why.** Rationale for this change and immediate
  compatibility consequences. Never the sole home for stable current behavior.
- **Implementation comments own Why not.** Only a stable, non-obvious reason
  a tempting simplification, refactor, API, ordering, or alternative must not
  be used. Test: _if deleted, could a maintainer make a locally sensible change
  that violates a hidden constraint?_ If no, omit it. Never narrate the code or
  keep historical rejected alternatives.
- **Docs, examples, API docstrings:** current usage and public contracts.
- **Schema, config, migration:** the data or compatibility contract.
- **Decision record, changelog, migration guide:** history future readers
  explicitly need.

## Workflow

1. Establish the current state from the source of truth and the diff. For a
   correction, describe the resulting state, not the rejected alternatives,
   unless the artifact is history-sensitive or the alternative is a plausible
   future mistake.
2. Find existing homes first; update or remove a competing explanation rather
   than adding another.
3. Assign each item one home. Add a projection only when it enforces a distinct
   contract or serves a reader who cannot rely on the authority, never just for
   readability.
4. If ownership or audience is ambiguous, inspect the artifacts and ask rather
   than duplicating everywhere.
5. Return the plan and any unresolved decision:

   | Knowledge | Authority | Projection or action | Reason |
   | --------- | --------- | -------------------- | ------ |
