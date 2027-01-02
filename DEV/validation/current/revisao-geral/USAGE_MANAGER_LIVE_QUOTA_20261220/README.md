# Usage Manager — leitura real de quota Codex

Data: 2026-12-20 22:46 UTC.

O helper usa `profile.RefreshUsageBatch` para ler a quota oficial de identidades autenticadas e distintas do Codex que já estão registradas no Nexus. Exclui a identidade autenticada do CLI host, não inicia conversa, não seleciona sessão, não envia prompt e não chama login/logout. Os dados escritos pelo fluxo são observações locais de quota e escopo de identidade.

Execuções registradas: `go run ./internal/usageprobe_live_20261220` e `go run ./DEV/validation/current/revisao-geral/USAGE_MANAGER_LIVE_QUOTA_20261220/read_only_quota_probe.go`, ambas exit 0. Depois da execução, a fonte foi mantida como `read_only_quota_probe.go.txt` para que `go test ./...` não descubra um pacote que consulta contas reais. O SHA-256 do helper é `104b3fdbdd96938cf6bea23675ef6ad41337cfc9f190372cf4d2b874db7050a3`. A consulta encontrou duas identidades distintas fora da conta host; o adapter declara `cross_account_resume=true`. Ambas reportaram `LIVE / OFFICIAL_API`, plano ChatGPT Plus:

```text
identity=A plan="ChatGPT Plus" probe= status=LIVE source=OFFICIAL_API windows=2; claude_gpt/5h remaining=97.0%; claude_gpt/weekly remaining=74.0%
identity=B plan="ChatGPT Plus" probe= status=LIVE source=OFFICIAL_API windows=2; claude_gpt/5h remaining=74.0%; claude_gpt/weekly remaining=49.0%
```

Nenhuma das duas contas estava naturalmente sem quota. Portanto, esta evidência confirma leitura live de duas identidades e suporte declarado a retomada entre contas, mas não demonstra a troca automática após esgotamento nem a retomada de uma sessão real. Não foi provocado esgotamento nem enviado prompt. A tarefa 14 continua EXTERNO/PARCIAL até haver um limite naturalmente observado numa sessão descartável autorizada.
