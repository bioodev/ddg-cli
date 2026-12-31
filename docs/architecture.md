# Arquitectura

Estado actual (v0.6.1). Es un binario único en Go, sin servidor ni estado persistente.

![Arquitectura de ddg-cli](img/arquitectura.svg)

Fuente del diagrama: [arquitectura.trama](arquitectura.trama), generado con [Trama](https://github.com/bioodev/trama).

## Componentes

| Archivo | Responsabilidad |
| --- | --- |
| `main.go` | Parseo de flags (`splitArgs` los reordena para que valgan antes o después de la consulta), formateadores de salida (texto, `-m`, `-u`, `-md`, `-j`), color y códigos de salida. `run` es `main` sin `os.Exit`. |
| `scraper.go` | `Searcher`: cliente HTTP con timeout, `GET` inicial, `POST` del `next_form` con el cursor (`vqd`), parseo del HTML de Lite, detección del challenge (`ErrBlocked`, exit `3`) y deduplicado. |
| `filter.go` | Filtros de resultado en cliente: dominio (`-d`, `-x`) y regex sobre título y descripción (`-g`, `-G`). Corren antes del conteo, así que `-limit` cuenta coincidencias. |
| `date.go` | Atajos y rangos de fecha (`-df`, `-since`, `-until`). Se envían como parámetro `df` en la primera petición; el cursor lo conserva. |

## Flujo de una búsqueda

![Flujo de una búsqueda](img/flujo-busqueda.svg)

1. `main.go` valida flags y construye el `Searcher`.
2. `scraper.go` pide la primera página por `GET` y parsea resultados y cursor.
3. Si la página es el challenge, devuelve `ErrBlocked` y el proceso sale con `3`.
4. Los resultados pasan por los filtros y el deduplicado.
5. Si faltan resultados y hay cursor (y quedan páginas, `-pages`), hace `POST` del `next_form` tras una pausa y repite desde el paso 2. Con filtros activos, una página sin coincidencias no detiene la búsqueda.
6. `main.go` da formato y escribe en stdout.

Si una página posterior falla, se devuelven los resultados ya reunidos junto con el error.

Uso por un agente: [flujo-agente.trama](flujo-agente.trama) (se muestra en el [README](../README.md#como-skill-para-agentes)).

## Dependencias

- Biblioteca estándar de Go y `golang.org/x/net/html` (v0.62.0). Agregar otra necesita justificación (ver [AGENTS.md](../AGENTS.md)).
- Go 1.26.2 o superior para compilar. Sin CGO.
- Servicio externo: `lite.duckduckgo.com/lite/`, sin API key. Los selectores dependen de su HTML; la investigación está en [ddg-specs/](../ddg-specs/).

## Pruebas

114 casos offline contra páginas guardadas en `testdata/` y un servidor `httptest` (`Searcher.Endpoint`). Nunca tocan la red.

## CI y releases

- `.github/workflows/ci.yml`: `go vet`, `gofmt`, `go test -race`, build y prueba de humo sin red.
- `.github/workflows/osv-scanner.yml`: escaneo de dependencias con OSV.
- `.github/workflows/release.yml`: al publicar un tag, prueba, compila 6 plataformas (Linux, macOS y Windows, amd64 y arm64), publica `SHA256SUMS` e incrusta la versión; cada archivo incluye `LICENSE`, `README.md` y `skills/`; las notas salen de [CHANGELOG.md](../CHANGELOG.md).
- `install.sh`: instalador para Linux y macOS. Resuelve la última release por la redirección de `/releases/latest`, verifica `SHA256SUMS`, instala en `~/.local/bin` y, con `--skill`, copia la skill en las carpetas de skills de los agentes detectados (no pisa enlaces simbólicos). ShellCheck lo revisa en CI.

## Decisiones

- [ADR 0001: fork a bioodev](adr/0001-fork-bioodev.md) (en inglés).
