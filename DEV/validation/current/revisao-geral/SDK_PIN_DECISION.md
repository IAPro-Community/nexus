# SDK: avaliação de atualização do pin (2026-12-17)

## Situação atual

```
Nexus go.mod:  github.com/IAPro-Community/IAPro-SDK v0.0.0-20261207165404-e38612070f4c
               sem `replace` local (verificado: `grep -c '^replace' go.mod` → 0)
SDK origin/main: 934204e  "feat(usage): normalize ccusage daily token reports"
```

O pin atual é imutável (pseudo-version com hash) e o build passa
(`go build -tags "production,gtk3" ./...` → rc=0).

## Tentativa de atualizar para a main (executada)

`go get github.com/IAPro-Community/IAPro-SDK@934204e` **compila quebrado**:

```
internal/app/remote_connect_sdk.go:13:2: no required module provides package
  github.com/IAPro-Community/IAPro-SDK/remoteconnect/wsadapter
```

## Causa raiz (não é falta de sincronização: é escopo)

A `main` do SDK **removeu deliberadamente** a camada de host runtime do Remote Connect:

| Símbolo consumido pelo Nexus | Presente na `main`? |
| --- | --- |
| `remoteconnect.NewHostRuntime` | não |
| `remoteconnect.NewOperationRouter` | não |
| `remoteconnect.NewOwnerApprovalQueue` | não |
| `remoteconnect.NewOwnerHandler` | não |
| `remoteconnect/wsadapter` (pacote inteiro) | não |
| `remoteconnect.NewRegistryClient` | sim |
| `remoteconnect.LoadIdentity` / `ProvisionIdentity` | sim |
| `remoteconnect.VerifyAdvance` / `SignEndpoint` | sim |

O `remoteconnect/README.md` da main declara o escopo explicitamente:

> "This package is not an access server or a working pairing implementation."

Confirmado por varredura de branches: `NewHostRuntime` existe **somente** em
`origin/feat/24-peer-proof` — a branch que o pin atual consome. Não há outra branch com a
superfície.

## Por que a atualização não é um "sim/não" técnico

O Nexus usa essa superfície em **um único arquivo** (`internal/app/remote_connect_sdk.go`,
160 linhas) para instalar o host no servidor já em escuta:

```
2026/12/17 14:25:36 INFO remote connect SDK host installed
```

Migrar exigiria:

1. Apagar `composeRemoteConnectHost` + `composeRemoteConnectForStartup` (160 linhas).
2. Perder o Remote Connect via SDK — o Nexus ainda tem `remote_owner.go`,
   `remote_presence.go` e `remoteconnect_owner.go` (170 linhas) no caminho legado, mas a
   paridade de permissões (viewer/controller/owner) só é exercida pelo host do SDK.
3. O goal proíbe explicitamente "não interfira em Maestro/Pi Desktop" e pede autorização
   restrita do Manager — remover transporte agora regride o item 13.

## O que a main traz que interessa ao Manager

| Recurso | Onde | Situação no Nexus |
| --- | --- | --- |
| Parser ccusage (`externalusage`) | `main:externalusage/ccusage.go` | Nexus **não duplica** hoje (0 referências a ccusage). Importar exigiria a mesma troca de pin |
| Telemetria de equipe (`capacity/team_report.go`) | `main:capacity/` | Nexus usa `capacity` do pin atual (observation/pacing/state) |
| Pacing e regra de percentual medido | já no pin atual | em uso |

## Decisão registrada

**Manter o pin atual** e tratar a convergência como trabalho de SDK, não do Nexus:

- O SDK deve decidir se o host runtime volta à `main` (como `remoteconnect/host`) ou se o
  Nexus passa a implementá-lo localmente por contrato público.
- Enquanto essa decisão não existe, subir para `934204e` **quebra o build** e **remove
  funcionalidade em produção local** — não é uma atualização segura.
- Os dois recursos novos do SDK (`externalusage`, `team_report`) ficam **pendentes de
  importação** e estão bloqueados pela mesma causa. Não foram reimplementados no Nexus para
  não duplicar o SDK (regra do goal, item 4).

## Ação necessária (decisão de terceiro)

Alinhar com o mantenedor do SDK: o host runtime do Remote Connect é parte da API pública ou
não? Duas saídas:

1. **SDK** restaura `remoteconnect/host` (HostRuntime, OperationRouter, OwnerHandler, transport
   upgrade) na `main` → Nexus atualiza o pin e ganha `externalusage` + `team_report` de graça.
2. **Nexus** absorve o host runtime por contrato próprio → precisa de PR no Nexus e o SDK
   passa a expor apenas grants/registry/identity (o que a main já faz).

Nenhuma das duas deve ser executada sem a resposta, porque ambas mudam quem é dono do código
de transporte.