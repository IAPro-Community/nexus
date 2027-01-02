#!/usr/bin/env bash
# Painel de contas: três processos no mesmo contêiner.
# O modo Manager é passivo (não consulta cotas), então o coletor roda junto.
# Os dois só escutam no loopback; o Caddy é a única entrada: HTTPS, leitura aberta
# e gravação bloqueada ou com senha.
# Se qualquer um cair, o contêiner sai e o Docker o reinicia.
set -euo pipefail

: "${MANAGER_HOST:?defina MANAGER_HOST no .env}"
export MANAGER_PORT="${MANAGER_PORT:-13000}"
export MANAGER_TLS="${MANAGER_TLS:-internal}"
users=/config/users

# Sem usuários, o painel é só leitura para todos. Com usuários, só eles gravam.
if grep -qE '^[^#[:space:]]+[[:space:]]+\$2[aby]\$' "$users" 2>/dev/null; then
  printf 'basic_auth @escrita {\n\timport %s\n}\n' "$users" >/tmp/escrita.caddy
  echo "nexus-manager: leitura aberta, gravação com senha"
else
  echo 'respond @escrita "painel somente leitura" 403' >/tmp/escrita.caddy
  echo "nexus-manager: somente leitura"
fi

caddy_run() {
  XDG_DATA_HOME=/data/caddy XDG_CONFIG_HOME=/data/caddy \
    caddy "$@" --config /etc/nexus-manager/Caddyfile --adapter caddyfile
}
mkdir -p /data/logs
caddy_run validate >/dev/null 2>/tmp/caddy-validate.log || {
  cat /tmp/caddy-validate.log >&2
  exit 1
}

pids=()
stop() {
  trap - TERM INT
  kill -TERM "${pids[@]}" 2>/dev/null || true
  wait || true
}
trap 'stop; exit 0' TERM INT

wait_port() {
  for _ in $(seq 1 60); do
    curl -s -o /dev/null --max-time 2 "http://127.0.0.1:$1/" && return 0
    kill -0 "$2" 2>/dev/null || return 1
    sleep 1
  done
  return 1
}

# O coletor sobe primeiro para que só um processo crie e migre o banco.
nexus web --no-open --port 13001 &
pids+=("$!")
wait_port 13001 "${pids[0]}" || { echo "nexus-manager: coletor não subiu" >&2; stop; exit 1; }

nexus web --no-open --listen 127.0.0.1 --port 13002 \
  --manager-internal --manager-allow-cidr 127.0.0.1/32 &
pids+=("$!")
wait_port 13002 "${pids[1]}" || { echo "nexus-manager: painel não subiu" >&2; stop; exit 1; }

caddy_run run &
pids+=("$!")

status=0
wait -n || status=$?
stop
echo "nexus-manager: um dos processos terminou (status ${status})" >&2
exit 1
