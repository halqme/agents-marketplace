---
name: better-commit
description: Use when drafting or revising a Git commit message for a concrete, coherent change. Writes the commit-specific what and why in the repository's established style. Does not stage or split changes; commits it creates are unsigned.
---

# Write a Commit Message

Write a message that stays useful when read later without the conversation.
Return only the message unless the user asks for explanation or alternatives.

## Workflow

1. Establish the exact commit scope from the request and the diff (`git status
--short`, `git diff`, `git diff --cached`). Do not mutate the repository.
2. If the scope is missing, ambiguous, or mixes unrelated concerns, ask for a
   resolved boundary instead of writing an umbrella message.
3. Read recent commit messages and match their conventions: types, scopes,
   capitalization, punctuation, wrapping, issue references, breaking-change
   notation. Local consistency outranks any generic format.
4. Subject says **what changed**; body, when needed, says **why**.

## Subject

With Conventional Commits, use `<type>(<scope>): <imperative subject>`. Pick
the narrowest type for the purpose (`feat`, `fix`, `refactor`, `perf`, `docs`,
`test`, `build`, `ci`, `chore`). Use a scope only for a stable subsystem; never
invent one or use vague ones like `src` or `core`.

Name the observable intent or resulting design, not edited files or work
performed. Avoid vague words such as "fix bug", "cleanup", "improvements".

Prefer `fix: preserve clipboard contents during text insertion` over
`fix: save and restore NSPasteboard contents`: the first names the corrected
behavior; the implementation stays in the diff.

## Body

Omit it when the reason is obvious from subject and diff. Otherwise explain
what the diff cannot: the problem with the old behavior, why this approach,
constraints, compatibility impact, or a non-obvious trade-off. Never list files,
functions, or edit steps.

For a breaking change, use the repository's notation (commonly `!`) and state
the migration impact. Add issue references or trailers only when the
repository or user calls for them; never fabricate them.

## Committing

When you also create the commit, do not sign it. A signature attests that the
person behind the key made the commit, so a commit an agent made on its own
must not carry it. Pass `--no-gpg-sign` to `git commit` and to any other
command that writes commits (`commit --amend`, `merge`, `rebase`,
`cherry-pick`, `revert`).
