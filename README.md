<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo-dark.svg">
    <img src="docs/assets/logo.svg" alt="ddg-cli" width="320">
  </picture>
</h1>

**Busca, filtra, lee. Sin abrir el navegador.**

DuckDuckGo desde la terminal: un binario estático en Go, sin API key y con salida que encaja en un pipe. Busca, filtra por dominio, texto o fecha, devuelve texto, URLs sueltas, markdown o JSON, y lee el contenido de las páginas como Markdown. Sirve a quien trabaja en shell y a los agentes de IA que necesitan encontrar URLs y leer lo que hay en ellas.

[![CI](https://github.com/bioodev/ddg-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/bioodev/ddg-cli/actions/workflows/ci.yml)
[![Licencia: Apache-2.0](https://img.shields.io/badge/licencia-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/github/go-mod/go-version/bioodev/ddg-cli)](go.mod)
[![Release](https://img.shields.io/github/v/release/bioodev/ddg-cli)](https://github.com/bioodev/ddg-cli/releases)

**Descargas:** [GitHub Releases](https://github.com/bioodev/ddg-cli/releases)

Es un fork de [kr4phy/ddg-cli](https://github.com/kr4phy/ddg-cli). Conserva su diseño y corrige lo que estorbaba en el uso diario; ver [Diferencias del fork](#diferencias-del-fork).

## Uso rápido

```bash
$ ddg-cli -n 2 "helm kubernetes"

1.	Helm - The package manager for Kubernetes
	URL: https://helm.sh/
	Description: Helm is a tool for managing Kubernetes applications with charts, which are easy to create, version, share, and publish. ...

2.	Quickstart Guide - Helm
	URL: https://helm.sh/docs/intro/quickstart/
	Description: Learn how to use Helm, a tool that simplifies the installation and management of Kubernetes applications. ...
```

```bash
$ ddg-cli -u "kubernetes helm" | head -3
https://helm.sh/
https://helm.sh/docs/intro/install/
https://github.com/helm/helm
```

La idea completa: una consulta entra, salen enlaces, sin nada en medio.

## Qué hace

- Busca en DuckDuckGo Lite y camina varias páginas hasta cumplir `-limit`.
- Filtra por dominio (`-d`, `-x`), por regex sobre título y descripción (`-g`, `-G`) y por fecha (`-df`, `-since`, `-until`).
- Formatos: texto, mínimo (`-m`), URLs (`-u`), markdown (`-md`) y JSON (`-j`).
- Lee páginas (`read`) y añade su contenido a los resultados (`-content`), sin IA: ver [Lectura de contenido](#lectura-de-contenido).
- Falla con claridad cuando DuckDuckGo responde con su challenge anti-bot, o con 403 o 429 (exit `3`).
- Los flags funcionan antes o después de la consulta.

## Arquitectura

![Arquitectura de ddg-cli](docs/img/arquitectura.svg)

El diagrama se genera con [Trama](https://github.com/bioodev/trama) desde [docs/arquitectura.trama](docs/arquitectura.trama). Más detalle en [docs/architecture.md](docs/architecture.md).

## Cómo funciona una búsqueda

![Flujo de una búsqueda](docs/img/flujo-busqueda.svg)

El diagrama se genera con [Trama](https://github.com/bioodev/trama) desde [docs/flujo-busqueda.trama](docs/flujo-busqueda.trama).

La primera página es un `GET` a Lite. Las siguientes son un `POST` con los campos ocultos del `next_form` (ver [Cómo funciona la paginación](#cómo-funciona-la-paginación)).

## Requisitos

- Para usar un binario publicado: nada más.
- Para compilar: Go 1.26.2 o superior.

## Instalación

### Instalador (recomendado, Linux y macOS)

```bash
curl -fsSL https://raw.githubusercontent.com/bioodev/ddg-cli/main/install.sh | bash
```

[`install.sh`](install.sh) detecta tu sistema y arquitectura, descarga la última release de
[GitHub Releases](https://github.com/bioodev/ddg-cli/releases), **verifica la suma SHA-256** con
`SHA256SUMS` e instala el binario en `~/.local/bin` sin `sudo`. Opciones:

```bash
# también la skill para agentes (ver «Como skill para agentes»)
curl -fsSL https://raw.githubusercontent.com/bioodev/ddg-cli/main/install.sh | bash -s -- --skill

# versión fija y carpeta de destino propia
curl -fsSL https://raw.githubusercontent.com/bioodev/ddg-cli/main/install.sh | DDG_CLI_VERSION=v0.8.0 INSTALL_DIR="$HOME/bin" bash
```

Si prefieres revisar el script antes de ejecutarlo:

```bash
curl -fsSLO https://raw.githubusercontent.com/bioodev/ddg-cli/main/install.sh
less install.sh
bash install.sh
```

### Descarga manual

Los binarios para Linux, macOS y Windows (amd64 y arm64) se publican en
[GitHub Releases](https://github.com/bioodev/ddg-cli/releases), con un archivo `SHA256SUMS`.

```bash
VERSION=v0.8.0            # la última está en la página de releases
PLATFORM=linux-amd64      # linux|darwin - amd64|arm64
BASE=https://github.com/bioodev/ddg-cli/releases/download/$VERSION

curl -fsSLO "$BASE/ddg-cli-$VERSION-$PLATFORM.tar.gz"
curl -fsSLO "$BASE/SHA256SUMS"
sha256sum -c SHA256SUMS --ignore-missing   # en macOS: shasum -a 256 -c SHA256SUMS --ignore-missing

tar -xzf "ddg-cli-$VERSION-$PLATFORM.tar.gz"
install -m 755 "ddg-cli-$VERSION-$PLATFORM/ddg-cli" ~/.local/bin/ddg-cli
ddg-cli -version
```

En Windows descarga el `.zip` de `windows-amd64` o `windows-arm64` y descomprímelo; contiene
`ddg-cli.exe`.

### Con go install

```bash
go install github.com/bioodev/ddg-cli@latest
```

### Desde el código

```bash
git clone https://github.com/bioodev/ddg-cli
cd ddg-cli
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o ddg-cli .
install -m 755 ddg-cli ~/.local/bin/ddg-cli
```

## Como skill para agentes

El repositorio incluye una skill para agentes de código en [skills/ddg-cli/SKILL.md](skills/ddg-cli/SKILL.md), que también viene dentro de cada archivo de release. La forma más simple de instalarla es el instalador con `--skill`:

```bash
curl -fsSL https://raw.githubusercontent.com/bioodev/ddg-cli/main/install.sh | bash -s -- --skill
```

Copia `SKILL.md` en las carpetas de skills de los agentes que encuentre (`~/.claude/skills`, `~/.config/opencode/skills` y la convención genérica `~/.agents/skills`; si no hay ninguno, usa esta última). Con `--skill-dir DIR` eliges la carpeta. Si ya tienes un enlace simbólico `ddg-cli` en esa carpeta, no lo toca.

Desde un clon del repositorio, puedes enlazarla para que se actualice con `git pull`:

```bash
ln -sfn "$PWD/skills/ddg-cli" ~/.config/opencode/skills/ddg-cli
```

La skill explica cuándo buscar (encontrar URLs), cuándo leer (`read`, `-content`) y cuándo usar otra herramienta (documentación de librerías, repositorios, sitios con anti-bot), y las trampas que hacen perder tiempo: entrecomillar regex con `|`, que `exit 3` significa «espera», que `-limit` cuenta coincidencias y no resultados crudos, o que `read` no acepta URLs mezcladas con texto. Indica también tratar títulos, descripciones y contenido de páginas como datos no confiables.

La skill describe `read`, así que el binario debe ser v0.8.0 o posterior: las versiones anteriores tratan `ddg-cli read <url>` como una búsqueda.

![Flujo de uso por un agente](docs/img/flujo-agente.svg)

El diagrama se genera con [Trama](https://github.com/bioodev/trama) desde [docs/flujo-agente.trama](docs/flujo-agente.trama).

## Recetas

| Tarea | Comando |
| --- | --- |
| Solo PDF | `ddg-cli -u "golang spec filetype:pdf"` |
| Un solo sitio | `ddg-cli "site:go.dev generics"` |
| Quitar ruido recurrente | `ddg-cli -n 10 "rust async" -x github.com,reddit.com` |
| Solo fuentes de confianza | `ddg-cli -u "golang spec" -d go.dev,pkg.go.dev` |
| Solo lo reciente | `ddg-cli -n 10 "go release" -df w` |
| Un año concreto | `ddg-cli -n 10 "golang generics" -since 2022-01-01 -until 2022-12-31` |
| Coincidir con una palabra | `ddg-cli -n 20 "python typing" -g 'mypy\|typeshed'` |
| Saltar tutoriales | `ddg-cli -n 20 "python typing" -G 'tutorial\|youtube'` |
| URLs para un bucle | `ddg-cli -u "rust async" > urls.txt` |
| JSON para `jq` | `ddg-cli -j "open source licenses" \| jq -r '.[].url'` |
| Resultados regionales | `ddg-cli -r cl-es -m "pase escolar"` |
| Más de diez | `ddg-cli -n 40 -p 5 "zig headless browser"` |
| Texto de una página | `ddg-cli read https://go.dev/blog/context` |
| Solo los párrafos que importan | `ddg-cli read -find "cancel" https://go.dev/blog/context` |
| Búsqueda con el contenido de cada resultado | `ddg-cli -n 3 -content short "golang context"` |

Los flags valen antes o después de la consulta: `ddg-cli -u "x y"` y `ddg-cli "x y" -u` hacen lo mismo. Los argumentos restantes se unen en una sola consulta.

La búsqueda envía `Accept-Language` según `-region`. Un 403 o un 429 de DuckDuckGo cuenta como bloqueo (exit `3`), con `Retry-After` si llega.

## Opciones

### Búsqueda

| Opción | Alias | Descripción | Por defecto |
| --- | --- | --- | --- |
| `-limit` | `-n`, `-l` | Máximo de resultados | `10` |
| `-pages` | `-p` | Máximo de páginas a recorrer (10 resultados cada una) | `10` |
| `-region` | `-r`, `-kl` | Región de DuckDuckGo (`wt-wt`, `us-en`, `cl-es`, …) | `wt-wt` |
| `-safe-search` | `-kp` | `1` activa, `-1` moderada, `-2` desactiva | `-1` |
| `-timeout` | | Timeout HTTP, en segundos | `15` |

### Salida

| Opción | Alias | Descripción |
| --- | --- | --- |
| `-minimal-output` | `-m` | Solo título y URL |
| `-urls` | `-u` | URLs sueltas, una por línea |
| `-markdown` | `-md` | Lista en markdown |
| `-json` | `-j` | JSON con claves en minúscula (ver [Lectura de contenido](#lectura-de-contenido) para los campos de `read`) |
| `-no-color` | | Desactiva el color ANSI |

### Filtros

| Opción | Alias | Descripción |
| --- | --- | --- |
| `-d` | `-only-domain` | Conserva solo estos dominios |
| `-x` | `-exclude-domain` | Descarta estos dominios |
| `-g` | `-grep` | Conserva resultados cuyo título o descripción coincida con una regex |
| `-G` | `-exclude-grep` | Descarta resultados cuyo título o descripción coincida con una regex |
| `-df` | `-date` | `d`, `w`, `m`, `y` o `YYYY-MM-DD..YYYY-MM-DD` |
| `-since` | | Fecha más antigua, `YYYY-MM-DD` |
| `-until` | | Fecha más reciente, `YYYY-MM-DD` |
| `-no-dedupe` | | Conserva URLs duplicadas |

### Lectura y consultas

| Opción | Descripción | Por defecto |
| --- | --- | --- |
| `-content` | Lee cada resultado (o cada URL de `read`): `short` (~800 caracteres), `long` (~4.000) o `full` (sin límite) | `short` en `read`; apagado en la búsqueda |
| `-find` | Conserva solo los párrafos que coinciden con una regex (sin distinguir mayúsculas) | apagado |
| `-camoufox` | Añade `camoufox-cli` como segundo navegador, solo en `read` | apagado |
| `-q` | Consulta adicional; se puede repetir | |
| `-version` | Muestra la versión (`-v`) | |

Sin consulta ni URLs, `ddg-cli` imprime esta lista y sale con `2`. `-h`, `-help` y `--help` imprimen la misma ayuda y salen con `0`, sin ninguna petición de red.

## Lectura de contenido

```bash
ddg-cli read https://go.dev/blog/context                       # ~800 caracteres
ddg-cli read -content full https://go.dev/blog/context         # sin límite
ddg-cli read -find "cancel" https://go.dev/blog/context        # solo párrafos que coinciden
ddg-cli read -j https://go.dev/blog/context https://go.dev/doc/ | jq '.[] | {url, via, error}'
ddg-cli -n 3 -content short "golang context"                   # búsqueda + contenido en anexo
ddg-cli -n 3 -find "cancel" -j "golang context" | jq '.[] | {url, via, error}'
ddg-cli -q "golang context" -q "go cancel" -n 5 -u             # varias consultas
```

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
- Los avisos de bloqueo nunca se devuelven como contenido. Se detectan por marcadores de texto
  (`captcha`, `access denied`, `just a moment...`, …) en lo que vería un lector: el título y el texto
  visible de una respuesta HTML (sin scripts, estilos ni atributos), o un Markdown o texto corto.
  Solo cuentan los textos cortos, así que un artículo largo que menciona captchas no se descarta.
  JSON y XML no se revisan.
- Una respuesta HTML cuyo texto extraído tiene menos de 200 caracteres se considera casi vacía.
- `robots.txt` sigue RFC 9309: comodines `*` y `$` final, la ruta se compara con su query, un grupo
  `ddg-cli` (sin distinguir mayúsculas) tiene prioridad sobre `*`, los grupos del mismo agente se
  combinan, gana la regla más larga y en empate `Allow`. Un `robots.txt` 4xx no restringe nada;
  5xx, 429 o un host inalcanzable impiden leer el sitio. Se pide antes de cada página, sin caché.
  Si prohíbe la ruta, la página trae `error: disallowed by robots.txt` y el exit es `1`, no `3`.
- 403, 429, 202 y 503 se reportan como bloqueo (exit `3` en `read`), con `Retry-After` si llega.
  Un 429 no escala a navegador.
- Si la página queda bloqueada o casi vacía, se intenta `lightpanda` si está en `PATH`. `lightpanda`
  pide el HTML renderizado (`--dump html`) y lo pasa por el mismo extractor que una página HTTP. Si
  no está instalado, el `error` lo dice y enlaza https://lightpanda.io; sin navegador, una página
  casi vacía conserva su texto corto junto con ese `error`. `-camoufox` añade `camoufox-cli` como
  segundo intento; su texto se usa tal cual. Ambos solo corren en `read`, nunca en la búsqueda, y
  `camoufox-cli` no corre sin `-camoufox`.
- En la búsqueda, las páginas leídas son direcciones que vienen de resultados, así que se bloquean
  las direcciones privadas y de loopback: `lightpanda` recibe `--block-private-networks` y
  `camoufox-cli` no se usa (hace su propia red). `read` con URLs del usuario no aplica ese bloqueo,
  a propósito: puedes leer `localhost`.
- `-timeout` vale para cada petición HTTP, incluida la de `robots.txt`; un navegador externo tiene
  45 segundos. Cada petición envía `User-Agent: ddg-cli (+https://github.com/bioodev/ddg-cli)`.
- Cada respuesta se lee hasta 4 MiB; lo que sobra se corta sin aviso.
- Con `-content`, la búsqueda lee cada resultado (hasta `-limit`), hasta cuatro páginas a la vez.
- En JSON, `read` devuelve un array de objetos con `url`, `content`, `via`, `error`, `truncated` y
  `blocked`. `via` es `markdown`, `extracted`, `text`, `lightpanda` o `camoufox`. La búsqueda añade
  `index`, `title` y `description` a cada resultado, sin `blocked`: una página bloqueada sale con su
  `error`.
- `-u` no se combina con `-content` ni con `-find` (exit `2`), tampoco en `read`. `read -u URL` también
  es error de uso (exit `2`): `read` imprime el texto de las páginas y `-u` solo imprime URLs de búsqueda.
- Exit en `read`: `0` si al menos una página dio contenido (`via`), aunque otra falle o una lleve un
  aviso; `3` si ninguna se leyó y alguna estaba bloqueada; `1` en otro caso. En la búsqueda, el exit
  depende solo de la búsqueda: con `-content`, cada resultado trae su propio `error`.
- `-q` ejecuta las consultas en orden, con una pausa de 0,7 s entre ellas, y deduplica las URLs
  entre consultas salvo con `-no-dedupe`.

## Formatos de salida

La forma por defecto, con color solo cuando stdout es una terminal:

```
1.	Helm
	URL: https://helm.sh/
	Description: Helm is a tool for managing Kubernetes applications ...
```

- `-m` quita la descripción.
- `-u` imprime una URL por línea, para pipelines.
- `-md` imprime una lista numerada en markdown.
- `-j` imprime JSON con claves en minúscula: `index`, `title`, `url`, `description`; con `-content`, también `content`, `via`, `error` y `truncated`.

El color se apaga solo cuando la salida va a un pipe o a un archivo, y siempre que `NO_COLOR` esté definida.

## Filtros

Hay dos cosas distintas y se combinan.

### Operadores de la consulta (en el servidor)

DuckDuckGo los entiende por sí mismo, así que no cuestan nada en local:

```bash
ddg-cli "site:go.dev generics"            # un solo sitio
ddg-cli "rust async -site:github.com"     # excluir un sitio
ddg-cli "golang spec filetype:pdf"        # solo PDF
ddg-cli '"garbage collector" go'          # frase exacta
```

`site:`, `-site:` y `filetype:` son fiables. `intitle:` se acepta, pero el endpoint Lite lo trata como pista y no como restricción.

### Filtros de resultado (en el cliente)

Descartan resultados que DuckDuckGo ya devolvió. Sirven cuando unos pocos dominios son ruido recurrente en todo un tema y reescribir cada consulta cansa:

```bash
ddg-cli -n 10 "rust async" -x github.com,reddit.com   # descarta dominios
ddg-cli -u "golang spec" -d go.dev,pkg.go.dev         # conserva solo esos
ddg-cli -n 20 "python typing" -g 'mypy|typeshed'      # conserva texto que coincide
ddg-cli -n 20 "python typing" -G 'tutorial|youtube'   # descarta texto que coincide
```

Conviene saber:

- `-limit` cuenta resultados que **coinciden**, no resultados crudos. Si se rechaza una página entera, la búsqueda sigue caminando hasta cumplir el límite o agotar las páginas. Una consulta muy filtrada es más lenta: cada página extra cuesta cerca de 0,7 s.
- Un dominio sin subdominio coincide con sus subdominios: `-d go.dev` conserva `go.dev` y `pkg.go.dev`, pero no `nogo.dev`. Al revés no funciona: `-d pkg.go.dev` no conserva `go.dev`.
- `-d` y `-x` reciben una lista separada por comas (entrecomíllala si prefieres espacios). Aceptan lo que pegas desde un navegador: `https://www.example.com/path` pasa a `example.com`.
- `-g` y `-G` no distinguen mayúsculas y comparan con título y descripción. La URL no se revisa; para filtrar por dominio usa `-x`.

### Rangos de fecha

La restricción de fecha es una **restricción de la consulta**, no un filtro de resultado. Viaja a DuckDuckGo como el parámetro `df`, porque los resultados no traen fecha de publicación y no hay nada local con qué comparar.

```bash
ddg-cli "go release" -df d                             # último día
ddg-cli "go release" -df w                             # última semana
ddg-cli "go release" -df m                             # último mes
ddg-cli "go release" -df y                             # último año
ddg-cli "golang generics" -df 2022-01-01..2022-12-31   # rango explícito
ddg-cli "golang generics" -since 2022-01-01 -until 2022-12-31
```

- `-df` y `-since`/`-until` son excluyentes; mezclarlos da error en lugar de adivinar.
- `-since` solo llega hasta hoy. `-until` solo empieza el `1990-01-01`.
- También valen los atajos escritos: `today`, `week`, `month`, `year`.
- La restricción sobrevive a la paginación: DuckDuckGo repite `df` en su propio cursor `next_form`, así que las páginas siguientes quedan dentro de la ventana.

## Códigos de salida

| Código | Significado |
| --- | --- |
| `0` | Éxito, incluido «sin resultados». En `read`, al menos una página dio contenido: revisa el `error` de cada una |
| `1` | Error de petición o de parseo. En `read`, ninguna página se leyó y no hubo bloqueo (URL no permitida, `robots.txt`, tipo no soportado, error de red) |
| `2` | Error de uso: flag o fecha inválida, `-content` o `-find` no válidos, `read` mezclado con texto, `-u` con `-content` o `-find`, `read -u` |
| `3` | DuckDuckGo respondió con su challenge anti-bot, 403 o 429. En `read`, ninguna página se pudo leer y alguna estaba bloqueada (también 202 y 503) |

Conviene manejar el `3` en los scripts: significa «espera y reintenta», no «nada coincidió».

## Límites

- **Hace scraping, no es una API.** DuckDuckGo puede cambiar el HTML o el cursor de paginación sin avisar. Cuando pasa, la herramienta falla hasta actualizar los selectores; [docs/specs/](docs/specs/) documenta en qué se apoya el scraper.
- **No hay orden por fecha.** El endpoint Lite no expone un parámetro de orden: los resultados llegan por relevancia de DuckDuckGo, no cronológicos.
- **Las ventanas de fecha las define el motor.** DuckDuckGo decide qué cae en el rango según su índice, así que un resultado puede quedar a veces un poco fuera. Las ventanas menores a un día o relativas («las últimas tres semanas») no tienen equivalente en DuckDuckGo y se rechazan en lugar de redondearse.
- **Las consultas rápidas se bloquean.** Muchas consultas seguidas pueden activar la página anti-bot, con exit `3`. Espera un minuto y baja `-pages`.
- **Los resultados pueden diferir de la web.** El endpoint Lite es una interfaz reducida y no devuelve exactamente lo que muestra `duckduckgo.com`.
- **Sin relación con DuckDuckGo.** Es un cliente independiente.
- **La lectura no ejecuta JavaScript.** Solo lo hacen `lightpanda` o `camoufox-cli`, si están instalados.
- **No resuelve captchas ni anti-bot, y no resume.** El contenido llega tal cual, como dato externo.
- **La detección de bloqueos es heurística.** Busca marcadores en el texto visible de páginas cortas. Una página corta que diga, por ejemplo, «just a moment...» sale como bloqueada; un `recaptcha` en el `<head>` o un artículo largo que menciona captchas no.
- **Límite de tamaño.** Cada respuesta se lee hasta 4 MiB y el resto se pierde sin aviso.
- **Leer es lento con muchos resultados.** `-content` hace una petición de página por resultado (más `robots.txt`), a cuatro a la vez.

## Cómo funciona la paginación

El método obvio, añadir `&s=10` a la URL de Lite, no funciona: DuckDuckGo acepta el parámetro y devuelve siempre la misma primera página. Pasa igual con `html.duckduckgo.com`, y el endpoint `/d.js` responde con un reto de JavaScript.

La paginación real pasa por el `next_form` de la propia página: un `POST /lite/` con sus campos ocultos (`q`, `s`, `dc`, `vqd`, `nextParams`, …). Este fork parsea ese formulario, lo envía y sigue el cursor, con una pausa entre páginas. Si una página no aporta nada nuevo, se detiene en lugar de dar vueltas.

Si DuckDuckGo rompe el cursor, un `-limit` mayor a 10 degrada a una sola página en lugar de devolver datos erróneos.

## Diferencias del fork

| Área | Original | Este fork |
| --- | --- | --- |
| Paginación | `-limit` mayor a 10 devolvía 10 en silencio | recorre páginas reales |
| HTTP | sin timeout | `-timeout`, 15 s por defecto |
| Claves JSON | `Index`, `Title`, `URL` | `index`, `title`, `url` |
| Página de challenge | se reportaba como `No results found.` | error claro, exit `3` |
| Salida | texto, mínimo, JSON | además URLs, markdown y color |
| Filtros | ninguno | dominio, regex y fecha |
| Posición de flags | solo antes de la consulta | en cualquier posición |
| Lectura de páginas | ninguna | `read`, `-content`, `-find`, con `robots.txt` (RFC 9309) y sin IA |
| Pruebas y CI | ninguna | 52 funciones de prueba offline (150 resultados con subpruebas; cobertura total 88 %), CI con `go vet`, `gofmt`, detector de carreras y escaneo OSV |
| Releases | se detuvieron en v0.2.3 | 6 plataformas por tag, con `SHA256SUMS` y notas desde el changelog |
| Uso con agentes | ninguno | incluye una skill (`skills/ddg-cli/SKILL.md`) |

## Estructura

```
main.go                    punto de entrada (go install apunta aquí)
internal/
  cli/                     flags, formatos de salida, color, versión, códigos de salida y `read`
  read/                    lectura de páginas: descarga, robots.txt, extracción y navegadores externos
  search/                  peticiones, paginación, parser HTML, filtros y fechas
    testdata/              páginas reales de DuckDuckGo Lite para las pruebas
skills/ddg-cli/            skill para agentes
docs/                      contexto, arquitectura, ADR, identidad, diagramas
  specs/                   investigación de endpoints (viene del original)
install.sh                 instalador para Linux y macOS
Makefile                   build, pruebas, cobertura y lint
.github/                   CI, OSV-Scanner, releases, Dependabot y plantillas
```

## Desarrollo

```bash
make                  # lint + pruebas + build en bin/ddg-cli
make lint             # go vet y gofmt
make cover            # cobertura por paquete
go run . -n 5 "alguna consulta"
```

Cómo proponer cambios: [CONTRIBUTING.md](CONTRIBUTING.md). Vulnerabilidades: [SECURITY.md](SECURITY.md).

## Pruebas

```bash
make test             # sin red
make race             # con detector de carreras
```

Las pruebas cubren el parser HTML, el cursor de paginación, la detección anti-bot (exit `3`), los filtros de dominio, regex y fecha, todos los formatos de salida, el parseo de flags en cualquier posición, la lectura de páginas (`read`, `-find`, bloqueos, robots.txt según RFC 9309, escalado a navegadores). Corren contra páginas de DuckDuckGo Lite guardadas en `internal/search/testdata/` y servidores locales falsos, así que nunca consultan DuckDuckGo ni los sitios que se leen. La CI las ejecuta junto con `go vet`, `gofmt` y un escaneo de dependencias con OSV en cada push y pull request. Las notas de cada versión están en [CHANGELOG.md](CHANGELOG.md).

Las reglas que mantienen honesto al scraper están en [AGENTS.md](AGENTS.md); las decisiones detrás del fork, en [docs/](docs/README.md).

## Autoría

Fork mantenido por Enrique Fernández Mora ([@bioodev](https://github.com/bioodev)), construido con agentes de IA. Proyecto original de [kr4phy](https://github.com/kr4phy/ddg-cli), sin cambios desde junio de 2026; este fork sigue su desarrollo de forma independiente.

## Licencia

Apache License 2.0. Ver [LICENSE](LICENSE). Es un fork mejorado del proyecto original de kr4phy: el original era GPL-3.0 hasta v0.2.3 y pasó a Apache-2.0 el 2026-06-03; este fork sigue la licencia vigente del original.

## Agradecimientos

Basado en [kr4phy/ddg-cli](https://github.com/kr4phy/ddg-cli). La investigación de endpoints en `docs/specs/` viene del original.
