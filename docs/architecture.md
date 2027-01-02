# Arquitectura

Estado actual: v0.8.0, con `read`, `-content`, `-find`, `-q` y `-camoufox`. Es un binario único en
Go, sin servidor ni estado persistente.

![Arquitectura de ddg-cli](img/arquitectura.svg)

Fuente del diagrama: [arquitectura.trama](arquitectura.trama), generado con [Trama](https://github.com/bioodev/trama).
## Componentes

```
main.go                  punto de entrada: os.Exit(cli.Run(...))
internal/cli/            comando: flags, salida, versión, códigos de salida, modo read
internal/read/          lectura de páginas: descarga, robots.txt, extracción, navegadores externos
internal/search/         buscador: HTTP, paginación, parser, filtros, fechas
internal/search/testdata páginas reales de DuckDuckGo Lite para las pruebas
skills/ddg-cli/          skill para agentes
docs/                    contexto, arquitectura, ADR, identidad, diagramas
docs/specs/              investigación de endpoints (viene del original)
install.sh               instalador para Linux y macOS
Makefile                 build, pruebas, cobertura y lint
.github/                 CI, OSV-Scanner, releases, Dependabot y plantillas
```

`internal/` deja el código fuera de la API pública del módulo: nada externo depende de él (ver
[ADR 0002](adr/0002-estructura-y-mantenimiento-propio.md)).

| Archivo | Responsabilidad |
| --- | --- |
| `internal/cli/cli.go` | `Run`: parseo de flags (`splitArgs` los reordena para que valgan antes o después de la consulta), validación, construcción del `Searcher`, desvío a `read` y códigos de salida. `run` es `Run` con un gancho para las pruebas. |
| `internal/cli/read.go` | Subcomando `read URL...` y la lectura de los resultados de la búsqueda con `-content`: presets (`short`, `long`, `full`), `-find`, anexo y exit de `read`. |
| `internal/cli/output.go` | Formatos de salida (texto, `-m`, `-u`, `-md`, `-j`) y color solo en terminal (respeta `NO_COLOR`). Con `-content`, añade el anexo y los campos de contenido en JSON. |
| `internal/cli/version.go` | Versión del fork, reemplazable en el build con `-ldflags`, más el commit corto. |
| `internal/read/read.go` | `Reader`: descarga con `Accept: text/markdown`, `User-Agent` de ddg-cli, bloqueos (202, 403, 429, 503), extracción de HTML con `go-trafilatura` y `html-to-markdown/v2`, lectura en paralelo (cuatro a la vez). Con `blockPrivate` rechaza direcciones privadas y de loopback. Un aviso de bloqueo nunca sale como contenido. |
| `internal/read/robots.go` | `robots.txt` según RFC 9309: grupo `ddg-cli` o `*`, comodines, la regla más larga gana y `Allow` en empate. |
| `internal/read/browser.go` | Escalado a `lightpanda` (`fetch --dump html`, HTML que pasa por el extractor; con `blockPrivate`, `--block-private-networks`) y a `camoufox-cli` (solo con `-camoufox` y fuera de la búsqueda; su texto se usa tal cual). Tiempo máximo de 45 s por navegador. |
| `internal/read/text.go` | Utilidades de texto: limpieza de caracteres de control, detección de avisos de bloqueo, `-find` (párrafos) y truncado por palabra. |
| `internal/search/search.go` | `Searcher`: cliente HTTP con timeout, `GET` inicial, `POST` del `next_form` con el cursor (`vqd`), pausa entre páginas y deduplicado. |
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
6. Con `-content` o `-find`, `internal/cli/read.go` lee cada URL de los resultados (ver flujo de lectura).
7. `internal/cli` da formato y escribe en stdout.

Si una página posterior falla, se devuelven los resultados ya reunidos junto con el error.

Fuente del diagrama: [flujo-busqueda.trama](flujo-busqueda.trama).

## Paginación

El método obvio, añadir `&s=10` a la URL de Lite, no funciona: DuckDuckGo acepta el parámetro y devuelve
siempre la misma primera página. Pasa igual con `html.duckduckgo.com`, y el endpoint `/d.js` responde con
un reto de JavaScript.

La paginación real pasa por el `next_form` de la propia página: un `POST /lite/` con sus campos ocultos
(`q`, `s`, `dc`, `vqd`, `nextParams`, …). Este fork parsea ese formulario, lo envía y sigue el cursor, con
una pausa entre páginas. Si una página no aporta nada nuevo, se detiene en lugar de dar vueltas.

Si DuckDuckGo rompe el cursor, un `-limit` mayor a 10 degrada a una sola página en lugar de devolver datos
erróneos.

## Uso por un agente

![Flujo de uso por un agente](img/flujo-agente.svg)

Fuente del diagrama: [flujo-agente.trama](flujo-agente.trama).

## Flujo de una lectura

1. `internal/cli` reconoce `read` con solo URL `http(s)` (o desvía a búsqueda si no hay URLs).
2. `internal/read` consulta `robots.txt` del host para cada URL. Si prohíbe la ruta, la página sale con error y exit `1`.
3. Pide la página con `Accept: text/markdown`. Markdown y texto se usan tal cual; HTML se extrae.
4. Si hay bloqueo (salvo 429), o el texto extraído tiene menos de 200 caracteres, escala a `lightpanda` (y, con `-camoufox`, a `camoufox-cli`). Un navegador sin contenido deja paso al siguiente.
5. `internal/cli` aplica `-find` y el preset (`-content`), marca `truncated` y escribe el anexo o el JSON.

## Dependencias

- Biblioteca estándar de Go y `golang.org/x/net/html` (v0.65.0). Para `internal/read`, además `go-trafilatura` v1.12.2 y `html-to-markdown/v2` v2.6.0 ([ADR 0003](adr/0003-lectura-de-contenido.md)). Agregar otra necesita justificación (ver [AGENTS.md](../AGENTS.md)).
- Navegadores externos opcionales, no empaquetados: `lightpanda` y `camoufox-cli` (este último solo con `-camoufox` y fuera de la búsqueda).
- Go 1.26.2 o superior para compilar. Sin CGO.
- Servicio externo: `lite.duckduckgo.com/lite/`, sin API key. Los selectores dependen de su HTML; la investigación está en [specs/](specs/).

## Pruebas

59 funciones de prueba, offline. Cubren el parser HTML, el cursor de paginación, la detección anti-bot (exit `3`), los filtros de dominio, regex y fecha, los formatos de salida, el parseo de flags en cualquier posición y la lectura de páginas (`read`, `-find`, bloqueos, `robots.txt`, escalado a navegadores). Los fixtures de la búsqueda están en `internal/search/testdata/`; la lectura usa servidores `httptest`, y `internal/cli` apunta el `Searcher` a un servidor falso. Ninguna prueba usa la red. Cobertura medida en `e85097e`: `internal/cli` 90,0 %, `internal/read` 80,6 %, `internal/search` 92,5 %, total 88,3 %. `make cover` la calcula.

## CI y releases

- `.github/workflows/ci.yml`: `go vet`, `gofmt`, `go test -race`, `govulncheck`, build y prueba de humo (`ddg-cli -version`) sin red; corre en cada push, en cada PR y una vez por semana.
- `.github/workflows/osv-scanner.yml`: escaneo de dependencias con OSV. No cubre la biblioteca estándar; para eso está `govulncheck`.
- Go de compilación: la última versión estable con parches (`go-version: stable`, `check-latest: true`). `go.mod` declara solo la versión mínima para compilar (1.26.2).
- `.github/dependabot.yml`: actualizaciones mensuales de módulos Go y de Actions.
- `.github/workflows/release.yml`: al publicar un tag, prueba, corre `govulncheck`, compila 6 plataformas (Linux, macOS y Windows, amd64 y arm64), publica `SHA256SUMS` e incrusta la versión (`-X github.com/bioodev/ddg-cli/internal/cli.buildVersion`); cada archivo incluye `LICENSE`, `README.md` y `skills/`; las notas salen de [CHANGELOG.md](../CHANGELOG.md).
- `install.sh`: instalador para Linux y macOS. Resuelve la última release por la redirección de `/releases/latest`, verifica `SHA256SUMS`, instala en `~/.local/bin` y, con `--skill`, copia la skill en las carpetas de skills de los agentes detectados (no pisa enlaces simbólicos). ShellCheck lo revisa en CI.

## Decisiones

- [ADR 0001: fork a bioodev](adr/0001-fork-bioodev.md) (en inglés).
- [ADR 0002: estructura en paquetes internos y mantenimiento propio](adr/0002-estructura-y-mantenimiento-propio.md).
- [ADR 0003: leer el contenido de las páginas](adr/0003-lectura-de-contenido.md).
