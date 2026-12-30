#!/usr/bin/env bash
# Liga a coleta contínua de cotas (vem desligada no Nexus). Pode repetir.
set -euo pipefail
umask 077
base=http://127.0.0.1:13001
jar=$(mktemp)
trap 'rm -f "$jar"' EXIT

token=$(cat /data/.local/share/nexus/web-auth/listen-*.json |
  jq -rs --arg u "$base" '[.[] | select(.loopback and .url == $u and .bootstrap_token)][0].bootstrap_token // empty')
[ -n "$token" ] || { echo "coletor sem token de acesso; o contêiner está no ar?" >&2; exit 1; }

jq -n --arg t "$token" '{token: $t}' |
  curl -fsS -o /dev/null -c "$jar" -H 'Content-Type: application/json' \
    -H "Origin: $base" --data-binary @- "$base/api/v1/auth/bootstrap"
csrf=$(curl -fsS -b "$jar" "$base/api/v1/session" | jq -r '.csrfToken // .csrf_token // empty')
[ -n "$csrf" ] || { echo "o coletor não abriu a sessão" >&2; exit 1; }

saved=$(curl -fsS -b "$jar" "$base/api/v1/capacity/preferences" |
  jq '.enabled = true | .background_enabled = true' |
  curl -fsS -b "$jar" -X PUT -H 'Content-Type: application/json' -H "Origin: $base" \
    -H "X-CSRF-Token: $csrf" --data-binary @- "$base/api/v1/capacity/preferences")
jq -e '.enabled and .background_enabled' >/dev/null <<<"$saved"
echo "coleta contínua ligada"
