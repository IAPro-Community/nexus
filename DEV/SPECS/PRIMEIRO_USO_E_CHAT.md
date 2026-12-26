# Do primeiro acesso ao trabalho em equipe pelo chat

Plano para o modelo executor · 15/12/2026 · base inspecionada `39a4e635` · execução pendente

## Missão e ordem de trabalho

Faça com que uma pessoa recém-chegada consiga obter uma resposta útil, resolver um bloqueio e pedir colaboração entre agentes sem aprender a arquitetura do Nexus. Preserve o caminho rápido de quem já configurou tudo. Execute as etapas em ordem, com uma mudança reversível por problema confirmado. Se receber apenas a tarefa de diagnóstico, entregue as etapas 0 a 2 e o backlog. Para implementação, prossiga até a etapa 5.

### 0. Prepare uma linha de base reproduzível

- Leia a hierarquia do AGENTS.md e os dois padrões em docs/engineering. Registre `git status -sb` e `git rev-parse HEAD`. Trabalhe em release/v1.0.0, preserve alterações locais e não faça commit, push ou publicação automática.
- Crie `DEV/validation/current/primeiro-uso-chat/` com relatório, matriz de jornadas, backlog e evidências antes/depois por SHA. Identifique diffs locais, sistema, versão, resolução e idioma. Use perfis descartáveis, projeto de exemplo com README e testes, provedor simulado determinístico e dados fictícios. Não limpe perfis reais. Separe ensaios simulados dos reais e respeite autorização para custos.
- Rastreie as rotas efetivamente montadas desde o início até o envio e a resposta. Comece em `web/src/app/modals/OnboardingGuide.tsx` e, em `web/src/features/`, siga `projects/firstRunReadiness.ts`, `chat/ChatSurface.tsx`, `conversation/ConversationSurface.tsx` e `conversation/useNexusConversationRuntime.ts`. Localize os consumidores e testes com git grep. Registre arquivo, símbolo, condição e ação disponível em cada decisão. Confirme em execução quais superfícies são usadas.

### 1. Observe a experiência sem ensinar o produto

Execute cada cenário primeiro sem tour, documentação ou atalhos conhecidos. Repita com teclado e depois com ajuda. Registre a primeira hesitação, inclusive quando a tarefa termina. Em sessões consentidas com iniciantes, leia somente a frase entre aspas. Registre onde pediram ajuda e o que esperavam encontrar. Separe observação humana de inspeção por modelo.

| Estado inicial | Tarefa | Sinal de sucesso |
|---|---|---|
| Instalação limpa, sem conta nem projeto | “Quero fazer uma pergunta.” | Encontra o próximo passo e sabe por que ele é necessário |
| Conta pronta, pasta fechada | “Explique o que é um teste unitário.” | Recebe resposta ou entende a dependência que impede conversar |
| Pasta de exemplo aberta | “Resuma este projeto e diga como testar.” | Confere a resposta no README e identifica a pasta usada |
| Login expirado durante o envio | “Quero continuar de onde parei.” | Corrige a conta e recupera texto e contexto sem envio duplicado |
| Conversa ativa | “Peça a alguém para analisar os testes e a outro para revisar a análise.” | Vê a proposta, controla a execução e recebe síntese verificável |
| Aplicativo reaberto durante revisão | “O que falta e como posso parar?” | Recupera o estado real e consegue interromper o trabalho |

**Comparação com Pi Desktop.** Identifique o produto por distribuição, origem e versão verificáveis. A referência exata ficou pendente nesta preparação. Se houver homônimos, solicite o link e continue o diagnóstico Nexus. Execute as mesmas tarefas suportadas em condições equivalentes. Compare tela inicial, foco, nova conversa, escolha de pasta/modelo, envio, interrupção, erro e retomada. Registre por tarefa os passos em cada produto, a diferença observada, captura sanitizada, princípio aproveitável e ajuste proposto. Marque recursos ausentes ou não verificáveis separadamente. Não presuma suporte multiagente nem copie identidade visual. Não declare a comparação concluída sem evidência.

Meça da abertura até o primeiro envio válido e até a resposta útil, separando espera do provedor. Conte ações obrigatórias, escolhas técnicas, retornos, pedidos de ajuda, abandonos e conclusões sem ajuda. Registre falhas no denominador. Compare medianas por cenário e tamanho da amostra. Alterne a ordem dos produtos entre participantes. Sem participantes, reporte apenas medidas do percurso e mantenha a validação humana pendente.

### 2. Localize manutenção e priorize

Exercite os sete estados de firstRunReadiness (checking, ready, needs-account, needs-login, verification-unknown, needs-provider, unavailable). Injete também detecção lenta, quota esgotada, pasta removida, rede interrompida e atualização com perfil antigo. Verifique se cada estado explica o impacto, oferece ação segura e volta à conversa. Instalação detectada não comprova autenticação nem saldo.

Procure validações divergentes entre guia, configurações e chat, chamadas repetidas, carregamento infinito, mensagens técnicas sem saída, perda de rascunho e seleções obsoletas. Para cada hipótese, reproduza em perfil isolado e rastreie até a causa. Classifique como defeito, manutenção preventiva ou melhoria de experiência. Evite refatoração sem risco demonstrável.

Use uma linha por achado com ID, cenário, passos, esperado, observado, evidência, frequência n/N, causa ou hipótese, arquivo responsável, impacto, esforço, correção mínima, teste e reversão. Priorize P0 para perda de dados, exposição ou gasto indevido, P1 para bloqueios do primeiro resultado ou recuperação e P2 para esforço adicional. Desempate por alcance e menor esforço. Entregue os três maiores obstáculos comprovados, ou menos se faltarem evidências.

### 3. Simplifique o caminho direto

Para cada P0/P1, escreva primeiro um teste que reproduza a falha. Experimente uma ação principal por estado, foco no campo de mensagem quando pronto e configurações avançadas sob demanda. Mostre conta, modelo e pasta em uso com opção de trocar. Se a conversa sem projeto for suportada, dispense a escolha de pasta até precisar de arquivos. Caso contrário, explique o requisito no ponto de uso. Preserve escolhas explícitas, rascunho e isolamento por projeto. Após corrigir um erro, permita retomar sem reenviar automaticamente. Repita o cenário antes de avançar.

### 4. Faça do chat o ponto de controle da equipe

Leia [coordenação conversacional](CONVERSATIONAL_MISSION_COORDINATION.md), [Conductor](NEXUS_CONDUCTOR.md) e [Composer](COMPOSER_EXECUTION_SPINE.md). Confirme no código e testes o que está ativo, condicionado por flag ou ausente. Trace envio → decisão → promoção → eventos → síntese. Verifique a fronteira atual com Maestro v1. Reutilize o caminho canônico, sem duplicar execução, memória ou ledger. Se faltar contrato no runtime, especifique a lacuna e mantenha o recurso indisponível até integração validada.

1. Mantenha perguntas simples no chat direto. Para pedido explícito de equipe ou trabalho decomponível, apresente proposta editável na conversa com papéis, dependências, contexto compartilhado, permissões, limites e custo conhecido ou desconhecido. Ofereça continuar sozinho, ajustar ou aprovar. Recusar não inicia execução. Mudança de escopo ou custo exige novo consentimento conforme política.
2. Promova uma única vez pelo fluxo existente do Conductor para Mission. Correlacione conversa, projeto, mensagem e execução com identificadores persistentes. Teste clique duplo e reconexão. WorkPlan e Flow refletem a mesma missão. Respeite o agendador e a autoridade de execução vigentes.
3. No projeto de exemplo, A identifica lacunas dos testes e entrega evidências. B verifica as conclusões de A contra os arquivos e solicita informação se faltar algo. Consulte memória autorizada antes de acionar outro agente. Encaminhe solicitações tipadas pela missão, com ContextCapsule mínimo e WorkReceipt por entrega. Proíba criação direta de agentes pelos pares. Limite rodadas, tempo, paralelismo e orçamento. Serialize escritas conflitantes.
4. Mostre no chat a atividade real por agente, dependências, bloqueios e ações disponíveis. Permita abrir detalhes no Flow sem exigir navegação. Ao cancelar, interrompa novas delegações e confirme o estado pelo runtime. Após queda, reidrate por ID e descarte eventos repetidos. Se B falhar, preserve A, identifique revisão pendente e permita repetir só B quando seguro.
5. Consolide uma resposta com evidências, divergências, falhas e pendências. Teste também dois trabalhos independentes em paralelo seguidos de síntese, agente indisponível, limite atingido e tentativa de acesso a outro projeto. Nenhum sucesso inferido por tempo ou silêncio.

### 5. Verifique e entregue

- Compare antes/depois por cenário. Metas propostas para piloto com cinco iniciantes por versão em condições equivalentes são pelo menos quatro conclusões sem ajuda na tarefa de primeira resposta, redução de ações obrigatórias onde houve redundância e nenhuma piora no percurso já configurado. Registre tempos e ressalvas da amostra. Exija zero execução sem consentimento, duplicação, perda de rascunho ou vazamento nos testes. Não homologue com P0/P1 aberto.
- Siga AGENTS.md para componentes, SCSS Modules, acessibilidade, PT-BR/EN/ES e anúncios em featureAnnouncements.ts. Cubra featureReveal, tourTargets e featureAnnouncements. Execute os scripts web de formato, lint, estilos, typecheck, testes e build, além de make web-verify. Para Go valide lint, testes e segurança conforme Makefile. Registre comandos, saídas e falhas anteriores separadamente.
- Faça E2E visual no SHA publicado quando disponível. Sem evidência obrigatória, registre NO_GO. Mantenha a promoção gradual desativável, preserve acesso às missões existentes e teste voltar ao chat direto sem perder histórico.
- Atualize DEV/WORKLOG.md, VERIFY.md, HANDOFF.md e SPECS/ACTIVE.md. Entregue matriz Nexus × Pi Desktop, backlog ordenado, mudanças por ID, métricas, testes, riscos residuais e próxima ação. Distinga diagnóstico, implementação e homologação.
