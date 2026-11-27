# hoxly-cli

The official command-line interface for the Hoxly API.

> Status: v0.1.0 (unreleased)

Every operation of the public API is a command, with a flag for each field:
orders, menus, tables, invoices, cash drawers, reports, reviews, shifts, time
off and the time clock of your venues.

## Install

Download the archive for your system from
[Releases](https://github.com/hoxly-app/hoxly-cli/releases), unpack it and put
`hoxly` on your `PATH`. Builds exist for macOS, Linux and Windows, on amd64
and arm64; `checksums.txt` has the SHA-256 of each archive.

With Go 1.26 or later:

```bash
go install github.com/hoxly-app/hoxly-cli/cmd/hoxly@latest
```

The binary has no dependencies.

## Log in

```bash
hoxly login
```

Paste an API key (`hxk_…`) from the dashboard, under Settings › API. The CLI
checks it with `GET /me` and saves it in `~/.config/hoxly/config.json`,
readable only by you. A key is read-only, so it can only send `GET` requests,
unless it was created with write access; a write with a read key fails with
`403` and the API's message.

Keys are read from, in order: `--api-key`, `HOXLY_API_KEY`, and the profile
(`--profile`, `HOXLY_PROFILE`, or `default`). Keep several businesses or
environments as profiles:

```bash
hoxly login --profile pre --base-url https://api.pre.hoxly.app/v1
hoxly orders list -p pre
hoxly whoami -p pre      # which key and base URL, the business, read or write access, scopes
hoxly logout -p pre
```

## Usage

Commands follow the API: `hoxly <resource> <operation>`, with names in
kebab-case (`time_off.decide` is `hoxly time-off decide`). Path parameters are
positional arguments, in the order of the path.

```bash
hoxly me get                                   # the business, the key's scopes and location ids
hoxly locations list
hoxly orders list                              # in progress and the last 24 hours
hoxly orders list --updated-since 2026-11-27T08:00:00Z
hoxly orders update-status 5b0e9a52-6f1c-4a8e-9d4b-2f7c1e8a9d30 --status ready
hoxly menus set-sold-out 9a1d4e7b-2c3f-4b8a-a6d5-1e0f2c3b4a59 c7e2b9a4-5d1f-4e3a-8b6c-0a9d8e7f6b12 --sold-out
hoxly time-off decide 0b2d4f6a-8c1e-4a3b-9d5f-7e9a1c3b5d64 --approve
hoxly invoices export --from 2026-10-01 --to 2026-12-31 > invoices-q4.csv
```

| Resource | Operations |
| --- | --- |
| `cash` | `get-drawer`, `list-drawers`, `z-report` |
| `invoices` | `export`, `get`, `list` |
| `locations` | `get`, `list` |
| `me` | `get` |
| `menus` | `get`, `get-published`, `list`, `set-sold-out`, `update-prices` |
| `orders` | `create`, `get`, `list`, `update-status` |
| `organization` | `get` |
| `reports` | `kitchen`, `orders`, `orders-export` |
| `reviews` | `list`, `update` |
| `shifts` | `copy-week`, `create`, `delete`, `publish`, `update`, `week` |
| `tables` | `get`, `list`, `list-orders` |
| `time-entries` | `export`, `list` |
| `time-off` | `decide`, `list` |

`hoxly <resource> <operation> --help` lists every flag, the scopes and plan
feature the operation needs, and an example; [docs/commands](docs/commands/hoxly.md)
has the same reference as Markdown.

### Flags and bodies

- Fields are kebab-case flags: `ubicacionId` is `--ubicacion-id`, `pageSize`
  is `--page-size`. Fields inside objects use dots.
- Booleans are switches: `--sold-out`, or `--sold-out=false`.
- Flags with fixed values (`--status`, `--kind`, `--rounding`…) are checked
  before sending, and complete in the shell.
- Fields the API lets you clear take the word `null`: `--member-id null`
  creates an open shift.
- Lists of objects, such as an order's `--lines`, take JSON inline or from a
  file: `--lines @lines.json`.
- `--data` (`-d`) sends a whole JSON body, inline, from a file (`@file`) or
  from stdin (`@-`). Flags given with it override its fields:

  ```bash
  hoxly orders create -d @order.json --notes "No onion"
  ```

- Required query parameters (`--from`, `--to`, `--week`…) are checked before
  sending.

### Any request

`hoxly api` sends any method and path, with your key and the same retries:

```bash
hoxly api GET /orders -f status=pending -F limit=20
hoxly api PATCH /reviews/7f1b3d5e-2a4c-4e6f-8b9d-1c3e5a7f9b28 -F reviewed=true
hoxly api POST /orders --data @order.json
```

`-f key=value` adds a string and `-F key=value` a typed value (`true`,
`false`, `null`, numbers, JSON, or `@file`). For GET and DELETE they become
query parameters; otherwise they go in the body, where `a.b` or `a[b]` nests
and `a[]` appends.

## Output

Answers are printed as the API sends them, as indented JSON on stdout;
`--compact` prints one line. The CSV exports (`invoices export`,
`reports orders-export`, `time-entries export`) are printed as they come:
semicolon-separated, decimal comma, UTF-8 with a BOM, ready for a
spreadsheet. Errors go to stderr, with the API's `code`, `message` and the
fields it refused. Pipe JSON to `jq` to pick fields:

```bash
hoxly tables list --compact | jq -r '.tables[] | [.zone, .number] | @tsv'
```

`--dry-run` prints the request instead of sending it, without needing a key.

## Paging

`invoices list`, `reports orders` and `reviews list` answer one page:
`--page` (from 1) and `--page-size` (5 to 100, 25 by default). Each answer
carries `page`, `pageSize`, `pages` and the filter's totals, with the items
in `invoices`, `rows` or `reviews`.

`--all` follows every page and prints all items as one JSON array:

```bash
hoxly invoices list --from 2026-11-01 --to 2026-11-30 --all | jq 'map(.total) | add'
```

It asks for 100 items a page unless you pass `--page-size`, starts at
`--page` (1 by default), and stops after the page whose number reaches
`pages`, or at an empty page. The API has no cursors: pages are cut from the
newest item, so an item added while `--all` runs can appear twice. Run it
over a closed date range, or drop `--all` to keep the totals.
`hoxly api GET … --all` pages the same way.

Other lists (`orders list`, `tables list`, `menus list`…) have no pages;
`orders list` takes `--limit`.

## Idempotency and retries

`orders create` needs an `Idempotency-Key`: the CLI sends a new UUID per
command, reused on every retry. Pass your own with `--idempotency-key` (8 to
200 characters), derived from your own data (`table-12-round-3`), so a
repeated command never sends the same order to the kitchen twice: the API
answers a repeated key with the first answer.

`429` is retried with backoff, honouring `Retry-After`. Network errors,
timeouts, `408` and `5xx` are retried only for requests that are safe to
repeat: `GET`, `DELETE` and `orders create` with its key. Other writes, such
as `menus update-prices` or `shifts publish`, are sent once, because a retry
could apply them twice. `--max-retries` (2) and `--timeout` (30 s per attempt)
change this.

## AI agents

For AI agents, Hoxly runs an MCP server at `https://api.hoxly.app/v1/mcp`,
with the same operations as tools (`orders.list` is `orders_list`) and the
same API keys, created in the dashboard under Settings › API. A read key gets
only the tools that read.
An agent with a shell can also use this CLI: every command has `--help` and
an example, `--dry-run` shows a request before sending it, and output is
JSON. The OpenAPI contract is at `https://api.hoxly.app/v1/openapi.json`.

## Shell completion

```bash
hoxly completion zsh > "${fpath[1]}/_hoxly"      # zsh
hoxly completion bash > /etc/bash_completion.d/hoxly
hoxly completion fish > ~/.config/fish/completions/hoxly.fish
hoxly completion powershell | Out-String | Invoke-Expression
```

## Environment

| Variable | Use |
| --- | --- |
| `HOXLY_API_KEY` | API key, instead of a profile |
| `HOXLY_PROFILE` | Profile to use when `--profile` is not given |
| `HOXLY_BASE_URL` | API base URL, such as the test environment `https://api.pre.hoxly.app/v1` |
| `HOXLY_CONFIG` | Path of the config file |
| `XDG_CONFIG_HOME` | Where `hoxly/config.json` lives (default `~/.config`) |

The base URL must use HTTPS, except for `localhost`, because the key is sent
with every request. Redirects are not followed, for the same reason.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Done |
| 1 | The API answered with an error, or it could not be reached |
| 2 | The command line was wrong: unknown flag, bad value, missing argument or required flag |

## Development

```bash
go test ./...
go run ./cmd/hoxly --help
```

`internal/spec/zz_generated.go` is generated from the API's OpenAPI contract
and lists every operation and its flags; the commands are built from it at
run time. Do not edit it: change the API, then regenerate. The generator
needs Node 22 or later and nothing else, and reads the live contract or a
local copy:

```bash
node gen/generate.mjs                                         # https://api.hoxly.app/v1/openapi.json
node gen/generate.mjs https://api.pre.hoxly.app/v1/openapi.json  # test environment
node gen/generate.mjs path/to/openapi.json
gofmt -w internal/spec/zz_generated.go                        # done for you when Go is installed
go run ./cmd/hoxly gen-docs docs/commands
```

Add an example for any new operation to `internal/cli/examples.go`, and for a
new paged operation the name of its items array to `pageItems` in
`internal/cli/resources.go`; tests fail until both are complete. CI checks
that `docs/commands` matches the code.

## Releasing

Bump `Version` in `internal/version/version.go` and the status line above,
then push a tag `v<version>`. The release workflow runs the tests and
[GoReleaser](https://goreleaser.com), which builds every platform and
publishes the archives and checksums as a GitHub release. The workflow runs
in the `release` environment, so add reviewers there to approve each release.

## License

MIT
