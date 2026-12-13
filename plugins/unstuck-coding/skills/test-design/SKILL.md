---
name: test-design
description: Use before adding, changing, or reviewing tests (tests/*, spec/*, *.test.*, *.spec.*) and when deciding what a change should verify. Treats tests as executable specifications of observable behavior, not of implementation details or transitional flags and shims.
---

# Test Design

Tests specify behavior; they do not prove the code has a particular shape.

## Before editing

1. Inspect the production boundary, callers, existing tests, fixtures, scripts, and CI.
2. Write acceptance conditions as observable outcomes: caller-visible results, durable or external effects, invariants, and rejection or recovery for invalid, concurrent, or failed inputs.
3. Choose the smallest useful boundary: prefer integration through the public API; use unit tests for pure or isolated failure-prone logic; never mock away the state transition under test.
4. If the contract or expected result is unclear, identify it before adding tests.

## Contract, not implementation

- Do not test function names, private state, call counts, registration or tool names, internal constants, defaults, config tables, or source text unless they are an explicit external contract. Even then, exercise the behavior that exposes them.
- Derive expected values from requirements, not from the current implementation or its helpers; that makes the test follow the bug.
- Do not assert the value, presence, or absence of a staging flag, legacy branch, shim, or fallback. Assert the behavior required once it is gone.
- Example: test that an operation times out and recovers, not that a timeout constant equals today's value.
- A regression test reproduces an observable failure: name the failing input, the harm, and the required outcome. If none exists, add no test. Replace existing tests that lock in internals.

## Phrase tests as observations

Names, descriptions, and assertion messages state what an outside observer can check: location, item, and each property. Each stated property maps to one assertion and vice versa.

- Good: "The footer displays a Help link, and the link points to /help."
- Bad: "Output a Help link in the footer."

## Cases to cover

For each acceptance condition, consider: success (minimal valid input); boundaries (empty, multiple, Unicode, limits); failure (invalid, missing, unsupported, I/O or permission errors); recovery (pass returned `next`/handles/continuations unchanged into the next call and complete); staleness and concurrency (reject or revalidate when the target changed); non-effect (failures leave files, databases, caches, external state untouched); ambiguity (multiple matches never silently pick the first). Use the smallest fixture that isolates one failure mechanism.

For LLM and tool APIs, test real call sequences, not schemas: feed the first response's continuation into the next call, assert text and structured details agree, check that recovery actually completes the task, and include natural model mistakes (directory vs file, stale IDs, missing targets, ambiguous matches).

## Isolation

Each test is independent: reset shared databases, caches, env vars, cwd, and globals. Never trigger process-global shutdown inside one test. Give temp files and ports unique names and clean them up on failure too. Avoid dependence on time, randomness, or order.

## Verification

1. Run the narrowest relevant tests first; record the command and observed result. A green run that did not exercise the claim is not evidence.
2. Map each acceptance condition to evidence. Each test must answer: which regression fails it, what harm that causes, and whether it survives an internal rewrite or removal of a non-contract staging construct.
3. Check fault detection with a mutation tool, never by hand-editing production code and reverting. Use the project's tool, or add the ecosystem standard (StrykerJS, mutmut, cargo-mutants, PIT, Gremlins, mutant) as a dev dependency and commit its config and command. Scope the run to touched modules and their tests.
4. Classify every survivor: **missing contract check** → add a behavioral test; **equivalent** → ignore with a reason; **implementation detail** → no test, exclude if recurring. Report command, scope, killed/survived counts, and classifications.
5. Report skipped boundaries, shared state, external dependencies, and nondeterminism.

Test count, coverage, and mutation score are not quality measures. Never raise them by asserting implementation details.
