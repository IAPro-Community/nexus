# Flow

> **Contrato-alvo, ainda não implementado:** Maestro é o dono da composição canônica e da execução de trabalhos delegados; Flow é editor e visualização. As referências abaixo ao `MissionRunner` descrevem o código da beta para runs de owner `NEXUS` e não autorizam duplicar scheduler/Goal Loop para runs de owner `MAESTRO`. Ver [ADR](../architecture/MAESTRO_EXTERNAL_AUTHORITY_ADR.md) e [#176](https://github.com/IAPro-Community/nexus/issues/176).


> **Interoperabilidade multiagente (regra obrigatória):** Nexus continua intermediando agentes e aplicações. Um mesmo Flow pode atribuir frontend ao **Antigravity (AGY)** e backend ao **OpenCode**, por decisão explícita do usuário. Maestro é a autoridade de contexto e das execuções delegadas, mas **não substitui a escolha de provider de cada WorkPackage**. Planejamento preview Codex-only **não significa execução Codex-only**. Ver [Contrato multi-provider](../architecture/MULTI_PROVIDER_INTEROP_CONTRACT.md), [#81](https://github.com/IAPro-Community/nexus/issues/81) e [Maestro #53](https://github.com/IAPro-Community/Orquestrador-Maestro/issues/53). A coordenação durável ainda está pendente: não considerar essa nota como implementação concluída.

Flow é o **editor de etapas** do WorkPlan canônico: Plan → Build → Review → Verify (e fases extras do preset quando existirem). Não é um segundo planner nem uma fonte paralela de verdade — projeta o plano e devolve mutações válidas ao runtime.

## Superfície

- **Planos:** o que espera aprovação, mais a criação de um plano pelo Composer ou à mão.
- **Histórico:** execuções do projeto. Se a leitura das execuções falhar, a tela avisa e só lista
  rascunhos, porque um plano aprovado pode já ter sido executado.
- **Plano aberto:** etapas numeradas na ordem de execução. A etapa escolhida mostra o que será
  feito, como saber que terminou, quem executa e com qual conta. **Dependências** mostra o grafo.
- **Alterar etapa** edita, divide ou remove. As alterações ficam no navegador até **Salvar** e
  criam uma nova versão, que precisa ser aprovada de novo.

### Conferir antes de executar

**Aprovar e executar** registra a aprovação e abre uma conferência com agente, conta e impedimentos
de cada etapa. Nada começa até **Executar agora**. Se agentes, contas ou custo mudarem entre a
leitura e a confirmação, a execução não começa e a conferência é mostrada de novo. Quando o servidor
exige confirmação de custo, ela é pedida ali.

O Nexus não estima custo e não aplica restrição de arquivos: "Arquivos envolvidos" é orientação para
o agente. Se uma conta atinge o limite, só para a etapa fixada em uma conta; as demais tentam outra.

Use Flow quando houver dependências, paralelismo, múltiplos agentes, gates, longa duração, recovery ou isolamento. Para uma tarefa curta, Direct ou Composer → Copy/Agent é suficiente.

Criar um draft não inicia Agent, MissionRun ou runtime. Prefira trazer um prompt refinado do Composer (**Transformar em Flow**). **Criar plano** cria um draft vazio editável — `auto_plan` / geração automática de plano na Web foi aposentado; decomposição rica passa pelo Composer (ou pelo Conductor na CLI).

Dúvidas críticas reutilizam o mesmo contrato de esclarecimento do Composer e não repregunta o que sessão ou memória já cobriram.

No modo Execution (`FlowRunSurface`), observe estados, attempts, artifacts, blockers e verification reais.


## Coordenação dinâmica no Flow Run

Quando uma Mission materializa trabalho auxiliar a partir de uma solicitação
`NEED_INFO`, `ARTIFACT_REQUEST`, `REVIEW_REQUEST` ou `DELEGATE`, o
trabalho dinâmico continua pertencendo à mesma Mission.

O Flow Run apresenta a projeção dessa verdade persistida:

- request e status de coordenação;
- package de origem;
- child package dinâmica;
- lineage;
- materialização pendente/concluída;
- WorkReceipt/resultados quando disponíveis.

Isso não transforma Flow em scheduler. O `MissionRunner` continua sendo a
autoridade da execução.

Veja [Coordenação entre Agents](agent-coordination.md).

## Contrato Composer → Flow v1

O Composer continua sendo consultor de descoberta e planejamento; Flow é o editor
e a projeção da execução canônica. A conversão de um PromptArtifact aprovado
persiste `composer.handoff.v1` em `WorkPlan.StructuredFacts`, com:

- `session_id`, `artifact_id`, `artifact_version` e `artifact_hash` imutáveis;
- objetivo, respostas aprovadas, hipóteses e propostas da IA identificadas;
- perguntas bloqueantes não resolvidas e critérios de aceite;
- recomendação de destino entre Direct/Agent e Flow, explicável e não vinculante.

A interface de Flow Draft e Flow Run exibe o mesmo contrato, sem editar o
Composer por baixo dos panos. Uma proposta da IA continua sendo PROPOSED, e
dados inferidos não viram fatos executivos em `StructuredFacts`. O
`ExecutionPreview` acrescenta um bloqueio se o handoff v1 mantiver questões
`BLOCKING` abertas; a admissão do MissionRunner revalida essa projeção no GO.

O editor usa `@xyflow/react` para o grafo, mas deixa as etapas como visão
inicial. O `MissionRunner` conserva toda a autoridade de execução, alocação,
retries, isolamento e recovery. Não há scheduler concorrente.

### Descoberta durante a execução e replanejamento

No Flow Run, a ação **Pedir mudança** cria uma **nova**
elaboração com o ID da Mission, revisão de origem e razão para revisão. A
navegação abre a nova sessão, sem reescrever o plano original, a execução ativa
ou o `ExecutionSnapshot`. A pessoa precisa revisar, aprovar e materializar um
novo artefato/WorkPlan para qualquer execução futura. Nunca é feito um retry,
merge, deploy ou restart implícito.

Esse processo requer Nexus Intelligence configurada e responsiva. Com IA
indisponível, o histórico de Composer continua legível, mas novas elaborações
ficam bloqueadas. Maestro permanece opcional e independente.

### Homologação

Validar, no mínimo, transferência de decisões e proveniência,
ausência de promoção de inferências a fatos, admissões bloqueadas por lacunas,
revisões imutáveis, composição sem IA, persistência de histórico, permissão
do usuário no replanejamento e navegação em abas já montadas.

**Não declarar release estável sem validação local e por plataforma.**


## Excluir Flows

Na lista de planos, cada plano possui a ação **Excluir**.
O plano aberto também oferece **Excluir plano**. Ambas apresentam confirmação
explícita e enviam `DELETE /api/v1/plans/{id}?expected_revision=N`.

A exclusão é definitiva apenas para Flows sem Mission, snapshot de execução
ou agendamento. Isso é validado pelo armazenamento em uma transação antes
do delete: um Flow usado em execução passa a integrar a trilha histórica e
não pode ser apagado em cascata, nem mesmo depois de a Mission terminar.
O Nexus retorna HTTP 409 explicando o impedimento ou uma revisão obsoleta.
A lista e a seleção local são atualizadas após exclusão bem-sucedida.

Quando o Flow veio de um Composer, remover esse Flow não remove a elaboração
original automaticamente; o usuário pode excluí-la separadamente após
remover todas as dependências.

## Tour guiado e clareza operacional

O Flow oferece **Conhecer esta área** na biblioteca, no editor e
no acompanhamento de Mission. O tour explica os caminhos
**Planejar → Revisar e aprovar → Executar Mission → Conferir evidências**
sem promover um rascunho manual a planejamento gerado por IA. A experiência
é contextual, acessível e não dispara uma execução. Consulte
[tours guiados Composer/Flow](composer-flow-tour.md) e suas verificações.
