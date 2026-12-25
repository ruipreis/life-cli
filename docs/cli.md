# CLI reference

[Home](../README.md) · [Cookidoo](#cookidoo) · [RegiBox](#regibox) · [Agent setup](agents.md) · [Experimental Auchan commands](auchan.md)

Examples assume `life` is on your PATH. From a local build, substitute `./life`.
Use `life COMMAND --help` for flags and `life describe --json` for the command catalogue.

## Output

Successful operations print one JSON object to stdout. For example, validating
a five-day draft with `life cookidoo validate weekdays.json` returns this result.

```json
{"command":"life cookidoo validate","data":{"length":5,"valid":true},"version":1}
```

Errors produce `{"version":1,"error":"..."}` on stderr and exit 1. Help is plain text.
The `effect` field in discovery identifies commands that read data, write local
files or require a confirmation token for remote changes.

## Cookidoo

Set `COOKIDOO_EMAIL` and `COOKIDOO_PASSWORD`. Legacy `EMAIL` and `PASSWORD`
are fallbacks. Quoting passwords with single quotes in `.env` preserves literal
dollar signs. Online commands accept `--country` and `--language` to override
`COOKIDOO_COUNTRY` and `COOKIDOO_LANGUAGE` (defaults `pt` and `pt-PT`).
The client signs in for each command and keeps tokens in memory.

| Command | Result |
| --- | --- |
| `life cookidoo check` | Tests login and calendar access |
| `life cookidoo shopping` | Read current recipes, ingredients, manual extras and ownership flags |
| `life cookidoo library --days 90` | Personal and managed collections plus scheduled meals by date |
| `life cookidoo search "salmão"` | Up to 20 results with IDs, names and URLs |
| `life cookidoo week --length 5 --output weekdays.json` | Saves a new draft and returns its contents in `data` |
| `life cookidoo validate weekdays.json` | Checks the draft offline |
| `life cookidoo publish weekdays.json` | Checks names, dates and the current shopping list online |

### Draft a week

```sh
life cookidoo week --length 5 --days 30 --theme chicken --theme fish --output dinners.json
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `--length` | 7 | Five or seven consecutive dinners |
| `--start` | Next Monday | First date, YYYY-MM-DD, today or later |
| `--days` | 14 | Exclude recipes scheduled within 1–365 days including today. Also applies to library |
| `--collection` | All | Restrict saved candidates by collection name. Repeat for more collections |
| `--theme` | Automatic | Supply catalogue search terms. Repeat for multiple searches |
| `--output` | week.json | Create a new file. Existing files are protected |

The planner treats the calendar as scheduling history. It cannot tell which
meals you cooked. It favors different sources and title words. Days three
and six prefer catalogue discoveries. A five-day plan only uses day three.

Automatic searches use up to three distinct words, choosing the longest word
from each recent or saved title. Themes replace these queries. They do not
enforce dietary restrictions. Review drafts for unsuitable recipes, including
desserts and drinks from saved collections.

### Edit a draft

Open the file created by `week`. It contains `version`, `meals`, `recent` and
`searches`. Keep private history out of shared files. To swap a dinner, replace
its `id` and `name` with an exact search result. Update optional `source` and
`url` fields for clarity. This example shows **one entry** in the meals array.

```json
{"date":"2030-01-07","id":"r34626","name":"Arroz de frango com ervilhas"}
```

Each plan needs five or seven consecutive dates and unique catalogue IDs.
Validation accepts version 1 and older unversioned drafts. Save the draft
itself rather than redirecting the entire CLI response into the input file.

### Publishing and recovery

1. Run `life cookidoo publish dinners.json`. Check `data.dinners` for servings
   and duration in seconds. Matching entries are skipped. Conflicting calendar entries block the plan.
2. Review `data.add_dates` and `data.delete_entire_list`. The latter contains
   **everything that will be removed**, including manual extras and checked items.
3. After approval, replace TOKEN in `life cookidoo publish dinners.json --confirm TOKEN`
   with the exact `data.token`. Changed previews require fresh approval.

The CLI saves `shopping-TOKEN.json` beside the draft, adds missing dinners,
verifies the calendar and checks the list again. It clears the list and adds
the planned recipes at default portions. It verifies recipe IDs, ingredient
presence and absence of extras. Even if all dates already match, confirmation
still replaces the list.

If interrupted, inspect the calendar and list before retrying. Writes can
partially succeed. Use the snapshot for manual recovery. An existing snapshot
with the same name blocks a repeat write. Preserve it under another name
before a deliberate retry. Native Go writes have been tested with simulated responses.

## RegiBox

Set `REGIBOX_EMAIL`, `REGIBOX_PASSWORD` and your numeric club ID in
`REGIBOX_BOX`. All times use Europe/Lisbon. Each command starts a new session.

```sh
life regibox login
life regibox schedule
life regibox schedule --week
life regibox bookings
```

Schedule groups classes by date and includes the coach, time, enrollment,
capacity and booking status. Use `--date YYYY-MM-DD` to choose another day.
Adding `--week` selects the Monday through Sunday containing that date.
Bookings lists upcoming reservations.

### Book or cancel

Choose a future class from the schedule. Substitute its date and start time.
Use the exact `--class` name to distinguish simultaneous classes.

```sh
life regibox book --date YYYY-MM-DD --time 18:00 --class CrossFit
life regibox cancel --date YYYY-MM-DD --time 18:00 --class CrossFit
```

Both commands preview one change. Review `data.preview` and repeat the chosen
command with `--confirm TOKEN` using `data.token`. The CLI checks the resulting
schedule. If verification fails, inspect `life regibox bookings` before retrying.
