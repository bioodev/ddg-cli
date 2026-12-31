# ddg-cli

[![CI](https://github.com/bioodev/ddg-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/bioodev/ddg-cli/actions/workflows/ci.yml)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/github/go-mod/go-version/bioodev/ddg-cli)](go.mod)
[![Release](https://img.shields.io/github/v/release/bioodev/ddg-cli)](https://github.com/bioodev/ddg-cli/releases)

DuckDuckGo from your terminal: one static Go binary, no API key, output that
pipes.

Search, filter by domain, text or date, and get results as plain text, bare
URLs, markdown or JSON.

This is a fork of [kr4phy/ddg-cli](https://github.com/kr4phy/ddg-cli),
maintained at [github.com/bioodev/ddg-cli](https://github.com/bioodev/ddg-cli). It keeps the upstream
design and fixes what got in the way of daily use — see
[Fork differences](#fork-differences).

## Install

### Download a binary (recommended)

Prebuilt binaries for Linux, macOS and Windows (amd64 and arm64) are published
on [GitHub Releases](https://github.com/bioodev/ddg-cli/releases). Each release
includes a `SHA256SUMS` file.

```bash
VERSION=v0.6.0            # see the releases page for the latest
PLATFORM=linux-amd64      # linux|darwin|windows - amd64|arm64
BASE=https://github.com/bioodev/ddg-cli/releases/download/$VERSION

curl -fsSLO "$BASE/ddg-cli-$VERSION-$PLATFORM.tar.gz"
curl -fsSLO "$BASE/SHA256SUMS"

# verify only the file you downloaded
sha256sum -c SHA256SUMS --ignore-missing

tar -xzf "ddg-cli-$VERSION-$PLATFORM.tar.gz"
install -m 755 "ddg-cli-$VERSION-$PLATFORM/ddg-cli" ~/.local/bin/ddg-cli
ddg-cli -version
```

On macOS use `shasum -a 256 -c SHA256SUMS --ignore-missing`. On Windows download
the `.zip` for `windows-amd64` or `windows-arm64` and unzip it; it contains
`ddg-cli.exe`.

### With go install

```bash
go install github.com/bioodev/ddg-cli@latest
```

### From source

```bash
git clone https://github.com/bioodev/ddg-cli
cd ddg-cli
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o ddg-cli .
install -m 755 ddg-cli ~/.local/bin/ddg-cli
```

Requires Go 1.26.2 or later.

## As an agent skill

The repo ships a skill for coding agents at `skills/ddg-cli/SKILL.md`. Link it
into your agent's skills directory so it is discovered:

```bash
ln -sfn "$PWD/skills/ddg-cli" ~/.config/opencode/skills/ddg-cli
```

The skill teaches when to reach for this tool (finding URLs) and when not to
(reading a page, library docs, a repo), plus the traps that waste time:
quoting regexes that contain `|`, `exit 3` meaning "rate limited, wait", and
`-limit` counting matches rather than raw results.

## Quick start

```bash
$ ddg-cli -n 2 "helm kubernetes"

1.	Helm - The package manager for Kubernetes
	URL: https://helm.sh/
	Description: Helm is a tool for managing Kubernetes applications with charts, which are easy to create, version, share, and publish. ...

2.	Quickstart Guide - Helm
	URL: https://helm.sh/docs/intro/quickstart/
	Description: Learn how to use Helm, a tool that simplifies the installation and management of Kubernetes applications. ...
```

```bash
$ ddg-cli -u "kubernetes helm" | head -3
https://helm.sh/
https://helm.sh/docs/intro/install/
https://github.com/helm/helm
```

That is the whole idea: a query in, links out, nothing in between.

## Recipes

| Task | Command |
| --- | --- |
| Only PDFs | `ddg-cli -u "golang spec filetype:pdf"` |
| Only one site | `ddg-cli "site:go.dev generics"` |
| Drop recurring noise | `ddg-cli -n 10 "rust async" -x github.com,reddit.com` |
| Only trusted sources | `ddg-cli -u "golang spec" -d go.dev,pkg.go.dev` |
| Recent only | `ddg-cli -n 10 "go release" -df w` |
| A specific year | `ddg-cli -n 10 "golang generics" -since 2022-01-01 -until 2022-12-31` |
| Match a word | `ddg-cli -n 20 "python typing" -g 'mypy\|typeshed'` |
| Skip tutorials | `ddg-cli -n 20 "python typing" -G 'tutorial\|youtube'` |
| URLs for a loop | `ddg-cli -u "rust async" > urls.txt` |
| JSON for `jq` | `ddg-cli -j "open source licenses" \| jq -r '.[].url'` |
| Regional results | `ddg-cli -r cl-es -m "pase escolar"` |
| More than ten | `ddg-cli -n 40 -p 5 "zig headless browser"` |

Flags work before or after the query, so both `ddg-cli -u "x y"` and
`ddg-cli "x y" -u` do the same thing. Remaining arguments are joined into one
query string.

## Options

### Search

| Option | Aliases | Description | Default |
| --- | --- | --- | --- |
| `-limit` | `-n`, `-l` | Maximum number of results | `10` |
| `-pages` | `-p` | Maximum pages to walk (10 results each) | `10` |
| `-region` | `-r`, `-kl` | DuckDuckGo region (`wt-wt`, `us-en`, `cl-es`, …) | `wt-wt` |
| `-safe-search` | `-kp` | `1` on, `-1` moderate, `-2` off | `-1` |
| `-timeout` | | HTTP timeout, in seconds | `15` |

### Output

| Option | Aliases | Description |
| --- | --- | --- |
| `-minimal-output` | `-m` | Title and URL only |
| `-urls` | `-u` | Bare URLs, one per line |
| `-markdown` | `-md` | Markdown list |
| `-json` | `-j` | JSON, lowercase keys |
| `-no-color` | | Disable ANSI colour |

### Filters

| Option | Aliases | Description |
| --- | --- | --- |
| `-d` | `-only-domain` | Keep only these domains |
| `-x` | `-exclude-domain` | Drop these domains |
| `-g` | `-grep` | Keep results whose title or description matches a regex |
| `-G` | `-exclude-grep` | Drop results whose title or description matches a regex |
| `-df` | `-date` | `d`, `w`, `m`, `y`, or `YYYY-MM-DD..YYYY-MM-DD` |
| `-since` | | Earliest date, `YYYY-MM-DD` |
| `-until` | | Latest date, `YYYY-MM-DD` |
| `-no-dedupe` | | Keep duplicate URLs |

`ddg-cli -h` prints the same list with defaults.

## Output formats

The default shape, colourised only when stdout is a terminal:

```
1.	Helm
	URL: https://helm.sh/
	Description: Helm is a tool for managing Kubernetes applications ...
```

- `-m` drops the description.
- `-u` prints one bare URL per line, for pipelines.
- `-md` prints a numbered markdown list.
- `-j` prints JSON with lowercase keys: `index`, `title`, `url`, `description`.

Colour turns itself off when output is piped or redirected, and whenever
`NO_COLOR` is set.

## Filtering

There are two different things here, and they compose.

### Query operators (server-side)

DuckDuckGo understands these itself, so they cost nothing locally:

```bash
ddg-cli "site:go.dev generics"            # only one site
ddg-cli "rust async -site:github.com"     # exclude a site
ddg-cli "golang spec filetype:pdf"        # only PDFs
ddg-cli '"garbage collector" go'          # exact phrase
```

`site:`, `-site:` and `filetype:` are reliable. `intitle:` is accepted, but the
Lite endpoint treats it as a hint rather than a restriction.

### Result filters (client-side)

These drop hits DuckDuckGo already returned. Use them when a few domains are
recurring noise across a whole topic and rewriting every query gets tiring:

```bash
ddg-cli -n 10 "rust async" -x github.com,reddit.com   # drop domains
ddg-cli -u "golang spec" -d go.dev,pkg.go.dev         # keep only those
ddg-cli -n 20 "python typing" -g 'mypy|typeshed'      # keep matching text
ddg-cli -n 20 "python typing" -G 'tutorial|youtube'   # drop matching text
```

Worth knowing:

- `-limit` counts **matching** results, not raw ones. If a whole page is
  rejected, the search keeps walking until the limit is met or the pages run
  out. A heavily filtered query is slower: each extra page costs about 0.7s.
- A bare domain matches its subdomains: `-d go.dev` keeps `go.dev` and
  `pkg.go.dev`, but not `nogo.dev`. The reverse does not hold: `-d pkg.go.dev`
  does not keep `go.dev`.
- `-d` and `-x` take a comma separated list (quote it if you prefer spaces).
  They accept what you paste from a browser: `https://www.example.com/path`
  becomes `example.com`.
- `-g` and `-G` are case-insensitive and match the title and description. The
  URL is not searched; use `-x` to filter by domain.

### Date ranges

Date restriction is a **query restriction**, not a result filter. It goes to
DuckDuckGo as the `df` parameter, because results carry no publication date and
there is nothing locally to compare against.

```bash
ddg-cli "go release" -df d                             # past day
ddg-cli "go release" -df w                             # past week
ddg-cli "go release" -df m                             # past month
ddg-cli "go release" -df y                             # past year
ddg-cli "golang generics" -df 2022-01-01..2022-12-31   # explicit range
ddg-cli "golang generics" -since 2022-01-01 -until 2022-12-31
```

- `-df` and `-since`/`-until` are mutually exclusive; mixing them is an error
  rather than a guess.
- `-since` alone runs to today. `-until` alone starts at `1990-01-01`.
- Spelled-out presets also work: `today`, `week`, `month`, `year`.
- The restriction survives pagination: DuckDuckGo echoes `df` in its own
  `next_form` cursor, so later pages stay inside the window.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Success, including "no results" |
| `1` | Request or parse error |
| `2` | Usage error |
| `3` | DuckDuckGo answered with its anti-bot challenge |

Code `3` is worth handling in scripts: it means "wait and retry", not "nothing
matched".

## Limits

Worth being straight about what this is:

- **It scrapes, it is not an API.** DuckDuckGo can change the markup or the
  pagination cursor without notice. When that happens the tool breaks until the
  selectors are updated; `ddg-specs/` documents what the scraper relies on.
- **There is no sort-by-date.** The Lite endpoint exposes no sort parameter, so
  results arrive in DuckDuckGo's relevance order, not chronological order.
- **Date windows are engine-defined.** DDG decides what falls in range from its
  own index, so a hit can occasionally sit slightly outside the window. Windows
  finer than a day, or relative ones like "the last three weeks", have no
  DuckDuckGo equivalent and are rejected rather than rounded.
- **Rapid queries get challenged.** Many queries in a row can trip the anti-bot
  page, which exits `3`. Wait a minute; also lower `-pages`.
- **Results can differ from the website.** The Lite endpoint is a stripped-down
  interface and does not return exactly what `duckduckgo.com` shows.
- **Not affiliated with DuckDuckGo.** This is an independent client.

## How pagination works

The obvious approach — appending `&s=10` to the Lite URL — does not work.
DuckDuckGo accepts the parameter and returns the same first page every time.
The same is true of `html.duckduckgo.com`, and the `/d.js` endpoint answers with
a JavaScript challenge.

Real pagination goes through the page's own `next_form`: a `POST /lite/`
carrying its hidden fields (`q`, `s`, `dc`, `vqd`, `nextParams`, …). This fork
parses that form, submits it, and follows the cursor, pausing between pages. If
a page yields nothing new, it stops rather than looping.

If DuckDuckGo breaks the cursor, `-limit` above 10 degrades to a single page
rather than returning wrong data.

## Fork differences

| Area | Upstream | This fork |
| --- | --- | --- |
| Pagination | `-limit` above 10 silently returned 10 | walks real result pages |
| HTTP | no timeout at all | `-timeout`, 15s default |
| JSON keys | `Index`, `Title`, `URL` | `index`, `title`, `url` |
| Challenge page | reported as `No results found.` | clear error, exit `3` |
| Output | text, minimal, JSON | plus bare URLs, markdown, colour |
| Filters | none | domain, regex and date |
| Flag position | before the query only | anywhere |
| Tests and CI | none | 114 offline test cases (93 % coverage), CI with `go vet`, `gofmt`, race detector and OSV scan |
| Releases | stopped at v0.2.3 | 6 platforms per tag, with `SHA256SUMS` and notes from the changelog |
| Agent use | none | ships an agent skill (`skills/ddg-cli/SKILL.md`) |

## Development

```bash
go build -trimpath -ldflags "-s -w" -o ddg-cli .
go vet ./...
gofmt -l .            # must print nothing
go run . -n 5 "some query"
```

### Testing

```bash
go test ./...          # no network needed
go test -race ./...
```

The tests cover the HTML parser, pagination cursor, anti-bot detection (exit
code `3`), the domain, regex and date filters, every output format and flag
parsing in any position. They run against saved DuckDuckGo Lite pages in
`testdata/` and a local fake server, so they never hit DuckDuckGo. CI runs them
together with `go vet`, `gofmt` and an OSV dependency scan on every push and pull
request. See [`CHANGELOG.md`](CHANGELOG.md) for release notes.

See `AGENTS.md` for the rules that keep the scraper honest, and `docs/` for the
decisions behind the fork.

## License

Apache License 2.0. See `LICENSE`.

Upstream was GPL-3.0 up to v0.2.3 and was relicensed to Apache-2.0 on
2026-06-03. This fork follows the current upstream licence.

## Authorship

Fork maintained by Enrique Fernández Mora ([@bioodev](https://github.com/bioodev)), built with AI
agents. Original project by [kr4phy](https://github.com/kr4phy).

## Acknowledgements

Based on [kr4phy/ddg-cli](https://github.com/kr4phy/ddg-cli). The `ddg-specs/`
directory of endpoint research comes from upstream.
