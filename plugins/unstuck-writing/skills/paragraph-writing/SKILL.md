---
name: paragraph-writing
description: Use this skill when co-authoring or restructuring multi-paragraph prose meant to be read continuously in any language—such as technical articles, design proposals, retrospectives, essays, papers, or analytical reports. Connects technical communication structure and cognitive rhythm with verified domain facts, locking in a topic-sentence layout with the user before drafting body prose. Do not use for short scan-first formats (incident reports, wikis, READMEs, checklists, brief emails), surface-only copyediting where structure is fixed, or literary and creative writing.
---

# Paragraph Writing

Clear prose is built through structure, grounded domain facts, and cognitive rhythm—not repaired afterward by polishing vocabulary.
This skill is a **co-authoring workflow** (adapted from Yasumi Kurashima's paragraph-writing method) that connects technical communication principles with the subject's domain knowledge. You and the user agree on the **topic-sentence-only layout** (`topics.md`) and its backing facts before any body prose is written.

## Four premises

First, **check the reading mode**: if the document is meant for scanning or lookup (specs, reference docs, checklists, runbooks), keep its scannable structure and do not turn it into continuous narrative prose. For continuous prose, establish these four premises before drafting:

1. **Understand the reader's mental model.** Identify what the reader already knows, what they assume or misunderstand, and why they are reading.
2. **Decide what to say and what to leave out.** Including everything weakens clarity; choose what to cut and what to keep during outlining.
3. **Use emphasis positions.** The start and end of a sentence—and the start and end of a paragraph—carry emphasis; place key points there and keep secondary details out of them.
4. **Treat the paragraph as the unit of thought.** Dedicate each paragraph to one topic in roughly 4–8 sentences (a topic sentence, supporting sentences, and an optional concluding sentence) so readers can skim topic sentences alone without losing the thread. When a table, list, or figure carries the supporting details, the paragraph itself can be shorter.

## Using tables, lists, and figures

Parallel items, chronological sequences, and numerical comparisons may be presented as a table, list, or figure instead of prose sentences.

- When a table, list, or figure carries the supporting facts, keep the accompanying paragraph to its topic sentence plus only what cannot be read directly from the visual—such as interpretation, causality, or exceptions.
- Do not pad the paragraph to 4–8 sentences by repeating entries already shown in the table or list.

## Workflow

Each step leaves a file in `./draft/`. Writing the intermediate artifacts is the method, not bookkeeping: the outline, the topic-sentence layout, and the reader reports are what the later steps and checks operate on.

### Revising an existing draft

When rebuilding or revising an existing draft, read it and its accessible primary sources before restructuring. The original's claims include their weight: which point is the conclusion, which is a concession or caveat, and which results the author puts forward. Restructuring may move them; it must not promote or demote them without the user's agreement.

1. **Gather domain facts and extract claim hierarchy.** Inspect accessible primary sources (code, git history, specs, data) relevant to the draft's claims. Have the reader (see [Reader review](#reader-review)) read the original draft and report: what is the main point, which points support it, which are concessions or secondary, and which concrete results the author puts forward. Record this in `./draft/outline.md`.
   - If the reader cannot settle the main point, or settles on one you would not, the author's intent is ambiguous. Show the candidate overview and top level of the tree and ask the user which point leads.
2. **Extract `topics.md` and diagnose structure.** Extract the overview and each paragraph's topic sentence (or infer its main claim) into `./draft/topics.md`, then run a reader review plus the **Skim test** (Check 1), **Topic test** (Check 2), **Cognitive rhythm check** (Check 3), and **Tree reconstruction test** (Check 8).
   - Extract what the paragraph says, not what it should say. If a paragraph argues two claims, record both; choosing one or smoothing them into a single sentence hides the defect you are looking for.
   - Run the Topic test on the original paragraphs, not only on `topics.md`: whether two claims share one paragraph shows in the support beneath the topic sentence.
3. **Decide whether to keep or rebuild structure.**
   - If the Skim test, Topic test, Cognitive rhythm check, and Tree reconstruction test all pass (and the claims match verified domain facts), keep the existing paragraph structure and move directly to Steps 6–7 or targeted edits.
   - If any of them fail, return to Step 2 to rebuild the outline—preserving the original's facts and claim hierarchy—and present your structural diagnosis together with the proposed `topics.md` layout at the [User agreement gate](#user-agreement-gate) before rewriting Steps 4–7. The one exception is a Topic test failure that is only about sentence order (support placed before its topic sentence): fix that in place.

### Step 0: [Setup & Facts] Prepare workspace and gather domain facts

1. **Inventory primary facts first.** Before proposing an outline, inspect the accessible primary sources in the workspace or prompt (code, git history, logs, specs, data, notes). Note which concrete facts exist and where they live, and list any factual or scope questions that cannot be answered from sources.
2. Create `./draft/` and `./draft/.gitignore` (containing `*`) so working files stay untracked:

| File                 | Written at | Contents                                                                        |
| -------------------- | ---------- | ------------------------------------------------------------------------------- |
| `./draft/outline.md` | Steps 1–2  | Reader's mental model, scope (in/out), overview, tree outline with fact sources |
| `./draft/topics.md`  | Step 3     | The overview paragraph and every topic sentence, in order, alone                |
| `./draft/draft.md`   | Steps 4–7  | The body text                                                                   |
| `./draft/check.md`   | Reviews    | Each reader report, what you changed in response, and the structural checks     |

### Step 1: [Structure] Write the overview paragraph

Lock in premises 1 and 2 (reader's mental model and scope—explicitly naming what you will leave out), then state the document's conclusion and full picture in one overview paragraph.

- For a proposal, lead with the recommendation and rationale; for an analytical report or retrospective, lead with the outcome and key takeaways.
- If you cannot write the overview paragraph, the structure is not settled yet—narrow the scope before outlining body paragraphs.

### Step 2: [Structure] Define topics, bind facts, and build the tree outline

Decompose the overview into topics small enough that each can be stated in one summary sentence, and arrange them in a blueprint.

- Model the blueprint as a **tree**: overview as the root, topics as trunks, topic sentences as branches, and supporting sentences as leaves (filled in at Step 4).
- Assign one paragraph per topic, and ensure every body sentence belongs to exactly one topic; split or reassign any sentence that spans two.
- **Apply the one-topic test to every trunk and every adjacent pair.** Judge by the support a claim needs, not by grammar or paragraph length (worked examples in [verification-guide.md](./references/verification-guide.md)):
  - **Split** when a topic holds two questions or claims that each need their own body of evidence. Joining them in one sentence ("A, and also B") does not make them one topic. A contrast, cause, or trade-off that the same evidence supports is one claim, even in a compound sentence.
  - **Fold into the parent** when a would-be topic is only a procedural detail or a single fact—an exclusion threshold, an aggregation rule—that answers What/Why/How for another topic. Make it a supporting sentence there, or a table or list entry if the parent grows long. It earns its own paragraph only when the document has to argue for it as a point in its own right.
  - **Merge** adjacent topics that are two halves of one claim, such as a fact and the restatement that says what it means.
- **Bind each topic to its domain facts.** Under each trunk in `./draft/outline.md`, note which verified primary facts (and source pointers) will support it, and mark any unverified facts or domain decisions explicitly so they are resolved with the user rather than guessed.

### Step 3: [Layout & Rhythm] Write the topic-sentence layout (`topics.md`)

Write one topic sentence per paragraph so that reading the overview and topic sentences alone conveys the document's full argument, logical flow, and cognitive progression.

Sentences fall into four types; only **abstract factual statements** and **arguable opinions** work as topic sentences (see [verification-guide.md](./references/verification-guide.md)):

| Category          | Type                                                         | Usable as a topic sentence? |
| ----------------- | ------------------------------------------------------------ | --------------------------- |
| Factual statement | Abstract statement (a summary unpacked by following support) | Yes                         |
| Factual statement | Concrete statement (a self-contained fact or number)         | No                          |
| Opinion           | Arguable opinion (a claim that requires reasons or evidence) | Yes                         |
| Opinion           | Obvious opinion (a truism with no room for disagreement)     | No                          |

Match every topic sentence's granularity to its corresponding item in the overview.

- A topic sentence must make sense when read right after the previous topic sentence, without the supporting sentences in between. A demonstrative that points back to earlier topic sentences ("these two problems") is fine, because a skimming reader has just read them. When the referent appears only in the previous paragraph's support, name it instead ("the manual approval step").
- Keep each topic sentence to its one claim, stated plainly. Do not pack background, cause, and result into it; that context belongs in the overview or supporting sentences. If a topic sentence resists this because it carries two claims, or only a detail of its neighbor's claim, the topic is wrong, not the wording: return to the one-topic test in Step 2.
- Do not introduce a label, option name, or term in a topic sentence before the reader knows what it stands for.
- **Shape cognitive rhythm at the `topics.md` level.** Rhythm is movement in the reader's understanding, not mechanical sentence-length variation or rhetorical drama. Read the topic sentences in sequence and check whether consecutive paragraphs do the exact same cognitive job (making the piece flat or uniformly dense). Where the subject genuinely supports it, let the progression move through meaningful shifts such as:
  - observation → interpretation
  - claim → evidence or qualification
  - problem → attempted explanation → resolution
  - framing → example → implication
  - confidence → genuine uncertainty → clarified boundary
  - These shifts connect separate topics. When the second part has no evidence of its own—an interpretation that only says what the observation means—both belong in one paragraph.
  - Never invent questions, uncertainty, conflict, surprise, or contrast just for dynamism. A plain direct sequence is better than artificial drama.
- Save the overview and the topic sentences, in order and with nothing else, to `./draft/topics.md`, and run the first **reader review** on it.

### User agreement gate

**Stop here and present the layout to the user before drafting body prose.** Do not skip this gate just to save a turn. Show:

1. **Reader's mental model & scope:** who is reading, what they assume, and what is deliberately left out.
2. **The topic-sentence-only layout (`topics.md`):** the overview and topic sentences in reading order, presented cleanly so the user can skim the entire argument and feel its rhythm ("let's write in this structure").
3. **Backing domain facts & open questions:** which verified facts (with source locations) support each topic, plus any unverified facts or domain trade-offs the user needs to confirm.

Wait for the user's confirmation or adjustments. Update `outline.md` and `topics.md` if the user changes the scope, order, or claims, and proceed to Step 4 only after the layout is agreed.

### Step 4: [Drafting] Write the supporting sentences

Support each agreed topic sentence by answering **What** (what it is), **Why** (why it holds), or **How** (how it works or is done), grounded in the verified domain facts from `outline.md`.

- Order supporting sentences with one consistent logic: **chronological**, **causal**, or **order of importance**.
- Cut or relocate any sentence that does not directly support its paragraph's topic sentence.
- Let sentence form follow meaning—vary sentence length or shape only for a real difference in function, emphasis, or certainty, never as a mechanical short-long-short pattern.
- **Apply factual and language standards while drafting** rather than as separate post-passes that break structure: use `factual-writing` for factual grounding and causal accuracy, and `natural-japanese-writing` when writing in Japanese.
- Add a concluding sentence only when needed, keeping prose-only paragraphs to roughly 4–8 sentences (paragraphs backed by a table, list, or figure may be shorter).

### Step 5: [Drafting] Connect the paragraphs

Make the logical relationship between adjacent paragraphs explicit: **addition**, **contrast**, **cause/effect**, **elaboration**, or **concession**.

- Do not write meta-commentary about the writing ("the key point is", "let us now turn to", "this raises an important question") unless it carries needed information.
- If you cannot state the logical link clearly without filler transitions, the defect is structural (wrong topic order or assignment)—**return to Step 2 and fix the outline**.

### Step 6: [Revision] Align parallel paragraphs

Write peer paragraphs—parallel items, comparable examples, or equivalent procedural stages—with the **same direction, granularity, and internal order**.

- Unaligned peer paragraphs lead readers to hunt for an unintended difference in meaning; align them whenever no difference is intended.

### Step 7: [Revision] Flow from known to new

Open each sentence with **known information** (already introduced earlier or shared by the reader's mental model) and close it with **new information** (what the sentence adds).

- Apply the same known-to-new progression at both the sentence level and the paragraph level.
- Because sentence ends are emphasis positions, place the key point of the new information at the very end.
- In topic sentences, the known information must be something a skimming reader has seen: the overview or an earlier topic sentence (see Step 3).

## Preventing local-patch loops

- **Outline-first rule for structural changes:** If a revision introduces a new classification axis, principle, or term definition, or changes a claim's scope, **do not patch body prose locally**. Update `outline.md` and `topics.md` first, check every affected paragraph for consistency, and confirm with the user if the agreed layout changes.
- **Iteration circuit breaker:** If `draft.md` reader review still surfaces new structural contradictions after 2–3 rounds, stop local patching immediately and rebuild from Step 2.

## Reader review

Rereading the text as its reader is part of the method. An LLM can make that reader real: a separate agent that knows only what the actual reader knows, not the writer's intent, notes, or source material.

**Who reads.** If your environment can launch a subagent (a fresh agent without this conversation's context), use one as the reader. Give it only:

- the reader's mental model from `outline.md` (who they are, what they already know, why they are reading), written as a role to play;
- the text under review (`topics.md` or `draft.md`);
- the questions below.

Do not give it the overview you intended, the tree outline, the brief, or the source material, and do not explain what you meant. If no subagent is available, do the review yourself in a separate pass: reread only the file under review, answer the same questions in writing, and judge only from what is on the page.

**First review: `topics.md` (after Step 3, before the User agreement gate).** Ask the reader to:

1. Summarize, in its own words, the document's conclusion and the line of reasoning that leads to it.
2. Point to each topic sentence where it could not tell what was being claimed, or why that claim comes next.
3. Point to any stretch where consecutive topic sentences feel repetitive, flat, or do the same job.
4. Point to any topic sentence that holds two different claims or questions, any consecutive topic sentences that really make one point between them, and any topic sentence that is only a procedural detail of another.
5. List every term, label, or reference it met before learning what it meant.

Compare the reader's summary with your overview. A mismatch is a structural defect: return to Step 1, 2, or 3, not to wording.

**Second review: `draft.md` (after Step 7).** Ask the reader to read the whole text and report:

1. Where it lost the connection between adjacent paragraphs.
2. Where a sentence or paragraph felt off-topic, out of order, or repetitive.
3. Any paragraph where the subject changes partway through, or where two separate points are mixed.
4. Where it was tempted to skip ahead, and why.
5. Its summary of the conclusion, as in the first review.
6. When revising an existing draft: the same main-point question it answered for the original. Compare the two answers. A point promoted, demoted, or dropped relative to the agreed claim hierarchy is a structural defect, even if every fact is still present.

**Acting on reports.** Record each report and your response in `./draft/check.md`. When the reader questions whether a paragraph has one topic, settle it with the one-topic test in Step 2 and record the reason if you keep the paragraph as it is. Fix structural problems at the responsible step (see the rollback map in [verification-guide.md](./references/verification-guide.md)), then have the reader read the revised file again. Follow the circuit breaker above rather than patching indefinitely.

## Structural verification

Verify the finished draft against all eight checks below (templates and the rollback map live in [verification-guide.md](./references/verification-guide.md)). When any check fails, return to the responsible step rather than patching surface wording.

1. **Skim test**: Extract only the overview and every paragraph's topic sentence. Confirm that reading them alone conveys the conclusion and logical flow.
2. **Topic test**: Name the single topic of each paragraph, apply the one-topic test from Step 2, and check sentence order. Confirm that no paragraph mixes two topics, no adjacent paragraphs share one, no procedural detail or single fact stands as its own topic, and no supporting detail precedes its topic sentence.
3. **Cognitive rhythm check**: Map the cognitive role of each topic sentence (observation, claim, evidence, qualification, example, resolution, etc.). Confirm that consecutive paragraphs do not stall in the same flat role without reason, and that no artificial drama was invented.
4. **Transition test**: Explain the logical link between every pair of adjacent paragraphs without filler transitions or meta-commentary. Confirm that every link reflects sound topic order and assignment.
5. **Known-to-new test**: Inspect the opening of each sentence. Confirm that sentences start with known information rather than abrupt new concepts or unfamiliar proper nouns.
6. **Emphasis test**: Inspect the end of each sentence and each paragraph. Confirm that the unit's most important point sits in the emphasis position.
7. **Granularity test**: List all topic sentences in a table and check **correspondence** (1-to-1 coverage with overview items), **uniformity** (no outlier that is overly concrete or overly abstract), and **support balance** (no prose-only paragraph with far too many or too few supporting sentences, and no concrete rule or single fact padded with a few sentences to look like a paragraph; treat a table, list, or figure as part of a paragraph's support).
8. **Tree reconstruction test**: Rebuild the tree diagram from the finished text and compare it with the Step 2 outline. Confirm there are no isolated supporting sentences, no unsupported topic sentences, no sharply unbalanced sibling branches, and that any carry-over chain rejoins the main tree.

Write the results of the eight checks to `./draft/check.md` alongside the reader reports.

## Delivering the result

Return only the finished document. The outline, topic sentences, reader reports, and check results stay in `./draft/`; do not append notes about the method, the steps you followed, or the files you created to the document itself. Mention them separately only if the user asks.

## Completion criteria

Finish only when all of the following hold:

- Primary domain facts were verified before outlining, and `./draft/outline.md`, `topics.md`, `draft.md`, and `check.md` exist and reflect the final text.
- The user agreed to the topic-sentence-only layout (`topics.md`), scope, and backing facts before Step 4 began.
- The latest reader review's summary matches the overview, and no structural issue from it remains open.
- When revising, the rewrite's main point and claim hierarchy match the agreed layout.
- The overview and topic sentences alone carry the conclusion, logical flow, and natural cognitive rhythm without manufactured drama.
- Every paragraph passes the one-topic test and has a valid topic sentence and What/Why/How support (in prose, or via a table, list, or figure with prose limited to interpretation, causality, or exceptions) in one consistent order.
- Adjacent transitions are clear without filler or meta-commentary, and peer paragraphs share direction, granularity, and internal order.
- Sentences and paragraphs move from known to new with key points in emphasis positions.
- All eight structural checks pass.
