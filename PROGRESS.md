# Progreso — 2026-11-15

## Objetivo

Tener un cliente de búsqueda propio, rápido de invocar y usable tanto desde la
terminal como desde agentes, sin API key y sin abrir navegador.

## Hecho

Fork de `kr4phy/ddg-cli` en `github.com/bioodev/ddg-cli` (público desde el 2026-12-31), con la
historia de upstream completa. Cinco releases propias:

- **v0.3.0** — paginación real (POST del `next_form` con cursor `vqd`), timeout
  HTTP configurable, detección del challenge anti-bot con exit `3`, claves JSON
  en minúscula, modos `-u` y `-md`, color en TTY, flags en cualquier posición.
- **v0.4.0** — filtros de resultado: `-d`, `-x`, `-g`, `-G`, aplicados antes del
  conteo para que `-limit` cuente coincidencias.
- **v0.5.0** — filtro por fecha: `-df`, `-since`, `-until`.
- Skill de agente en `skills/ddg-cli/`, enlazada en `~/.config/opencode/skills/ddg-cli`.

Binario instalado en `~/.local/bin/ddg-cli`.

## Verificación

```bash
go vet ./...        # OK
gofmt -l .          # sin archivos por formatear
go test ./...       # sin archivos de test (ver Pendiente)
gitleaks detect     # 0 hallazgos en historial y en árbol
```

Prueba manual de cada flag contra DuckDuckGo real: `-n 40 -p 5` devuelve 40;
`-d "go.dev pkg.go.dev"` solo devuelve esos dominios; `-df y` trae contenido del
último año; `-g`/`-G` filtran y siguen paginando hasta llenar el cupo.

## Pendiente

1. **Tests.** No hay ninguno. Candidatos puros, sin red: `parseDomainList`,
   `buildDateFilter` y `Filter.Match`.
2. **PR upstream** de los dos bugs reales (falta de timeout y paginación muerta).
   El repo de upstream está dormido desde 2026-06-03.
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
  la herramienta se rompe hasta actualizarlos. `ddg-specs/` documenta la base.
- El cursor de paginación es indocumentado. Si se rompe, `-limit` sobre 10
  degrada a una página en vez de devolver datos incorrectos.
- Licencia: upstream era GPL-3.0 hasta v0.2.3 y se relicenció a Apache-2.0 el
  2026-06-03. Este fork sigue Apache-2.0.

## Siguiente acción

Escribir `filter_test.go` con casos de `parseDomainList` (incluye URL pegada y
`www.`) y de `Filter.Match` (subdominios, `pkg.go.dev` que no debe casar con
`go.dev`, regex insensible a mayúsculas).

## Ideas (pendiente)

- **Filtro de prompt injection para uso con agentes** (idea, 2026-12-31): flag tipo `-agent-safe` o
  `-sanitize` que marque o neutralice en títulos y snippets patrones típicos de inyección
  («ignore previous instructions», etiquetas de rol/sistema, texto oculto, instrucciones dirigidas a
  la IA), envuelva los resultados en delimitadores explícitos de «contenido externo no confiable» y
  agregue un campo `flags` por resultado en la salida JSON. Sin bloquear resultados por defecto:
  señalar, no censurar. Documentar sus límites (es heurístico, no una garantía).
- **Pruebas y CI**: hoy no hay `*_test.go`. Parser con páginas guardadas (fixtures, sin red),
  filtros, formatos de salida y paginación; workflow con `go test`, `go vet`, `gofmt` y OSV.
- **Releases con binarios**: el workflow `release.yml` ya compila 6 plataformas al crear un tag `v*`;
  en el fork de GitHub hay que activar Actions y publicar una release (los tags v0.3.0–v0.5.0 no la
  generaron).
