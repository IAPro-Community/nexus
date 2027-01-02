# ADR-02 · Aprovar uma revisão antes da admissão no Maestro

**Adotada no candidato local em 24/12/2026. Exposição externa bloqueada.** Complementa a [ADR-01](../decisions/ADR-01-continuidade.md) e implementa a parte sob autoridade do Nexus da [especificação](../specs/delegacao.md). Referências de implementação em `ab8af91c` e `41662217`.

## Contexto e escolha

A [caracterização anterior](../evidence/eng-maestro.md) demonstrou falhas nos campos da requisição e na projeção das tarefas. Corrigir só a serialização permitiria chegar mais longe sem uma decisão verificável sobre o conteúdo, o orçamento e o executor. Mantemos o fluxo avançado opcional. O usuário pode editar, salvar e revisar o plano sem executar.

1. [Cliente](../../../web/src/features/work/MaestroRoutingPreview.tsx) separa o rascunho das atribuições. Alterar orçamento ou rota exige nova prévia. A API mantém os campos HTTP em snake_case. Clientes antigos sem os novos termos precisam abrir novamente a prévia e confirmar. Os controles de leitura e cancelamento seguem separados.
2. [Servidor](../../../internal/control/web/maestro_admission.go) exige controle e CSRF, projeto e sessão Composer finalizada, identidade e hash do artefato, plano MAESTRO em READY, revisão, de uma a 32 tarefas sem repetição e uma escolha para cada tarefa. O orçamento explícito de 0 a 100 USD é um limite de entrada. O cumprimento financeiro depende do executor. Sem autorização para uso pago neste ensaio.
3. A prévia gera referência efêmera descartável de cinco minutos vinculada a sessão, plano e termos. Nova prévia da mesma sessão e plano substitui a anterior. Reiniciar invalida as referências. A [rota](../../../internal/control/web/handlers_maestro_runs.go) confere outra vez as atribuições devolvidas pelo Bridge, incluindo identidade do workspace, ramo e commit. Divergência interrompe a tentativa antes do despacho.
4. Uma [transação do Store](../../../internal/nexus/store/maestro_review.go) confere a revisão, registra aprovação por plano e tentativa pendente por artefato na cadeia de auditoria existente. [Exclusão de plano](../../../internal/nexus/store/plans.go) protege aprovações registradas. Na resposta válida, grava o recibo de admissão. Se falhar essa gravação, entrega o recibo recebido, sinaliza indisponibilidade da auditoria e mantém o bloqueio. Recusa explícita do Bridge registrada permite nova revisão. Perda da resposta deixa o envio incerto e bloqueia mais uma tentativa local do mesmo artefato, inclusive em outra sessão.

```mermaid
sequenceDiagram
  participant U as Operador
  participant N as Nexus
  participant S as Store local
  participant M as Maestro
  U->>N: Salvar revisão e escolher atribuições
  N->>S: Ler plano, projeto e artefato
  N->>M: Consultar rota sem executar
  M-->>N: Contexto para revisar
  N-->>U: Mostrar tarefas, rota e limite
  U->>N: Consentir no envio revisado
  N->>M: Revalidar contexto
  N->>S: Conferir revisão e reservar artefato
  alt Contexto válido e sem tentativa incerta
    N->>M: Solicitar admissão
    alt Resposta válida
      M-->>N: Recibo ou recusa
      N->>S: Registrar desfecho
    else Sem confirmação
      N-->>U: Bloquear reenvio e consultar a fila
    end
  else Divergência
    N-->>U: Interromper sem despachar
  end
```

## Consequências e fronteira restante

Há uma consulta extra ao Bridge e escritas de auditoria. A decisão favorece prevenção de repetição. Uma queda entre reserva e despacho pode exigir reconciliação mesmo sem trabalho na fila. Falta prova de deduplicação entre instalações, de identidade no instante do enfileiramento e de correlação de uma resposta perdida via [poll](../../../internal/control/handoff/maestro_submissions.go). O [clientKey](../../../internal/control/handoff/maestro_submit.go) deriva do artefato. Uma resposta de admissão não prova conclusão. Não liberar reservas manualmente nem editar o log.

**Alternativas descartadas.** Confirmação só em React, repetição automática, armazenamento de tokens persistentes e segundo scheduler introduzem risco de divergência ou execução duplicada. O bloqueio atual sacrifica disponibilidade diante de resposta incerta. Nenhum serviço ou migração adicional.

**Aceite para abrir o modo avançado.** Repetir o [contrato local](../../../internal/control/web/maestro_admission_test.go) com a versão real do Bridge em ambiente autorizado. Testar duas sessões e dois planos derivados do mesmo artefato, troca de worktree entre verificações, conflito de revisão, desconexão e recuperação do recibo canônico sem segundo débito. Exigir reconciliação verificável pela autoridade e cancelamento observado. Sem isso, suspender novas admissões, preservar evidências e consultar as já existentes no Maestro. Nunca retomar localmente um plano de propriedade externa.

## Escolha do executável

Na máquina de teste o nome versionado apontava para 1.1.0 e o alias estável para 1.3.1. A própria descoberta podia preferir o segundo e as operações abriam diretamente o primeiro. A prévia real não encontrou o binário explicitamente configurado quando o PATH foi isolado. Desde `f7d597d6`, [MaestroCommands](../../../internal/runtime/maestro.go) aplica a configuração explícita ou a prioridade de aliases também nas chamadas de memória e de projeto. A descoberta ainda pesquisa caminhos adicionais e testa disponibilidade. Para fixar a mesma instalação em hosts ambíguos, definir `NEXUS_MAESTRO_BIN` com o caminho absoluto do executável verificado. Falha de um executável explícito interrompe a operação. Não repetimos o RPC contra outra instalação.

O teste de interoperabilidade 1.3.1 verifica capacidades e uma prévia real sem worker, com Git temporário e sem provedor instalado. O contrato anterior de validação apenas continua rejeitando um Bridge que anuncia envio. O [registro dos gates](quality.md) mantém ambos os resultados. Nenhuma alteração no repositório do Maestro.
