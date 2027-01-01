# 0001 — Fork ddg-cli into bioodev

## Status

Accepted — 2026-11-15.

## Context

`kr4phy/ddg-cli` is a small Go client for DuckDuckGo's Lite endpoint. It was
used daily but had three defects that could not be corrected from outside the
binary:

1. `ScrapeDuckDuckGo` accepted a `page` argument and never used it, so every
   `-limit` above 10 quietly returned 10 results.
2. The HTTP client was `http.DefaultClient`, which has no timeout. A stalled
   connection hung the process indefinitely.
3. `SearchResult` was serialised without struct tags, so JSON keys came out as
   `Index`, `Title`, `URL` — awkward in `jq` pipelines.

Two further gaps were visible: no anti-bot detection (a challenge page was
reported as `No results found.`) and no way to get just URLs for a pipeline.

The upstream project is effectively dormant: no pushes since 2026-06-03, no
description, no stars, and its own README lists TUI, cache and coloured output
as unimplemented.

## Decision

Fork upstream into a private repository, preserving
full commit history, and fix the defects plus the pipeline ergonomics.

Pagination is implemented by parsing the page's `next_form` and posting its
hidden fields. The documented `s` query parameter is accepted by DuckDuckGo and
ignored, and `/d.js` requires solving a JavaScript challenge, so neither is
usable.

## Consequences

- The CLI returns the requested number of results, fails loudly on challenges,
  and can no longer hang forever.
- The JSON contract changes: keys are now lowercase. This is a breaking change
  against upstream, harmless here because the fork has one consumer.
- Pagination depends on an undocumented cursor. If DuckDuckGo changes it, the
  tool degrades to one page of results rather than producing wrong data. The
  risk is accepted and documented.
- The fork must keep the upstream licence. Upstream was GPL-3.0 up to
  v0.2.3 and was relicensed to Apache-2.0 on 2026-06-03; this fork follows the
  current Apache-2.0.
- The module path changed to the private repository location at first.

**Update 2026-12-31:** the fork is now public at
[github.com/bioodev/ddg-cli](https://github.com/bioodev/ddg-cli) (a GitHub fork of
kr4phy/ddg-cli) and the module path is `github.com/bioodev/ddg-cli`, so
`go install github.com/bioodev/ddg-cli@latest` works without `GOPRIVATE`.
Later the same day the fork became independently maintained and moved to
internal packages; see [ADR 0002](0002-estructura-y-mantenimiento-propio.md).

## Alternatives

- **Wrapper script.** Rejected: could reformat JSON but could not add pagination
  or a timeout, which live inside the binary.
- **Patch upstream via pull request only.** Rejected as the sole path: the
  project is dormant, so the fixes would not land in time to be useful. Still a
  reasonable later step for the two bug fixes.
- **Use the `s` query parameter for pagination.** Rejected after testing: it
  returns the same first page regardless of offset.
- **Use `ddgr` (Python) instead.** Rejected: heavier startup, and the Go binary
  is already fast and dependency-free.
