# unstuck-writing

Agent skills that keep prose from getting stuck.

| Skill                                                          | Purpose                                                                                                                                       |
| -------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| [`paragraph-writing`](skills/paragraph-writing/)               | Co-author or restructure continuous prose by connecting technical communication, cognitive rhythm, and verified domain facts via `topics.md`. |
| [`factual-writing`](skills/factual-writing/)                   | Keep claims grounded in primary sources, direct observations, accurate causal strength, and consistent terminology.                           |
| [`natural-japanese-writing`](skills/natural-japanese-writing/) | Polish or translate Japanese wording, syntax, and register while preserving established facts and structure.                                  |

When combining these skills, settle structure and cognitive rhythm first with `paragraph-writing` (locking in `topics.md` with the user), then apply `factual-writing` and `natural-japanese-writing` together while drafting body prose rather than as separate post-passes that alter agreed structure.

Each skill includes `references/` for supporting material.

For skills used while making code changes, see [`unstuck-coding`](../unstuck-coding/).

## Install

```sh
/plugin marketplace add halqme/plugins
/plugin install unstuck-writing@halqme
```

See the [repository README](../../README.md) for other clients.

## Provenance and license

`paragraph-writing` adapts Yasumi Kurashima's paragraph-writing method for coding agents. The other skills were extracted from [my personal Pi extensions packages](https://github.com/halqme/pi-kit/tree/v1). The `natural-japanese-writing` references list additional sources. Licensed under the [MIT License](LICENSE).
