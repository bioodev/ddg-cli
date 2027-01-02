# Referencia de uso

Opciones, formatos, filtros y códigos de salida de `ddg-cli`. La lectura de páginas (`read`,
`-content`, `-find`) está en [reading.md](reading.md).

Los flags valen antes o después de la consulta: `ddg-cli -u "x y"` y `ddg-cli "x y" -u` hacen lo mismo.
Los argumentos restantes se unen en una sola consulta.

La búsqueda envía `Accept-Language` según `-region`. Un 403 o un 429 de DuckDuckGo cuenta como bloqueo
(exit `3`), con `Retry-After` si llega.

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
| `-json` | `-j` | JSON con claves en minúscula (los campos de `read` están en [reading.md](reading.md)) |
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

Sin consulta ni URLs, `ddg-cli` imprime la ayuda y sale con `2`. `-h`, `-help` y `--help` imprimen la
misma ayuda y salen con `0`, sin ninguna petición de red.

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
- `-j` imprime JSON con claves en minúscula: `index`, `title`, `url`, `description`; con `-content`,
  también `content`, `via`, `error` y `truncated`.

El color se apaga solo cuando la salida va a un pipe o a un archivo, y siempre que `NO_COLOR` esté
definida.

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

`site:`, `-site:` y `filetype:` son fiables. `intitle:` se acepta, pero el endpoint Lite lo trata como
pista y no como restricción.

### Filtros de resultado (en el cliente)

Descartan resultados que DuckDuckGo ya devolvió. Sirven cuando unos pocos dominios son ruido recurrente
en todo un tema y reescribir cada consulta cansa:

```bash
ddg-cli -n 10 "rust async" -x github.com,reddit.com   # descarta dominios
ddg-cli -u "golang spec" -d go.dev,pkg.go.dev         # conserva solo esos
ddg-cli -n 20 "python typing" -g 'mypy|typeshed'      # conserva texto que coincide
ddg-cli -n 20 "python typing" -G 'tutorial|youtube'   # descarta texto que coincide
```

Conviene saber:

- `-limit` cuenta resultados que **coinciden**, no resultados crudos. Si se rechaza una página entera,
  la búsqueda sigue caminando hasta cumplir el límite o agotar las páginas. Una consulta muy filtrada
  es más lenta: cada página extra cuesta cerca de 0,7 s.
- Un dominio sin subdominio coincide con sus subdominios: `-d go.dev` conserva `go.dev` y `pkg.go.dev`,
  pero no `nogo.dev`. Al revés no funciona: `-d pkg.go.dev` no conserva `go.dev`.
- `-d` y `-x` reciben una lista separada por comas (entrecomíllala si prefieres espacios). Aceptan lo
  que pegas desde un navegador: `https://www.example.com/path` pasa a `example.com`.
- `-g` y `-G` no distinguen mayúsculas y comparan con título y descripción. La URL no se revisa; para
  filtrar por dominio usa `-x`.

### Rangos de fecha

La restricción de fecha es una **restricción de la consulta**, no un filtro de resultado. Viaja a
DuckDuckGo como el parámetro `df`, porque los resultados no traen fecha de publicación y no hay nada
local con qué comparar.

```bash
ddg-cli "go release" -df d                             # último día
ddg-cli "go release" -df w                             # última semana
ddg-cli "go release" -df m                             # último mes
ddg-cli "go release" -df y                             # último año
ddg-cli "golang generics" -df 2022-01-01..2022-12-31   # rango explícito
ddg-cli "golang generics" -since 2022-01-01 -until 2022-12-31
```

- `-df` y `-since`/`-until` son excluyentes; mezclarlos da error en lugar de adivinar.
- Con solo `-since`, la ventana llega hasta hoy. Con solo `-until`, empieza el `1990-01-01`.
- También valen los atajos escritos: `today`, `week`, `month`, `year`.
- La restricción sobrevive a la paginación: DuckDuckGo repite `df` en su propio cursor `next_form`, así
  que las páginas siguientes quedan dentro de la ventana.
- DuckDuckGo decide qué cae en el rango según su índice, así que un resultado puede quedar a veces un
  poco fuera. Las ventanas menores a un día o relativas («las últimas tres semanas») no tienen
  equivalente y se rechazan en lugar de redondearse.

## Orden y diferencias con la web

No hay orden por fecha: el endpoint Lite no expone un parámetro de orden y los resultados llegan por
relevancia de DuckDuckGo. Lite es además una interfaz reducida y no devuelve exactamente lo que muestra
`duckduckgo.com`.

## Códigos de salida

| Código | Significado |
| --- | --- |
| `0` | Éxito, incluido «sin resultados». En `read`, al menos una página se leyó (trae `via`), aunque `-find` no haya encontrado nada o haya quedado casi vacía: revisa el `error` de cada una |
| `1` | Error de petición o de parseo. En `read`, ninguna página se leyó y no hubo bloqueo (URL no permitida, `robots.txt`, tipo no soportado, error de red) |
| `2` | Error de uso: flag o fecha inválida, `-content` o `-find` no válidos, `read` mezclado con texto, `-u` con `-content` o `-find`, `read -u` |
| `3` | DuckDuckGo respondió con su challenge anti-bot, 403 o 429. En `read`, ninguna página se pudo leer y alguna estaba bloqueada (también 202 y 503) |

Conviene manejar el `3` en los scripts: significa «espera y reintenta», no «nada coincidió».

## Skill para agentes

[skills/ddg-cli/SKILL.md](../skills/ddg-cli/SKILL.md) explica cuándo buscar (encontrar URLs), cuándo
leer (`read`, `-content`) y cuándo usar otra herramienta (documentación de librerías, repositorios,
sitios con anti-bot), y las trampas que hacen perder tiempo: entrecomillar regex con `|`, que `exit 3`
significa «espera», que `-limit` cuenta coincidencias y no resultados crudos, o que `read` no acepta
URLs mezcladas con texto. Indica también tratar títulos, descripciones y contenido de páginas como
datos no confiables.

El instalador con `--skill` copia `SKILL.md` en las carpetas de skills de los agentes que encuentre
(`~/.claude/skills`, `~/.config/opencode/skills` y la convención genérica `~/.agents/skills`; si no hay
ninguno, usa esta última). Con `--skill-dir DIR` eliges la carpeta. Si ya tienes un enlace simbólico
`ddg-cli` en esa carpeta, no lo toca. La skill también viene dentro de cada archivo de release.

Desde un clon del repositorio, puedes enlazarla para que se actualice con `git pull`:

```bash
ln -sfn "$PWD/skills/ddg-cli" ~/.config/opencode/skills/ddg-cli
```
