#!/bin/sh
# Instalador de ltmproto (LTM): descarga el binario, VERIFICA su sha256 y lo instala.
# Uso:   sudo sh install.sh --all          (instala el binario y todos los protocolos)
#        sudo sh install.sh                (solo instala el binario; luego escribe: menu)
set -eu

VERSION="0.2.6"
SHA256="239fd152f3c624167b7f49b9428be12be1496d826690817fe39488eae0200ec0"
URL="https://ltmia.darkzfull.cloud/proto/ltmproto/ltmproto-${VERSION}-linux-amd64"

# colores solo si la salida es una terminal
if [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; then
  C="$(printf '\033[1;36m')"; B="$(printf '\033[1;34m')"; G="$(printf '\033[1;32m')"
  R="$(printf '\033[1;31m')"; D="$(printf '\033[2m')"; N="$(printf '\033[0m')"
else
  C=""; B=""; G=""; R=""; D=""; N=""
fi
ok()   { printf '  %s✔%s %s\n' "$G" "$N" "$1"; }
fail() { printf '  %s✘ %s%s\n' "$R" "$1" "$N"; exit 1; }
step() { printf '%s[%s]%s %s\n' "$C" "$1" "$N" "$2"; }

printf '%s\n' "$C ██╗     ████████╗███╗   ███╗$N"
printf '%s\n' "$B ██║     ╚══██╔══╝████╗ ████║$N"
printf '%s\n' "$C ██║        ██║   ██╔████╔██║$N"
printf '%s\n' "$B ██║        ██║   ██║╚██╔╝██║$N"
printf '%s\n' "$C ███████╗   ██║   ██║ ╚═╝ ██║$N"
printf '%s\n' "$B ╚══════╝   ╚═╝   ╚═╝     ╚═╝$N"
printf '%s\n\n' "$D gestor de protocolos VPN/SSH · ltmproto ${VERSION} · by DarkZFull$N"

[ "$(id -u)" -eq 0 ] || fail "Ejecuta como root (sudo sh install.sh)"
[ "$(uname -s)" = "Linux" ] || fail "Solo Linux"
case "$(uname -m)" in x86_64|amd64) ;; *) fail "Por ahora solo x86_64 (amd64)" ;; esac

TMP="$(mktemp)"
trap 'rm -f "$TMP"' EXIT
step "1/3" "Descargando ltmproto ${VERSION}"
if command -v curl >/dev/null 2>&1; then
  curl -fsSL "$URL" -o "$TMP"
elif command -v wget >/dev/null 2>&1; then
  wget -q -O "$TMP" "$URL"
else
  fail "Necesito curl o wget"
fi

if ! echo "${SHA256}  ${TMP}" | sha256sum -c - >/dev/null 2>&1; then
  fail "el hash del binario NO coincide con el que fija este script. No se instala nada."
fi
step "2/3" "Verificando integridad (sha256)"
ok "hash correcto"
step "3/3" "Instalando en /usr/local/bin/ltmproto"

install -m 0755 "$TMP" /usr/local/bin/ltmproto
ok "ltmproto ${VERSION} instalado"
echo

if [ "$#" -gt 0 ]; then
  exec /usr/local/bin/ltmproto install "$@"
fi
printf '  Instalar todo:      %ssudo ltmproto install --all%s\n' "$C" "$N"
printf '  Menú interactivo:   %ssudo ltmproto menu%s\n' "$C" "$N"
