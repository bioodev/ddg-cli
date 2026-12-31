#!/usr/bin/env bash
# Instalador de ddg-cli: descarga el binario de GitHub Releases, verifica SHA256SUMS e instala.
#
#   curl -fsSL https://raw.githubusercontent.com/bioodev/ddg-cli/main/install.sh | bash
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

err() { printf 'ddg-cli install: %s\n' "$*" >&2; exit 1; }
info() { printf '%s\n' "$*"; }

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
