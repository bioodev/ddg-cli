# 0002. Estructura en paquetes internos y mantenimiento propio del fork

- **Estado:** Accepted (2026-12-31)

## Contexto

Hasta v0.6.1 todo el código vivía en el paquete `main` en la raíz (`main.go`, `scraper.go`,
`filter.go`, `date.go` y sus pruebas), junto a `testdata/` y `ddg-specs/`. Funcionaba, pero la raíz
mezclaba código, fixtures, investigación y documentación, y todo era un solo paquete.

El original ([kr4phy/ddg-cli](https://github.com/kr4phy/ddg-cli)) no recibe cambios desde el
2026-06-03. Mantener la estructura idéntica solo servía para facilitar PRs hacia un proyecto sin
actividad.

## Decisión

1. El fork se **mantiene de forma independiente**. Se puede proponer mejoras al original, pero no
   se condiciona la estructura a eso.
2. Nueva estructura:
   - `main.go` en la raíz, mínimo, para que `go install github.com/bioodev/ddg-cli@latest` siga
     funcionando.
   - `internal/cli`: flags, salida, color, versión y códigos de salida (`cli.Run`).
   - `internal/search`: `Searcher`, paginación, parser HTML (`parse.go`), filtros y fechas; sus
     fixtures en `internal/search/testdata/`.
   - `ddg-specs/` pasa a `docs/specs/`.
3. Herramientas de mantenimiento: `Makefile`, `CONTRIBUTING.md`, `SECURITY.md`, Dependabot
   (módulos Go y Actions) y plantillas de issue y PR.

`internal/` evita exponer una API pública que habría que mantener estable; si más adelante se quiere
usar el buscador como biblioteca, se promueve `internal/search` a `search/` con una decisión aparte.

## Consecuencias

- La raíz queda con el punto de entrada, el instalador y los archivos canónicos.
- La versión se inyecta con `-X github.com/bioodev/ddg-cli/internal/cli.buildVersion=…`
  (antes `main.buildVersion`).
- Las 114 pruebas se conservan; ahora se reportan por paquete.
- Un PR hacia el original requiere adaptar los cambios a su estructura plana.

## Alternativas

- **Mantener la estructura plana.** Descartada: sin un original activo, no compensa.
- **`cmd/ddg-cli/`.** Descartada: cambia la ruta de `go install` y no aporta con un solo binario.
- **Paquete público `search/`.** Pospuesta: compromete una API sin que nadie la pida.
