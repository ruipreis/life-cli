![life](docs/assets/banner.svg)

# life-cli

**Manage everyday life from your terminal.**

`life` brings the services you use into one command line. Check what's coming
up, make a plan across services and review changes before they go live.
Run commands yourself, combine them in scripts or ask an AI agent to help.

[Quickstart](#quickstart) · [CLI reference](docs/cli.md) · [Agent setup](docs/agents.md) · [Contributing](CONTRIBUTING.md)

## How it works

Every integration follows the same pattern.

1. **Check** your accounts for current information.
2. **Plan** the next step using structured JSON you can save, edit or pass to another tool.
3. **Review** the proposed changes and confirm exactly what you want to apply.

Each service has its own commands and an embedded guide. Adding a service
makes it discoverable through the same CLI and agent workflow.

## Quickstart

Build from the repository root with Go 1.23 or newer. These commands work offline.

```sh
go build -o life ./cmd/life
./life --help
./life describe --json
./life skills list
```

Copy [`.env.example`](.env.example) to `.env` if you don't already have one.
Fill in only the service you want to use. The CLI reads `.env` from your current
directory. You can also export the variables in your shell.

| Service | Configuration | First read-only command |
| --- | --- | --- |
| [Cookidoo](docs/cli.md#cookidoo) | `COOKIDOO_EMAIL`, `COOKIDOO_PASSWORD`, country and language | `./life cookidoo check` |
| [RegiBox](docs/cli.md#regibox) | `REGIBOX_EMAIL`, `REGIBOX_PASSWORD`, `REGIBOX_BOX` | `./life regibox schedule --week` |
| [Auchan Portugal](docs/auchan.md) | No credentials needed for catalogue searches | `./life auchan search "arroz"` |

## Example workflow · Plan dinners around your schedule

Check your upcoming classes, then draft five dinners starting next Monday.
The planner looks through your collections and skips recipes scheduled in the last 30 days.

```sh
./life regibox bookings
./life cookidoo week --length 5 --days 30 --output weekdays.json
./life cookidoo validate weekdays.json
./life cookidoo publish weekdays.json
```

The last command **previews** the calendar and shopping list changes.
To swap a dinner, use `./life cookidoo search "salmon"`, copy the exact recipe
ID and name into the draft, then preview again.

> [!WARNING]
> Confirming a Cookidoo plan replaces the entire shopping list, including
> checked ingredients and manual extras. Review [publishing and recovery](docs/cli.md#publishing-and-recovery)
> before using `--confirm`.

## Example workflow · Price a shopping list

Read your current Cookidoo list, then search Auchan Portugal for each ingredient
you still need. You can also run the search on its own without an account.

```sh
./life cookidoo shopping
./life auchan search "lombos de pescada"
```

Skip items marked `is_owned`, combine repeated ingredients and compare the
cost of enough packs for each recipe. Use `./life auchan product URL` with
a URL from the search results to check availability. These commands leave
your cart unchanged.

## Use with Codex or Claude Code

The executable includes workflow instructions for both agents. Put `life` on
your PATH and [install the skills](docs/agents.md). For example, ask your agent to plan around training days.

> Check my classes next week. Draft five dinners with quick options on training
> days. Show me the plan before changing anything.

Use `life describe --json` to discover commands, flags and which operations
can change remote state. [See the JSON format](docs/cli.md#output).

## Project status

Cookidoo, RegiBox and the public Auchan Portugal catalogue are available.
Auchan login, orders and cart changes remain experimental and unverified.
This is an independent project with no affiliation
to the services it connects to.

To add a service, follow the [integration guide](CONTRIBUTING.md).
The [cookidoo-api](https://github.com/miaucl/cookidoo-api) project provided
a reference for Cookidoo's service protocol and market domains.
