---
name: factual-writing
description: Use when writing or revising factual, technical, analytical, or evidence-based prose in any language—such as reports, technical articles, experiment summaries, design explanations, or documentation—so claims stay grounded in primary sources, observable behavior, and accurate causal strength. Do not use for creative fiction or pure surface copyediting where facts are fixed.
---

# Factual Writing

Clear, trustworthy prose is grounded in verifiable facts before wording is chosen. Never invent specifics to make a draft sound concrete, and never blur concrete observations into vague abstractions.

## 1. Verify facts before writing or concretizing

Before drafting a claim or replacing a vague phrase ("breaks silently", "improved", "for years"), check where the underlying fact lives:

1. **Inspect accessible primary sources first.** If the claim refers to code, git history, logs, specs, data, or a source document in the workspace or prompt, read the source before writing or rewriting the sentence.
2. **Stop short when evidence is missing.** If a fact is not in the provided material and cannot be verified, do not invent numbers, durations, roles, internal mechanisms, or failure modes to make the text sound concrete. Keep the verified scope/abstraction, or surface the missing fact to the user as an open question.

## 2. Preserve meaning invariants

Whether drafting from source material or revising an existing text, keep these invariants intact:

- Who or what is acting, and on which target
- What actually happened, was done, or changed state
- Causal, conditional, comparative, and exception relationships
- Numbers, timestamps, ranges, and preconditions
- Distinctions between domain terms and concepts
- Direction of evaluation already stated in the source (desirable vs. undesirable)
- Intentional ambiguity or uncertainty

## 3. Write observations, actions, and comparisons directly

Lead with who/what did what, under which condition, with what result or comparison. Separate the observed result from the interpretation drawn from it.

- Do not use broad evaluative or abstract nouns ("improvement", "alignment", "change", "trend", "effect", "impact", "suggestion", "level") to stand in for observations you have not stated yet. State the metric, condition, and values first.
- When multiple experiments, conditions, models, or metrics appear, do not bundle them under blanket labels ("this improvement", "these changes", "similar trend"). Repeat the specific condition, metric, or value so each referent is unambiguous.
- **Keep valid abstraction.** Summaries, headings, and established domain terms (e.g., "optimistic locking") serve a real role—do not unpack them unnecessarily. When a metric and its values are already given alongside an evaluative direction ("false-positive rate improved from 8.4% to 2.1%"), keep that direction rather than flattening it to a neutral verb ("dropped") that hides which way is better.

## 4. Concretize without fabricating, summarize without losing detail

- **Concretizing vague predicates:** Words like "breaks", "works", "silently", or "fails" are not banned as words, but they hide what happened. When the actual behavior is verified, state the observable state ("returns an empty array without an error when the cache expires"). When it is not verified, do not guess—and never replace one vague phrase with another vague phrase.
- **Preserving concreteness when revising:** Do not collapse concrete actions, conditions, and targets into vague benefit nouns ("logs the error code when the API fails" → "enhances observability"). If a reader loses who did what under which condition, the edit is a regression even if the wording sounds smoother.

## 5. Match causal and epistemic strength to the evidence

- Do not turn correlation into causation, possibility into certainty, or suggestion into proof.
- **Avoid attributing agency or stronger causation than observed.** Everyday verbs like "helped", "prevented", "boosted", or "drove" often overstate what a comparison showed. Instead of "Model B was helped by the extra instruction," state the comparison: "Removing the extra instruction turned 9 correct answers into errors for Model B." Use causal verbs only within the bounds of the evidence.
- **Stay faithful to cited findings.** When summarizing prior work or an external source, describe the phenomenon that source actually measured—not an unmeasured internal process or a different effect.

## 6. Use reader-grounded identifiers and consistent terms

- **Eliminate writer-only labels.** Working names like "the original run", "the re-run", "the old version", or "that condition" are obvious to the writer but opaque to the reader. Name each item with identifiers the reader already knows ("the first experiment, with extra instructions") and keep paired names symmetrical.
- **Call the same thing by the same name.** Once a concept or operation is named, reuse that exact term. Switching from "empty cell" to "target cell" signals a different object to the reader. Introduce a new term only for a distinct object or operation.

## 7. Avoid unearned rhetoric and empty framing

- Cut prefaces, transitions, or emphasis that merely announce or restate what immediately follows without clarifying the relationship.
- Do not add contrast ("not X, but Y"), concession, artificial tension, or dramatic framing unless the argument genuinely needs it (for example, correcting a misconception stated right before). If a negative framing exists only to make the next sentence sound sharper, cut it.

## 8. Working with other writing skills

- **With `paragraph-writing`:** Use `factual-writing` during fact inventory (before outlining) and while drafting supporting sentences, not as a separate post-pass that reshapes agreed structure.
- **With `natural-japanese-writing`:** Use `factual-writing` for factual grounding, causal strength, and terminology accuracy; use `natural-japanese-writing` for Japanese phrasing, syntax, and translation.

## Examples

See [examples.md](./references/examples.md) for concrete before/after cases covering fact verification, direct observation, causal strength, citations, and consistent naming.

## Completion criteria

- Every concrete claim, number, behavior, and failure mode is grounded in the prompt, source text, or verified primary sources.
- Missing facts were flagged or left at their verified level of abstraction—never fabricated.
- Observations, actions, and comparisons are stated directly; multiple results are not conflated under blanket labels.
- No concrete behavior or condition was collapsed into a vague benefit noun, and no vague phrase was merely swapped for another vague phrase.
- Causal strength, epistemic certainty, and cited phenomena stay within what the evidence supports.
- Identifiers are understandable to the reader, terms are used consistently, and no unearned rhetoric was added.
