#!/usr/bin/env bash
# Saudável = coletor e painel respondem a leitura pública abre e a gravação anônima é recusada.
set -euo pipefail
port="${MANAGER_PORT:-13000}"
curl -s -o /dev/null --max-time 3 http://127.0.0.1:13001/
curl -fsS -o /dev/null --max-time 3 http://127.0.0.1:13002/api/v1/manager/access
publico() {
  curl -sk -o /dev/null -w '%{http_code}' --max-time 3 "$@" \
    --connect-to "::127.0.0.1:${port}" "https://${MANAGER_HOST}:${port}/manager"
}
[ "$(publico)" = 200 ]
# Gravação anônima nunca pode passar.
case "$(publico -X PUT)" in 401 | 403) ;; *) exit 1 ;; esac
