# Add a service to life

Start with one read-only operation that solves a specific task. Use
[RegiBox](integrations/regibox/command.go) for command registration and the
[RegiBox tests](tests/regibox/regibox_test.go) for an offline example.

## Integration checklist

1. Create `integrations/<name>/` and export `Command() *cobra.Command`.
   Register it in [newRoot](cmd/life/main.go). Command construction must work
   without credentials or network access.
2. Register commands with [service.Add](internal/service/service.go) or Cobra.
   Include usage, a short description, argument validation, typed flags and
   one effect from the table below.
3. Add service-prefixed variables to [the environment template](.env.example).
   Keep passwords, tokens, private URLs and response bodies out of errors and fixtures.
4. Return `cli.Result(cmd, data)` for success and sanitized Go errors for
   failure. Consumers rely on the [output contract](docs/cli.md#output).
   Give saved artifacts an integer version and validate them before use.
5. Write `skills/<name>/SKILL.md` with YAML fields `name: life-<name>` and
   `description`. Describe when to use the service, how to review changes
   and when to stop. The build embeds these files automatically.
6. Add setup instructions, a working example and recovery steps to the docs.
   Rebuild and verify the new command and skill appear in discovery.

| Effect | Example | Expected behavior |
| --- | --- | --- |
| `read` | Search recipes | Leave remote state unchanged |
| `local-write` | Save a draft | Protect existing files |
| `remote-write-with-confirmation` | Reserve a class | Preview by default, recheck state and verify the write |

Use `service.Change` for a single remote change when possible. Bind the token
to the account, action and observed state. For multi-step operations, document
partial failures and how the user can recover. Never automatically retry a
write after an ambiguous response.

## Verify locally

```sh
go test ./...
go vet ./...
go build -o life ./cmd/life
./life describe --json
./life skills list
```

Place CLI tests in `tests/<service>/`. Keep tests of private implementation
details in their Go package. Include success, invalid input, stale approval
and failed verification cases. Use synthetic data and fake transports for CI.
The test suite checks skill coverage and installer behavior.

The optional Cookidoo login test requires exported credentials and reads
the live account. Run it explicitly with
`LIFE_LIVE=1 go test -count=1 ./tests/cookidoo -run TestLiveLogin`.
