# Specs de endpoints de DuckDuckGo

Investigación del proyecto original ([kr4phy/ddg-cli](https://github.com/kr4phy/ddg-cli)), abril de
2026. Cada documento está en inglés y en coreano (`-ko`). Es la base de los selectores de
`internal/search/parse.go`.

| Documento | Endpoint |
| --- | --- |
| [lite-result-spec.md](lite-result-spec.md) | `lite.duckduckgo.com/lite/`, el que usa ddg-cli |
| [html-result-spec.md](html-result-spec.md) | `html.duckduckgo.com/html/` |
| [full-result-spec.md](full-result-spec.md) | `duckduckgo.com` (página completa) |
| [djs-api-spec.md](djs-api-spec.md) | `/d.js` (resultados por JavaScript) |
| [tjs-api-spec.md](tjs-api-spec.md) | `/t.js` |
| [param-spec.md](param-spec.md) | Parámetros de consulta (`q`, `kl`, `kp`, `df`, …) |
| [progress.md](progress.md) | Bitácora de la investigación (coreano) |

Lo verificado después en este fork (paginación por `next_form`, `s` ignorado, `/d.js` con challenge)
está en [../../PROGRESS.md](../../PROGRESS.md#callejones-sin-salida).
