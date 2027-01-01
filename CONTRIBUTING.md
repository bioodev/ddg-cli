# Contribuir a ddg-cli

Gracias por tu interés. Este fork se mantiene de forma activa; el proyecto original
([kr4phy/ddg-cli](https://github.com/kr4phy/ddg-cli)) no recibe cambios desde junio de 2026.

## Antes de empezar

- Para un error, abre un issue con la versión (`ddg-cli -version`), el comando exacto y la salida.
- Para un cambio grande o una dependencia nueva, abre un issue primero y lo conversamos.
- Las vulnerabilidades se reportan en privado: ver [SECURITY.md](SECURITY.md).

## Entorno

Go 1.26 o superior. Sin CGO. Opcional: `shellcheck` para `install.sh`.

```bash
make            # lint + pruebas + build en bin/ddg-cli
make test       # pruebas offline
make race       # con detector de carreras
make cover      # cobertura
make lint       # go vet y gofmt
make vuln       # govulncheck
```

## Estructura

| Ruta | Contenido |
| --- | --- |
| `main.go` | Punto de entrada mínimo: llama a `cli.Run`. |
| `internal/cli/` | Flags, formatos de salida, color, versión, códigos de salida y el subcomando `read`. |
| `internal/read/` | Lectura de páginas: descarga, `robots.txt`, extracción, bloqueos y navegadores opcionales. |
| `internal/search/` | Peticiones a DuckDuckGo Lite, paginación, parser HTML, detección anti-bot y filtros. |
| `internal/search/testdata/` | Páginas reales guardadas; las pruebas nunca usan la red. |
| `docs/` | Contexto, arquitectura, ADR, specs de endpoints y diagramas. |
| `skills/ddg-cli/` | Skill para agentes de código. |

Las reglas del scraper (paginación por `next_form`, filtros antes del conteo, exit `3` ante el
challenge) están en [AGENTS.md](AGENTS.md). Léelas antes de tocar `internal/search/`. Las de la
lectura (`robots.txt`, bloqueos, direcciones privadas en los resultados, `camoufox-cli` solo con
`-camoufox`) están en el mismo archivo; léelas antes de tocar `internal/read/`.

## Pull requests

1. Una rama por cambio, con pruebas que lo cubran.
2. `make lint test` debe pasar; la CI corre además `-race`, `govulncheck`, ShellCheck y OSV-Scanner.
3. Si cambia el comportamiento, actualiza el README, `docs/` y la sección `Unreleased` de
   [CHANGELOG.md](CHANGELOG.md).
4. Un fixture nuevo debe venir de una respuesta real de DuckDuckGo y quedar anotado en
   `internal/search/testdata/README.md`.

Commits en modo imperativo y breves (`fix: …`, `feat: …`, `docs: …`).

## Releases

El mantenedor crea un tag `vX.Y.Z`; `.github/workflows/release.yml` prueba, compila 6 plataformas,
publica `SHA256SUMS` y usa la entrada del changelog como notas.

## Licencia

Al contribuir aceptas que tu aporte se publique bajo la [Apache License 2.0](LICENSE), igual que
el resto del proyecto.
