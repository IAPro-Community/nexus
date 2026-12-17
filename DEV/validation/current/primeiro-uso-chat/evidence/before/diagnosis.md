# Diagnóstico antes — 39a4e635 (perfil descartável, providers reais detectados, sem conta registrada)

Ambiente: Linux x86_64, node v22.17.0, go1.26.12, Chrome headless 1366x850, pt-BR.
Servidor isolado `nexus web --port 0` com NEXUS_DATA_DIR/NEXUS_CONFIG_DIR/NEXUS_STATE_DIR temporários e
`NEXUS_FEATURES_ENABLED=false` (todas as flags opcionais OFF). Nenhum perfil real tocado.

## Cenário 1 — instalação limpa, sem conta nem projeto (sonda 1)
- URL final: `/projects` (ProjectHub). WelcomeModal NÃO foi aberto (welcomeOpen=0), mesmo com
  `localStorage` vazio. O guia só abre depois de um projeto existir (WelcomeModal é montado
  em NexusWorkspaceSession, que retorna ProjectHub antes).
- ProjectHub mostra "Adicionar um repositório local", 2 inputs (caminho, nome), botões
  Procurar Pastas no SO / Escanear Projetos do Sistema / Adicionar Projeto / Verificar novamente /
  Importar sessões existentes / Adicionar conta agy.
- O bloco de prontidão diz "5 provedores instalados" e sugere importar sessões; a mensagem de
  impacto (o que impede conversar) é longa e não há CTA primário "Conversar/Primeira pergunta".
- Não existe qualquer superfície de chat sem projeto (a busca por "[data-workspace-chat]" retornou 0
  em /projects).

## Cenário 2 — conta pronta, pasta fechada (sonda 2)
- Ao abrir `/p/{id}/chat` (deep link), a URL muda para `/overview` e a superfície Chat não monta
  (`hasChat=0`): `validProjectSurfaces` em routes.ts NÃO contém 'chat', então a rota cai em overview.
- O único caminho para o chat é o botão do rail num popover ("Chat" em Ferramentas).
- Overview mostra banner de prontidão ("5 provedores instalados… Configurar contas de IA /
  Guia de primeiros passos / Verificar novamente").

## Cenário 3 — pasta de exemplo aberta; primeira pergunta (sonda 4)
- Abrir o projeto de exemplo (README + tests/sum.test.mjs + package.json, git init) e clicar em
  "Chat" no rail abre o ChatSurface (mas a URL CONTINUA `/overview`, ver acima).
- Enviar "Explique o que é um teste unitário." sem provider autenticado:
  - O turno cai em `delegated turn: delegated task may modify files, but the source session is SAFE
    and cannot forward interactive approvals; the turn stayed with the Lead` (texto cru, em inglês)
    ANTES de qualquer verificação de provider. A mensagem de "sem recurso registrado" só aparece no
    segundo envio: `delegated turn: no eligible registered resource for delegated turn: Nenhum
    recurso registrado está disponível para a tarefa.`
  - O erro não distingue "preciso escolher modo Autônomo" de "não tenho conta conectada"; uma pessoa
    nova não sabe qual é o bloqueio real.
  - Retry ("Tentar novamente") reenvia exatamente o mesmo texto e falha de novo com o mesmo erro.
  - O estado de erro some do cabeçalho assim que o próximo envio começa, e o texto de retry fica
    preso ao erro anterior.
  - Nenhuma UI de colaboração/promoção a Mission: 0 ocorrências de "promissão/equipe/proposta";
    todo pedido de equipe é tratado como um turno único delegado.

## Achados observados no ChatSurface (código 39a4e635)
- `turnsToEvents`: ignorado o payload; ANSI cru do provider chega ao markdown.
- `pollRun`: deadline hard-coded de 11 min, sem AbortController; trocar de thread durante polling
  continua atualizando `turns` da thread antiga (race).
- `startWorkspaceChatRun` no erro 409 (run ativo): `activeRun` não é restaurado do payload, o usuário
  não consegue retomar o acompanhamento após reabrir o app durante um run (o estado real é ignorado).
- `onSend` só limpa `pendingIdempotencyKey` depois do 202; num erro de rede o usuário perde o texto e
  pode gerar chave nova no retry (risco de envio duplicado).

## Cenário 4 — Pi Desktop (referência)
- Produto identificado por distribuição pública: github.com/vastsa/PI-Desktop (v0.25.x; npm/Electron+
  Rust; LGPL-3.0; 7e463dcb HEAD). Sem binário Linux instalado neste ambiente; não foi executado.
- Princípios aproveitáveis do README/estrutura: sessão persistente com fila de prompts, seletor de
  modelo por sessão, @ arquivos, slash commands, delegação a subagentes e "Session Orchestrator"
  (worker sessions paralelas), permissões Allow/Ask/Deny visíveis. Não copiar identidade visual.
- Comparação executada (passos por tarefa) permanece PENDENTE (sem binário/build disponível).
