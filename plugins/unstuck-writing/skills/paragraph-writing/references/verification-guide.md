# Outlining, Topic Sentences, and Structural Verification Guide

Templates, examples, and rollback targets for executing `SKILL.md`.

## 1. Tree outline template (Step 2 / Check 8)

Build the outline in four layers—**Root (overview) -> Trunk (topic + backing facts) -> Branch (topic sentence) -> Leaf (supporting sentence)**—drafting roots, trunks with primary-source pointers, and provisional branches in Step 2, and filling in leaves in Step 4 after the user agrees to `topics.md`.

```text
[Root] Overview paragraph (conclusion and full scope)
├── [Trunk 1] Topic 1 (Facts: path/to/file.ts, git commit abc123)
│   └── [Branch 1] Topic sentence 1
│       ├── [Leaf 1-1] Supporting sentence (What / Why / How)
│       ├── [Leaf 1-2] Supporting sentence
│       └── [Leaf 1-3] Supporting sentence
├── [Trunk 2] Topic 2 (Facts: benchmark table in notes.md)
│   └── [Branch 2] Topic sentence 2
│       ├── [Leaf 2-1] Supporting sentence
│       └── [Leaf 2-2] Supporting sentence
└── [Trunk 3] Topic 3 (Open question for user: confirm scope boundary)
    └── [Branch 3] Topic sentence 3
        └── ...
```

### Handling carry-over chains

When one paragraph hands its conclusion directly to the next (for example, a causal sequence), those paragraphs form a linear **chain** rather than parallel branches:

```text
[Trunk 1] Cause A -> [Trunk 2] Impact B -> [Trunk 3] Remedy C
```

During the tree reconstruction test, trace where the chain rejoins the higher-level branch of the overview; a chain that never rejoins indicates a tangent.

## 2. Four sentence types for topic sentences (Step 3)

| Category          | Avoid as a topic sentence                                   | Why it fails                                  | Use as a topic sentence                                                                                |
| ----------------- | ----------------------------------------------------------- | --------------------------------------------- | ------------------------------------------------------------------------------------------------------ |
| Factual statement | "The cache TTL is set to 300 seconds." (concrete statement) | Self-contained fact; leaves nothing to unpack | "The current cache retention window is too long for our update rate." (abstract statement)             |
| Opinion           | "Fewer system outages are better." (obvious opinion)        | No room for disagreement; nothing to argue    | "Our reliability work should prioritize simpler recovery over automated detection." (arguable opinion) |

Rewording a concrete statement in abstract terms does not by itself turn it into a topic. Use the one-topic test below to decide whether it deserves a paragraph at all.

## 3. One-topic test examples (Step 2 / Check 2)

For each topic, ask what evidence the reader would need before accepting it. Two separate bodies of evidence mean two topics; evidence that only completes another paragraph's claim belongs in that paragraph.

| Draft topic(s)                                                                                                                        | Evidence needed                                               | Decision                                                |
| ------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------- | ------------------------------------------------------- |
| "The new form shortened registration, and it also reduced support requests."                                                          | Completion times; separately, request counts                  | Split: two claims joined by "and"                       |
| "The new form is faster for first-time visitors but slower for returning ones."                                                       | One comparison of completion times by visitor type            | Keep: one claim, stated as a contrast                   |
| "Sessions under five seconds were excluded." (followed by three sentences on the cutoff)                                              | None of its own; it explains how completion time was measured | Fold into the paragraph on measurement                  |
| "The five-second cutoff, not the new form, could explain the improvement."                                                            | Results recomputed under other cutoffs                        | Keep: the cutoff is now a claim the document must argue |
| P4 "Most visitors abandoned the form at the address field." / P5 "The address field was therefore the main obstacle to registration." | The same abandonment figures for both                         | Merge: P5 only says what P4 means                       |
| P4 as above / P5 "Visitors abandoned the address field because they feared unwanted mail."                                            | Abandonment figures for P4; interview responses for P5        | Keep both: the interpretation needs its own evidence    |

## 4. Granularity and cognitive-rhythm table template (Checks 3 & 7)

Extract every topic sentence into a table to inspect correspondence, cognitive role, uniformity, and support balance (aim for roughly 4–8 sentences per prose-only paragraph; paragraphs backed by a table, list, or figure may have fewer prose sentences because the visual carries the support):

| #   | Overview item | Cognitive role | Topic sentence                  | Support count | Notes                                           |
| --- | ------------- | -------------- | ------------------------------- | ------------- | ----------------------------------------------- |
| P1  | Item A        | Problem        | (paste topic sentence verbatim) | 4             | OK                                              |
| P2  | Item B        | Evidence       | (paste topic sentence verbatim) | 11            | Too long: likely two topics mixed               |
| P3  | (none)        | Evidence       | (paste topic sentence verbatim) | 2             | Missing from overview: cut or revise overview   |
| P4  | Item A        | Evidence       | (paste topic sentence verbatim) | 3             | One rule plus elaboration: fold into P1's topic |

A support count can look normal while the topic is wrong. When a topic sentence is a concrete rule or single fact followed by two to four sentences of elaboration (P4), check whether it only answers What/Why/How for another topic; if so, fold it into that parent. Short paragraphs are not defects in themselves: a paragraph whose support sits in a table, list, or figure, or one that argues its own claim briefly, stays. If folding makes the parent too long, trim the detail or move it to a table or list rather than splitting it off again.

Watch for three or more consecutive rows with the same cognitive role when the prose feels flat; reorder, merge, or split at Step 2–3 only where the subject supports a genuine shift (e.g., observation → interpretation, claim → qualification).

## 5. Verification-to-step rollback map

When a check fails, fix the structural cause at the responsible step instead of masking it with phrasing tweaks. If a revision introduces a new classification axis, principle, or term definition—or if `draft.md` review still finds structural contradictions after 2–3 rounds—return to Step 2 and rebuild the outline.

| Check               | Typical structural defect                                                                                                        | Return to                                               |
| ------------------- | -------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------- |
| 1. Skim             | Topic sentences alone do not convey the conclusion or flow                                                                       | Step 1 (overview) or Step 3 (topic sentences)           |
| 2. Topic            | Two topics in one paragraph, one topic across two paragraphs, a detail promoted to a topic, or support before the topic sentence | Step 2 (split, merge, or fold) or Steps 3–4 (placement) |
| 3. Cognitive rhythm | Consecutive paragraphs repeat the same cognitive role and stall, or fake drama was invented                                      | Step 2–3 (resequence/merge/split in `topics.md`)        |
| 4. Transition       | Cannot explain the logical link between adjacent paragraphs without filler or meta-text                                          | Step 2 (order/assignment) -> Step 5                     |
| 5. Known-to-new     | Unfamiliar term or proper noun appears abruptly at sentence start                                                                | Step 7 (sentence ordering)                              |
| 6. Emphasis         | Key point is buried in the middle of a sentence or paragraph                                                                     | Step 3 and Step 7 (reposition to end)                   |
| 7. Granularity      | Overview mismatch, uneven abstraction, lopsided support counts, or a concrete rule padded into a paragraph                       | Steps 1–3 (overview, outline, topic sentences)          |
| 8. Tree test        | Isolated support, unsupported topic sentence, unbalanced sibling branches, or unclosed chain                                     | Step 2 (rebuild outline) -> Step 4 (reorganize support) |
