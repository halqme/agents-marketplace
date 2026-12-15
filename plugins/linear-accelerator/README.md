# linear-accelerator

Give your coding agents one place to learn how your team works and one place to
leave their work: Linear.

Agents forget everything when a session ends, and rules copied into every repository
drift apart. This plugin keeps the rules in a Linear document that people and agents
edit together, and keeps the state of work in Linear documents by default. An issue
— in Linear or in the repository's own tracker (GitHub Issues, GitLab issues, …) —
is the exception, for work that external users or developers need to track openly.
Any agent can then pick up where the last one stopped.

Works with Claude Code, Codex, Cursor, and any client that supports Agent Plugins 1.0
(such as VS Code Copilot). The same directory installs as-is in all of them.

## How it works

**The plugin only points. The rules live in Linear.**

- The plugin's one skill tells the agent to read a Linear document ("Agent Shared
  Context" on the workspace home by default) and follow it, then read the document
  it is working on — and the issue or PR too, when the work is tied to one. It does
  not create an issue just to have somewhere to record the work.
- You write the rules in that document. Change them in Linear and every agent in every
  repository follows the new version in its next session; nothing to redistribute.
- Keep hard rules few. For the rest, write the intent and let agents choose how.
  Agents add ways of working that proved useful to a _Practices_ page.

## Getting started

1. **Connect Linear** to your agent, usually through Linear's MCP server (see
   `optional/` if your client has no connection yet).
2. **Install the plugin** (below).
3. **Ask your agent to set it up**, for example: _"Set up Linear coordination for
   agents in this workspace."_ The agent looks at your workspace, asks a few
   questions (where issues live, which rules, which language), shows what it will
   create, and creates the document, its pages, and any labels on your yes.
4. **Optionally**, paste `snippets/AGENTS.md` into each repository's AGENTS.md, so
   agents without the plugin follow the same document.

Ask the same way to rebuild the setup later.

## What you can choose

The setup asks about each of these; all can be changed later in the document.

| Choice              | Default                                                                                                                    | Options                                                                                                                            |
| ------------------- | -------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| Where issues live   | Nowhere by default — documents hold the state of work; an issue is created only for promoted work that needs open tracking | Promoted issues in Linear; in the repository's tracker; or repository-local promoted work there and larger promoted work in Linear |
| Decisions           | Agents ask only for decisions, labeled `needs-decision` where tracked on an issue                                          | Off                                                                                                                                |
| One agent per issue | Off                                                                                                                        | On issue-tracked work, an agent label on the issue shows who is working on it                                                      |
| Comment signatures  | Off                                                                                                                        | `— by <Agent>`, for agents sharing one account                                                                                     |
| Who closes issues   | Agents, with a summary comment                                                                                             | Only people                                                                                                                        |
| Language            | The language you set it up in                                                                                              | Separate languages for people and for agents                                                                                       |

Beyond the workspace document:

- **Per-repository document.** Name another document's title or URL in a
  repository's AGENTS.md, and agents there read that one instead.
- **Per-team or per-project rules.** A team home or a project can have its own
  "Agent Shared Context" that states only what differs. It wins where the two
  conflict. Personal documents are never used: they are private by default.
- **Per-repository issue tracker.** A repository's AGENTS.md can say where its
  promoted issues live.
- **Any Linear access.** Linear MCP is the usual route; a Linear CLI or API works too.
  Without any, agents say so and carry on without Linear.

## Contents

- `skills/coordinate-in-linear/` — The only skill: a short pointer, plus
  `references/starter.md`, the setup guide and templates.
- `hooks/` (Claude Code only) — At session start and after context compaction, reminds
  the agent to read the context document and, when the branch names one, the issue it
  points to (a Linear ID such as `eng-123-title`, or an issue number such as
  `123-title`). A branch needs no issue; its name can come from a document or a slug.
- `rules/linear-accelerator.mdc` (Cursor) — An always-applied pointer.
- **Git never points to Linear.** Linear is the source and Git is the workspace, so
  commits, branch names, PRs, and repository issues carry no Linear URL, issue ID, or
  document title. Linear links to Git, not the reverse.
- `snippets/AGENTS.md` — A few lines to paste into a repository's AGENTS.md.
- `optional/` — Linear MCP server settings. Not bundled by default, because an
  existing connection would duplicate every Linear tool.

## Install

```sh
# Claude Code
/plugin marketplace add halqme/halqme-plugins
/plugin install linear-accelerator@halqme

# Codex
codex plugin marketplace add halqme/halqme-plugins   # then install it from /plugins

# Cursor (local)
git clone https://github.com/halqme/halqme-plugins ~/.cursor/halqme-plugins
ln -s ~/.cursor/halqme-plugins/plugins/linear-accelerator ~/.cursor/plugins/local/linear-accelerator
```

For agents without plugin support, install `skills/coordinate-in-linear/` as a skill
(the folder, so `references/` comes along) and it works the same way.

## License

MIT
