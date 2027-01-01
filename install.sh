#!/usr/bin/env bash
# Instalador de ddg-cli: descarga el binario de GitHub Releases, verifica SHA256SUMS e instala.
#
#   curl -fsSL https://raw.githubusercontent.com/bioodev/ddg-cli/main/install.sh | bash
#
# Con la skill para agentes (Claude Code, OpenCode y ~/.agents/skills):
#   curl -fsSL https://raw.githubusercontent.com/bioodev/ddg-cli/main/install.sh | bash -s -- --skill
#
# Opciones:
#   --skill           instala también la skill en las carpetas de skills de los agentes detectados
#   --skill-dir DIR   instala la skill en DIR/ddg-cli (implica --skill; se puede repetir)
#   -h, --help        muestra esta ayuda
#
# Variables opcionales:
#   DDG_CLI_VERSION  versión a instalar (p. ej. v0.6.0). Por defecto, la última release.
#   INSTALL_DIR      carpeta de destino. Por defecto, ~/.local/bin (sin sudo).
#
# Soporta Linux y macOS (amd64 y arm64). En Windows, descarga el .zip desde la página de releases.
set -euo pipefail

REPO="bioodev/ddg-cli"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
VERSION="${DDG_CLI_VERSION:-}"
WITH_SKILL=0
SKILL_DIRS=()

err() { printf 'ddg-cli install: %s\n' "$*" >&2; exit 1; }
info() { printf '%s\n' "$*"; }

usage() {
  cat <<'USAGE'
Instalador de ddg-cli (Linux y macOS).

  curl -fsSL https://raw.githubusercontent.com/bioodev/ddg-cli/main/install.sh | bash [-s -- OPCIONES]

Opciones:
  --skill           instala también la skill en las carpetas de skills de los agentes detectados
                    (~/.claude/skills, ~/.config/opencode/skills, ~/.agents/skills)
  --skill-dir DIR   instala la skill en DIR/ddg-cli (implica --skill; se puede repetir)
  -h, --help        muestra esta ayuda

Variables: DDG_CLI_VERSION (p. ej. v0.6.1), INSTALL_DIR (por defecto ~/.local/bin)
USAGE
}

while [ $# -gt 0 ]; do
  case "$1" in
    --skill) WITH_SKILL=1 ;;
    --skill-dir)
      [ $# -ge 2 ] || err "--skill-dir necesita una carpeta"
      WITH_SKILL=1
      SKILL_DIRS+=("$2")
      shift
      ;;
    --skill-dir=*) WITH_SKILL=1; SKILL_DIRS+=("${1#*=}") ;;
    -h | --help) usage; exit 0 ;;
    *) err "opción desconocida: $1 (usa --help)" ;;
  esac
  shift
done

need() { command -v "$1" >/dev/null 2>&1 || err "falta el comando '$1'"; }
need curl
need tar
need uname

case "$(uname -s)" in
  Linux) os=linux ;;
  Darwin) os=darwin ;;
  *) err "sistema no soportado por este instalador: $(uname -s). Descarga el binario en https://github.com/$REPO/releases" ;;
esac

case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *) err "arquitectura no soportada: $(uname -m)" ;;
esac

if [ -z "$VERSION" ]; then
  # La URL /releases/latest redirige a /releases/tag/<versión>: no hace falta la API ni jq.
  latest_url=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/$REPO/releases/latest") ||
    err "no se pudo consultar la última release"
  VERSION="${latest_url##*/}"
fi
case "$VERSION" in
  v[0-9]*) ;;
  *) err "versión inválida: '$VERSION' (se espera algo como v0.6.0)" ;;
esac

name="ddg-cli-$VERSION-$os-$arch"
base="https://github.com/$REPO/releases/download/$VERSION"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

info "Descargando ddg-cli $VERSION ($os-$arch)…"
curl -fsSL -o "$tmp/$name.tar.gz" "$base/$name.tar.gz" || err "no existe $name.tar.gz en la release $VERSION"
curl -fsSL -o "$tmp/SHA256SUMS" "$base/SHA256SUMS" || err "la release $VERSION no tiene SHA256SUMS"

expected=$(awk -v f="$name.tar.gz" '$2 == f || $2 == "*"f {print $1}' "$tmp/SHA256SUMS")
[ -n "$expected" ] || err "SHA256SUMS no incluye $name.tar.gz"
if command -v sha256sum >/dev/null 2>&1; then
  actual=$(sha256sum "$tmp/$name.tar.gz" | awk '{print $1}')
elif command -v shasum >/dev/null 2>&1; then
  actual=$(shasum -a 256 "$tmp/$name.tar.gz" | awk '{print $1}')
else
  err "no hay sha256sum ni shasum para verificar la descarga"
fi
[ "$expected" = "$actual" ] || err "la suma SHA-256 no coincide: descarga corrupta o alterada"
info "Suma SHA-256 verificada."

tar -xzf "$tmp/$name.tar.gz" -C "$tmp"
[ -f "$tmp/$name/ddg-cli" ] || err "el archivo no contiene $name/ddg-cli"

mkdir -p "$INSTALL_DIR"
install -m 755 "$tmp/$name/ddg-cli" "$INSTALL_DIR/ddg-cli"
info "Instalado en $INSTALL_DIR/ddg-cli"
"$INSTALL_DIR/ddg-cli" -version || true

case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *) info "Aviso: $INSTALL_DIR no está en tu PATH. Agrégalo, por ejemplo: export PATH=\"$INSTALL_DIR:\$PATH\"" ;;
esac

[ "$WITH_SKILL" = 1 ] || exit 0

# Skill para agentes: viene dentro del archivo de la release (desde v0.6.1); si no, se baja del mismo tag.
skill_src="$tmp/$name/skills/ddg-cli/SKILL.md"
if [ ! -f "$skill_src" ]; then
  skill_src="$tmp/SKILL.md"
  curl -fsSL -o "$skill_src" "https://raw.githubusercontent.com/$REPO/$VERSION/skills/ddg-cli/SKILL.md" ||
    err "la release $VERSION no incluye la skill (está desde v0.6.1)"
fi

if [ ${#SKILL_DIRS[@]} -eq 0 ]; then
  # Carpetas de skills de los agentes instalados; si no hay ninguno, la convención genérica.
  [ -d "$HOME/.claude" ] && SKILL_DIRS+=("$HOME/.claude/skills")
  [ -d "$HOME/.config/opencode" ] && SKILL_DIRS+=("$HOME/.config/opencode/skills")
  [ -d "$HOME/.agents" ] && SKILL_DIRS+=("$HOME/.agents/skills")
  [ ${#SKILL_DIRS[@]} -gt 0 ] || SKILL_DIRS+=("$HOME/.agents/skills")
fi

for dir in "${SKILL_DIRS[@]}"; do
  dest="$dir/ddg-cli"
  if [ -L "$dest" ]; then
    # Un enlace simbólico suele apuntar a un clon del repo: no se pisa.
    info "Skill: $dest es un enlace simbólico; no se modifica."
    continue
  fi
  if mkdir -p "$dest" 2>/dev/null && install -m 644 "$skill_src" "$dest/SKILL.md" 2>/dev/null; then
    info "Skill instalada en $dest/SKILL.md"
  else
    info "Skill: no se pudo escribir en $dest; se omite."
  fi
done
