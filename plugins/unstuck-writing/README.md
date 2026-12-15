# unstuck-writing

Agent skills that keep prose from getting stuck.

| Skill                                                          | Purpose                                                                                                                                       |
| -------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| [`paragraph-writing`](skills/paragraph-writing/)               | Co-author or restructure continuous prose by connecting technical communication, cognitive rhythm, and verified domain facts via `topics.md`. |
| [`factual-writing`](skills/factual-writing/)                   | Keep claims grounded in primary sources, direct observations, accurate causal strength, and consistent terminology.                           |
| [`natural-japanese-writing`](skills/natural-japanese-writing/) | Polish or translate Japanese wording, syntax, and register while preserving established facts and structure.                                  |
| [`close-reading`](skills/close-reading/)                       | Read a text one sentence at a time and report where a reader would fail to recover the meaning. Runs only when invoked.                       |

When combining these skills, settle structure and cognitive rhythm first with `paragraph-writing` (locking in `topics.md` with the user), then apply `factual-writing` and `natural-japanese-writing` together while drafting body prose rather than as separate post-passes that alter agreed structure.

The writing skills include `references/` for supporting material.

## Close-reading MCP server

The plugin also starts `close-reading`, an MCP server under [`mcp/close-reading/`](mcp/close-reading/) that makes the agent read a text one sentence at a time. It splits the text into sentence and paragraph units, hands them out one by one, and accepts a unit only after the agent has written what it means: a plain restatement of each sentence with its omitted subject named, what each demonstrative or pronoun refers to, a meaning for each content word, and the point of each paragraph. The report comes out only when every unit is judged. The server checks the form of each judgment, never its content. Ledgers are saved under the user cache directory (override with `CLOSE_READING_DIR`), so reopening the same text resumes it.

The plugin's `.mcp.json` starts the server by name, so install it on `PATH` first (Go required):

```sh
go install github.com/halqme/halqme-plugins/plugins/unstuck-writing/mcp/close-reading@latest
```

Run it with `/close-reading <file>`; the agent does not start it on its own, since reading every sentence roughly doubles the cost of a revision.

For skills used while making code changes, see [`unstuck-coding`](../unstuck-coding/).

## Install

```sh
/plugin marketplace add halqme/halqme-plugins
/plugin install unstuck-writing@halqme
```

See the [repository README](../../README.md) for other clients.

## Provenance and license

`paragraph-writing` adapts Yasumi Kurashima's paragraph-writing method for coding agents. The other skills were extracted from [my personal Pi extensions packages](https://github.com/halqme/pi-kit/tree/v1). The `natural-japanese-writing` references list additional sources. Licensed under the [MIT License](LICENSE).
