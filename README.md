# ddg-cli

Get DuckDuckGo search results quickly from your terminal.

`ddg-cli` is a lightweight DuckDuckGo CLI client written in Go. It scrapes the DuckDuckGo Lite endpoint and keeps dependencies minimal (standard library plus `golang.org/x/net/html`).

This repository is a **fork** of [kr4phy/ddg-cli](https://github.com/kr4phy/ddg-cli) maintained at `gitea.bioodev.work/bioodev/ddg-cli`. It keeps the upstream design and fixes the parts that got in the way of daily use.

## What this fork changes

- **Pagination actually works.** Upstream declared a `page` parameter and never used it, so `-limit 100` silently returned 10 results. This fork walks real result pages.
- **HTTP timeout.** Upstream used `http.DefaultClient`, which never times out; a stalled connection could hang the process forever. Now `-timeout` (default 15s).
- **Lowercase JSON keys.** Upstream serialised exported Go fields, producing `"Index"`/`"Title"`/`"URL"`. Now `index`/`title`/`url`/`description`.
- **Anti-bot detection.** When DuckDuckGo serves its challenge page, the CLI says so and exits `3`. Upstream printed `No results found.`, which is misleading.
- **New output modes:** `-u` (URLs only), `-md` (markdown), plus colour on a terminal.
- **Friendly flags:** `-n`, `-r`, `-p`, `-u`, `-md`, `-no-color`, `-no-dedupe`.
- **Duplicate filtering** across pages.
- **Result filters:** `-d`/`-x` for domains and `-g`/`-G` for regex, applied as results arrive.
- **Date ranges:** `-df` for presets (`d`, `w`, `m`, `y`) or an explicit range, plus `-since`/`-until`.
- **Flags anywhere.** Filters can follow the query; upstream required them first.

## Requirements

- Go 1.26.2 or later (only to build)

## Installation

### Build from source

```bash
git clone https://gitea.bioodev.work/bioodev/ddg-cli
cd ddg-cli
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o ddg-cli .
install -m 755 ddg-cli ~/.local/bin/ddg-cli
```

### Install using go

Because the module lives on a private Gitea instance, tell Go where to find it:

```bash
go env -w GOPRIVATE=gitea.bioodev.work
go install gitea.bioodev.work/bioodev/ddg-cli@latest
```

## Usage

```bash
ddg-cli [options] <query>
```

Put the query after the options. Remaining arguments are joined into a single query string.

### Examples

```bash
ddg-cli golang
ddg-cli -n 20 -m golang cli
ddg-cli -u kubernetes helm | head -5
ddg-cli -md -r cl-es trámite pase escolar
ddg-cli -j open source licenses | jq '.[].url'
ddg-cli -n 50 -p 5 rust async
ddg-cli -n 10 "rust async" -x github.com,reddit.com
ddg-cli -u "golang spec" -d go.dev,pkg.go.dev
ddg-cli -n 20 "python typing" -g 'mypy|typeshed'
ddg-cli -n 10 "go release" -df y
ddg-cli -n 10 "golang generics" -since 2022-01-01 -until 2022-12-31
```

## Options

| Option | Aliases | Description | Default |
| --- | --- | --- | --- |
| `-limit` | `-l`, `-n` | Maximum number of results | `10` |
| `-pages` | `-p` | Maximum pages to fetch (10 results each) | `10` |
| `-region` | `-r`, `-kl` | DuckDuckGo region (`wt-wt`, `us-en`, `cl-es`, …) | `wt-wt` |
| `-safe-search` | `-kp` | `1` on, `-1` moderate, `-2` off | `-1` |
| `-timeout` | | HTTP timeout in seconds | `15` |
| `-minimal-output` | `-m` | Show only title and URL | `false` |
| `-urls` | `-u` | Print only URLs, one per line | `false` |
| `-markdown` | `-md` | Print results as a markdown list | `false` |
| `-json` | `-j` | Print results as JSON | `false` |
| `-no-color` | | Disable ANSI colours | `false` |
| `-no-dedupe` | | Keep duplicate URLs | `false` |
| `-d` | `-only-domain` | Keep only these domains (comma separated) | |
| `-x` | `-exclude-domain` | Drop these domains (comma separated) | |
| `-g` | `-grep` | Keep results whose title or description matches this regex | |
| `-G` | `-exclude-grep` | Drop results whose title or description matches this regex | |
| `-df` | `-date` | Date restriction: `d`, `w`, `m`, `y` or `YYYY-MM-DD..YYYY-MM-DD` | |
| `-since` | | Earliest date, `YYYY-MM-DD` | |
| `-until` | | Latest date, `YYYY-MM-DD` | |
| `-version` | `-v` | Print version information and exit | `false` |

Run `ddg-cli -h` for the built-in help.

## Output formats

Default output, colourised only when stdout is a terminal:

```
1.	Helm
	URL: https://helm.sh/
	Description: The package manager for Kubernetes ...
```

- `-m` drops the description.
- `-u` prints bare URLs, one per line, for pipelines.
- `-md` prints a markdown list.
- `-j` prints JSON with lowercase keys: `index`, `title`, `url`, `description`.

Colour is disabled automatically when output is piped or redirected, and whenever `NO_COLOR` is set.

## Filtering results

There are two different things, and they compose.

**Query operators** narrow the search server-side. DuckDuckGo understands them, so nothing needs to be done here:

```bash
ddg-cli -u "site:go.dev generics"                 # only one site
ddg-cli -u "rust async -site:github.com"          # exclude a site
ddg-cli -u "golang spec filetype:pdf"             # only PDFs
ddg-cli -u '"garbage collector" go'               # exact phrase
```

`site:`, `-site:` and `filetype:` are reliable. `intitle:` is accepted but the Lite endpoint treats it as a hint rather than a restriction.

**Result filters** run on this side, after DuckDuckGo answers. Use them when a few domains are recurring noise for a whole topic and rewriting every query gets tiring:

```bash
ddg-cli -n 10 "rust async" -x github.com,reddit.com   # drop domains
ddg-cli -u "golang spec" -d go.dev,pkg.go.dev         # keep only those domains
ddg-cli -n 20 "python typing" -g 'mypy|typeshed'      # keep matching titles/descriptions
ddg-cli -n 20 "python typing" -G 'tutorial|youtube'   # drop matching titles/descriptions
```

Behaviour worth knowing:

- `-limit` counts **matching** results, not raw ones. If a page is rejected entirely, the search keeps walking pages until the limit is met or the pages run out. A heavily filtered query is therefore slower: each extra page costs about 0.7s.
- A bare domain also matches its subdomains: `-d go.dev` keeps `go.dev` and `blog.go.dev`. `pkg.go.dev` is a different registrable domain and is **not** matched.
- `-d` and `-x` accept what you paste from a browser: `https://www.example.com/path` becomes `example.com`.
- `-g` and `-G` are case-insensitive. They match the title and the description; the URL is not searched. Use `-x` when you want to filter by domain.
- Filters run before the count, and query operators are unaffected by them.

## Filtering by date

Date restriction is a **query restriction**, not a result filter: it goes to DuckDuckGo as the `df` parameter. That matters because DuckDuckGo's results carry no publication date, so there is nothing on this side to compare against.

```bash
ddg-cli -n 10 "go release" -df y                    # past year
ddg-cli -n 10 "go release" -df m                    # past month
ddg-cli -n 10 "go release" -df w                    # past week
ddg-cli -n 10 "go release" -df d                    # past day
ddg-cli -n 10 "golang generics" -df 2022-01-01..2022-12-31
ddg-cli -n 10 "golang generics" -since 2022-01-01 -until 2022-12-31
```

Rules and limits worth knowing:

- `-df` and `-since`/`-until` are mutually exclusive; mixing them is an error rather than a guess.
- `-since` alone means "from that date until today". `-until` alone means "from 1990-01-01 until that date".
- The spelled-out presets also work: `today`, `week`, `month`, `year`.
- The restriction survives pagination: DuckDuckGo echoes `df` inside its own `next_form` cursor, so later pages stay inside the window.
- There is **no sort-by-date** option. The Lite endpoint exposes no sort parameter, so results arrive in DuckDuckGo's relevance order, not chronological order.
- DDG decides what counts as in-range from its own indexing. A hit can occasionally sit slightly outside the window; that is the engine's behaviour, not a bug here.
- For anything finer than a day, or relative windows like "the last three weeks", there is no DuckDuckGo equivalent, so the CLI rejects the input instead of rounding it silently.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Success (including "no results") |
| `1` | Request or parse error |
| `2` | Usage error |
| `3` | DuckDuckGo returned its anti-bot challenge |

## How pagination works

The obvious approach — appending `&s=10` to the Lite URL — does not work. DuckDuckGo accepts the parameter and returns the same first page every time. The same is true of `html.duckduckgo.com`, and the `/d.js` endpoint answers with a JavaScript challenge.

Real pagination goes through the page's own `next_form`: a `POST /lite/` carrying the hidden fields (`q`, `s`, `dc`, `vqd`, `nextParams`, …). This fork parses that form, submits it, and follows the cursor, pausing between pages. If a page yields nothing new, it stops rather than looping.

That cursor is undocumented and DuckDuckGo can change it without notice. If pagination breaks, `-limit` above 10 degrades to a single page rather than returning wrong data.

## Notes

- If you get no results, try visiting [lite.duckduckgo.com/lite](https://lite.duckduckgo.com/lite) in a browser. A captcha may be the cause; this tool cannot solve captchas.
- Only the standard library and `golang.org/x/net/html` are used.

## License

Apache License 2.0. See `LICENSE` for details.

Upstream was GPL-3.0 until 2026-06-03, when the author relicensed it to Apache-2.0. This fork follows the current upstream licence.

## Acknowledgements

Based on [kr4phy/ddg-cli](https://github.com/kr4phy/ddg-cli). The `ddg-specs/` directory with the endpoint research comes from upstream.
