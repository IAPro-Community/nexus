# ADR: manter WebSockets já autenticados durante rotação de sessão

- **Status:** Accepted (implementado localmente; ainda não publicado)
- **Data:** 2026-12-25
- **Escopo:** conexões WebSocket abertas antes de `/api/v1/session/rotate`

## Contexto

O Core troca o ID e o CSRF da sessão a cada rotação. Antes desta decisão, a rotação apagava o ID anterior e notificava imediatamente seus watchers. Um terminal móvel aberto mantinha o ID antigo, então a conexão era fechada no meio da digitação, mesmo depois de o navegador receber a nova sessão.

## Decisão

Conexões WebSocket já autenticadas podem acompanhar rotações sucessivas por aliases mantidos em memória. `WatchSession`, `SessionActive` e `TouchSession` resolvem esses aliases para a sessão atual. Os aliases são removidos quando o watcher termina ou quando a sessão atual é revogada/expira.

Aliases servem somente para conexões WebSocket que já passaram pela autenticação. `AuthenticateRequest` continua consultando apenas IDs de sessão atuais; um cookie antigo não pode abrir um novo pedido HTTP nem uma nova conexão.

Logout, revogação explícita do dispositivo, troca de geração do túnel e expiração fecham watchers antigos junto com a sessão atual.

## Alternativas consideradas

1. Fechar o WebSocket na rotação e reconectar: simples, mas cria uma janela em que a digitação direta pode ser descartada e muda o terminal para modo de observação.
2. Aceitar todos os IDs antigos por uma janela de graça: rejeitado porque estenderia a validade do bearer cookie para novos pedidos.
3. Manter a autorização do socket ligada à sessão atual sem aliases: exige que a camada de rotação conheça e migre cada conexão; o modelo atual já centraliza watchers no `AuthManager`.

## Consequências

- Rotação normal não interrompe terminais móveis conectados.
- Revogação continua imediata para sessões e dispositivos.
- O mapa de aliases é volátil e não altera migrações nem dados persistidos.
- Testes cobrem rotação repetida, rejeição do cookie antigo em HTTP, manutenção do watcher ativo e corte após revogação.

## Validação

- `go test ./internal/control/web` — PASS.
- `go test -race ./internal/control/web -run 'Test(AuthManagerSessionRotationKeepsExistingSocketsUntilFinalRevocation|RemoteRotationPreservesDeviceAndRole|AuthManagerSessionWatcher)' -count=1` — PASS.
- `golangci-lint run ./internal/control/web` — 0 issues.
- `govulncheck ./internal/control/web` — sem vulnerabilidades.
