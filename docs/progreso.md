# Progreso — 2026-12-31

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
- **v0.6.0** — 114 pruebas sin red (fixtures en `internal/search/testdata/`), CI y OSV-Scanner en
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
go test -race ./... # 114 pruebas, cobertura ~93 %
gitleaks detect     # 0 hallazgos en historial y en árbol
```

Prueba manual de cada flag contra DuckDuckGo real: `-n 40 -p 5` devuelve 40;
`-d "go.dev pkg.go.dev"` solo devuelve esos dominios; `-df y` trae contenido del
último año; `-g`/`-G` filtran y siguen paginando hasta llenar el cupo.

## En curso: lectura de contenido (rama `feat/lectura-de-contenido`, sin publicar)

- Diseño en `docs/plans/2027-01-01-plan-lectura-de-contenido.md`, decisión en ADR 0003.
- Implementado: `read`, `-content`, `-find`, `-q` repetible, `internal/read` (descarga, `robots.txt`,
  extracción, escalado opcional a `lightpanda`/`camoufox-cli`), 429/403 como bloqueo,
  `Accept-Language`.
- Hallazgo abierto: el `robots.txt` de medium.com (regla `Disallow: /*/edit$` y similares) bloquea
  todo el sitio para `*`, porque el parser corta las reglas con comodín en el primer `*` y queda
  el prefijo `/`. Pendiente decidir: implementar el comodín y `$` según RFC 9309, o dejarlo
  conservador.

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

- Sin dependencias nuevas: solo stdlib y `golang.org/x/net/html`.
- Los selectores dependen del markup del endpoint Lite; si DuckDuckGo lo cambia,
  la herramienta se rompe hasta actualizarlos. `docs/specs/` documenta la base.
- El cursor de paginación es indocumentado. Si se rompe, `-limit` sobre 10
  degrada a una página en vez de devolver datos incorrectos.
- Licencia: upstream era GPL-3.0 hasta v0.2.3 y se relicenció a Apache-2.0 el
  2026-06-03. Este fork sigue Apache-2.0.

## Siguiente acción

Avanzar con la idea del filtro de prompt injection (ver
Ideas).

## Ideas (pendiente)

- **Filtro de prompt injection para uso con agentes** (idea, 2026-12-31): flag tipo `-agent-safe` o
  `-sanitize` que marque o neutralice en títulos y snippets patrones típicos de inyección
  («ignore previous instructions», etiquetas de rol/sistema, texto oculto, instrucciones dirigidas a
  la IA), envuelva los resultados en delimitadores explícitos de «contenido externo no confiable» y
  agregue un campo `flags` por resultado en la salida JSON. Sin bloquear resultados por defecto:
  señalar, no censurar. Documentar sus límites (es heurístico, no una garantía).
- **Fixtures reales de challenge y de «sin resultados»**: hoy son páginas mínimas escritas a mano
  (`internal/search/testdata/README.md`); sustituirlas si se logra capturar las reales.
