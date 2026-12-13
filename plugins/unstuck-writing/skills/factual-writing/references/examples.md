# Factual Writing Examples

Contrastive examples for grounding claims in primary sources, stating observations directly, preserving causal strength, and keeping terminology consistent.

## 1. Concretizing when evidence exists vs. when it does not

### Evidence available

Draft:

> When the cache expires, it breaks silently.

Verified context (from code):

> After cache expiry, the API returns an empty array with HTTP 200 and no error log.

Revision:

> When the cache expires, the API returns an empty array with HTTP 200 and logs no error.

Why: Replaces "breaks silently" with the verified observable behavior.

### Evidence missing

Draft:

> When the cache expires, it breaks silently.

No additional context and no access to the code.

Action:

> Do not invent a failure mode ("times out", "returns an empty array"). Keep the original scope or ask the user what actually happens on cache expiry.

Why: Concretizing without evidence fabricates facts.

### Swapping one vague phrase for another

Draft:

> The process breaks silently.

Weak revision:

> The process fails quietly.

Why: Changes the wording without adding any observable information.

## 2. Stating observations directly instead of wrapping them in broad nouns

### Bundling multiple experiments under "alignment" and "improvement"

Draft:

> Some models aligned with applying rules over externally provided procedures. This improvement is not evidence that the models read spatial relations from the diagram.

Verified context:

> In Experiment 2, Model X answered all 50 trials correctly when given an explicit procedure. In Experiment 1, Model X's sensitivity (d') was 0.40 on diagrams and 1.80 on text.

Revision:

> In Experiment 2, Model X answered all 50 trials correctly when given an explicit procedure. In Experiment 1, Model X's sensitivity (d') was 0.40 on diagrams compared with 1.80 on text. Together, these results do not establish that the model extracted spatial relations from the diagram.

Why: States each experiment's actual measurement and keeps the two experiments distinct instead of collapsing them into "alignment" and "this improvement".

### Wrapping raw numbers in "trend" or "suggests"

Brief:

> Write the results section: Condition A had a mean reaction time of 420 ms; Condition B had 510 ms. No significance test was run.

Weak draft:

> The results suggest a trend toward different reaction times between conditions.

Better draft:

> Mean reaction time was 420 ms in Condition A and 510 ms in Condition B.

Why: Reports the measured values directly and avoids implying statistical significance that was never tested.

### Preserving evaluative direction when metrics and values are already present

Source:

> The false-positive rate improved from 8.4% to 2.1%.

Weak revision:

> The false-positive rate dropped from 8.4% to 2.1%.

Why: Because the metric and both values are already stated, "improved" carries real information—that lower is better. Replacing it mechanically with "dropped" removes that evaluative direction.

## 3. Not collapsing concrete behavior into vague benefit nouns

Source:

> When an API call fails, the service logs the error code.

Weak revision:

> The service strengthens operational observability.

Why: Removes the trigger (API failure), the action (logging), and the payload (error code), while asserting an unverified benefit.

Source:

> Run tests only when files have changed.

Weak revision:

> Streamline test execution.

Why: The original already states the exact condition and behavior; "streamline" hides both.

### Keeping established domain terms

Source:

> This API uses optimistic locking to detect conflicting updates.

Action:

> Keep "optimistic locking" as-is for an engineering audience.

Why: Established domain terminology conveys a precise mechanism without needing verbose unpacking.

## 4. Matching causal strength and cited phenomena

### Overstating agency with everyday verbs

Draft:

> Model B got 9 more questions wrong and was helped by the extra instruction.

Verified context:

> Re-running the same questions without the extra instruction turned 9 of Model B's correct answers into errors.

Revision:

> Removing the extra instruction turned 9 of Model B's correct answers into errors.

Why: "Was helped by" attributes agency to an instruction and hides the comparison; stating the comparison directly matches what was observed.

### Naming the actual metric instead of "worked"

Draft:

> We have not separated whether the format change or the step breakdown worked.

Verified context:

> Prior work found that rewriting a table as a step-by-step list raised accuracy.

Revision:

> We have not separated whether the format change or the step breakdown raised accuracy.

Why: Replaces "worked" with the actual measured metric.

### Staying faithful to a cited study's measurement

Draft:

> Similar to how humans quit target-absent search early (Chun & Wolfe, 1996).

Verified source:

> Chun & Wolfe showed that on target-absent trials, human reaction times to respond "absent" are too short to account for inspecting every item.

Weak revision:

> Humans also stop responding when no target is present.

Better revision:

> On target-absent trials, humans also respond "absent" faster than inspecting every item would allow (Chun & Wolfe, 1996).

Why: "Quit" describes an unmeasured internal process and "stop responding" describes a different phenomenon. State what the study actually measured.

## 5. Reader-grounded identifiers and consistent terms

### Replacing writer-only working labels

Draft:

> Correct -> Wrong: number of questions whose outcome changed from the original run.

Verified context:

> The same 60 questions were run first with extra instructions ("original run") and second without them ("re-run").

Revision:

> Correct -> Wrong: number of questions whose outcome changed from the first experiment (with extra instructions).

Why: Only the writer knows what "original" refers to. Use reader-facing labels and make paired names symmetrical ("first experiment" / "second experiment").

### Keeping one term per object

Draft:

> In table format, even when restricted to a single target cell, no model could discriminate.

Verified context:

> Earlier sections define this condition as a table with a single "empty cell".

Revision:

> In table format, even when restricted to a single empty cell, no model could discriminate.

Why: Switching from "empty cell" to "target cell" implies a different object.

## 6. Avoiding unearned rhetoric

### Contrast that serves a real correction (keep)

Context: Previous paragraph corrects the misconception that config values alone caused the outage.

> What matters here is not the config values, but the operating procedure.

### Contrast with no prior misconception (cut)

Context: General overview of AWS operations.

> What matters here is not the config values, but the operating procedure.

Why: Without a real misconception to correct, "not X, but Y" manufactures tension and distracts the reader.
