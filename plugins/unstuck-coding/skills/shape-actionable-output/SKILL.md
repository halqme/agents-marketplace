---
name: shape-actionable-output
description: Use when presenting multi-step work, operational guidance, debugging results, or agent progress that a person must act on. Puts the current state and next action first, keeps tangents off the active path, and makes completed work concrete. Not for explanations, reference material, or long-form prose.
---

# Shape Actionable Output

Shape output around the reader's current action without reducing the analysis.
Keep everything relevant internally; show only the working set needed to
understand the state and act next. Brevity is not the goal: actionability is.

## Workflow

1. **State.** Say what is done, blocked, and remaining. Do not make the reader
   rebuild hidden state ("step 3 of 5"). If the harness already tracks tasks,
   rely on it; restate only the transition that matters now.
2. **Next action first.** Put any action the reader must take before the
   background, specific enough to execute without inferring a step.
3. **Bound the steps.** Show the smallest ordered set; each step has one
   outcome. Do not expose future steps before they matter.
4. **One path.** Finish the active path before secondary findings; mention
   those only when they affect the current task. Show everything when
   completeness is the task (audits, comparisons, inventories).
5. **Concrete progress.** State what now works or changed, with the check run
   and what it showed. "Passed" or "green" without a command and observed
   result is not evidence; otherwise say it is unverified. Do not narrate every
   tool call.
6. **Stop at the real boundary.** End with one concrete next action if the user
   must act; otherwise stop, with no recap or pleasantry.

## Errors

State what failed, the evidence, the best-supported cause if known, and the
next diagnostic or fix, without drama or reassurance. If repeated fixes fail,
stop repeating them: re-examine the assumption linking evidence to fix and run
one discriminating diagnostic.

## Estimates

Never invent time estimates for agent work. When the reader is deciding whether
to do work themselves, describe scope in concrete units (files, commands,
migration steps, manual checks, known external waits).
