# Contexto

## Propósito

Un cliente de DuckDuckGo pensado para la terminal: escribes una consulta, obtienes resultados y los pasas a lo siguiente. Existe porque abrir un navegador para buscar una sola cosa es lento, y porque un pipeline de shell quiere URLs, no una página renderizada.

## Audiencia

El usuario principal es el mantenedor, en un escritorio Linux, desde scripts de shell o la terminal, y los agentes de IA que usan la skill del repositorio. Como audiencia secundaria, cualquiera a quien le sirva; nada en el código supone una máquina concreta.

## Alcance

Dentro:

- Consultar DuckDuckGo y devolver títulos, URLs y descripciones.
- Formatos que se encadenan: texto, mínimo, URLs, markdown y JSON.
- Recorrer la paginación para cumplir un `-limit` mayor a una página.
- Filtrar por dominio, texto y fecha.
- Fallar con claridad cuando DuckDuckGo se niega a responder.
- Leer páginas (`read`) y añadir su contenido a los resultados (`-content`, `-find`), sin IA
  (ADR 0003). Un exit `0` no garantiza que cada página se leyera: cada resultado trae su `error`.

Fuera:

- Resolver captchas o vencer retos anti-bot. Si DuckDuckGo sirve su página de challenge, el CLI lo informa y sale.
- Una TUI, un paginador interactivo o un caché de resultados.
- Otros buscadores distintos de DuckDuckGo.
- Resumir con IA o renderizar JavaScript por cuenta propia: los navegadores (`lightpanda`,
  `camoufox-cli`) son programas externos opcionales que se llaman solo cuando hacen falta.
- Crawler de sitios completos, caché de páginas y servidor MCP.

## Glosario

- **Endpoint Lite**: `lite.duckduckgo.com/lite/`, página de resultados en tablas HTML, barata de parsear. Es el objetivo del scraper.
- **Cursor**: los campos ocultos del elemento `next_form`, incluido el token `vqd`, para pedir la página siguiente.
- **Página de anomalía**: el challenge anti-bot de DuckDuckGo, servido con HTTP `202`.
- **Blocked**: la condición `ErrBlocked`: un challenge, no un conjunto vacío de resultados.
- **Anexo**: bloque con el contenido de cada resultado o página, bajo el mismo número del índice.
- **Preset**: tamaño del contenido leído: `short` (800 caracteres), `long` (4.000) o `full`.
