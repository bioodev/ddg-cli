<div align="center">

<h1>
  <img src="docs/assets/logo-card.svg" alt="ddg-cli" width="346">
</h1>

<p><b>Busca, filtra, lee. Sin abrir el navegador.</b></p>

<p>DuckDuckGo desde la terminal,<br>para quien trabaja en shell y para agentes de IA.</p>

<p>
  <a href="https://github.com/bioodev/ddg-cli/actions/workflows/ci.yml"><img src="https://github.com/bioodev/ddg-cli/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/bioodev/ddg-cli/releases"><img src="https://img.shields.io/github/v/release/bioodev/ddg-cli" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/licencia-Apache--2.0-blue.svg" alt="Licencia: Apache-2.0"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/bioodev/ddg-cli" alt="Go"></a>
</p>

<p>
  <a href="#uso-rápido">Uso</a> ·
  <a href="#instalación">Instalación</a> ·
  <a href="docs/README.md">Documentación</a> ·
  <a href="CHANGELOG.md">Cambios</a>
</p>

<p><img src="docs/img/loop.gif" alt="Animación: un agente de IA busca con ddg-cli, recibe JSON y ve el error cuando una página lo bloquea (recreación)" width="560"></p>

</div>

DuckDuckGo desde la terminal: un binario estático en Go, sin API key y con salida que encaja en un pipe. Busca, filtra por dominio, texto o fecha, devuelve texto, URLs sueltas, markdown o JSON, y lee el contenido de las páginas como Markdown. Sirve a quien trabaja en shell y a los agentes de IA que necesitan encontrar URLs y leer lo que hay en ellas.

**Descargas:** [GitHub Releases](https://github.com/bioodev/ddg-cli/releases)

Es un fork de [kr4phy/ddg-cli](https://github.com/kr4phy/ddg-cli) que conserva su diseño y corrige lo que estorbaba en el uso diario; ver las [diferencias](docs/fork.md).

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

## Qué hace

- Busca en DuckDuckGo Lite y camina varias páginas hasta cumplir `-limit`.
- Filtra por dominio (`-d`, `-x`), por regex sobre título y descripción (`-g`, `-G`) y por fecha (`-df`, `-since`, `-until`).
- Formatos: texto, mínimo (`-m`), URLs (`-u`), markdown (`-md`) y JSON (`-j`).
- Lee páginas (`read`) y añade su contenido a los resultados (`-content`), sin IA: ver [lectura de contenido](docs/reading.md).
- Falla con claridad cuando DuckDuckGo responde con su challenge anti-bot, o con 403 o 429 (exit `3`).
- Los flags funcionan antes o después de la consulta.

## Instalación

Los binarios publicados no necesitan nada más. Para compilar hace falta Go 1.26.2 o superior.

### Instalador (recomendado, Linux y macOS)

```bash
curl -fsSL https://raw.githubusercontent.com/bioodev/ddg-cli/main/install.sh | bash
```

[`install.sh`](install.sh) descarga la última release, **verifica la suma SHA-256** e instala el binario en `~/.local/bin` sin `sudo`.

```bash
# versión fija y carpeta de destino propia
curl -fsSL https://raw.githubusercontent.com/bioodev/ddg-cli/main/install.sh | DDG_CLI_VERSION=v0.8.0 INSTALL_DIR="$HOME/bin" bash

# revisar el script antes de ejecutarlo
curl -fsSLO https://raw.githubusercontent.com/bioodev/ddg-cli/main/install.sh
less install.sh
bash install.sh
```

### Descarga manual

Los binarios para Linux, macOS y Windows (amd64 y arm64) están en [GitHub Releases](https://github.com/bioodev/ddg-cli/releases), con un archivo `SHA256SUMS`.

```bash
VERSION=v0.8.0            # la última está en la página de releases
PLATFORM=linux-amd64      # linux|darwin - amd64|arm64
BASE=https://github.com/bioodev/ddg-cli/releases/download/$VERSION

curl -fsSLO "$BASE/ddg-cli-$VERSION-$PLATFORM.tar.gz"
curl -fsSLO "$BASE/SHA256SUMS"
sha256sum -c SHA256SUMS --ignore-missing   # en macOS: shasum -a 256 -c SHA256SUMS --ignore-missing

tar -xzf "ddg-cli-$VERSION-$PLATFORM.tar.gz"
mkdir -p ~/.local/bin
install -m 755 "ddg-cli-$VERSION-$PLATFORM/ddg-cli" ~/.local/bin/ddg-cli
ddg-cli -version
```

En Windows descarga el `.zip` de `windows-amd64` o `windows-arm64` y descomprímelo; contiene `ddg-cli.exe`.

### Con go install o desde el código

```bash
go install github.com/bioodev/ddg-cli@latest
```

```bash
git clone https://github.com/bioodev/ddg-cli
cd ddg-cli
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o ddg-cli .
mkdir -p ~/.local/bin
install -m 755 ddg-cli ~/.local/bin/ddg-cli
```

## Como skill para agentes

El repositorio incluye una [skill para agentes de código](skills/ddg-cli/SKILL.md). El instalador la copia en las carpetas de skills que encuentre:

```bash
curl -fsSL https://raw.githubusercontent.com/bioodev/ddg-cli/main/install.sh | bash -s -- --skill
```

Necesita el binario v0.8.0 o posterior: las versiones anteriores tratan `ddg-cli read <url>` como una búsqueda. Carpetas de destino, enlace desde un clon y contenido de la skill: [docs/usage.md](docs/usage.md#skill-para-agentes).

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
| Varias consultas en una llamada | `ddg-cli -u -q "golang context" -q "go cancel"` |
| Más de diez | `ddg-cli -n 40 -p 5 "zig headless browser"` |
| Texto de una página | `ddg-cli read https://go.dev/blog/context` |
| Solo los párrafos que importan | `ddg-cli read -find "cancel" https://go.dev/blog/context` |
| Búsqueda con el contenido de cada resultado | `ddg-cli -n 3 -content short "golang context"` |

Todas las opciones, formatos y filtros están en la [referencia de uso](docs/usage.md).

## Códigos de salida

| Código | Significado |
| --- | --- |
| `0` | Éxito, incluido «sin resultados». En `read`, al menos una página se leyó: revisa el `error` de cada una |
| `1` | Error de petición o de parseo |
| `2` | Error de uso |
| `3` | Bloqueo (challenge anti-bot, 403 o 429): espera y reintenta, no significa que nada coincidió |

El detalle, incluido `read`, está en [docs/usage.md](docs/usage.md#códigos-de-salida).

## Arquitectura

![Arquitectura de ddg-cli](docs/img/arquitectura.svg)

Componentes, flujos y paginación en [docs/architecture.md](docs/architecture.md).

## Límites

- **Hace scraping, no es una API.** Si DuckDuckGo cambia el HTML o el cursor de paginación, la herramienta falla hasta actualizar los selectores.
- **Las consultas rápidas se bloquean** (exit `3`). Espera un minuto y baja `-pages`.
- **No hay orden por fecha**, y los resultados pueden diferir de los de `duckduckgo.com`.
- **La lectura no ejecuta JavaScript por sí sola.** Si `lightpanda` está instalado, se usa en páginas bloqueadas o casi vacías, también al buscar con `-content` o `-find`.
- **No resuelve captchas y no resume.** El contenido llega como dato externo no confiable.
- **La detección de bloqueos es heurística**, y cada respuesta se corta en 4 MiB sin aviso.
- **Sin relación con DuckDuckGo.** Es un cliente independiente.

## Desarrollo

```bash
make                  # lint + pruebas + build en bin/ddg-cli
make test             # pruebas, sin red
make race             # con detector de carreras
go run . -n 5 "alguna consulta"
```

Cómo proponer cambios: [CONTRIBUTING.md](CONTRIBUTING.md). Vulnerabilidades: [SECURITY.md](SECURITY.md). Versiones: [CHANGELOG.md](CHANGELOG.md). Más documentación: [docs/](docs/README.md).

## Autoría y licencia

Fork mantenido por Enrique Fernández Mora ([@bioodev](https://github.com/bioodev)), construido con agentes de IA. Proyecto original de [kr4phy](https://github.com/kr4phy/ddg-cli), sin cambios desde junio de 2026; este fork sigue su desarrollo de forma independiente. La investigación de endpoints en [docs/specs/](docs/specs/) viene del original.

[Apache License 2.0](LICENSE). El original era GPL-3.0 hasta v0.2.3 y pasó a Apache-2.0 el 2026-06-03; este fork sigue la licencia vigente del original.
