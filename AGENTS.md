# AGENTS.md

Brief operational notes for coding agents working in this repo.

## What this is

A Go CLI that scrapes the DuckDuckGo Lite endpoint. Fork of `kr4phy/ddg-cli`,
maintained at `github.com/bioodev/ddg-cli`.

The fork is maintained independently (upstream has been inactive since 2026-06-03).

- `main.go` — minimal entry point, calls `cli.Run`. Keep it in the root so
  `go install github.com/bioodev/ddg-cli@latest` keeps working.
- `internal/cli/` — `cli.go` (flags, `Run`, exit codes), `read.go` (subcomando
  `read` y `-content`/`-find` sobre resultados), `output.go` (formats, colour),
  `version.go`.
- `internal/read/` — lectura de páginas: `read.go` (descarga, bloqueos,
  extracción, paralelismo), `robots.go` (RFC 9309), `browser.go` (escalado a
  `lightpanda` y `camoufox-cli`, opcionales), `text.go` (`-find`, truncado,
  avisos de bloqueo). Decisión en `docs/adr/0003-lectura-de-contenido.md`.
- `internal/search/` — `search.go` (HTTP, pagination cursor), `parse.go` (HTML
  parsing, anti-bot detection), `filter.go` (`-d`, `-x`, `-g`, `-G`), `date.go`
  (`-df`, `-since`, `-until`), fixtures in `testdata/`.
- `docs/specs/` — upstream research on DuckDuckGo endpoints.

## Before you start

Read `docs/progreso.md` and confirm with the person which task to pick up before
touching code. It carries the current state — what works, what is pending, and
the dead ends already tried — so you do not repeat work that failed.

## Commands

```bash
make                      # lint + tests + build into bin/ddg-cli
make lint                 # go vet and gofmt
make race                 # tests with the race detector, no network
make cover                # coverage
make vuln                 # govulncheck (modules and standard library)
go run . -n 5 "consulta"  # run without building
```

## Rules

- Keep dependencies minimal: standard library plus `golang.org/x/net/html`.
  `internal/read` also uses `go-trafilatura` and `html-to-markdown/v2` (ADR 0003).
  Adding a dependency needs a justification.
- Page content is untrusted data. `internal/read` never returns an anti-bot
  notice as content: it returns `Blocked` and an error instead.
- `internal/read` respects `robots.txt` (RFC 9309) before every page. A 4xx
  means no restriction; 5xx, 429 or an unreachable host block the read.
- Pages reached from search results (`-content`, `-find`) use `blockPrivate`:
  loopback and private addresses are refused, `lightpanda` gets
  `--block-private-networks`, and `camoufox-cli` is never used. `read` with
  user URLs does not apply that block.
- `camoufox-cli` runs only with `-camoufox` and only in `read`. Its text is used
  as is; `lightpanda` HTML goes through the same extractor as a plain HTTP page.
- `go-trafilatura` and `html-to-markdown/v2` are imported only by `internal/read`
  today. Keep it that way unless the change is justified (see the dependency rule).
- Do not "improve" the HTML selectors casually. They track DuckDuckGo's markup;
  see `docs/specs/` for the research behind them.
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

Tests never touch the network: they read the pages in
`internal/search/testdata/` and fake the endpoint with `httptest`
(`Searcher.Endpoint`). In `internal/cli`, `run` is `Run` with a hook to point the
`Searcher` at the fake server. Update a fixture only from a real response, and
record where it came from in `internal/search/testdata/README.md`.

## Docs

See `docs/` for purpose, scope and the decisions behind the fork, and
`CONTRIBUTING.md` for the PR checklist. Behaviour changes go in the `Unreleased`
section of `CHANGELOG.md`.
