# Arquitectura

Estado actual (v0.7.1). Es un binario único en Go, sin servidor ni estado persistente.

![Arquitectura de ddg-cli](img/arquitectura.svg)

Fuente del diagrama: [arquitectura.trama](arquitectura.trama), generado con [Trama](https://github.com/bioodev/trama).

## Componentes

```
main.go                  punto de entrada: os.Exit(cli.Run(...))
internal/cli/            comando: flags, salida, versión, códigos de salida
internal/search/         buscador: HTTP, paginación, parser, filtros, fechas
internal/search/testdata páginas reales de DuckDuckGo Lite para las pruebas
```

`internal/` deja el código fuera de la API pública del módulo: nada externo depende de él (ver
[ADR 0002](adr/0002-estructura-y-mantenimiento-propio.md)).

| Archivo | Responsabilidad |
| --- | --- |
| `internal/cli/cli.go` | `Run`: parseo de flags (`splitArgs` los reordena para que valgan antes o después de la consulta), validación, construcción del `Searcher` y códigos de salida. `run` es `Run` con un gancho para las pruebas. |
| `internal/cli/output.go` | Formatos de salida (texto, `-m`, `-u`, `-md`, `-j`) y color solo en terminal (respeta `NO_COLOR`). |
| `internal/cli/version.go` | Versión del fork, reemplazable en el build con `-ldflags`, más el commit corto. |
| `internal/search/search.go` | `Searcher`: cliente HTTP con timeout, `GET` inicial, `POST` del `next_form` con el cursor (`vqd`), pausa entre páginas y deduplicado. |
| `internal/read/` | Lectura de páginas: descarga con `Accept: text/markdown`, extracción de HTML, `robots.txt` según RFC 9309 (`robots.go`), escalado opcional a `lightpanda`/`camoufox-cli` (`browser.go`; `lightpanda` devuelve HTML renderizado (`--dump html`) que pasa por la misma extracción que una página HTTP, `camoufox-cli` devuelve texto tal cual; con `blockPrivate` se pasa `--block-private-networks` a `lightpanda` y no se usa `camoufox-cli`), utilidades de texto (`text.go`). Lo usa `read` y `-content` en `internal/cli/read.go`. |
| `internal/search/parse.go` | Parseo del HTML de Lite: resultados, cursor del `next_form` y detección del challenge (`ErrBlocked`, exit `3`). |
| `internal/search/filter.go` | Filtros de resultado en cliente: dominio (`-d`, `-x`) y regex sobre título y descripción (`-g`, `-G`). Corren antes del conteo, así que `-limit` cuenta coincidencias. |
| `internal/search/date.go` | Atajos y rangos de fecha (`-df`, `-since`, `-until`). Se envían como parámetro `df` en la primera petición; el cursor lo conserva. |

## Flujo de una búsqueda

![Flujo de una búsqueda](img/flujo-busqueda.svg)

1. `internal/cli` valida flags y construye el `Searcher`.
2. `internal/search` pide la primera página por `GET` y parsea resultados y cursor.
3. Si la página es el challenge, devuelve `ErrBlocked` y el proceso sale con `3`.
4. Los resultados pasan por los filtros y el deduplicado.
5. Si faltan resultados y hay cursor (y quedan páginas, `-pages`), hace `POST` del `next_form` tras una pausa y repite desde el paso 2. Con filtros activos, una página sin coincidencias no detiene la búsqueda.
6. `internal/cli` da formato y escribe en stdout.

Si una página posterior falla, se devuelven los resultados ya reunidos junto con el error.

Uso por un agente: [flujo-agente.trama](flujo-agente.trama) (se muestra en el [README](../README.md#como-skill-para-agentes)).

## Dependencias

- Biblioteca estándar de Go y `golang.org/x/net/html` (v0.65.0). Para `internal/read`, además `go-trafilatura` v1.12.2 y `html-to-markdown/v2` v2.6.0 ([ADR 0003](adr/0003-lectura-de-contenido.md)). Agregar otra necesita justificación (ver [AGENTS.md](../AGENTS.md)).
- Navegadores externos opcionales, no empaquetados: `lightpanda` y `camoufox-cli` (este último solo con `-camoufox` y fuera de la búsqueda).
- Go 1.26.2 o superior para compilar. Sin CGO.
- Servicio externo: `lite.duckduckgo.com/lite/`, sin API key. Los selectores dependen de su HTML; la investigación está en [specs/](specs/).

## Pruebas

114 casos offline contra páginas guardadas en `internal/search/testdata/` y un servidor `httptest` (`Searcher.Endpoint`). Nunca tocan la red. Cobertura: 95 % en `internal/cli`, 92 % en `internal/search`. `make cover` la calcula.

## CI y releases

- `.github/workflows/ci.yml`: `go vet`, `gofmt`, `go test -race`, `govulncheck`, build y prueba de humo sin red; corre en cada push, en cada PR y una vez por semana.
- `.github/workflows/osv-scanner.yml`: escaneo de dependencias con OSV. No cubre la biblioteca estándar; para eso está `govulncheck`.
- Go de compilación: la última versión estable con parches (`go-version: stable`, `check-latest: true`). `go.mod` declara solo la versión mínima para compilar (1.26.2).
- `.github/dependabot.yml`: actualizaciones mensuales de módulos Go y de Actions.
- `.github/workflows/release.yml`: al publicar un tag, prueba, corre `govulncheck`, compila 6 plataformas (Linux, macOS y Windows, amd64 y arm64), publica `SHA256SUMS` e incrusta la versión (`-X github.com/bioodev/ddg-cli/internal/cli.buildVersion`); cada archivo incluye `LICENSE`, `README.md` y `skills/`; las notas salen de [CHANGELOG.md](../CHANGELOG.md).
- `install.sh`: instalador para Linux y macOS. Resuelve la última release por la redirección de `/releases/latest`, verifica `SHA256SUMS`, instala en `~/.local/bin` y, con `--skill`, copia la skill en las carpetas de skills de los agentes detectados (no pisa enlaces simbólicos). ShellCheck lo revisa en CI.

## Decisiones

- [ADR 0001: fork a bioodev](adr/0001-fork-bioodev.md) (en inglés).
- [ADR 0002: estructura en paquetes internos y mantenimiento propio](adr/0002-estructura-y-mantenimiento-propio.md).
