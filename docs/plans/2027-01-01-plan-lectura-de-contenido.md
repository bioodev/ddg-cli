# Diseño: lectura de contenido

Decisión: [ADR 0003](../adr/0003-lectura-de-contenido.md). Aprobado y **implementado** el 2027-01-01 en la rama `feat/lectura-de-contenido`; **no publicado** (sin versión asignada). Los comportamientos de la implementación están en el [README](../../README.md#lectura-de-contenido) y el estado en [progreso.md](../progreso.md).

## Uso

    ddg-cli "consulta"                   # igual que hoy
    ddg-cli -content short "consulta"    # ~800 caracteres por resultado
    ddg-cli -content long  "consulta"    # ~4.000
    ddg-cli -content full  "consulta"    # todo, en Markdown
    ddg-cli read [-content full] URL     # una página (short por defecto)

## Salida

Índice de resultados (`[n]`) y un anexo con el contenido bajo el mismo número. En JSON, los mismos
objetos con campos adicionales. Cada resultado indica cómo se obtuvo el contenido o por qué falló.

## Obtención

1. Pedir con `Accept: text/markdown`.
2. Si llega HTML, extraer dentro del binario.
3. Si queda bloqueada o casi vacía, `lightpanda` si está instalado; si no, indicar cómo instalarlo.
4. `camoufox-cli` solo con una opción explícita.

Descargas en paralelo, con límite de tiempo por página; una falla no detiene las demás. Un aviso de
bloqueo nunca se presenta como contenido.

## Junto con esto

- Tratar 429 y 403 como bloqueo (salida 3) y respetar `Retry-After`.
- Enviar `Accept-Language` según la región.
- Respetar `robots.txt` al leer páginas.

## Fuera de alcance

- Resúmenes con IA.
- Imitar la huella TLS (`utls`), proxies y resolver captchas.
- Navegador empaquetado (Lightpanda, Camoufox, ombrine) y módulos WASM.
- Crawler de sitios completos y caché.
- Otros buscadores (Tavily, SearXNG) y respaldo con la versión HTML de DuckDuckGo.
- Servidor MCP.
- `llms.txt` (segunda etapa: `read -llms dominio`).

## Mediciones previas

Una pasada sobre 8 páginas: 4 sitios entregaron Markdown con la cabecera `Accept`. Con
`go-trafilatura` y `html-to-markdown` el análisis tomó menos de 0,5 s por página. Medium respondió
403 y el extractor tomó el aviso como contenido; una portada dio solo 656 caracteres.

## Por decidir al implementar

- Biblioteca de extracción (se probó solo `go-trafilatura`).
- Umbral de "casi vacía".
- Cómo detectar los avisos de bloqueo.

## Observado en uso real (propuesto, por confirmar)

En un ejemplo de Claude Code, el agente encadenó tres consultas con `sleep 3` entre ellas y luego
leyó tres páginas con `lightpanda fetch`, filtrando con `grep` y cortando con `head -60`.

| Necesidad | Propuesta |
| --- | --- |
| Varias consultas en una llamada | `-q` repetible, con la pausa dentro y sin URLs repetidas |
| Varias páginas en una llamada | `read URL1 URL2 URL3`, en paralelo |
| Solo la parte relevante | `-find "regex"`: párrafos que coinciden (`-g` ya filtra resultados) |
| Salida acotada | Los presets limitan cada página y avisan cuando cortan |

Segundo ejemplo: otras dos consultas separadas por `sleep 3` (refuerza `-q`) y un `curl ... | head -8`
sobre un `LICENSE` en texto plano. `read` debe entregar `text/plain` y JSON tal cual, sin extraer.
