# Progreso — 2027-01-01

## Objetivo

Tener un cliente de búsqueda propio, rápido de invocar y usable tanto desde la
terminal como desde agentes, sin API key y sin abrir navegador.

## Hecho

Fork de `kr4phy/ddg-cli` en `github.com/bioodev/ddg-cli` (público desde el 2026-12-31), con la
historia de upstream completa. Releases propias (detalle en `CHANGELOG.md`):

- **v0.3.0** — paginación real (POST del `next_form` con cursor `vqd`), timeout
  HTTP configurable, detección del challenge anti-bot con exit `3`, claves JSON
  en minúscula, modos `-u` y `-md`, color en TTY, flags en cualquier posición.
- **v0.4.0** — filtros de resultado: `-d`, `-x`, `-g`, `-G`, aplicados antes del
  conteo para que `-limit` cuente coincidencias.
- **v0.5.0** — filtro por fecha: `-df`, `-since`, `-until`.
- **v0.6.0** — pruebas sin red (fixtures en `internal/search/testdata/`), CI y OSV-Scanner en
  GitHub Actions, release con `SHA256SUMS` y notas desde `CHANGELOG.md`,
  `golang.org/x/net` v0.62.0, correcciones de `--` y `WWW.` en filtros.
- **v0.6.1** — `install.sh` (con `--skill` para instalar la skill en las carpetas de los agentes);
  la skill viaja en cada archivo de release.
- **v0.7.0** — reorganización: paquetes `internal/cli` e `internal/search`,
  `docs/specs/`, Makefile, CONTRIBUTING, SECURITY, Dependabot y plantillas (ADR 0002). El fork se
  mantiene de forma independiente del original, inactivo desde 2026-06-03.
- **v0.7.1** — seguridad: binarios compilados con el Go estable más reciente (antes con 1.26.2,
  con vulnerabilidades de la biblioteca estándar), `golang.org/x/net` v0.65.0, `govulncheck` en CI
  y release, CI semanal.
- Skill de agente en `skills/ddg-cli/`, enlazada en `~/.config/opencode/skills/ddg-cli`.

Binario instalado en `~/.local/bin/ddg-cli`.

## Verificación

```bash
go vet ./...        # OK
gofmt -l .          # sin archivos por formatear
go test ./...       # 52 funciones de prueba, 150 resultados con subpruebas; cobertura total 88 %
gitleaks detect     # 0 hallazgos en historial y en árbol (última revisión registrada, antes de la lectura)
```

Prueba manual de cada flag contra DuckDuckGo real: `-n 40 -p 5` devuelve 40;
`-d "go.dev pkg.go.dev"` solo devuelve esos dominios; `-df y` trae contenido del
último año; `-g`/`-G` filtran y siguen paginando hasta llenar el cupo.

## En curso: lectura de contenido (rama `feat/lectura-de-contenido`, sin publicar)

- Diseño en `docs/plans/2027-01-01-plan-lectura-de-contenido.md`, decisión en ADR 0003.
  El plan está implementado; no publicado todavía, sin número de versión asignado.
- Implementado: `read URL...` (paralelo, hasta cuatro a la vez), `-content short|long|full`,
  `-find`, `-q` repetible, `-camoufox`, `internal/read` (descarga, `robots.txt` RFC 9309,
  extracción con `go-trafilatura`, escalado a `lightpanda` con su HTML por el mismo extractor,
  `camoufox-cli` opcional), bloqueos 202/403/429/503 sin contenido, direcciones privadas
  bloqueadas en los resultados de búsqueda, `Accept-Language`.
- Documentación y skill actualizadas a este comportamiento. Pendiente en los diagramas Trama
  (ver abajo).

### Pendiente antes de publicar

1. Decidir la versión y escribir la entrada de release en `CHANGELOG.md` (hoy en `Unreleased`).
2. Regenerar los diagramas Trama (`arquitectura`, `flujo-busqueda`, `flujo-agente`): no muestran
   `read` ni `-content`, y el de arquitectura repite la cifra de casos de prueba que ya no cuadra.
3. Comprobar `lightpanda` y `camoufox-cli` con binarios reales: hoy las pruebas usan
   dobles; la opción `--block-private-networks` de `lightpanda` y el comando `text body` de
   `camoufox-cli` no se han verificado contra las versiones instaladas.

### Gaps conocidos (comportamiento actual, sin corregir)

- `-h` y `-help` no son flags: se toman como consulta y lanzan una búsqueda. La ayuda sale solo
  sin argumentos (exit `2`).
- `read -u URL` da error de uso: `read` fija `-content short` antes de validar `-u`, y el mensaje
  habla de `-content`.
- `read` con una URL que no dio contenido (`-find` sin coincidencias, o casi vacía sin navegador)
  sale con exit `0` porque la página lleva `via`.
- `-camoufox` sin `camoufox-cli` instalado: el `error` de la página solo menciona `lightpanda`.
- `robots.txt` se pide otra vez para cada URL, sin caché; dos URLs del mismo host lo piden dos veces.
- Las respuestas se cortan en 4 MiB sin aviso.
- La detección de bloqueos mira los primeros 1.500 bytes del HTML crudo, con marcadores como
  `captcha`: un `recaptcha` en el `<head>` puede marcar una página legítima como bloqueada. No se ha
  reproducido con una página real; se dedujo leyendo `internal/read/read.go` y `text.go`.
- Con `-content` en la búsqueda, el exit no refleja los bloqueos de las páginas y no hay prueba
  propia de ese camino (las pruebas cubren `read` y `-find`).

## Pendiente

1. ~~Publicar v0.6.0~~ — hecho el 2026-12-31: release en
   https://github.com/bioodev/ddg-cli/releases/tag/v0.6.0 con 6 binarios y `SHA256SUMS`,
   verificada descargando el binario de linux-amd64.
2. **PR upstream** (opcional) de los dos bugs reales (falta de timeout y paginación muerta).
   El original está inactivo desde 2026-06-03 y el fork ya se mantiene por su cuenta (ADR 0002);
   un PR requiere adaptar el cambio a su estructura plana.
3. **MCP opcional** (`ddg-cli mcp`, JSON-RPC por stdio) solo si se quiere usar
   desde clientes sin shell. Descartado por ahora: un CLI ya es interfaz para
   agentes, y el skill cubre el «cuándo».

## Callejones sin salida

- **`&s=N` para paginar.** Tanto `lite` como `html` aceptan el parámetro y
  devuelven siempre la primera página. Se verificó con sonda en Go.
- **`/d.js`.** Responde con un challenge JavaScript que termina siempre en
  `anomalyDetectionBlock`; inviable sin ejecutar JS.
- **Probar el endpoint con `curl`.** Devuelve HTTP 202 con `anomaly-modal`
  (fingerprint TLS), mientras un cliente Go con el mismo User-Agent pasa con
  200. Diagnosticar con `curl` aquí lleva a conclusiones falsas.
- **`go install` para auditar.** Dejó el binario en `~/go/bin`, que va antes en
  el PATH y eclipsaba al instalado en `~/.local/bin`.

## Restricciones

- Dependencias: stdlib y `golang.org/x/net/html` para la búsqueda; para `internal/read`, además
  `go-trafilatura` y `html-to-markdown/v2` (ADR 0003).
- Los selectores dependen del markup del endpoint Lite; si DuckDuckGo lo cambia,
  la herramienta se rompe hasta actualizarlos. `docs/specs/` documenta la base.
- El cursor de paginación es indocumentado. Si se rompe, `-limit` sobre 10
  degrada a una página en vez de devolver datos incorrectos.
- Licencia: upstream era GPL-3.0 hasta v0.2.3 y se relicenció a Apache-2.0 el
  2026-06-03. Este fork sigue Apache-2.0.

## Siguiente acción

Cerrar los pendientes antes de publicar (arriba) y decidir si los gaps de la lectura se corrigen
antes de la release. Después, avanzar con la idea del filtro de prompt injection (ver Ideas).

## Ideas (pendiente)

- **Filtro de prompt injection para uso con agentes** (idea, 2026-12-31): flag tipo `-agent-safe` o
  `-sanitize` que marque o neutralice en títulos y snippets patrones típicos de inyección
  («ignore previous instructions», etiquetas de rol/sistema, texto oculto, instrucciones dirigidas a
  la IA), envuelva los resultados en delimitadores explícitos de «contenido externo no confiable» y
  agregue un campo `flags` por resultado en la salida JSON. Sin bloquear resultados por defecto:
  señalar, no censurar. Documentar sus límites (es heurístico, no una garantía). Ahora aplica
  también al contenido de `read` y `-content`.
- **Fixtures reales de challenge y de «sin resultados»**: hoy son páginas mínimas escritas a mano
  (`internal/search/testdata/README.md`); sustituirlas si se logra capturar las reales.
