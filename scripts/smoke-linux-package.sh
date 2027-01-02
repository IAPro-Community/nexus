#!/bin/sh
# Installs a .deb or .rpm in a clean system, checks what it delivers and removes
# it. Meant to run as root inside a throwaway container.
# Usage: smoke-linux-package.sh <package> <version>
set -eu

package=$(realpath "${1:?usage: smoke-linux-package.sh <package> <version>}")
version=${2:?usage: smoke-linux-package.sh <package> <version>}

case "$package" in
  *.deb)
    export DEBIAN_FRONTEND=noninteractive
    apt-get update -qq
    apt-get install -y -qq "$package" >/dev/null
    remove() { apt-get remove -y -qq nexus >/dev/null; }
    ;;
  *.rpm)
    dnf install -y -q "$package" >/dev/null
    remove() { dnf remove -y -q nexus >/dev/null; }
    ;;
  *)
    echo "unsupported package: $package" >&2
    exit 2
    ;;
esac

reported=$(nexus version)
case "$reported" in
  *"$version"*) echo "$reported" ;;
  *) echo "installed nexus reports '$reported', expected $version" >&2; exit 1 ;;
esac
command -v curl >/dev/null || { echo "curl was not installed with the package" >&2; exit 1; }

for bin in nexus-desktop nexus-hud; do
  if ldd "/usr/local/bin/$bin" | grep -F 'not found'; then
    echo "$bin has unresolved libraries" >&2
    exit 1
  fi
done
test -f /usr/share/applications/com.iapro.nexus.desktop.desktop

remove
for bin in nexus nexus-desktop nexus-hud; do
  if [ -e "/usr/local/bin/$bin" ]; then
    echo "$bin still exists after uninstall" >&2
    exit 1
  fi
done
echo "package ok: $package"
