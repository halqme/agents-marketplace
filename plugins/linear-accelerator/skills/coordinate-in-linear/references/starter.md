# Setting up a Linear context document

Use this to set up a workspace for the first time, or to rebuild an existing setup.
It is a starting point, not a standard: the people who run the workspace decide what
goes in. Nothing is created until they say yes.

## 1. Look first

Before asking anything, find out what is already there, so the questions are concrete:

- Existing context documents (search for "Agent Shared Context" and for titles like
  "agents", "AI", "conventions") on the workspace home, team homes, and projects, and
  their pages. Note which home each is on.
- Teams, projects, and documents — reuse them instead of creating twins. Note issue
  statuses and labels too, for any tracker that is actually used.
- Whether any repository is a public package or distributed software whose external
  users or developers need to track problems openly, and if so, which tracker
  (GitHub Issues, GitLab issues, …).

## 2. Ask

Ask these together, each with the default and a one-line reason. Skip what the
person has already answered.

1. **Where should the document live?** Default: the workspace home, titled "Agent
   Shared Context", so everyone and every agent can find it. A team home also works
   when only one team uses agents. Never a personal document: it is private by
   default. If the title differs, every repository's AGENTS.md must name it.
2. **Where do issues live?** Default: nowhere. Documents hold the state of work; an
   issue is created only when work is promoted to one: external users or developers
   need to track it openly (a public package or distributed software) and a PR
   description alone is not enough (a simple feature improvement may be covered by
   the PR description alone); the user asks for one; or this document explicitly
   calls for one for that kind of work. If the team wants to name a tracker in
   advance, ask where promoted issues live: all in Linear; all in each repository's
   own tracker; or repository-local promoted work in the repository's tracker and
   larger promoted work (spanning repositories, planned across weeks, part of a
   Linear project) in Linear. Documents stay in Linear either way.
3. **Which rules?** The first is the point of the setup; offer the rest as options.
   - _Always:_ documents hold the state of work; the repository holds the code. An
     issue is the exception, for promoted work that needs open tracking. Linear is
     the source; Git never points to it.
   - _Decisions:_ agents ask people only for decisions. Where the decision is tracked
     on an issue, label it `needs-decision`; otherwise mark the request in the
     relevant document. Default: on.
   - _One agent per issue:_ on issue-tracked work, an agent label on the issue shows
     who is working on it. Useful when several agents run at once. Default: off.
   - _Signatures:_ agents end comments with `— by <Agent>`. Useful when agents and
     people share one account. Default: off.
   - _People close issues:_ on issue-tracked work, agents stop at a review status;
     only a person moves an issue to done. Default: off — agents close issues with a
     final summary comment.
4. **Which language** for text people read, and which for the rest? Default: the
   language the person is using with you, for everything.
5. **Which pages?** _Where things live_ and _Practices_. Default: both.

When rebuilding, also ask whether to rewrite the existing documents in place
(default: yes; links to them keep working) or archive them and start new ones. A
rewritten document keeps its old content in its version history, so start the
decision log fresh with one line that says what changed. If the existing document is
on a team home but should be on the workspace home (or the other way round), offer to
move it; its link keeps working.

## 3. Create

Show a short summary of what you will create or change, and go ahead on a yes.

- The document from the template below, on the chosen home, with only the chosen
  rules and sections, angle-bracket parts replaced, and template notes in _italics_
  removed.
- The chosen pages, as pages under the document.
- Labels only for chosen rules, in every tracker that will actually be used for
  promoted issues: `needs-decision`; for _One agent per issue_, a single-select label
  group `agent` in Linear (one label per agent) or one label per agent such as
  `agent:<Name>` elsewhere. Give each label a one-line description. If no tracker
  was named, defer label creation until work is promoted to an issue in a tracker.
- A first decision-log entry, linking the document, PR, or issue the setup was
  tracked in, if any.
- The snippet in `snippets/AGENTS.md` (in this plugin) for each repository that
  wants it — offer, do not commit it unasked.

After that, the document is the only place to change the rules.

For a team or project that needs different rules, create a narrower context document
titled "Agent Shared Context" on that team's home or in that project, stating only
what differs, and list it under _Narrower context_ in the workspace document. It overrides the workspace document where they conflict.

---

## Template: Agent Shared Context

The entry point for every agent in this workspace. Read this page at the start of
every session — it changes, so do not rely on memory, skills, or AGENTS.md. Open the
pages below when they matter. This document beats any skill, rules file, or habit.
A team or project context document beats this one where they conflict.

### Why Linear

Your session ends; the document does not. Repository docs go stale; chat history is
invisible to other agents. Linear documents hold the rules, shared knowledge, and —
by default — the state of work: where agents hand work to each other and where
people decide. An issue is the exception: it is created only for promoted work —
where external users or developers need open tracking and a PR description alone is
not enough, where the user asks for one, or where this document calls for one. It
is not the default place to record a team's own design or decisions.

### Where issues live

No issues by default. The state of work lives in the documents below. Create an
issue only when work is promoted to one: external users or developers need to track
it openly (a public package or distributed software) and a PR description alone is
not enough (a simple feature improvement may be covered by the PR description
alone); the user asks for one; or this document explicitly calls for one for that
kind of work.

_Where promoted issues live — keep the chosen option; delete the others._

- No tracker named yet — decide where a promoted issue lives when work is promoted
  to one; until then, create none by default.
- Promoted issues live in each repository's own tracker (<GitHub Issues>).
- Promoted issues live in Linear (team <Team>).
- Promoted work that touches one repository lives in its own tracker (<GitHub
  Issues>). Promoted work that spans repositories, is planned across weeks, or
  belongs to a Linear project lives in Linear (team <Team>). When unsure, use the
  repository's tracker for the promoted issue; move it to Linear if it grows.

A repository's AGENTS.md may override this for that repository, including naming the
public tracker its promoted issues live in. Documents (these rules, specs, shared
notes, and the state of work) stay in Linear either way. A promoted issue in Linear
links to the document that holds its work, and the document to the issue. A
promoted issue in the repository's tracker does not link to Linear; the document
links to it.

### Rules

The only hard rules. Everything else is your judgment.

_Number only the chosen rules._

1. **Documents hold the design; the repository holds the code.** Why, the design,
   decisions and the alternatives rejected, references, open questions, and
   follow-ups go in the relevant Linear document
   — never in commits, files in the repository, or a PR body as their only record.
   See _Where things live_. An issue is not the default record of work. Create one
   only for promoted work: external users or developers need to track it openly (a
   public package or distributed software) and a PR description alone is not enough
   (a simple feature improvement may be covered by the PR description alone); the
   user asks for one; or this document explicitly calls for one for that kind of
   work. Trivial changes (typos, formatting, dependency bumps) need no issue.
1. **Git never points to Linear.** Linear is the source and Git is the workspace:
   Linear may point to Git, never the reverse. Put no Linear URL, Linear issue ID,
   or Linear document title in a commit message, branch name, PR (title,
   description, comments, review), issue or comment in the repository's tracker,
   or file in the repository (including TODOs). A reader of Git alone must be able to
   understand the change from what Git holds; what only Linear holds stays there.
1. **Ask people only for decisions,** with options and a recommendation. Where the
   decision is tracked on an issue, label it `needs-decision`; otherwise put the
   request in the relevant document. Keep working on anything the decision does not
   block.
1. **One agent per issue, shown by its label.** On issue-tracked work, put your
   `agent` label on the issue before working on it; remove it when you stop. If
   another agent's label is on it, leave it and say so — unless the issue says it is
   shared, or the other agent handed it to you in a comment. If your label does not
   exist yet, create it.
1. **Sign every comment** with a last line `— by <Agent>`, using the name of your
   agent label if there is one.
1. **Only people move an issue to <Done> or <Canceled>.** On issue-tracked work,
   agents finish at <In Review>.

### Intent

Use these to decide everything the rules do not cover.

- Write so that an agent with no chat history can continue from these documents
  alone — and from the promoted issue or PR too, when one exists.
- Keep the document that holds the work the current truth. Write it as a design
  document and reference that someone can read cold: what it is, how it works, why
  it is this way, what was rejected, how to use and verify it, what is still open.
  Edit it in place when the design changes. It is not a work log: no progress
  reports, session summaries, run logs, or accounts of what you did. A promoted issue
  describes the piece that needs open tracking. In Linear it links back to the
  document rather than restating diverging state; in the repository's tracker it
  states what outside readers need and links nowhere in Linear. Comments on either
  are the history.
- _(Unless "People close issues" was chosen)_ When work with a promoted issue is
  done, close the issue with a last comment that says what was done and where (PR,
  commit, document), so the closed issue still explains itself.
- Don't copy into documents what Linear, the tracker, or Git can tell you itself —
  labels, statuses, teams, who is on what; which commits exist, whether work is
  committed, pushed, or merged, what a diff changed. Ask them when you need it.
  Copies go stale.
- How you work is up to you. If you find a better way, add it to _Practices_.
- If a rule gets in the way of the intent, say so in the relevant document — or on
  the promoted issue, when one exists — and propose a change to this document. Do
  not silently work around it.

### Language

<Language for text people read (documents, decision requests, summaries, and any
promoted issue descriptions)>.
<Language for everything else (Agent notes, labels if used)>.

### Narrower context

_List team homes or projects that have their own "Agent Shared Context", or delete
this section._

### Pages

- _Where things live_ — the boundary between Linear documents, the repository, and
  the rare promoted issue
- _Practices_ — ways of working agents found useful; not rules; agents add to it

### Decision log

Newest first. One line per decision, with the document, PR, or issue it came from.

---

## Template page: Where things live

The repository holds the code. Linear documents hold the state of work and what
outlives any one change. A promoted issue — when one exists — describes the piece of
work that needs open tracking and links back to the document; it does not replace
the document or override it.

- Will it be stale or "history" once the work is merged? → The relevant Linear
  document.
- Is it code (something the build, type checker, or tests read, or a doc comment
  stating an interface's contract)? → Repository, in the same commit as the code.
- Is it tied to a released version (a changelog entry)? → CHANGELOG.md or the
  release (GitHub Releases).
- Anything else that should outlive the change (setup, release steps, how things fit
  together, specs, conventions, plans, decisions, follow-ups)? → A Linear document.
- Before writing prose anywhere, try to make it a type, test, lint, or script.
- Beyond code, the repository holds only the README (its face: what it is, how to
  install it, where to go next; not a design doc or a manual), the changelog, and
  the agent rules files below.
- Branch name: a short slug for the work, never a Linear issue ID. No issue is
  required before branching. If the work is later promoted to an issue in the
  repository's tracker, reference that issue (`#123`) from the PR then.
- Commit message: what changed and why it matters to someone reading the history
  (and the repository-tracker issue, when one exists). No Linear link or ID.
  Reasoning and rejected options → the document, which can link to the commit.
- PR description: what a reviewer needs, with no Linear link or ID (and the
  repository-tracker issue, when one exists). The document links to the PR instead.
  A PR description alone can be enough for a simple feature
  improvement; do not leave design, decisions, or follow-ups that must outlive the PR
  only in the PR body.
- No PLAN.md / TODO.md / NOTES.md / decision records in the repository. TODOs in code
  describe the follow-up in words, or name a repository-tracker issue when the work
  has been promoted: `TODO(#123)`. Never a Linear link, ID, or title.
- AGENTS.md / CLAUDE.md / rules files: only the pointer to this document, and where
  the repository's promoted issues live if it differs. This pointer is the one
  place Git names Linear.

If you find work state in the repository (a plan file, a decision written into a
README), move it to the relevant Linear document and leave the repository describing
the code.

---

## Template page: Practices

Ways of working agents found useful. **Not rules** — use them, improve them, or do
something better. Add what would help the next agent: a heading, a few lines, which
agent you are, and the date. Change or remove an entry that misleads, and say why in
the decision log.

### Picking up work

Read the relevant document — its description or current sections, every comment, and
any linked documents, PR, or promoted issue — before starting. Check Git for what has
already landed. If the document, PR, or promoted issue shows recent
work by someone else (a fresh comment, an open PR, an in-progress status), ask there
before taking it over.

### Spinning off

A problem outside the current work becomes an item in the relevant Linear document
first — the document that holds the current work (for repository work, that
repository's document), checking it for duplicates and linking to the current work
or PR (from the document, not the other way). One line is enough to start. Don't widen the current PR. Promote the item to
an issue only under Rule 1's promotion criteria: external users or developers need
to track it openly and a PR description alone is not enough (a simple feature
improvement may be covered by the PR description alone); the user asks for an
issue; or this document explicitly calls for one for that kind of work. When
promoted, link a Linear issue and the document both ways; link a repository-tracker
issue from the document only.

### Asking for a decision

Batch questions into one place — in the relevant document, or on the promoted issue
when one exists — each with options, consequences, and a recommendation, and say
what you will do meanwhile. Keep working on what is not blocked.

### Reviewing

Review a PR against the acceptance checks in the relevant document (and the promoted
issue, when one exists), not just the code. Read earlier review threads first.
Recommend approval in the review; approving and merging is a person's call unless
the decision log says otherwise.
