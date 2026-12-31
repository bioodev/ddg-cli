# AGENTS.md

Brief operational notes for coding agents working in this repo.

## What this is

A Go CLI that scrapes the DuckDuckGo Lite endpoint. Fork of `kr4phy/ddg-cli`,
maintained at `github.com/bioodev/ddg-cli`.

Four files carry the logic:

- `scraper.go` — HTTP, pagination cursor handling, HTML parsing.
- `main.go` — flag parsing, output formatting, colour, exit codes.
- `filter.go` — client-side result filters (`-d`, `-x`, `-g`, `-G`).
- `date.go` — date presets and ranges (`-df`, `-since`, `-until`).

## Before you start

Read `docs/progreso.md` and confirm with the person which task to pick up before
touching code. It carries the current state — what works, what is pending, and
the dead ends already tried — so you do not repeat work that failed.

## Commands

```bash
go build -trimpath -ldflags "-s -w" -o ddg-cli .   # build
go vet ./...                                        # static checks
gofmt -l .                                          # must print nothing
go test -race ./...                                 # tests, no network
go run . -n 5 "consulta"                            # run without building
```

## Rules

- Keep dependencies minimal: standard library plus `golang.org/x/net/html`.
  Adding a dependency needs a justification.
- Do not "improve" the HTML selectors casually. They track DuckDuckGo's markup;
  see `ddg-specs/` for the research behind them.
- Pagination is a `POST` of the `next_form` hidden fields, not the `s` query
  parameter. The query parameter is accepted and ignored by DuckDuckGo.
- Never print `No results found.` for an anti-bot challenge. Return `ErrBlocked`
  and exit `3`.
- HTTP calls must go through `Searcher.Client`, which has a timeout.
- Result filters must run **before** the result count, never after: `-limit`
  counts matching results. With a filter active, a page with no matches does
  not mean "stop" — keep walking pages until the limit is met or the cursor
  runs out.
- Flags are reordered by `splitArgs` so they work before or after the query.
  Unknown `-something` tokens stay in the query, which is what keeps
  `-site:example.com` working.
- Date restriction is the `df` parameter on the first request. Do not try to
  filter by date on this side: DuckDuckGo returns no publication dates. The
  cursor echoed in `next_form` already carries `df`, so pagination keeps it.

## Tests

Tests never touch the network: they read the pages in `testdata/` and fake the
endpoint with `httptest` (`Searcher.Endpoint`). `run` is `main` without
`os.Exit`. Update a fixture only from a real response, and record where it came
from in `testdata/README.md`.

## Docs

See `docs/` for purpose, scope and the decisions behind the fork.
