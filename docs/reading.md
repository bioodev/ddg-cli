# Lectura de contenido

`read` lee páginas y las devuelve como Markdown; `-content` y `-find` hacen lo mismo con los resultados
de una búsqueda. Sin IA. Decisión en [ADR 0003](adr/0003-lectura-de-contenido.md).

```bash
ddg-cli read https://go.dev/blog/context                       # ~800 caracteres
ddg-cli read -content full https://go.dev/blog/context         # sin límite
ddg-cli read -find "cancel" https://go.dev/blog/context        # solo párrafos que coinciden
ddg-cli read -j https://go.dev/blog/context https://go.dev/doc/ | jq '.[] | {url, via, error}'
ddg-cli -n 3 -content short "golang context"                   # búsqueda + contenido en anexo
ddg-cli -n 3 -find "cancel" -j "golang context" | jq '.[] | {url, via, error}'
ddg-cli -q "golang context" -q "go cancel" -n 5 -u             # varias consultas
```

## Qué se lee y cómo

- `read` acepta varias URLs en una llamada, lee hasta cuatro a la vez e imprime en el orden dado.
  Solo acepta `http://` y `https://`. Mezclar URLs y texto es un error de uso (exit `2`); `read the
  docs` sigue siendo una búsqueda.
- `-content short|long|full` elige el tamaño: unos 800 caracteres, 4.000 o sin límite. El corte cae
  en una palabra y la página lo indica con `truncated`. `-find` conserva los párrafos (separados por
  líneas vacías) que coinciden con la expresión regular; si ninguno coincide, la página trae
  `error: no paragraph matches -find`. Con `-find` y sin `-content`, el tamaño es `short`.
- Se pide `Accept: text/markdown`. Si llega Markdown o texto plano, se usa tal cual; si llega HTML,
  se extrae dentro del binario (`go-trafilatura`) y se convierte a Markdown. JSON y XML se devuelven
  sin extraer. PDF y otros binarios no se leen: la página trae `unsupported content type`.
- Con `-content` o `-find`, la búsqueda lee cada resultado (hasta `-limit`), hasta cuatro páginas a la
  vez. Hace una petición de página por resultado (más `robots.txt`), así que con muchos es lento.
- `-timeout` vale para cada petición HTTP, incluida la de `robots.txt`; un navegador externo tiene
  45 segundos. Cada petición envía `User-Agent: ddg-cli (+https://github.com/bioodev/ddg-cli)`.
- Cada respuesta se lee hasta 4 MiB; lo que sobra se corta sin aviso.

## Bloqueos y robots.txt

- Los avisos de bloqueo nunca se devuelven como contenido. Se detectan por marcadores de texto
  (`captcha`, `access denied`, `just a moment...`, …) en lo que vería un lector: el título y el texto
  visible de una respuesta HTML (sin scripts, estilos ni atributos), o un Markdown o texto corto.
  Solo cuentan los textos cortos, así que un artículo largo que menciona captchas no se descarta.
  JSON y XML no se revisan.
- La detección es heurística: una página corta que diga, por ejemplo, «just a moment...» sale como
  bloqueada; un `recaptcha` en el `<head>` o un artículo largo que menciona captchas no.
- Una respuesta HTML cuyo texto extraído tiene menos de 200 caracteres se considera casi vacía.
- `robots.txt` sigue RFC 9309: comodines `*` y `$` final, la ruta se compara con su query, un grupo
  `ddg-cli` (sin distinguir mayúsculas) tiene prioridad sobre `*`, los grupos del mismo agente se
  combinan, gana la regla más larga y en empate `Allow`. Un `robots.txt` 4xx no restringe nada;
  5xx, 429 o un host inalcanzable impiden leer el sitio. Se pide antes de cada página, sin caché.
  Si prohíbe la ruta, la página trae `error: disallowed by robots.txt` y el exit es `1`, no `3`.
- 403, 429, 202 y 503 se reportan como bloqueo (exit `3` en `read`), con `Retry-After` si llega.
  Un 429 no escala a navegador.

## Navegadores externos

- Si la página queda bloqueada o casi vacía, se intenta `lightpanda` si está en `PATH`, **tanto en
  `read` como en la búsqueda con `-content` o `-find`**. `lightpanda` pide el HTML renderizado
  (`--dump html`) y lo pasa por el mismo extractor que una página HTTP. Si no está instalado, el
  `error` lo dice y enlaza https://lightpanda.io; sin navegador, una página casi vacía conserva su
  texto corto junto con ese `error`.
- `-camoufox` añade `camoufox-cli` como segundo intento, solo en `read`; su texto se usa tal cual.
- En la búsqueda, las páginas leídas son direcciones que vienen de resultados, así que se bloquean
  las direcciones privadas y de loopback: `lightpanda` recibe `--block-private-networks` y
  `camoufox-cli` no se usa (hace su propia red). `read` con URLs del usuario no aplica ese bloqueo,
  a propósito: puedes leer `localhost`.

## Salida y códigos de salida

- En JSON, `read` devuelve un array de objetos con `url`, `content`, `via`, `error`, `truncated` y
  `blocked`. `via` es `markdown`, `extracted`, `text`, `lightpanda` o `camoufox`. La búsqueda añade
  `index`, `title` y `description` a cada resultado, sin `blocked`: una página bloqueada sale con su
  `error`.
- `-u` no se combina con `-content` ni con `-find` (exit `2`), tampoco en `read`. `read -u URL` también
  es error de uso (exit `2`): `read` imprime el texto de las páginas y `-u` solo imprime URLs de búsqueda.
- Exit en `read`: `0` si al menos una página se leyó (trae `via`) y no está bloqueada, aunque otra
  falle; `3` si ninguna se leyó y alguna estaba bloqueada; `1` en otro caso. Una página en la que
  `-find` no encontró nada, o casi vacía, conserva su `via` y cuenta como leída: el exit es `0` y el
  aviso va en `error`.
- En la búsqueda, el exit depende solo de la búsqueda: con `-content`, cada resultado trae su propio
  `error`.
- `-q` ejecuta las consultas en orden, con una pausa de 0,7 s entre ellas, y deduplica las URLs
  entre consultas salvo con `-no-dedupe`.
