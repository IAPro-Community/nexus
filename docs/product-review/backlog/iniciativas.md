# Backlog proposto · Decisões executáveis

Todos os itens estão propostos. Uma pessoa mantenedora com contribuições pontuais é a premissa de capacidade. S indica uma mudança localizada, M exige coordenação de mais de uma camada, L requer entregas separadas. Confiança se refere à existência da necessidade. Não é probabilidade de sucesso. [Ordem e dependências](../17-product-roadmap.md).

## REV-01 · P0 · Reconciliar distribuição e promessa

- **Problema e objetivo.** [Publicação Linux e README](../01-project-history.md) divergem e o [site](../evidence/ecossistema.md) consulta ativos. Um novo usuário deve conseguir identificar a versão instalável e o que terá ao abrir.
- **Escopo.** Release, README, instalação, CLI help, matriz de provedores, referência de download no site. Derivar de tag, SHA, plataforma, artefato, exceções e flags uma tabela única com origem. Não republicar ou alterar a exceção. Descartar inferência por VERSION.
- **Dependência e esforço.** S por repositório, confiança alta. Requer metadados verificáveis da release e revisão editorial. Atraso perpetua instruções incompatíveis.
- **Aceite e teste.** Comparar ativos válidos, API indisponível, prévia sem certificação e configuração padrão. Usuário deve distinguir download, compilação própria e capacidade optativa. Medir divergências verificadas e falhas de instalação por versão.
- **Risco e retorno.** Conteúdo antigo em cache. Invalidar a promessa específica e manter referência explícita ao registro da release se a consulta falhar.

## REV-02 · P0 para delegação · Admissão e consentimento

- **Problema e objetivo.** [400 e 409](../evidence/eng-maestro.md) impedem um envio normal. [ENG-02](../09-security-audit.md) exige avaliar a autorização antes de permitir efeitos. Obter uma admissão comprovável e única.
- **Escopo.** MaestroRoutingPreview, cliente nexusApi, handlers de runs, handoff e testes de contrato. Implementar a [especificação](../specs/delegacao.md). Excluir novo scheduler e repetição cega. Flexibilizar decoder não resolve contagem nem autorização.
- **Dependência e esforço.** M por fatia, confiança alta no erro e média na suficiência dos controles. Validar versão do Bridge, confirmação e reconciliação antes de exposição. Atraso bloqueia a oferta avançada, sem impedir piloto Direct.
- **Aceite e teste.** Exemplo produzido pelo cliente chega ao handler. Contrato positivo, revisão obsoleta, recusa, timeout e reenvio. Medir admissões válidas por tentativa elegível, despachos duplicados e rejeições explicáveis.
- **Risco e retorno.** Custo ou trabalho indevido. Isolar a correção atrás da configuração existente, desativar novas submissões e consultar as anteriores pelo proprietário. Não perder histórico.

## REV-03 · P1 · Devolver controle de leitura ao operador

- **Problema e objetivo.** [UX-01](../evidence/telas/agent-terminal-follow-failure.png) e duas execuções de Follow. Possibilitar pausar e retomar sem tocar na posse.
- **Escopo.** AgentTerminal, sua barra e FeatureHint. Reservar espaço para controles operacionais e mover secundários para menu existente sob restrição de largura. Não remover descoberta global nem forçar clique no teste.
- **Dependência e esforço.** S, confiança alta, independente. Atraso mantém uma ação essencial obstruída.
- **Aceite e teste.** E2E agent-terminal-follow completo, clique, teclado, toque, pausa durante chegada de dados e retomada sem pedido de lease. Exercitar janelas internas e strings longas. Contar sobreposições e entradas emitidas sem autorização, ambas incompatíveis com aceite.
- **Risco e retorno.** Perder acesso ao tour em modo compacto. Reverter composição local e oferecer descoberta pelo menu já disponível.

## REV-04 · P1 · Tornar inequívoco o destino de trabalho

- **Problema e objetivo.** [UX-02](../evidence/telas/ramo.png). Distinguir ramo padrão e HEAD real em qualquer entrada da tarefa.
- **Escopo.** NexusShell, ProjectOverviewSurface, WorkspaceTaskbar e menu Git. Compartilhar a observação vigente do projeto. Não criar outro polling ou mudar checkout. Substituir toda ausência por main produziria indicação falsa.
- **Dependência e esforço.** M, confiança alta na divergência e baixa na incidência. Verificar contrato atual de leitura Git. Atraso mantém risco de erro de contexto.
- **Aceite e teste.** Comparar com Git em repositório vazio, branch diferente do padrão, worktree, HEAD destacado e indisponibilidade. Testar troca rápida entre projetos e resposta antiga. Medir inconsistências simultâneas, pedidos adicionais e identificação correta pelo participante.
- **Risco e retorno.** Cache antigo em projeto vizinho. Remover indicador redundante até confirmar observação, manter preferência no editor do projeto.

## REV-05 · P1 · Primeiro resultado sem configuração obrigatória desnecessária

- **Problema e objetivo.** [UX-03 a 06](../06-ux-ui-audit.md). O guia sem CLI avança para contas e possui tablist inválida. Oferecer percurso local ou conexão consciente.
- **Escopo.** WelcomeModal, Project Hub, Nova Sessão IA e mensagens de erro segundo [especificação](../specs/primeiro-resultado.md). Manter balanceamento acessível quando aplicável. Evitar outro assistente e redesign total.
- **Dependência e esforço.** M, confiança alta nos sintomas e média no benefício. Usar REV-01 para instruções e EXP-02 para comparação. Atraso prejudica interpretação do piloto.
- **Aceite e teste.** Perfil vazio, uma CLI sem login, várias contas, importação recusada, caminho inválido. Rodar axe com guia visível, teclado, zoom e idiomas. Medir desistências, orientação necessária e tempo até resultado aceito.
- **Risco e retorno.** Ocultar caminhos avançados. Preservar acesso por menu, restaurar ordem anterior independentemente das correções semânticas.

## REV-06 · P1 · Validar a vantagem de continuidade

- **Problema e objetivo.** [HIP-01 a 05](../02-problem-discovery.md) e FUN-082. Saber se a pessoa retomaria e aceitaria trabalho com menos esforço do que na própria CLI.
- **Escopo.** Pesquisa, Direct, sessões, histórico e revisão de diff. Executar [EXP-01 a 04 e 06](../19-validation-strategy.md), usando protótipo descartável do resumo. Não criar backend de telemetria, segunda memória ou compromisso comercial. Downloads não substituem retorno.
- **Dependência e esforço.** M, confiança baixa na demanda. Iniciar entrevistas consentidas em paralelo. Para piloto funcional verificar REV-03/04/05 e provedor elegível. Adiar perpetua investimento sem evidência de adoção.
- **Aceite e teste.** Planilha pseudônima, casos negativos e comparação pareada de ordem alternada. Separar reanexação, retomada e nova sessão. Medir North Star, esforço, rejeições corretas, repetição, custo e retorno voluntário. Encerrar com decisão registrada, inclusive se for não avançar.
- **Risco e retorno.** Viés de recrutamento e vazamento de conteúdo. Usar projetos autorizados e minimização, parar diante de falha de privacidade, retirar protótipo e eliminar dados segundo consentimento.

## REV-07 · P1 · Reduzir risco na cadeia de desenvolvimento

- **Problema e objetivo.** [ENG-05](../09-security-audit.md). Avaliar o alerta alto de es-toolkit via commitlint e três moderados sem confundir toolchain e produto.
- **Escopo.** Lock de web, lint, hooks e CI. Localizar consumidores, escolher atualização compatível com correção ou isolar o job. [Advisory](https://github.com/advisories/GHSA-mc5p-3gj7-h877) registra correção em 1.53.1. Descartar atualização geral sem evidência. Não modificar contratos do Core.
- **Dependência e esforço.** S–M, confiança alta nos avisos, exposição não demonstrada. Requer revisão de licença e compatibilidade. Atraso mantém alerta alto na verificação de supply chain.
- **Aceite e teste.** Instalação congelada, auditoria total e de produção, teste de commits válidos e inválidos, lint e build reproduzível. Registrar alertas residuais com decisão e responsável.
- **Risco e retorno.** Incompatibilidade de hooks. Reverter pins em conjunto e manter job afetado isolado até uma versão validada.

## REV-08 · P2 · Separar responsabilidades do terminal

- **Problema e objetivo.** [ENG-03](../08-code-quality-audit.md). Reduzir o número de comportamentos concorrentes a avaliar ao mudar uma mensagem.
- **Escopo.** Handler de terminal e launcher, uma fronteira por alteração segundo [plano](../18-refactoring-plan.md). Não substituir WebSocket, PTY ou servidor de sessão. Uma nova camada de serviço aumentaria coordenação.
- **Dependência e esforço.** M por fatia, confiança média. Requer REV-03 e traços de caracterização. Antecipar sem mudança funcional consumiria capacidade de validação.
- **Aceite e teste.** Dois clientes, reconexão, resize, replay, promoção e encerramento sob race. Comparar ordem, propriedade, duplicatas, recursos pendentes e regressões por alteração.
- **Risco e retorno.** Bloqueio ou perda de entrada. Reverter a extração individual sem migrar estado.

## REV-09 · P2 antes de migração · Provar restauração

- **Problema e objetivo.** [ENG-06](../09-security-audit.md). Demonstrar que reverter binário também preserva o estado recuperável.
- **Escopo.** Store, migrações, updater, backup SQLite consistente e evidências. Excluir dados reais. Cópia do arquivo principal em uso não oferece garantia de WAL consistente.
- **Dependência e esforço.** M, confiança média. Fixar origem publicada, destino e fixture com projetos, custos, revisões e runs pendentes. Adiamento impede afirmar rollback integral.
- **Aceite e teste.** Avançar em cópia, interromper migração, recuperar em outro diretório, abrir com versão anterior. Comparar invariantes, duração, bytes e ausências. Nenhum run reiniciado automaticamente.
- **Risco e retorno.** Perda de compatibilidade. Manter original intocado e impedir cutover irreversível quando a verificação falhar.

## REV-10 · P3 · Controlar crescimento do frontend

- **Problema e objetivo.** [ENG-04](../08-code-quality-audit.md), [orçamento CSS](../11-performance-costs.md) e FUN-081. Recuperar margem e reduzir importações cíclicas.
- **Escopo.** ContextDrawer, agregador, fronteiras de features, estilos mais caros e rota experimental. Primeiro atribuir bytes por módulo. Não apagar módulos só por análise estática ou aumentar o limite para passar.
- **Dependência e esforço.** S por grupo, confiança alta no orçamento, média na economia. Se build ultrapassar o teto, tratar a causa antes de integrar a mudança que rompeu o limite.
- **Aceite e teste.** Repetir build:check-budget e grafo, comparar foco, contraste, carregamento e links. Remover spike apenas com alternativa provada. Acompanhar bytes e ciclos em relação ao SHA anterior.
- **Risco e retorno.** Cascata visual ou import indireto. Reverter cada grupo e restaurar alias de rota se necessário.

## REV-11 · P4 · Testar valor de intervenção remota e suporte

- **Problema e objetivo.** [EXP-05/06](../19-validation-strategy.md). Descobrir se urgência fora do computador ou suporte de compatibilidade justifica custo contínuo.
- **Escopo.** Protótipo sem conexão, papéis, entrada móvel e entrevista com possível comprador. Separar compra de suporte de demanda por controle remoto. Não abrir túnel público, construir SaaS ou cobrar no experimento.
- **Dependência e esforço.** S na descoberta e L se virar produto, confiança baixa. Depende de REV-06, revogação verificável e política de privacidade antes de qualquer piloto conectado. Antecipar adicionaria custo fixo.
- **Aceite e teste.** Pessoa explica quem vê, age e revoga. Confrontar incidentes reais com esperar pelo host e registrar compromisso concreto, tempo de suporte e confusões de privilégio.
- **Risco e retorno.** Exposição e disponibilidade excessiva. Suspender expansão e descartar protótipo. Qualquer falha comprovada de segurança no produto atual sobe para P0 independentemente desta hipótese.
