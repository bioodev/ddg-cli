# Changelog

All notable changes to this fork of [kr4phy/ddg-cli](https://github.com/kr4phy/ddg-cli).
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Fixed

- Sponsored results (ads) are no longer returned as search results.
- `-version` reports v0.8.0 in builds without `-ldflags` (`go install`); it still said v0.7.1.

## [v0.8.0] - 2027-01-01

### Added
- `ddg-cli read [-content short|long|full] URL...`: lee páginas y devuelve su contenido como
  Markdown (ADR 0003). Sin IA. Pide `Accept: text/markdown`, extrae HTML dentro del binario y
  escala a `lightpanda` (o a `camoufox-cli` con `-camoufox`) solo si la página queda bloqueada o
  casi vacía. Respeta `robots.txt` según RFC 9309 (comodines `*` y `$`, grupo `ddg-cli`, 4xx permite,
  5xx y 429 bloquean). Un aviso de bloqueo nunca se devuelve como contenido. Sin `lightpanda`, el
  error de la página indica cómo instalarlo. `read` con URLs y texto mezclados sale con `2`. Exit
  `0` no garantiza que cada página se leyera: revisa el `error` de cada una.
- `-content short|long|full` en la búsqueda: anexo con el contenido de cada resultado bajo su
  número (o campos `content`, `via`, `error`, `truncated` en JSON). Presets de 800, 4.000 y sin
  límite caracteres.
- `-find <regex>`: conserva solo los párrafos que coinciden (sin distinguir mayúsculas).
- `-q <consulta>` repetible: varias consultas en una ejecución, con 0,7 s de pausa entre ellas y URLs deduplicadas.
- `-u` no se combina con `-content` ni con `-find` (exit `2`).
- `-camoufox`: con `read`, añade `camoufox-cli` como segundo navegador de respaldo. Sin la opción no se usa.
- `read` devuelve en JSON el campo `blocked` para las páginas bloqueadas.

### Changed
- Dependencias nuevas: `github.com/markusmobius/go-trafilatura` v1.12.2 y
  `github.com/JohannesKaufmann/html-to-markdown/v2` v2.6.0 (solo usadas por `internal/read`).
  Con `make build` (sin símbolos de depuración) el binario pesa 16,6 MB.

### Fixed
- HTTP 403 y 429 de DuckDuckGo se reportan como bloqueo (exit `3`), con `Retry-After` si llega.
- La búsqueda envía `Accept-Language` según la región (`-r`).
- Con `-content`, las páginas leídas son direcciones de resultados: se bloquean las privadas y de
  loopback, `lightpanda` recibe `--block-private-networks` y `camoufox-cli` no se usa en la búsqueda.
- `lightpanda` en `read` pide `--dump html` y extrae el artículo con el mismo extractor que una
  página HTTP. Antes pedía Markdown, que conservaba la navegación del sitio (con `-content short`
  casi solo quedaba navegación). Si el HTML no da contenido, se prueba el siguiente navegador y, si
  ninguno da contenido, se mantiene el resultado de la descarga HTTP con su error. `camoufox-cli`
  sigue devolviendo texto tal cual.
- La detección de bloqueos de `read` mira el título y el texto visible de la página, no los primeros
  1.500 bytes del HTML crudo. Una página normal que carga reCAPTCHA en `<head>` ya no sale como
  bloqueada; un desafío («Just a moment...») sigue detectándose. Un artículo largo que menciona
  captchas se lee.
- `-h`, `-help` y `--help` imprimen la ayuda y salen con `0` sin hacer ninguna petición. Antes se
  buscaban como consulta.
- `read -u URL` da un error de uso (exit `2`) que nombra `read` y `-u`. Antes hablaba de `-content`,
  que el usuario no había escrito.

## [v0.7.1] - 2026-12-31

### Security
- Release binaries are now built with the latest patched stable Go (`go-version: stable`,
  `check-latest: true`) instead of the minimum version in `go.mod` (1.26.2). Binaries up to v0.7.0
  carried known standard library vulnerabilities (`net/http`, `crypto/x509`, `mime/multipart`;
  e.g. GO-2026-6809, GO-2026-7049).
- `golang.org/x/net` v0.62.0 → v0.65.0 (GO-2026-7051, GO-2026-7052).

### Added
- `govulncheck` in CI and in the release workflow, plus a weekly scheduled CI run; `make vuln`.

## [v0.7.0] - 2026-12-31

### Changed
- Code moved from a flat `main` package into `internal/cli` (flags, output, version, exit codes)
  and `internal/search` (requests, pagination, parser, filters, dates); `main.go` is a thin entry
  point, so `go install github.com/bioodev/ddg-cli@latest` is unchanged. Build-time version flag
  is now `-X github.com/bioodev/ddg-cli/internal/cli.buildVersion=…`.
- `ddg-specs/` moved to `docs/specs/`; fixtures to `internal/search/testdata/`.
- The fork is maintained independently of the inactive upstream (ADR 0002).

### Added
- `Makefile` (build, test, race, cover, lint), `CONTRIBUTING.md`, `SECURITY.md`, Dependabot for Go
  modules and Actions, issue and PR templates.

### Fixed
- `install.sh --skill` skips a skill folder it cannot write to (e.g. a broken symlink) instead of
  aborting.

## [v0.6.1] - 2026-12-31

### Added
- `install.sh`: one-line installer for Linux and macOS (`curl -fsSL …/install.sh | bash`). Detects
  OS and architecture, downloads the latest (or `DDG_CLI_VERSION`) release, verifies it against
  `SHA256SUMS` and installs to `~/.local/bin` (or `INSTALL_DIR`) without sudo.
- `install.sh --skill` also installs the agent skill into the skill folders of the detected agents
  (`~/.claude/skills`, `~/.config/opencode/skills`, `~/.agents/skills`); `--skill-dir DIR` picks
  the folder. Existing symlinks (e.g. to a clone of the repo) are left untouched.
- Release archives include `skills/ddg-cli/SKILL.md`.
- CI runs ShellCheck on `install.sh`.

## [v0.6.0] - 2026-12-31

### Added
- Test suite (`go test ./...`, no network): parser, pagination cursor, anti-bot
  detection, domain/regex/date filters, output formats, flag parsing and exit
  codes, run against fixtures in `testdata/`.
- GitHub Actions: `ci.yml` (vet, gofmt, tests with `-race`, build) and
  `osv-scanner.yml` (dependency scan).
- Release workflow publishes `SHA256SUMS`, embeds the version in the binary and
  uses the matching `CHANGELOG.md` entry as release notes.

### Changed
- README: install from GitHub Releases (with checksum verification), badges and a
  Testing section.
- `golang.org/x/net` v0.47.0 -> v0.62.0 (fixes six OSV advisories).
- Internal refactor so the code is testable: `parsePage`, `run` and output writers
  that take an `io.Writer`; no visible behaviour change.

### Fixed
- Query tokens that look like flags and come first (`ddg-cli -site:go.dev generics`)
  no longer make the flag parser fail; `--` is now honoured.
- `-d`/`-x` normalise `WWW.` in upper case.
- Docs: `-d go.dev` also keeps `pkg.go.dev` (it is a subdomain); the README claimed
  the opposite.

## [v0.5.0] - 2026-11-15

### Added
- Date filtering: `-df` (`d`, `w`, `m`, `y` or `YYYY-MM-DD..YYYY-MM-DD`), `-since`
  and `-until`, sent to DuckDuckGo as `df` so pagination keeps the window.
- Agent skill in `skills/ddg-cli/`.

## [v0.4.0] - 2026-11-15

### Added
- Result filters `-d`/`-x` (domains) and `-g`/`-G` (case-insensitive regex over
  title and description), applied before the count so `-limit` counts matches.

## [v0.3.0] - 2026-11-15

### Added
- Real pagination: POST of the page's `next_form` (cursor with `vqd`) instead of
  the ignored `s` parameter.
- Configurable HTTP timeout (`-timeout`, 15 s default).
- Anti-bot challenge detection with its own error and exit code `3`, instead of
  printing "No results found."
- Output modes `-u` (bare URLs) and `-md` (markdown), colour on TTYs, `NO_COLOR`.
- Flags accepted before or after the query.

### Changed
- JSON keys are lowercase (`index`, `title`, `url`, `description`).

[v0.8.0]: https://github.com/bioodev/ddg-cli/releases/tag/v0.8.0
[v0.6.0]: https://github.com/bioodev/ddg-cli/releases/tag/v0.6.0
[v0.5.0]: https://github.com/bioodev/ddg-cli/releases/tag/v0.5.0
[v0.4.0]: https://github.com/bioodev/ddg-cli/releases/tag/v0.4.0
[v0.3.0]: https://github.com/bioodev/ddg-cli/releases/tag/v0.3.0
