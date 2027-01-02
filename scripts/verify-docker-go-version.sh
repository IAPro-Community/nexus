#!/usr/bin/env bash
# O Go do Dockerfile precisa ser o mesmo do go.mod: com GOTOOLCHAIN=local, uma
# tag atrasada só aparece quando alguém tenta construir a imagem.
set -euo pipefail
root="${1:-$(cd "$(dirname "$0")/.." && pwd)}"
want=$(sed -nE 's/^toolchain go([0-9.]+)$/\1/p' "$root/go.mod")
[ -n "$want" ] || want=$(sed -nE 's/^go ([0-9.]+)$/\1/p' "$root/go.mod")
got=$(sed -nE 's/^FROM golang:([0-9.]+).*/\1/p' "$root/Dockerfile" | sort -u)
if [ -z "$want" ] || [ "$got" != "$want" ]; then
  echo "Dockerfile usa Go '${got}', mas o go.mod pede '${want}'" >&2
  exit 1
fi
echo "Go do Dockerfile confere com o go.mod (${want})"
