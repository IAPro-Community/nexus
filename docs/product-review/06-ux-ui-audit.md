# 06 · A primeira decisão do usuário

A experiência mais convincente nesta máquina foi voltar ao terminal com a saída preservada. A tela que aparece primeiro, porém, pede uma instalação antes de mostrar esse benefício. A conclusão vale para um perfil limpo sem CLI de IA. [Execução e limites](evidence/testes.md) · [Pareceres](evidence/pareceres-campo.md).

## Percurso observado

No Chrome em português, 1366 × 768, movimento reduzido, o guia abriu com foco visível no botão de fechar. Avançar abriu contas mesmo sem provedor. Escape liberou o Hub. Introduzi um diretório inválido e corrigi o mesmo campo para uma pasta Git descartável. A visão geral abriu. Em Nova Sessão IA vi uma recomendação sem conta elegível e fechei com Escape. Um clique em Terminal do Projeto iniciou um shell real. O comando `echo NEXUS_OK` produziu saída. Troquei de aba, redimensionei para 390 × 844, abri Maestro e configurações, retornei e recarreguei. A saída continuou disponível em uma superfície. Encerrar o shell foi uma ação explícita.

No caminho válido há quatro ações até pedir o shell, contando dispensar guia, preencher caminho uma vez, adicionar e abrir terminal. É uma decomposição da tarefa. O percurso exploratório incluiu erros intencionais. O tempo humano até uma primeira entrega de IA continua desconhecido.

[Guia](evidence/telas/inicio.png) → [Hub](evidence/telas/hub.png) → [projeto](evidence/telas/projeto.png) → [sessão sem conta](evidence/telas/sessao.png) → [terminal](evidence/telas/ramo.png) → [recarregamento](evidence/telas/reload.png).

![Terminal do projeto com o branch real no Git e na barra inferior e o padrão no topo](evidence/telas/ramo.png)

## Achados priorizados

| ID e gravidade | Evidência e impacto na jornada | Mudança proposta e critério de validação |
|---|---|---|
| UX-01 alta | [Falha de interação](evidence/telas/agent-terminal-follow-failure.png) no agente de teste. A ação Novidades intercepta Pausar rolagem. Usuário que tenta ler saída antiga perde o controle do acompanhamento. | Dar prioridade ao comando operacional. Levar itens secundários ao menu existente. Clique normal e teclado devem pausar e retomar sem adquirir controle de escrita, inclusive em janela estreita. |
| UX-02 alta | [Git e rodapé em master, topo em main](evidence/telas/ramo.png). [NexusShell](../../web/src/app/NexusShell.tsx#L163) usa a preferência e [WorkspaceTaskbar](../../web/src/workspace/WorkspaceTaskbar.tsx#L52) distingue HEAD. Risco de interpretar errado o destino de uma ação. Nenhuma escrita indevida observada. | Rotular ramo padrão somente na configuração. Mostrar HEAD observado com origem e estado desconhecido quando necessário. Testar projeto vazio, mudança externa, worktree e HEAD destacado. |
| UX-03 alta para tecnologia assistiva | [axe do guia](evidence/telas/inicio.json) sinaliza filhos inválidos de tablist como critical e salto de título como moderate. [WelcomeModal](../../web/src/app/modals/WelcomeModal.tsx#L74). O último rótulo também aparece cortado no [primeiro quadro](evidence/telas/inicio.png). | Reutilizar abas acessíveis ou grupo de botões comum. Validar foco, seleção, setas quando forem abas, Escape, retorno de foco, zoom de 200% e leitor de tela. |
| UX-04 média | [Contas](evidence/telas/contas.png) depois de avançar com zero provedores e [sessão](evidence/telas/sessao.png) sugerindo escolha explícita sem conta disponível. Pode induzir esforço inútil. | Oferecer continuar localmente e conectar provedor, mostrando saldo e balanceamento só onde aplicáveis. Fazer participante explicar o que pode rodar e chegar ao primeiro resultado sem assistência. |
| UX-05 média | [Erro de caminho](evidence/telas/erro.png) em inglês técnico no fluxo PT-BR. [Maestro ausente](evidence/telas/maestro.png) mistura diagnóstico técnico e apresentação de capacidades. | Mensagem localizada, ação recuperável e detalhe técnico opcional. Corrigir sem perder o caminho. Repetir sem Maestro e confirmar que nenhum trabalho é despachado. |
| UX-06 média | [Hub](evidence/telas/hub.json) tem dois tipos de alerta de landmarks. [Celular](evidence/telas/mobile.png) preserva o texto do terminal, mas corta títulos. Com quatro abas, houve controles fora dos 390 px, mesmo com largura da página igual a 390. Não foi comprovada inacessibilidade por rolagem interna. | Landmark principal, título e aba ativa visíveis. Navegar com teclado, toque e ampliação por todas as abas sem perder contexto. Validar em aparelho físico antes de declarar suporte. |

## Outras jornadas e controles

- **Administração e permissões.** Abrimos [Acesso Remoto](evidence/telas/remoto.png) sem ativar túnel, publicar link ou conceder acesso. No cenário de agente, visualizar um runtime parado não o reiniciou e anexar a projeção ativa não pediu posse antes da falha UX-01. Validar revogação real em laboratório fechado.
- **Configuração.** [Preferências](evidence/telas/config.png), temas, densidade, acordeão e modo sistema passaram no cenário de hardening. [Balanceamento](evidence/telas/accounts-balancing.png) e [cancelamento móvel](evidence/telas/direct-session-cancel-mobile.png) usaram contas simuladas. Não foram testados logins reais.
- **Orquestração.** [Composer compacto](evidence/telas/e2e_surface_work_390x844.png), [Flow](evidence/telas/e2e_surface_flow_graph.png) e [evidência da missão](evidence/telas/mission-attention-opened-mission.png) dependem de capacidades optativas e dados controlados. A validação de interface não cobre [admissão ao Maestro](evidence/eng-maestro.md).
- **Recuperação.** Testes de chunk obsoleto, erro de [Hub estreito](evidence/telas/e2e_project_hub_error_775x483.png) e snapshots exercitam recuperação. O teste de snapshots preservou o ID ativo e manteve o runtime encerrado parado. Falta observar o entendimento da espera em redes lentas e após interrupção real de provedor.
- **Escopo visual.** [Projeto](evidence/telas/projeto.json) e [sessão](evidence/telas/sessao.json) não apresentaram violações automáticas nesse estado. Há verificações inconclusivas. O teste de [hardening](../../web/scripts/e2e-hardening-verify.mjs#L476) exclui xterm e oculta o guia no preparo. Não equivale a conformidade WCAG, a testar todos os temas nem a certificar Wails.
- **Mudança posterior.** [Inbox em português](evidence/telas/delta-c22f6c8e.png) é do commit [c22f6c8e](https://github.com/IAPro-Community/nexus/commit/c22f6c8e), em ensaio separado com atenção simulada. O teste cobriu 24 combinações e resposta única. Em [c78c2111](evidence/testes.md) observa-se também devolução de controle ao computador. Reavaliar UX-06 em aparelho físico.

## Proposta conceitual para teste

| Estado | Ação principal | Alternativa | Informação secundária |
|---|---|---|---|
| Sem projeto | Abrir pasta | Conectar CLI | Requisitos detectados |
| Projeto sem CLI | Abrir terminal local | Configurar provedor | Caminho e ramo ativo |
| Projeto com sessão interrompida | Retomar sessão identificada | Nova sessão | Última atividade, posse e motivo da pausa |
| Aguardando decisão | Revisar solicitação | Manter em espera | Destino, efeitos e custo conhecidos |

Ordem proposta para protótipo. Conservar acesso por teclado, recursos avançados por escolha, consentimentos e tours opcionais. Medir contra a experiência registrada em [19](19-validation-strategy.md).
