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
