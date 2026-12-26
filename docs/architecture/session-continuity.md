# Session continuity

## Histórico entre homes locais

O índice `nexus resume` agrega sessões pelo harness e mantém o perfil associado
à conversa selecionada. `--continue` resolve a sessão mais recente do harness
no workspace atual e encaminha seu ID nativo ao perfil que a contém. Codex usa
a descoberta unificada, incluindo validação de identidade. AGY combina
`conversation_summaries.db` somente leitura com `history.jsonl` legado e exige
o arquivo de conversa correspondente. Cursor CLI descobre sessões via
`~/.cursor/chats/**/meta.json` nos homes dos perfis e do host. A listagem não
altera os bancos dos providers; disponibilidade de retomada ainda depende dos
artefatos locais e da autenticação do perfil escolhido.

A continuidade de uma sessão supervisionada **não** significa que dois providers
compartilham a mesma conversa nativa. O Nexus distingue reattach do mesmo runtime,
resume nativo verificável, handoff de conta, handoff de contexto e abertura de
nova sessão. Um processo iniciado não transforma `NATIVE_RESUME_UNVERIFIED` em
continuidade comprovada.

## Controlador de continuidade (beta.10, código de 22/10/2026)

`internal/nexus/continuity_controller.go` adiciona um
`ContinuityController` para substituir o recurso de um **runtime supervisionado
existente**, sem criar uma Mission. O ponto de entrada é
`ContinueRuntime(ctx, runtimeID, reason)`; o monitor de quota é conectado pelo
`wireQuotaContinuity` em `internal/nexus/nexus.go`.

A sequência implementada é:

1. Localizar o runtime na registry e verificar o contexto da chamada.
2. Limitar a quatro saltos de continuidade (`nexus.continuity_hops`).
3. Consultar recursos; excluir o provider/profile atual, os já tentados e
   profiles que compartilhem o mesmo `AccountScope` upstream verificado.
4. Priorizar outra conta elegível do **mesmo** provider; na falta dela,
   considerar outra conta/provider elegível.
5. Registrar `nexus.continuity_pending` e publicar
   `QUOTA_FAILOVER_REQUESTED`.
6. Invocar o serviço de handoff existente: `AccountHandoff` para o mesmo
   provider ou `ContextHandoff` para outro. O serviço de handoff é responsável
   por preflight, transferência e regras de writer único.
7. Registrar labels de rastreabilidade e a nova geração; atualizar a identidade
   lógica do Agent, emitir `RUNTIME_REPLACED` e
   `QUOTA_FAILOVER_COMPLETED`. Em falha, emitir `QUOTA_FAILOVER_FAILED`.

Os labels de origem são clonados para a nova sessão, sem aliasing de mapas.
O `AccountScope` de destino é fornecido no launch. O Lead interativo da CLI
possui caminho de reattach para a geração substituta.

## Quando a troca automática pode acontecer

`internal/nexus/quota_monitor_service.go` aciona o controlador apenas quando
`QuotaDropMonitor.CheckAccount` retorna um **evento concreto de esgotamento**
vinculado a um runtime ativo. Uma leitura de quota ausente não é convertida
artificialmente em zero. `UNKNOWN`, `UNSUPPORTED` e falhas de leitura não são
prova de esgotamento. A ausência de métrica não autoriza a troca automática.

`ContinuityReasonForFailure` mapeia causas tipadas (quota, rate limit,
autenticação, indisponibilidade de provider/rede), mas a existência desse
mapeamento **não significa** que todos os eventos de erro do runtime estejam
ligados ao monitor nem que todos disparem recuperação automática.

## Invariantes e limites

- Agent, Project, workspace, geração e lineage precisam continuar rastreáveis.
- Dois profiles da mesma conta upstream não constituem fallback independente.
- `PIN` explícito não pode ser silenciosamente reinterpretado como `AUTO`.
- Um handoff entre providers usa uma cápsula de contexto limitada, **não** um
  session ID nativo de outro provider.
- Status `UNVERIFIED` e falha de attach devem permanecer visíveis.
- O controlador não autoriza replay de ações externas não comprovadamente
  idempotentes, nem dispensa autorização de execução de Mission.

## Níveis de prova e binding de sessão

Uma troca de conta só pode alegar a continuidade que realmente provou. Os níveis são ordenados e o zero é "nada provado":

| Nível | Evidência exigida | Onde é obtida hoje |
|---|---|---|
| L0 | processo vivo no workspace, estado `RUNNING` | `VerifyResumeContinuity` |
| L1 | argumentos de resume referenciam o session ID esperado | `VerifyResumeContinuity` |
| L2 | provider reconheceu o session ID **e** histórico carregado (turn count + hash de prefixo) | não coletado |
| L3 | canário semântico casou com o handoff pack | não coletado |
| L4 | turno real concluiu na nova conta e o uso reconciliou | não coletado |

`internal/control/handoff/proof.go` calcula o nível a partir da evidência fornecida e **para no primeiro pré-requisito ausente**: `HistoryVerified` sem `TurnCount > 0` e sem hash de prefixo válido (64 hex) não é L2. O caminho local de conta chega a **L1** e registra isso na label `nexus.continuity_proof` e no `LineageRecord.ProofLevel`; nunca grava `VERIFIED`.

`SessionBinding` registra como o session ID foi aprendido. O protocolo do provider informa o ID (label `nexus.session_binding=confirmed`, origem `protocol`); uma varredura do diretório de sessões apenas **infere** (`inferred`, origem `filesystem`). O controlador de continuidade recusa troca automática quando o binding é `inferred`, antes de qualquer efeito externo: retomar a conversa errada é pior que parar. `AllowsAutomaticSwitch` exige `confirmed` e prova ≥ L2.

## Paridade com a máquina de estados do SDK

`internal/control/handoff/sdk_parity.go` mapeia cada estado local para `routing.HandoffPhase` numa tabela auditável, marcando cada divergência:

- `PREFLIGHT` → `REQUESTED` (refinamento local), `TARGET_RESUMED` e `NATIVE_RESUME_UNVERIFIED` → `TARGET_STARTING` (o SDK exige confirmação do provider antes de `VERIFIED`), `ROLLING_BACK` → `ROLLBACK_REQUIRED` (refinamento).
- `FAILED_SAFE` é **local-only**: um abort seguro preserva a origem e não produz efeito externo, então o SDK não tem fase para ele. `SDKPhaseFor` devolve `false` e a transição é recusada explicitamente, em vez de mapeada para uma fase que o SDK aceitaria.
- `SDKCompletionPhase(proof)` traduz prova em fase: abaixo de L2, ou com binding inferido, a fase é `TARGET_STARTING`. O sucessor carrega `nexus.sdk_handoff_phase`, de modo que quem lê o registry vê `STARTING` mesmo quando o estado local diz `COMPLETED`.

Limite declarado: a tabela valida vocabulário e ordem de fases, não a semântica de evidência do SDK (`Authorized`, `LeaseValid`). O lease entre processos/máquinas continua fora desta fatia.

## Implementação, testes e gates

- Código: `internal/nexus/continuity_controller.go`,
  `internal/nexus/quota_monitor_service.go`,
  `internal/control/handoff/account.go`,
  `internal/control/handoff/context.go`,
  `internal/app/control_cmd.go`.
- Testes registrados: `internal/nexus/continuity_controller_test.go`
  (seleção, account scope compartilhado, alternância e falhas tipadas).
- **Ainda não certificado:** failover com duas contas autenticadas reais,
  integridade do terminal/PTY durante handoff, rollback sob falha, continuidade
  no Web/Desktop e smoke Windows/macOS/Linux do mesmo SHA.

Veja [contas](../product/account-switching.md),
[resource routing](resource-routing.md) e
[status da release](../release-status.md).
