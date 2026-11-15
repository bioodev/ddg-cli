# Context

## Purpose

A terminal-first DuckDuckGo client. Type a query, get results, pipe them into
whatever comes next. It exists because opening a browser to look up one thing is
slow, and because a shell pipeline wants URLs, not a rendered page.

## Audience

The primary user is the maintainer, on a Linux desktop, using it from a shell
script or a terminal. A secondary audience is anyone who finds the tool useful;
nothing in the code assumes a specific machine.

## Scope

In scope:

- Querying DuckDuckGo and returning titles, URLs and snippets.
- Formats that compose: plain text, minimal, bare URLs, markdown, JSON.
- Driving pagination to honour a `-limit` above one page.
- Failing clearly when DuckDuckGo refuses to answer.

Out of scope:

- Solving captchas or defeating anti-bot challenges. When DuckDuckGo serves its
  challenge page, the CLI reports it and exits.
- A TUI, an interactive pager, or a result cache.
- Search engines other than DuckDuckGo.
- Rendering or summarising page content; it returns links, not articles.

## Glossary

- **Lite endpoint** — `lite.duckduckgo.com/lite/`, a table-based HTML result page,
  cheap to parse. The scraper targets it.
- **Cursor** — the hidden form fields of the `next_form` element, including the
  `vqd` token, used to request the following page.
- **Anomaly page** — DuckDuckGo's anti-bot challenge, served with HTTP `202`.
- **Blocked** — the `ErrBlocked` condition: a challenge, not an empty result set.
