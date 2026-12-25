# Manage everyday tasks with Codex or Claude Code

[Home](../README.md) · [CLI reference](cli.md) · [Adding an integration](../CONTRIBUTING.md)

The CLI works from a shell. Its embedded skills explain how to choose commands,
review changes and recover from interrupted operations. No MCP server is needed.

## Install

From the checkout, build the executable into a directory on your PATH. For
example, on Linux or macOS you can use the following commands.

```sh
mkdir -p "$HOME/.local/bin"
go build -o "$HOME/.local/bin/life" ./cmd/life
export PATH="$HOME/.local/bin:$PATH"
life skills list
```

Make sure the shell used by the agent also has that directory on PATH.
Choose the install command for your agent.

| Target | Command | Destination |
| --- | --- | --- |
| Codex | `life skills install --codex` | `~/.agents/skills/` |
| Claude Code | `life skills install --claude` | `~/.claude/skills/` |
| Both | `life skills install --all` | Both directories |

Each installation includes [life](../skills/life/SKILL.md),
[life-cookidoo](../skills/cookidoo/SKILL.md),
[life-regibox](../skills/regibox/SKILL.md) and the experimental
[life-auchan](../skills/auchan/SKILL.md). Inspect any bundled instructions with
`life skills show cookidoo`. The Markdown is in the JSON response's `data` field.

The installer copies instructions only. Configure credentials separately in
the agent's environment or in a trusted working directory containing `.env`.
Do not paste secrets into prompts or store them in skill files.

## Try a workflow

> Read my RegiBox bookings for next week. Draft five Cookidoo dinners, avoiding
> recipes scheduled in the last month. Put the simplest meals on class days.
> Save a draft and show me the dates and servings before publishing.

The agent can combine the two services by reading their JSON. The CLI does
not automatically send booking details to Cookidoo. A draft can be edited
across turns. Use the path returned by your agent for the next preview.

Before confirming Cookidoo changes, review both the dinner plan and the
current shopping list that will be cleared. A preview token identifies the
reviewed state. The user supplies approval.

## Update or remove

Rebuild after changing embedded Markdown. Rerun the same install command to
refresh unchanged copies. The installer skips locally modified and unmanaged
skills. Read the status for each path to see which files were updated.

```sh
life skills uninstall --codex
life skills uninstall --claude
```

Use `--all` to remove both sets. Uninstall preserves local edits and unrelated files.
