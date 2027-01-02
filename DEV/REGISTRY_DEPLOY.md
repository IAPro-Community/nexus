# Deploy do Remote Registry (`connect.nexus.iapro.club`) — guia de 1 comando

> Estado em 2026-12-09: o domínio responde `503 "Remote Connect - Setup pending"`
> (placeholder já deployado por outra via — o source do SDK local não contém
> esse texto). O serviço do SDK está pronto e testado em
> `/projetos/IAPro-SDK/services/remote-registry/`, mas exige credenciais da
> conta Cloudflare, que só o owner tem. Este guia deixa o deploy em um comando.

## Por que só o owner pode fazer

O Worker é da conta Cloudflare do owner (`iapro.nexus.iapro.club` zone).
`wrangler deploy` exige OAuth interativo (`wrangler login`) ou um API token com
permissões **Workers Scripts:Edit, D1:Edit, Workers KV:Edit, Zone DNS:Edit**.
O agente não possui nem deve receber essas credenciais.

## O que o deploy cria (conta gratuita, sem serviço pago)

1. **D1 database** `iapro-remote-registry` (SQLite gerenciado; guarda só chaves
   públicas, hashes de tokens e records assinados).
2. **Rate-limit namespace** dedicado (60 req/min por localização).
3. **Worker** `iapro-remote-registry` (PUT endpoint, withdraw, grants, leitura).
4. **DNS** `connect.nexus.iapro.club` → Worker (custom domain).

## Comandos (executar na máquina do owner)

```bash
cd /projetos/IAPro-SDK/services/remote-registry

# 1. autenticar (abre o navegador para autorizar)
npx wrangler login

# 2. criar a database D1 e anotar o database_id retornado
npx wrangler d1 create iapro-remote-registry

# 3. copiar wrangler.example.toml para wrangler.toml e colar o database_id
cp wrangler.example.toml wrangler.toml
# editar wrangler.toml: database_id = "<id do passo 2>"

# 4. aplicar o schema
npx wrangler d1 execute iapro-remote-registry --remote --file migrations/0001_registry.sql

# 5. deploy + domínio
npx wrangler deploy
npx wrangler triggers deploy   # custom domain, se pedido no prompt

# 6. verificar
curl -s https://connect.nexus.iapro.club/health
```

## Gate de ativação (do próprio README do SDK)

- O flow de enrollment **automático** ainda não existe; o registry atual é
  discovery-only com publicação assinada. Não tratar como onboarding público.
- Rate-limit é aproximado e por localização; revisar quotas da conta.
- `workers.dev` e preview URLs ficam **desligados** no toml (já configurado).

## Depois do deploy (o agente pode fazer)

Assim que o `/health` responder 200, o Nexus passa a funcionar de ponta a
ponta automaticamente — nada a mudar no código: `remote_connect_sdk=true`,
`nexus tunnel provision` já executado, e a oferta de pareamento sai de 409
para 200 (com tunnel ativo, pois o SDK candidate exige Quick Tunnel para
presence; endereço fixo do launcher é a audiência, não o transporte).
A automação de monitoramento avisa quando o health mudar.
