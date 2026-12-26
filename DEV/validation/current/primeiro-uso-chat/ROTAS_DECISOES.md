# Rastreio de rotas e decisões — primeiro uso até envio/resposta (15/12/2026)

Base `39a4e635` + correções do working tree. Cada linha registra arquivo, símbolo,
condição e ação disponível no ponto de decisão reproduzido em execução (Playwright,
perfil descartável isolado).

| Etapa | Arquivo / símbolo | Condição | Ação disponível | Antes | Depois |
|---|---|---|---|---|---|
| Entrada sem projeto | `web/src/app/NexusWorkspaceSession.tsx` `NexusWorkspaceSessionBody` | `projects.length === 0` | `ProjectHub` + `HubWelcomeMount` | só `ProjectHub` (guia inacessível; `welcomeOpen=0`) | `HubWelcomeMount` abre `WelcomeModal` 1x/instalação e escuta `nexus:open-welcome`; botão "Guia de primeiros passos" no Hub |
| Prontidão | `web/src/features/projects/firstRunReadiness.ts` `deriveFirstRunReadiness` | 7 estados (`checking`, `ready`, `needs-account`, `needs-login`, `verification-unknown`, `needs-provider`, `unavailable`) | `readiness` alimenta `OnboardingGuide` | estado exposto no banner/Hub | inalterado (contrato existente) |
| Deep link do chat | `web/src/app/routes.ts` `validProjectSurfaces` | rota `/p/{id}/chat` | `projectSurface(id,'chat')` | `chat` ausente → fallback `/overview` | `chat` incluído; `routes.chat.test.ts` cobre |
| CTA de primeira pergunta | `web/src/features/overview/ProjectOverviewSurface.tsx` `onOpenChat`; `web/src/app/WorkspaceSurfaceHost.tsx` | Overview | botão "Abrir Chat" | só rail/popover | CTA no Overview (`overview.openChat`, 3 locales) |
| Composer | `web/src/features/chat/ChatSurface.tsx` + `conversation/ConversationSurface.tsx` | `loading=false` | foco no compositor (`shellRef`) | sem foco automático | foco quando pronto, sem roubar foco de outro campo |
| Modo de execução | `ChatSurface.tsx` (`executionMode` SAFE/YOLO) + `workspaceChat.executionMode` | envio em projeto com trabalho que modifica arquivos | seletor no compositor | erro SAFE cru sem dica | erro + `workspaceChat.preflightHint` (modo e conta) |
| Envio direto | `ChatSurface.onSend` → `nexus.startWorkspaceChatRun` → `handlers_workspace_chat_run.go` | pergunta simples (`!isTeamRequest`) | envio único; retry reusa texto, sem auto-reenvio | retryText persistia; 409 genérico | `retryText` limpo no envio; 409 com `active_run` reconecta ao poll real |
| Pedido de equipe | `ChatSurface.tsx` `isTeamRequest` + `proposeTeam` → `POST .../promote` (`handlers_workspace_chat_promote.go`) | pedido explícito de equipe/colaboração | proposta editável (`ChatTeamProposalCard`): papéis, dependências, permissões, limites, custo; Aprovar / Recusar / Continuar sozinho | turno único delegado; `promote=0` | cartão renderiza; `201 POST .../promote` observado; recusa nunca inicia |
| Consentimento | `POST .../promote/{pid}/approve` → `nexus.StartDispatch` (Conductor → WorkPlan → Mission) | aprovação humana | idempotente; goal alterado → 409; admissão bloqueada → `REJECTED` sem run id | n/a | testes Go cobrem dupla aprovação, recusa, cross-project |
| Acompanhamento | `ChatSurface` tracker + `nexus.getRun` poll | `run_id` presente | "Abrir no Flow" (`nexus:open-flow-run` → `FlowRunSurface`); "Cancelar equipe" (`POST .../promote/{pid}/cancel` → `CancelMissionRun`) | n/a | estado real do Runner; cancelamento confirmado pelo runtime |
| Reabertura | `handlers_workspace_chat_sessions.go` GET sessions (`active_run`) + efeito de reattach | reload durante run | retoma poll pelo id | listagem sem `active_run` | `active_run` exposto; teste Go `...ExposesActiveRunForReattach` |
| Fronteira Maestro | `internal/control/web/handlers_workspace_chat_promote.go` | promoção de equipe | Mission via `StartDispatch`/`MissionRunner`; Maestro v1 segue fora do caminho (sem duplicar scheduler/ledger) | n/a | documentado no relatório; sem novo motor |
