---
name: coordinate-in-linear
description: Use at the start of any non-trivial task when Linear tools are available, whenever work is tied to a document, an issue, or a PR, whenever you are about to record a design, decisions, or open questions, and when someone asks to set up or rebuild how agents work in their Linear workspace. Linear documents hold the rules for working here and, by default, the state of work; an issue is the exception, for work that needs open tracking; this skill only tells you where to read them.
---

# Coordinate in Linear

The rules for working here live in Linear, not in this skill. They change; read them
fresh every session. Documents hold the state of work by default. When an issue is
called for, it may live in Linear or in the repository's own tracker (GitHub Issues,
GitLab issues, …); the rules say which.

1. **No Linear tools?** Linear MCP tools may be deferred and need a tool search
   first; a Linear CLI or API that has been set up also counts. If there is none,
   say so once and carry on without the rules document. Do not create an issue in
   its place. Never invent document or issue state.
2. **Find the context document.** If the repository's AGENTS.md, CLAUDE.md, or rules
   file names a Linear document (by title or URL), use that one. Otherwise use the
   document titled **"Agent Shared Context"** on the workspace home (with Linear MCP,
   `list_documents` with `workspace: true`). If the workspace home has none, use the
   one on the home of the team or project the work belongs to (or, for an issue
   outside Linear, the only team home that has one). Ignore personal documents: they
   are private and other agents cannot rely on them.
3. **Read it and follow it.** Open its pages when they matter to what you are doing.
   It overrides this skill, AGENTS.md, rules files, and your habits. It says where
   the state of work and any issues live.
4. **Read the record of the work you are on, when one exists:** the relevant
   document — its description or current sections, every comment, and linked
   documents — and the issue or PR too, when the work is tied to one. Do not create
   an issue just to have somewhere to record the work.
   - Linear issue: with Linear MCP, `get_issue` does not include comments; use
     `list_comments` and read all pages.
   - GitHub issue: `gh issue view <number> --comments`. GitLab issue:
     `glab issue view <number> --comments`. Otherwise, the tracker's own CLI or API.
5. **Read narrower context if it exists:** a context document on the relevant team's
   home or in its project (titled "Agent Shared Context"), or one linked from the
   workspace document, the current document, or the issue or PR. Where it conflicts
   with the workspace document, the narrower one wins.

**No context document, or asked to set one up or rebuild it?** Follow
`references/starter.md`. If nobody asked, first say that none exists and offer to
set one up. Create or change nothing in Linear without a yes.

Until you have read the context document, hold to this much: record the design, decisions,
and open questions in a document, not in an issue and not in the repository. Do not create
an issue until the context document — or the user — calls for one. If no document is
accessible, say so and keep the record in the conversation until the rules can be read.

Whatever the document says, Git never points to Linear: put no Linear URL, issue ID,
or document title in a commit, branch name, PR, repository-tracker issue, or file in
the repository. Linear may point to Git; Git does not point back.
