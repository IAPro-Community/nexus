#!/usr/bin/env bash
# Backup do painel. Rode no servidor, na pasta do compose.yaml (root ou dono dos dados).
# Para o contêiner, compacta e religa mesmo se algo falhar; depois confere a cópia.
# O arquivo contém as credenciais das contas: guarde com acesso restrito.
set -euo pipefail
umask 077
cd "$(dirname "$0")"
set -a; . ./.env; set +a
data="${NEXUS_DATA_HOST:-/srv/nexus/data}"
dest="${NEXUS_BACKUP_HOST:-/srv/nexus/backup}"
keep="${NEXUS_BACKUP_KEEP:-14}"
mkdir -p "$dest"
out="$dest/data-$(date +%Y%m%d-%H%M%S).tar.gz"
work=""

finish() {
  rc=$?
  docker compose start >/dev/null 2>&1 || { echo "ATENÇÃO: o painel não religou" >&2; rc=1; }
  rm -f "$out.parcial"
  [ -z "$work" ] || rm -rf "$work"
  exit "$rc"
}
trap finish EXIT

docker compose stop >/dev/null
tar -C "$data" -czf "$out.parcial" .
docker compose start >/dev/null

work=$(mktemp -d "$dest/.confere-XXXXXX")
tar -C "$work" -xzf "$out.parcial"
db=$(cd "$work" && find . -name nexus.db -not -path './*/profiles/*' | head -1)
[ -n "$db" ] || { echo "backup sem nexus.db" >&2; exit 1; }
result=$(docker run --rm --network none --user "$(stat -c %u:%g "$work/$db")" -v "$work:/r" \
  --entrypoint sqlite3 "iapro/nexus-manager:$NEXUS_TAG" "/r/$db" 'PRAGMA integrity_check;')
[ "$result" = ok ] || { echo "banco do backup com problema: $result" >&2; exit 1; }

mv "$out.parcial" "$out"
find "$dest" -maxdepth 1 -name 'data-*.tar.gz' | sort -r | tail -n +"$((keep + 1))" | xargs -r rm -f
echo "backup conferido: $out"
